// SPDX-License-Identifier: Apache-2.0
package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/oci"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/runner"
)

type doctorRow struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Pass     bool   `json:"pass"`
	Critical bool   `json:"critical"` // P0 capability
	Detail   string `json:"detail"`
	Remedy   string `json:"remedy,omitempty"`
}

// cmdDoctor diagnoses required capabilities with stable codes (FR-030).
// Exit 0 only when every P0 capability is available.
func (g *Global) cmdDoctor(ctx context.Context, args []string) error {
	imageRef := "assureweave-runner:" + Version
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--runner-image" && i+1 < len(args):
			i++
			imageRef = args[i]
		default:
			return errUsage("doctor: unknown argument %q", args[i])
		}
	}
	var rows []doctorRow
	add := func(id, name string, pass, critical bool, detail, remedy string) {
		rows = append(rows, doctorRow{ID: id, Name: name, Pass: pass, Critical: critical, Detail: detail, Remedy: remedy})
	}

	add("DOC-OS", "operating system", runtime.GOOS == "linux" && runtime.GOARCH == "amd64", true,
		fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH), "the declared channel is linux/amd64 only")

	cpus := runtime.NumCPU()
	add("DOC-CPU", "logical CPUs", cpus >= 2, true, fmt.Sprintf("%d available (2 required)", cpus), "provide at least 2 CPUs")

	wd, werr := os.Getwd()
	writable := false
	if werr == nil {
		probe := filepath.Join(wd, ".aw-doctor-probe")
		if f, err := os.Create(probe); err == nil {
			_ = f.Close()
			_ = os.Remove(probe)
			writable = true
		}
	}
	add("DOC-FSW", "working directory writable", writable, true, wd, "run from a writable directory")

	eng := oci.NewDockerEngine()
	engCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	ver, eerr := eng.Info(engCtx)
	add("DOC-ENGINE", "container engine reachable", eerr == nil, true, ver, "start a Docker-compatible engine; there is no host execution fallback")

	imageOK := false
	imageDetail := "engine unreachable"
	var imageID string
	if eerr == nil {
		id, ierr := eng.ResolveImage(engCtx, imageRef)
		if ierr != nil {
			id, ierr = eng.ResolveImage(engCtx, "assureweave-runner:dev")
		}
		if ierr == nil {
			imageOK = true
			imageID = id
			imageDetail = id
		} else {
			imageDetail = "image " + imageRef + " not loaded"
		}
	}
	add("DOC-IMAGE", "runner image loaded", imageOK, true, imageDetail, "docker load -i runner-image.oci.tar")

	constraintOK := false
	constraintDetail := "not attempted"
	if imageOK {
		probeCtx, pcancel := context.WithTimeout(ctx, 30*time.Second)
		spec := runner.Spec{
			Obligation: probeObligation(),
			Image:      imageID,
			SourceDir:  wd,
			RunName:    "aw-doctor-probe",
			WorkPath:   filepath.Join(os.TempDir(), "aw-doctor"),
		}
		obs, perr := runner.Execute(probeCtx, eng, spec)
		pcancel()
		if perr == nil && obs.Executed && obs.ExitCode == 0 {
			constraintOK = true
			constraintDetail = "nonroot, cap-drop, no-network, read-only, resource-limited container ran"
		} else if perr != nil {
			constraintDetail = perr.Error()
		} else {
			constraintDetail = fmt.Sprintf("probe exit %d (%s)", obs.ExitCode, obs.InfraMsg)
		}
	}
	add("DOC-ISOLATE", "constrained container run", constraintOK, true, constraintDetail, "engine must enforce --network=none, --user, --cap-drop, --read-only, cgroup limits")

	allPass := true
	for _, r := range rows {
		if r.Critical && !r.Pass {
			allPass = false
		}
	}

	if g.JSON {
		rvs := make([]any, 0, len(rows))
		for _, r := range rows {
			rvs = append(rvs, map[string]any{"id": r.ID, "name": r.Name, "pass": r.Pass, "critical": r.Critical, "detail": r.Detail, "remedy": r.Remedy})
		}
		if err := g.emitJSON(map[string]any{"schema_version": "1.0", "all_pass": allPass, "rows": rvs}); err != nil {
			return err
		}
	} else {
		for _, r := range rows {
			mark := "PASS"
			if !r.Pass {
				mark = "FAIL"
			}
			_, _ = fmt.Fprintf(g.Stdout, "%-4s %-12s %-32s %s\n", mark, r.ID, r.Name, r.Detail)
			if !r.Pass && r.Remedy != "" {
				_, _ = fmt.Fprintf(g.Stdout, "     remedy: %s\n", r.Remedy)
			}
		}
	}
	if !allPass {
		// The capability table above is the authoritative output; only the
		// exit code carries the failure so stdout stays one JSON value.
		return &CmdError{Code: ExitInfra, Stage: "doctor", Message: "one or more required capabilities are unavailable", Recovery: "apply the printed remedies", Silent: true}
	}
	return nil
}

// probeObligation is the minimal constrained-run capability probe.
func probeObligation() *ceir.Obligation {
	return &ceir.Obligation{
		ID: "DOCTOR-PROBE", Type: ceir.ObBehavior, Criticality: "noncritical",
		ArtifactStage: ceir.StageSource,
		Command: ceir.Command{
			Argv: []string{"/bin/awtool", "version"}, TimeoutSeconds: 20,
			MaxOutputBytes: 4096, CPUs: 1, MemoryBytes: 32 << 20, Pids: 8, TmpfsBytes: 1 << 16,
		},
		Oracle:               ceir.Oracle{Type: ceir.OracleExitCode, AllowedExitCodes: []int64{0}},
		ExpectedEvidenceType: ceir.EvNative,
	}
}
