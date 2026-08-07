// SPDX-License-Identifier: Apache-2.0
package runner

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/fstree"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/oci"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/oracle"
)

// interruptDelay is when the interrupt_action fault kills the action. The
// recovery fixture's action must hold its vulnerable window open longer
// than this (e.g. awtool restore --slow-ms 1500), making the schedule
// deterministic in practice.
const interruptDelay = 300 * time.Millisecond

// ExecuteRecovery orchestrates a recovery_transition obligation (WF-04):
// for the normal schedule and each declared fault point, it copies the
// declared fixture to a disposable state volume, applies the fault, runs
// the action, observes post/last-good state, and runs compensation once
// where declared. Host project state is never the test subject.
func ExecuteRecovery(ctx context.Context, eng oci.Engine, spec Spec) (*oracle.Observation, error) {
	ob := spec.Obligation
	rt := ob.Oracle.Recovery
	if rt == nil {
		return nil, fmt.Errorf("obligation %s lacks recovery declaration", ob.ID)
	}
	fixtureSrc := filepath.Join(spec.SourceDir, filepath.FromSlash(rt.Fixture))

	obs := &oracle.Observation{ObligationID: ob.ID, Executed: true, Recovery: &oracle.RecoveryObservation{}}

	schedules := []ceir.FaultPoint{{ID: "NORMAL", Kind: "none"}}
	schedules = append(schedules, rt.FaultPoints...)

	for _, fp := range schedules {
		res, err := runSchedule(ctx, eng, spec, rt, fixtureSrc, fp)
		if err != nil {
			obs.Executed = false
			obs.StartErr = true
			obs.InfraMsg = fmt.Sprintf("schedule %s: %v", fp.ID, err)
			return obs, nil
		}
		obs.Recovery.Schedules = append(obs.Recovery.Schedules, *res)
	}
	return obs, nil
}

func runSchedule(ctx context.Context, eng oci.Engine, spec Spec, rt *ceir.RecoveryTransition, fixtureSrc string, fp ceir.FaultPoint) (*oracle.ScheduleResult, error) {
	res := &oracle.ScheduleResult{ID: fp.ID, Kind: fp.Kind}
	stateDir := filepath.Join(spec.WorkPath, "state-"+SanitizeName(fp.ID))
	if err := PrepareWritableDir(stateDir); err != nil {
		return nil, err
	}
	if err := copyDir(fixtureSrc, stateDir); err != nil {
		return nil, fmt.Errorf("materialize fixture: %w", err)
	}
	if err := openTreeToSandbox(stateDir); err != nil {
		return nil, err
	}

	// Precondition: the materialized fixture must match the declaration.
	pre, _, err := fstree.Digest(stateDir, nil)
	if err != nil {
		return nil, err
	}
	if pre != rt.PreconditionTree {
		return nil, fmt.Errorf("precondition tree %s != declared %s", pre, rt.PreconditionTree)
	}

	if fp.Kind == "corrupt_input" {
		target := filepath.Join(stateDir, filepath.FromSlash(fp.Target))
		data, err := os.ReadFile(target)
		if err != nil || len(data) == 0 {
			return nil, fmt.Errorf("corrupt_input target unreadable: %v", err)
		}
		data[0] ^= 0xff
		if err := os.WriteFile(target, data, 0o666); err != nil {
			return nil, err
		}
	}

	start := time.Now()
	var actionCtx context.Context
	var cancel context.CancelFunc
	if fp.Kind == "interrupt_action" {
		actionCtx, cancel = context.WithTimeout(ctx, interruptDelay)
	} else {
		actionCtx, cancel = context.WithTimeout(ctx, time.Duration(rt.BudgetMS)*time.Millisecond)
	}
	defer cancel()

	actionSpec := spec
	actionSpec.StateDir = stateDir
	actionSpec.OutputsDir = ""
	actionSpec.WorkPath = filepath.Join(spec.WorkPath, "cap-"+SanitizeName(fp.ID))
	actionSpec.RunName = spec.RunName + "-" + SanitizeName(fp.ID)
	actionObs, err := executeArgv(actionCtx, eng, actionSpec, spec.Obligation.Command.Argv)
	if err != nil {
		return nil, err
	}
	// A genuine engine start failure (daemon unreachable, retries exhausted)
	// returns StartErr with Executed=false and ExitCode 0. Recording that as a
	// completed action would digest the untouched fixture, match LastGoodTree,
	// and pass the schedule though no container ever ran -- a false recovery
	// pass. An interrupt fault also arrives via StartErr but sets Executed, so
	// guard on Executed to let interrupts through while failing real start
	// errors closed. The caller maps this error to an invalid observation.
	if actionObs.StartErr && !actionObs.Executed {
		return nil, fmt.Errorf("action container did not start: %s", actionObs.InfraMsg)
	}
	res.ActionExit = actionObs.ExitCode
	res.ActionTimedOut = actionObs.TimedOut
	res.DurationMS = time.Since(start).Milliseconds()

	post, _, err := fstree.Digest(stateDir, nil)
	if err != nil {
		return nil, err
	}
	res.PostTree = post
	lastGood, _, err := fstree.Digest(filepath.Join(stateDir, filepath.FromSlash(rt.LastGoodPath)), nil)
	if err != nil {
		res.LastGoodTree = "unreadable"
	} else {
		res.LastGoodTree = lastGood
	}

	// Compensation runs exactly once, on fault schedules, when declared.
	if fp.Kind != "none" && len(rt.Compensation) > 0 {
		compSpec := actionSpec
		compSpec.WorkPath = filepath.Join(spec.WorkPath, "comp-"+SanitizeName(fp.ID))
		compSpec.RunName = spec.RunName + "-c-" + SanitizeName(fp.ID)
		compCtx, compCancel := context.WithTimeout(ctx, time.Duration(rt.BudgetMS)*time.Millisecond)
		compObs, err := executeArgv(compCtx, eng, compSpec, rt.Compensation)
		compCancel()
		if err != nil {
			return nil, err
		}
		// Same fail-closed guard as the action run: a compensation container
		// that never started must not be recorded as CompensationRan with exit 0.
		if compObs.StartErr && !compObs.Executed {
			return nil, fmt.Errorf("compensation container did not start: %s", compObs.InfraMsg)
		}
		res.CompensationRan = true
		res.CompensationExit = compObs.ExitCode
		// Re-observe state after compensation: last-good must still hold.
		if lg, _, err := fstree.Digest(filepath.Join(stateDir, filepath.FromSlash(rt.LastGoodPath)), nil); err == nil {
			res.LastGoodTree = lg
		}
	}
	return res, nil
}

// executeArgv runs one container with an explicit argv override.
func executeArgv(ctx context.Context, eng oci.Engine, spec Spec, argv []string) (*oracle.Observation, error) {
	obCopy := *spec.Obligation
	cmd := obCopy.Command
	cmd.Argv = argv
	obCopy.Command = cmd
	specCopy := spec
	specCopy.Obligation = &obCopy
	return Execute(ctx, eng, specCopy)
}

// copyDir copies a tree with sandbox-writable permissions, for material
// the container must be able to modify (recovery fixtures, mounted inputs).
func copyDir(src, dst string) error {
	_, entries, err := fstree.Digest(src, nil)
	if err != nil {
		return err
	}
	for _, e := range entries {
		to := filepath.Join(dst, filepath.FromSlash(e.Path))
		if e.Type == "d" {
			if err := os.MkdirAll(to, 0o777); err != nil {
				return err
			}
			continue
		}
		data, err := os.ReadFile(filepath.Join(src, filepath.FromSlash(e.Path)))
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(to), 0o777); err != nil {
			return err
		}
		if err := os.WriteFile(to, data, 0o666); err != nil {
			return err
		}
	}
	return nil
}

// openTreeToSandbox makes every entry beneath root accessible to the
// container's nonroot uid. root sits inside the 0700 run workspace, so
// this does not expose data to other host users.
func openTreeToSandbox(root string) error {
	return filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return os.Chmod(p, 0o777)
		}
		return os.Chmod(p, 0o666)
	})
}

// copyDirPrivate copies a tree with user-private permissions, for material
// retained in the state root (collected outputs, evidence). The state root
// is 0700, and retained files stay 0600 (TB-05).
func copyDirPrivate(src, dst string) error {
	_, entries, err := fstree.Digest(src, nil)
	if err != nil {
		return err
	}
	for _, e := range entries {
		to := filepath.Join(dst, filepath.FromSlash(e.Path))
		if e.Type == "d" {
			if err := os.MkdirAll(to, 0o700); err != nil {
				return err
			}
			continue
		}
		data, err := os.ReadFile(filepath.Join(src, filepath.FromSlash(e.Path)))
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
			return err
		}
		if err := os.WriteFile(to, data, 0o600); err != nil {
			return err
		}
	}
	return nil
}
