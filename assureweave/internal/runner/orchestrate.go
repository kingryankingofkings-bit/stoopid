// SPDX-License-Identifier: Apache-2.0
package runner

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/canon"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/fstree"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/graph"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/oci"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/oracle"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/policy"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/redact"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/store"
)

// Options configures an execution.
type Options struct {
	Workers    int
	FailFast   bool
	Only       map[string]bool // nil = all
	Progress   io.Writer       // human progress (stderr); nil = silent
	NDJSONPath string          // optional lifecycle event file
	Epoch      string          // SOURCE_DATE_EPOCH value ("" = real time)
}

// Executor runs a compiled plan against a state root.
type Executor struct {
	Engine      oci.Engine
	Store       *store.Store
	Plan        *graph.Plan
	SourceDir   string // absolute validated source root
	ContractDir string // directory containing assureweave.json (import files)
	Image       string // engine image ID (must equal contract pin)
	Redactor    *redact.Redactor
	Opts        Options

	events *eventWriter
}

// RunOutput is the result of a source-stage or package-stage execution.
type RunOutput struct {
	RunID    string
	Run      *store.Run
	Evidence map[string]*policy.Evidence
	// ArtifactPaths maps produced artifact IDs to collected host paths.
	ArtifactPaths map[string]string
}

// RunID derives the deterministic run identity: graph, source, image and
// stage. The exclusive store lock serializes writers, so no nonce is needed
// for collision avoidance, and resumed runs reuse the same ID by
// construction (FR-031).
func RunID(graphDigest, sourceDigest, image, stage string) string {
	b, _ := canon.MarshalCanonical(map[string]any{
		"graph": graphDigest, "source": sourceDigest, "image": image, "stage": stage, "v": "1",
	})
	return canon.SHA256Hex(b)
}

func (x *Executor) progressf(format string, a ...any) {
	if x.Opts.Progress != nil {
		_, _ = fmt.Fprintf(x.Opts.Progress, format+"\n", a...)
	}
}

// now returns the evidence timestamp: SOURCE_DATE_EPOCH-normalized when set
// (reproducible identity, DR-002/ADR-006), real UTC otherwise. Real timing
// always goes to the journal and NDJSON events.
func (x *Executor) now() string {
	if x.Opts.Epoch != "" {
		if sec, err := strconv.ParseInt(x.Opts.Epoch, 10, 64); err == nil {
			return time.Unix(sec, 0).UTC().Format(time.RFC3339)
		}
	}
	return time.Now().UTC().Format(time.RFC3339)
}

func (x *Executor) evDuration(realMS int64) int64 {
	if x.Opts.Epoch != "" {
		return 0
	}
	return realMS
}

// VerifySource executes every source-stage obligation in dependency order
// with bounded deterministic parallelism (FR-012, FR-013).
func (x *Executor) VerifySource(ctx context.Context, sourceDigest string) (*RunOutput, error) {
	return x.execute(ctx, sourceDigest, ceir.StageSource, "", "")
}

// VerifyPackage executes package-stage obligations against an extracted
// package directory bound to the final artifact digest (FR-017).
func (x *Executor) VerifyPackage(ctx context.Context, sourceDigest, pkgDir, artifactDigest string) (*RunOutput, error) {
	return x.execute(ctx, sourceDigest, ceir.StagePackage, pkgDir, artifactDigest)
}

func (x *Executor) execute(ctx context.Context, sourceDigest, stage, pkgDir, artifactDigest string) (*RunOutput, error) {
	plan := x.Plan
	runID := RunID(plan.GraphDigest, sourceDigest, x.Image, stage)
	run, err := x.Store.CreateRun(runID)
	if err != nil {
		return nil, err
	}
	if x.Opts.NDJSONPath != "" {
		ew, err := newEventWriter(x.Opts.NDJSONPath)
		if err != nil {
			return nil, err
		}
		defer func() { _ = ew.Close() }()
		x.events = ew
	}

	var order []string
	if stage == ceir.StageSource {
		order = plan.TopoSource
	} else {
		order = plan.TopoPackage
	}
	selected := map[string]bool{}
	for _, id := range order {
		if x.Opts.Only == nil || x.Opts.Only[id] {
			selected[id] = true
		}
	}

	// Resume: a prior interrupted run's committed nodes are reused after
	// digest verification; a completed prior run re-executes non-cacheable
	// obligations (cache policy, SC-08).
	committed, err := run.CommittedEvidence()
	if err != nil {
		return nil, err
	}
	priorComplete := false
	if _, err := os.Stat(filepath.Join(run.Dir, "result.json")); err == nil {
		priorComplete = true
	}
	evidence := map[string]*policy.Evidence{}
	reused := map[string]bool{}
	for oid := range committed {
		ob := plan.Contract.ObligationByID(oid)
		if ob == nil || !selected[oid] {
			continue
		}
		if priorComplete && !ob.Cacheable {
			continue // re-execute: cross-run reuse denied for non-cacheable
		}
		data, err := os.ReadFile(run.EvidencePath(oid))
		if err != nil {
			continue
		}
		ev, err := policy.DecodeEvidence(data)
		if err != nil {
			continue
		}
		ev.CacheHit = true
		evidence[oid] = ev
		reused[oid] = true
	}

	// Dependency state tracking.
	type nodeState struct {
		state string
	}
	states := map[string]*nodeState{}
	var mu sync.Mutex
	depsOK := func(ob *ceir.Obligation) (ready bool, blockedBy string) {
		for _, dep := range ob.DependsOn {
			depOb := plan.Contract.ObligationByID(dep)
			if depOb.ArtifactStage != stage {
				continue // cross-stage deps checked by pack pipeline
			}
			if !selected[dep] {
				return false, dep
			}
			st, done := states[dep]
			if !done {
				return false, ""
			}
			if st.state != ceir.StatePass {
				return false, dep
			}
		}
		return true, ""
	}

	workers := x.Opts.Workers
	if workers < 1 {
		workers = 1
	}
	if workers > ceir.MaxWorkers {
		workers = ceir.MaxWorkers
	}

	pending := map[string]bool{}
	for _, id := range order {
		if selected[id] && !reused[id] {
			pending[id] = true
		}
	}
	for oid := range reused {
		states[oid] = &nodeState{state: evidence[oid].State}
		x.progressf("reuse   %s (committed, digest-verified)", oid)
	}

	artifactPaths := map[string]string{}
	failFastTripped := false
	consecutiveInfra := 0

	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup

	for len(pending) > 0 {
		// Deterministic ready set.
		var ready []string
		mu.Lock()
		for _, id := range order {
			if !pending[id] {
				continue
			}
			ob := plan.Contract.ObligationByID(id)
			ok, blockedBy := depsOK(ob)
			if ok {
				ready = append(ready, id)
			} else if blockedBy != "" {
				// Dependency reached a non-pass terminal state: skip.
				delete(pending, id)
				states[id] = &nodeState{state: ceir.StateSkipped}
				ev := x.skeletonEvidence(ob, sourceDigest, artifactDigest)
				ev.State = ceir.StateSkipped
				ev.SkipReason = "dependency " + blockedBy + " did not pass"
				ev.Detail = ev.SkipReason
				evidence[id] = ev
				x.commitEvidence(run, ob, ev)
				x.progressf("skipped %s (%s)", id, ev.SkipReason)
			}
		}
		mu.Unlock()
		if failFastTripped || consecutiveInfra >= 3 {
			// Remaining work is recorded, never silently dropped.
			mu.Lock()
			for _, id := range order {
				if pending[id] {
					delete(pending, id)
					ob := plan.Contract.ObligationByID(id)
					ev := x.skeletonEvidence(ob, sourceDigest, artifactDigest)
					if consecutiveInfra >= 3 {
						ev.State = ceir.StateError
						ev.Detail = "run-level breaker open after 3 consecutive infrastructure failures"
					} else {
						ev.State = ceir.StateSkipped
						ev.SkipReason = "fail-fast stop"
						ev.Detail = ev.SkipReason
					}
					states[id] = &nodeState{state: ev.State}
					evidence[id] = ev
					x.commitEvidence(run, ob, ev)
				}
			}
			mu.Unlock()
			break
		}
		if len(ready) == 0 {
			mu.Lock()
			n := len(pending)
			mu.Unlock()
			if n > 0 {
				// Wait for in-flight workers to finish and retry.
				wg.Wait()
				continue
			}
			break
		}

		for _, oid := range ready {
			mu.Lock()
			if !pending[oid] {
				mu.Unlock()
				continue
			}
			delete(pending, oid)
			mu.Unlock()
			ob := plan.Contract.ObligationByID(oid)
			wg.Add(1)
			sem <- struct{}{}
			go func(ob *ceir.Obligation) {
				defer wg.Done()
				defer func() { <-sem }()
				ev, artPath := x.runOne(ctx, run, ob, sourceDigest, stage, pkgDir, artifactDigest)
				mu.Lock()
				states[ob.ID] = &nodeState{state: ev.State}
				evidence[ob.ID] = ev
				if artPath != "" && ob.ProducesArtifact != "" {
					artifactPaths[ob.ProducesArtifact] = artPath
				}
				if ev.State == ceir.StateError {
					consecutiveInfra++
				} else {
					consecutiveInfra = 0
				}
				if x.Opts.FailFast && ev.State != ceir.StatePass {
					failFastTripped = true
				}
				mu.Unlock()
			}(ob)
		}
		wg.Wait()
	}
	wg.Wait()

	// Contradiction scan across the run's records (FR-010).
	var recs []*policy.Evidence
	var ids []string
	for id := range evidence {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		recs = append(recs, evidence[id])
	}
	policy.MarkContradictions(recs)
	for _, ev := range recs {
		if len(ev.Contradicts) > 0 {
			x.rewriteEvidence(run, plan.Contract.ObligationByID(ev.ObligationID), ev)
		}
	}

	return &RunOutput{RunID: runID, Run: run, Evidence: evidence, ArtifactPaths: artifactPaths}, nil
}

// runOne executes a single obligation end to end: journal, container (or
// recovery orchestration), redaction, blobs, oracle, evidence commit.
func (x *Executor) runOne(ctx context.Context, run *store.Run, ob *ceir.Obligation, sourceDigest, stage, pkgDir, artifactDigest string) (*policy.Evidence, string) {
	startWall := time.Now()
	x.progressf("start   %s (%s)", ob.ID, ob.Type)
	x.emit("start", ob.ID, "", 0)
	_ = run.Append(store.JournalEntry{Phase: store.PhasePlanned, Obligation: ob.ID})

	ev := x.skeletonEvidence(ob, sourceDigest, artifactDigest)

	fail := func(state, detail string) (*policy.Evidence, string) {
		ev.State = state
		ev.Detail = detail
		ev.DurationMS = x.evDuration(time.Since(startWall).Milliseconds())
		ev.EndedAt = x.now()
		x.commitEvidence(run, ob, ev)
		x.progressf("%-7s %s (%s)", state, ob.ID, detail)
		x.emit("end", ob.ID, state, time.Since(startWall).Milliseconds())
		return ev, ""
	}

	workPath := filepath.Join(run.Dir, "work", ob.ID)
	if err := os.MkdirAll(workPath, 0o700); err != nil {
		return fail(ceir.StateError, "workspace: "+err.Error())
	}

	spec := Spec{
		Obligation: ob,
		Image:      x.Image,
		SourceDir:  x.SourceDir,
		RunName:    "aw-" + SanitizeName(run.ID[:12]) + "-" + SanitizeName(ob.ID),
		WorkPath:   workPath,
	}
	if stage == ceir.StagePackage {
		spec.PackageDir = pkgDir
	}

	// Inputs from prior obligations' collected outputs.
	if len(ob.InputsFrom) > 0 {
		inputsDir := filepath.Join(workPath, "in")
		if err := PrepareWritableDir(inputsDir); err != nil {
			return fail(ceir.StateError, "inputs: "+err.Error())
		}
		inputDigests := map[string]any{}
		for _, dep := range ob.InputsFrom {
			depOut, err := run.OutputsDir(dep)
			if err != nil {
				return fail(ceir.StateError, "inputs: "+err.Error())
			}
			dst := filepath.Join(inputsDir, dep)
			if err := copyDir(depOut, dst); err != nil {
				return fail(ceir.StateError, fmt.Sprintf("inputs from %s: %v", dep, err))
			}
			d, _, err := fstree.Digest(dst, nil)
			if err != nil {
				return fail(ceir.StateError, "inputs digest: "+err.Error())
			}
			inputDigests[dep] = d
		}
		if err := openTreeToSandbox(inputsDir); err != nil {
			return fail(ceir.StateError, "inputs perms: "+err.Error())
		}
		spec.InputsDir = inputsDir
		b, _ := canon.MarshalCanonical(inputDigests)
		ev.InputDigest = canon.SHA256Hex(b)
	}

	// Outputs volume (source stage only).
	if stage == ceir.StageSource {
		outDir := filepath.Join(workPath, "out")
		if err := PrepareWritableDir(outDir); err != nil {
			return fail(ceir.StateError, "outputs: "+err.Error())
		}
		spec.OutputsDir = outDir
	}

	_ = run.Append(store.JournalEntry{Phase: store.PhaseStarted, Obligation: ob.ID})

	// Imported-oracle obligations consume a declared structured file
	// through the exact-version adapter instead of executing a container.
	if ob.Oracle.Type == ceir.OracleImported {
		return x.runImport(run, ob, ev, fail)
	}

	var obs *oracle.Observation
	var err error
	if ob.Oracle.Type == ceir.OracleRecovery {
		obs, err = ExecuteRecovery(ctx, x.Engine, spec)
	} else {
		obs, err = Execute(ctx, x.Engine, spec)
	}
	if err != nil {
		return fail(ceir.StateError, "runner: "+err.Error())
	}

	// An operator interrupt (SIGINT/SIGTERM) is ambiguous, not a result:
	// leave the obligation uncommitted so it reruns on resume rather than
	// resuming as a spurious error (RL/FR-031, "committed-only resume").
	if obs.StartErr && obs.InfraMsg == interruptedBySignal {
		ev.State = ceir.StateError
		ev.Detail = obs.InfraMsg
		ev.EndedAt = x.now()
		x.progressf("interrupt %s (not committed; will rerun)", ob.ID)
		x.emit("end", ob.ID, ceir.StateError, time.Since(startWall).Milliseconds())
		return ev, ""
	}

	// Redact then store raw streams immutably (SR-007, FR-014, FR-015).
	var redactions int64
	for _, stream := range []struct{ name, path string }{{"stdout", obs.StdoutPath}, {"stderr", obs.StderrPath}} {
		if stream.path == "" {
			continue
		}
		data, rerr := os.ReadFile(stream.path)
		if rerr != nil {
			continue
		}
		if x.Redactor != nil {
			var n int64
			data, n = x.Redactor.Apply(data)
			redactions += n
			if werr := os.WriteFile(stream.path, data, 0o600); werr != nil {
				return fail(ceir.StateError, "redaction rewrite: "+werr.Error())
			}
		}
		digest, size, perr := x.Store.PutBlob(readerOf(data), ceir.MaxStreamBytes)
		if perr != nil {
			return fail(ceir.StateError, "blob store: "+perr.Error())
		}
		ev.RawRefs = append(ev.RawRefs, policy.RawRef{Name: stream.name, SHA256: digest, Bytes: size})
	}
	ev.Redactions = redactions
	_ = run.Append(store.JournalEntry{Phase: store.PhaseRawStored, Obligation: ob.ID})

	// Collect declared outputs into the run store and hash them.
	artPath := ""
	if spec.OutputsDir != "" {
		collectDir, cerr := run.OutputsDir(ob.ID)
		if cerr == nil {
			_ = os.RemoveAll(collectDir)
			if err := copyDirPrivate(spec.OutputsDir, collectDir); err == nil {
				if ob.ProducesArtifact != "" {
					decl := x.Plan.Contract.ArtifactByID(ob.ProducesArtifact)
					if decl != nil {
						cand := filepath.Join(collectDir, filepath.FromSlash(decl.Filename))
						if info, serr := os.Stat(cand); serr == nil && info.Mode().IsRegular() && info.Size() <= decl.MaxBytes {
							artPath = cand
						}
					}
				}
			}
		}
	}

	// Evaluate the closed oracle and derive the fail-closed state.
	res := oracle.Evaluate(ob.Oracle, obs)
	state := policy.DeriveState(obs, res)
	ev.State = state
	ev.Detail = res.Detail
	if obs.StartErr {
		ev.Detail = obs.InfraMsg
	}
	ev.ExitCode = obs.ExitCode
	ev.Truncated = obs.StdoutTruncated || obs.StderrTruncated
	ev.DurationMS = x.evDuration(obs.DurationMS)
	ev.EndedAt = x.now()

	x.commitEvidence(run, ob, ev)
	x.progressf("%-7s %s (%s)", state, ob.ID, truncate(ev.Detail, 100))
	x.emit("end", ob.ID, state, obs.DurationMS)
	return ev, artPath
}

func (x *Executor) skeletonEvidence(ob *ceir.Obligation, sourceDigest, artifactDigest string) *policy.Evidence {
	evType := ob.ExpectedEvidenceType
	subject := ""
	if ob.ArtifactStage == ceir.StagePackage {
		subject = artifactDigest
	}
	clock := policy.ClockObserved
	if x.Opts.Epoch != "" {
		clock = policy.ClockNormalized
	}
	envB, _ := canon.MarshalCanonical(map[string]any{"image": x.Image, "engine": "docker"})
	inB, _ := canon.MarshalCanonical(map[string]any{"argv": ob.Command.Argv, "env": ob.Command.Env})
	return &policy.Evidence{
		SchemaVersion:   ceir.ResultSchemaCurrent,
		ID:              evidenceID(x.Plan.GraphDigest, sourceDigest, ob.ID),
		ObligationID:    ob.ID,
		EvidenceType:    evType,
		StartedAt:       x.now(),
		EndedAt:         x.now(),
		SourceDigest:    sourceDigest,
		GraphDigest:     x.Plan.GraphDigest,
		ImageDigest:     x.Image,
		EnvDigest:       canon.SHA256Hex(envB),
		InputDigest:     canon.SHA256Hex(inB),
		OracleType:      ob.Oracle.Type,
		ArtifactSubject: subject,
		Clock:           clock,
	}
}

func (x *Executor) commitEvidence(run *store.Run, ob *ceir.Obligation, ev *policy.Evidence) {
	b, err := canon.MarshalCanonical(ev.Value())
	if err != nil {
		x.progressf("error   %s (evidence serialization: %v)", ob.ID, err)
		return
	}
	if _, err := run.WriteEvidence(ob.ID, b); err != nil {
		x.progressf("error   %s (evidence store: %v)", ob.ID, err)
	}
}

// rewriteEvidence re-persists a record whose contradiction set changed.
// Raw blobs are immutable; the normalized record gains only contradiction
// references, and the journal records the re-commit.
func (x *Executor) rewriteEvidence(run *store.Run, ob *ceir.Obligation, ev *policy.Evidence) {
	x.commitEvidence(run, ob, ev)
}

func evidenceID(graphDigest, sourceDigest, obligationID string) string {
	b, _ := canon.MarshalCanonical(map[string]any{"g": graphDigest, "s": sourceDigest, "o": obligationID})
	return "EV-" + strings0(canon.SHA256Hex(b))
}

// strings0 converts a hex digest into the uppercase entity-id alphabet.
func strings0(hexDigest string) string {
	up := make([]byte, 24)
	for i := 0; i < 24; i++ {
		c := hexDigest[i]
		if c >= 'a' && c <= 'f' {
			c = c - 'a' + 'A'
		}
		up[i] = c
	}
	return string(up)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

type readerBytes struct {
	data []byte
	off  int
}

func readerOf(b []byte) *readerBytes { return &readerBytes{data: b} }

func (r *readerBytes) Read(p []byte) (int, error) {
	if r.off >= len(r.data) {
		return 0, io.EOF
	}
	n := copy(p, r.data[r.off:])
	r.off += n
	return n, nil
}

// ---- NDJSON lifecycle events (OB-002) ----

type eventWriter struct {
	f *os.File
}

func newEventWriter(path string) (*eventWriter, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	return &eventWriter{f: f}, nil
}

func (w *eventWriter) Close() error { return w.f.Close() }

func (x *Executor) emit(kind, obligationID, state string, durationMS int64) {
	if x.events == nil {
		return
	}
	doc := map[string]any{
		"schema_version": "1.0",
		"event":          kind,
		"obligation":     obligationID,
		"at":             time.Now().UTC().Format(time.RFC3339),
	}
	if state != "" {
		doc["state"] = state
	}
	if kind == "end" {
		doc["duration_ms"] = durationMS
	}
	b, err := canon.MarshalCanonical(doc)
	if err != nil {
		return
	}
	_, _ = x.events.f.Write(append(b, '\n'))
}
