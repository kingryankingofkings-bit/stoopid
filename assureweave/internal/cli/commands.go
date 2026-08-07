// SPDX-License-Identifier: Apache-2.0
package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ablate"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/canon"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/capsule"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/check"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/diff"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/fstree"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/graph"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/oci"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/policy"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/redact"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/report"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/runner"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/store"
)

// classifyContractErr maps parse/compile failures onto exit classes.
func classifyContractErr(err error) *CmdError {
	var uv *ceir.UnsupportedVersionError
	if errors.As(err, &uv) {
		return &CmdError{Code: ExitUnsupported, Stage: "parse", Message: uv.Error(), Recovery: "use a supported contract schema_version"}
	}
	var pe *ceir.ParseError
	if errors.As(err, &pe) {
		entity := ""
		return &CmdError{Code: ExitContract, Stage: "parse", EntityID: entity, Message: pe.Error(), Recovery: "repair the listed fields and re-run lint"}
	}
	var ge *graph.CompileError
	if errors.As(err, &ge) {
		entity := ""
		if len(ge.Diags) > 0 {
			entity = ge.Diags[0].EntityID
		}
		return &CmdError{Code: ExitContract, Stage: "compile", EntityID: entity, Message: ge.Error(), Recovery: "repair the graph diagnostics and re-run compile"}
	}
	return &CmdError{Code: ExitContract, Stage: "parse", Message: err.Error(), Recovery: "validate the contract file"}
}

func readContract(path string) ([]byte, *ceir.Contract, *CmdError) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, &CmdError{Code: ExitUsage, Stage: "load", Message: "contract unreadable: " + err.Error(), Recovery: "check the --contract path"}
	}
	c, perr := ceir.ParseContract(data)
	if perr != nil {
		return nil, nil, classifyContractErr(perr)
	}
	return data, c, nil
}

// ---- lint ----

func (g *Global) cmdLint(args []string) error {
	var contractPath string
	for i := 0; i < len(args); i++ {
		if args[i] == "--contract" && i+1 < len(args) {
			i++
			contractPath = args[i]
		} else {
			return errUsage("lint: unknown argument %q", args[i])
		}
	}
	if contractPath == "" {
		return errUsage("lint requires --contract FILE")
	}
	_, c, cerr := readContract(contractPath)
	if cerr != nil {
		return cerr
	}
	if g.JSON {
		return g.emitJSON(map[string]any{
			"schema_version": "1.0", "ok": true, "contract_id": c.ContractID,
			"entities": int64(c.EntityCount()),
		})
	}
	_, _ = fmt.Fprintf(g.Stdout, "lint ok: %s (%d entities)\n", c.ContractID, c.EntityCount())
	return nil
}

// ---- compile ----

func (g *Global) cmdCompile(args []string) error {
	var contractPath, outPath string
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--contract" && i+1 < len(args):
			i++
			contractPath = args[i]
		case args[i] == "--out" && i+1 < len(args):
			i++
			outPath = args[i]
		default:
			return errUsage("compile: unknown argument %q", args[i])
		}
	}
	if contractPath == "" {
		return errUsage("compile requires --contract FILE")
	}
	if outPath == "" {
		outPath = filepath.Join(filepath.Dir(contractPath), "assureweave.lock.json")
	}
	_, c, cerr := readContract(contractPath)
	if cerr != nil {
		return cerr
	}
	plan, err := graph.Compile(c)
	if err != nil {
		return classifyContractErr(err)
	}
	srcDigest, err := sourceDigest(contractPath, c)
	if err != nil {
		return &CmdError{Code: ExitContract, Stage: "source", Message: err.Error(), Recovery: "check source.root and file types"}
	}
	if c.Source.Digest != "" && c.Source.Digest != srcDigest {
		return &CmdError{Code: ExitContract, Stage: "source", Message: fmt.Sprintf("source tree digest %.12s does not match pinned %.12s (stale identity)", srcDigest, c.Source.Digest), Recovery: "update source.digest or restore the pinned tree"}
	}
	lock := graph.BuildLock(plan, srcDigest, Version)
	b, err := canon.MarshalCanonical(lock)
	if err != nil {
		return &CmdError{Code: ExitInternal, Stage: "canonicalize", Message: err.Error()}
	}
	if err := store.WriteFileAtomic(outPath, append(b, '\n'), 0o644); err != nil {
		return &CmdError{Code: ExitInfra, Stage: "write", Message: err.Error(), Recovery: "check disk space and permissions"}
	}
	if g.JSON {
		return g.emitJSON(map[string]any{
			"schema_version": "1.0", "ok": true, "lock": outPath,
			"graph_digest": plan.GraphDigest, "source_digest": srcDigest,
			"critical_claims": int64(len(plan.CriticalClaims)),
			"topo_source":     int64(len(plan.TopoSource)),
			"topo_package":    int64(len(plan.TopoPackage)),
		})
	}
	_, _ = fmt.Fprintf(g.Stdout, "compiled: graph %.16s source %.16s -> %s\n", plan.GraphDigest, srcDigest, outPath)
	return nil
}

// sourceDigest computes the source tree digest relative to the contract dir.
func sourceDigest(contractPath string, c *ceir.Contract) (string, error) {
	dir := filepath.Dir(contractPath)
	root := filepath.Join(dir, filepath.FromSlash(c.Source.Root))
	sum, _, err := fstree.Digest(root, []string{".assureweave", "assureweave.lock.json", "dist"})
	return sum, err
}

// ---- lock loading shared by verify/pack ----

type loadedLock struct {
	Plan         *graph.Plan
	SourceDigest string
	LockPath     string
	ContractDir  string
	SourceAbs    string
	Bytes        []byte
	ContractRaw  []byte
}

func loadLock(lockPath string) (*loadedLock, *CmdError) {
	data, err := os.ReadFile(lockPath)
	if err != nil {
		return nil, &CmdError{Code: ExitUsage, Stage: "load", Message: "lock unreadable: " + err.Error(), Recovery: "run 'assureweave compile' first"}
	}
	val, derr := canon.DecodeStrict(data, canon.ContractLimits())
	if derr != nil {
		return nil, &CmdError{Code: ExitContract, Stage: "lock", Message: derr.Error(), Recovery: "recompile the lock"}
	}
	obj := val.(*canon.Object)
	sv, _ := obj.Get("schema_version")
	if s, _ := sv.(string); s != ceir.LockSchemaCurrent {
		return nil, &CmdError{Code: ExitUnsupported, Stage: "lock", Message: fmt.Sprintf("lock schema_version %v unsupported", sv), Recovery: "recompile with this binary"}
	}
	cv, ok := obj.Get("contract")
	if !ok {
		return nil, &CmdError{Code: ExitContract, Stage: "lock", Message: "lock lacks embedded contract", Recovery: "recompile the lock"}
	}
	contractBytes, err := canon.Canonicalize(cv)
	if err != nil {
		return nil, &CmdError{Code: ExitContract, Stage: "lock", Message: err.Error()}
	}
	c, perr := ceir.ParseContract(contractBytes)
	if perr != nil {
		return nil, classifyContractErr(perr)
	}
	plan, gerr := graph.Compile(c)
	if gerr != nil {
		return nil, classifyContractErr(gerr)
	}
	gd, _ := obj.Get("graph_digest")
	if s, _ := gd.(string); s != plan.GraphDigest {
		return nil, &CmdError{Code: ExitContract, Stage: "lock", Message: fmt.Sprintf("lock graph digest %.12v does not match recompiled %.12s (stale lock)", gd, plan.GraphDigest), Recovery: "recompile the lock from the current contract"}
	}
	sd, _ := obj.Get("source_digest")
	sds, _ := sd.(string)

	contractDir := filepath.Dir(lockPath)
	sourceAbs, err := filepath.Abs(filepath.Join(contractDir, filepath.FromSlash(c.Source.Root)))
	if err != nil {
		return nil, &CmdError{Code: ExitContract, Stage: "lock", Message: err.Error()}
	}
	currentSrc, _, err := fstree.Digest(sourceAbs, []string{".assureweave", "assureweave.lock.json", "dist"})
	if err != nil {
		return nil, &CmdError{Code: ExitContract, Stage: "source", Message: "source tree unreadable: " + err.Error(), Recovery: "check source.root"}
	}
	if currentSrc != sds {
		return nil, &CmdError{Code: ExitContract, Stage: "source", Message: fmt.Sprintf("source tree digest %.12s does not match locked %.12s (stale identity)", currentSrc, sds), Recovery: "recompile after intentional source changes"}
	}
	return &loadedLock{Plan: plan, SourceDigest: sds, LockPath: lockPath, ContractDir: contractDir, SourceAbs: sourceAbs, Bytes: data, ContractRaw: contractBytes}, nil
}

func (g *Global) stateRoot(contractDir string) string {
	if g.StateDir != "" {
		return g.StateDir
	}
	return filepath.Join(contractDir, ".assureweave")
}

func (g *Global) buildExecutor(ll *loadedLock, st *store.Store, workers int, failFast bool, only map[string]bool, ndjson string) (*runner.Executor, *CmdError) {
	eng := oci.NewDockerEngine()
	image := ll.Plan.Contract.Runner.ImageDigest
	resolved, err := eng.ResolveImage(context.Background(), image)
	if err != nil || resolved != image {
		return nil, &CmdError{Code: ExitInfra, Stage: "engine", Message: fmt.Sprintf("pinned runner image %s is not loaded in the engine", image), Recovery: "run 'assureweave doctor' and load the runner image (make runner-image)"}
	}
	exactVals := map[string]string{}
	for _, name := range ll.Plan.Contract.SecretPolicy.RedactValuesEnv {
		if v := os.Getenv(name); v != "" {
			exactVals[name] = v
		}
	}
	red, rerr := redact.New(ll.Plan.Contract.SecretPolicy.RedactPatterns, exactVals)
	if rerr != nil {
		return nil, &CmdError{Code: ExitContract, Stage: "redaction", Message: rerr.Error(), Recovery: "fix secret_policy.redact_patterns"}
	}
	return &runner.Executor{
		Engine: eng, Store: st, Plan: ll.Plan,
		SourceDir: ll.SourceAbs, ContractDir: ll.ContractDir, Image: image,
		Redactor: red,
		Opts: runner.Options{
			Workers: workers, FailFast: failFast, Only: only,
			Progress: g.Stderr, NDJSONPath: ndjson,
			Epoch: os.Getenv("SOURCE_DATE_EPOCH"),
		},
	}, nil
}

// ---- verify ----

func (g *Global) cmdVerify(ctx context.Context, args []string) error {
	lockPath := ""
	workers := 0
	failFast := false
	var only map[string]bool
	ndjson := ""
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--lock" && i+1 < len(args):
			i++
			lockPath = args[i]
		case args[i] == "--jobs" && i+1 < len(args):
			i++
			n, err := strconv.Atoi(args[i])
			if err != nil || n < 1 || n > ceir.MaxWorkers {
				return errUsage("--jobs must be 1..%d", ceir.MaxWorkers)
			}
			workers = n
		case args[i] == "--fail-fast":
			failFast = true
		case args[i] == "--only" && i+1 < len(args):
			i++
			only = map[string]bool{}
			for _, id := range strings.Split(args[i], ",") {
				only[strings.TrimSpace(id)] = true
			}
		case args[i] == "--events" && i+1 < len(args):
			i++
			ndjson = args[i]
		default:
			return errUsage("verify: unknown argument %q", args[i])
		}
	}
	if lockPath == "" {
		return errUsage("verify requires --lock FILE")
	}
	if workers == 0 {
		workers = 4
	}
	ll, cerr := loadLock(lockPath)
	if cerr != nil {
		return cerr
	}
	st, err := store.Open(g.stateRoot(ll.ContractDir))
	if err != nil {
		return &CmdError{Code: ExitInfra, Stage: "store", Message: err.Error(), Recovery: "check state directory permissions"}
	}
	release, err := st.AcquireLock()
	if err != nil {
		return &CmdError{Code: ExitInfra, Stage: "lock", Message: err.Error(), Recovery: "wait for the other run or clear a confirmed-stale lock"}
	}
	defer release()

	x, cerr := g.buildExecutor(ll, st, workers, failFast, only, ndjson)
	if cerr != nil {
		return cerr
	}
	out, rerr := x.VerifySource(ctx, ll.SourceDigest)
	if rerr != nil {
		return &CmdError{Code: ExitInfra, Stage: "execute", Message: rerr.Error(), Recovery: "run 'assureweave doctor'"}
	}

	id := policy.Identity{SourceDigest: ll.SourceDigest, GraphDigest: ll.Plan.GraphDigest, ImageDigest: x.Image, At: g.At, NormalizedAt: packEpoch()}
	// Source-stage verify verdict: every selected obligation must pass.
	allPass := true
	counts := map[string]int64{}
	for _, s := range ceir.AllStates {
		counts[s] = 0
	}
	var failures []map[string]any
	for oid, ev := range out.Evidence {
		state := ev.State
		counts[state]++
		if state != ceir.StatePass {
			allPass = false
			failures = append(failures, map[string]any{"obligation_id": oid, "state": state, "detail": ev.Detail})
		}
	}
	resultDoc := map[string]any{
		"schema_version": "1.0", "run_id": out.RunID,
		"graph_digest": ll.Plan.GraphDigest, "source_digest": ll.SourceDigest,
		"counts": toAnyMap(counts), "all_pass": allPass,
		"failures": failures,
	}
	// An interrupted run is not complete: leaving result.json unwritten lets
	// a later invocation resume committed nodes instead of re-executing them.
	if ctx.Err() == nil {
		b, merr := canon.MarshalCanonical(resultDoc)
		if merr == nil {
			_ = out.Run.WriteResult(append(b, '\n'))
		}
	}
	_ = id
	if g.JSON {
		if err := g.emitJSON(resultDoc); err != nil {
			return err
		}
	} else {
		_, _ = fmt.Fprintf(g.Stdout, "verify run %s: ", out.RunID[:16])
		for _, s := range ceir.AllStates {
			if counts[s] > 0 {
				_, _ = fmt.Fprintf(g.Stdout, "%s=%d ", s, counts[s])
			}
		}
		_, _ = fmt.Fprintln(g.Stdout)
	}
	if !allPass {
		return &CmdError{Code: ExitEvidence, Stage: "verify", Message: fmt.Sprintf("%d obligation(s) did not pass", len(failures)), Recovery: "inspect the run evidence and repair the change or contract", Silent: true}
	}
	return nil
}

func toAnyMap(m map[string]int64) map[string]any {
	out := map[string]any{}
	for k, v := range m {
		out[k] = v
	}
	return out
}

// ---- pack ----

func (g *Global) cmdPack(ctx context.Context, args []string) error {
	lockPath, artifactPath, outPath := "", "", ""
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--lock" && i+1 < len(args):
			i++
			lockPath = args[i]
		case args[i] == "--artifact" && i+1 < len(args):
			i++
			artifactPath = args[i]
		case args[i] == "--out" && i+1 < len(args):
			i++
			outPath = args[i]
		default:
			return errUsage("pack: unknown argument %q", args[i])
		}
	}
	if lockPath == "" || outPath == "" {
		return errUsage("pack requires --lock FILE and --out FILE")
	}
	ll, cerr := loadLock(lockPath)
	if cerr != nil {
		return cerr
	}
	st, err := store.Open(g.stateRoot(ll.ContractDir))
	if err != nil {
		return &CmdError{Code: ExitInfra, Stage: "store", Message: err.Error()}
	}
	release, err := st.AcquireLock()
	if err != nil {
		return &CmdError{Code: ExitInfra, Stage: "lock", Message: err.Error(), Recovery: "wait for the other run"}
	}
	defer release()

	x, cerr := g.buildExecutor(ll, st, 2, false, nil, "")
	if cerr != nil {
		return cerr
	}

	// Load the completed source-stage run.
	srcRunID := runner.RunID(ll.Plan.GraphDigest, ll.SourceDigest, x.Image, ceir.StageSource)
	srcRun, rerr := st.OpenRun(srcRunID)
	if rerr != nil {
		return &CmdError{Code: ExitEvidence, Stage: "pack", Message: "no completed verify run for this identity", Recovery: "run 'assureweave verify' first"}
	}
	srcEvidence, cerr2 := loadRunEvidence(srcRun, ll.Plan)
	if cerr2 != nil {
		return cerr2
	}

	// Locate the artifact: explicit path or the build obligation's output.
	prim := ll.Plan.Contract.ArtifactByID(ll.Plan.Contract.ArtifactPlan.Primary)
	if prim == nil {
		return &CmdError{Code: ExitContract, Stage: "pack", Message: "primary artifact not declared"}
	}
	if artifactPath == "" {
		outDir, _ := srcRun.OutputsDir(prim.BuildObligation)
		artifactPath = filepath.Join(outDir, filepath.FromSlash(prim.Filename))
	}
	info, serr := os.Stat(artifactPath)
	if serr != nil {
		return &CmdError{Code: ExitEvidence, Stage: "pack", Message: "artifact not found: " + serr.Error(), Recovery: "verify must produce the artifact, or pass --artifact"}
	}
	if info.Size() > prim.MaxBytes {
		return &CmdError{Code: ExitSecurity, Stage: "pack", Message: fmt.Sprintf("artifact exceeds declared max_bytes %d", prim.MaxBytes), Recovery: "raise the declared bound deliberately or fix the build"}
	}
	artifactBytes, rerr2 := os.ReadFile(artifactPath)
	if rerr2 != nil {
		return &CmdError{Code: ExitInfra, Stage: "pack", Message: rerr2.Error()}
	}
	artifactDigest := canon.SHA256Hex(artifactBytes)

	// Classified-path exclusion (SR-008): the packaged artifact must not be
	// a classified input, and classified files never enter the capsule.
	for _, cp := range ll.Plan.Contract.SecretPolicy.ClassifiedPaths {
		if filepath.ToSlash(artifactPath) == cp || strings.HasSuffix(filepath.ToSlash(artifactPath), "/"+cp) {
			return &CmdError{Code: ExitSecurity, Stage: "pack", Message: "artifact path is classified by contract policy", Recovery: "choose a non-classified artifact"}
		}
	}

	// Fresh extraction for package-stage obligations (FR-017).
	pkgDir := filepath.Join(st.Root, "runs", "pkg-"+artifactDigest[:16])
	if err := runner.PrepareWritableDir(pkgDir); err != nil {
		return &CmdError{Code: ExitInfra, Stage: "extract", Message: err.Error()}
	}
	if err := safeExtractTarGz(artifactBytes, pkgDir); err != nil {
		return &CmdError{Code: ExitEvidence, Stage: "extract", Message: "artifact does not extract safely: " + err.Error(), Recovery: "the packaged bytes must be a safe tar.gz"}
	}

	pkgOut, perr := x.VerifyPackage(ctx, ll.SourceDigest, pkgDir, artifactDigest)
	if perr != nil {
		return &CmdError{Code: ExitInfra, Stage: "package-verify", Message: perr.Error()}
	}

	// Merge evidence: source stage + package stage.
	evidence := map[string]*policy.Evidence{}
	for k, v := range srcEvidence {
		evidence[k] = v
	}
	for k, v := range pkgOut.Evidence {
		evidence[k] = v
	}

	id := policy.Identity{
		SourceDigest: ll.SourceDigest, GraphDigest: ll.Plan.GraphDigest,
		ImageDigest: x.Image, ArtifactSubject: artifactDigest, At: g.At,
		NormalizedAt: packEpoch(),
	}
	verdict := policy.Evaluate(ll.Plan, evidence, id)

	// Assemble capsule entries.
	epoch := packEpoch()
	entries, cerr3 := buildCapsuleEntries(ll, st, prim, artifactBytes, evidence, verdict)
	if cerr3 != nil {
		return cerr3
	}
	man := capsule.Manifest{
		SchemaVersion:   ceir.CapsuleSchemaCurrent,
		ContractID:      ll.Plan.Contract.ContractID,
		ChangeID:        ll.Plan.Contract.ChangeID,
		GraphDigest:     ll.Plan.GraphDigest,
		SourceDigest:    ll.SourceDigest,
		ArtifactSubject: artifactDigest,
		ReleasePass:     verdict.ReleasePass,
		ToolName:        "assureweave",
		ToolVersion:     Version,
		CreatedAt:       epoch.UTC().Format(time.RFC3339),
	}
	if err := capsule.Pack(outPath, man, entries, epoch); err != nil {
		return &CmdError{Code: ExitInfra, Stage: "pack", Message: err.Error()}
	}

	doc := map[string]any{
		"schema_version": "1.0", "capsule": outPath,
		"artifact_subject": artifactDigest, "release_pass": verdict.ReleasePass,
		"counts": countsValue(verdict), "critical_failures": int64(len(verdict.CriticalFailures)),
	}
	if g.JSON {
		if err := g.emitJSON(doc); err != nil {
			return err
		}
	} else {
		_, _ = fmt.Fprintf(g.Stdout, "capsule written: %s (artifact %.16s, release_pass=%v)\n", outPath, artifactDigest, verdict.ReleasePass)
	}
	if !verdict.ReleasePass {
		return &CmdError{Code: ExitEvidence, Stage: "pack", Message: "capsule created but release gates are not passing", Recovery: "run 'assureweave check' for the detailed verdict", Silent: true}
	}
	return nil
}

func countsValue(v *policy.Verdict) map[string]any {
	out := map[string]any{}
	for k, c := range v.Counts {
		out[k] = c
	}
	return out
}

func packEpoch() time.Time {
	if e := os.Getenv("SOURCE_DATE_EPOCH"); e != "" {
		if sec, err := strconv.ParseInt(e, 10, 64); err == nil {
			return time.Unix(sec, 0).UTC()
		}
	}
	return time.Unix(0, 0).UTC()
}

func loadRunEvidence(run *store.Run, plan *graph.Plan) (map[string]*policy.Evidence, *CmdError) {
	committed, err := run.CommittedEvidence()
	if err != nil {
		return nil, &CmdError{Code: ExitInfra, Stage: "store", Message: err.Error()}
	}
	out := map[string]*policy.Evidence{}
	for oid := range committed {
		data, rerr := os.ReadFile(run.EvidencePath(oid))
		if rerr != nil {
			continue
		}
		ev, derr := policy.DecodeEvidence(data)
		if derr != nil {
			return nil, &CmdError{Code: ExitCorrupt, Stage: "store", Message: "evidence record corrupt: " + derr.Error(), Recovery: "quarantine the run and re-verify"}
		}
		out[oid] = ev
	}
	return out, nil
}

func buildCapsuleEntries(ll *loadedLock, st *store.Store, prim *ceir.ArtifactDecl, artifactBytes []byte, evidence map[string]*policy.Evidence, verdict *policy.Verdict) ([]capsule.Entry, *CmdError) {
	var entries []capsule.Entry
	add := func(path, media string, data []byte) {
		entries = append(entries, capsule.Entry{Path: path, MediaType: media, Data: data})
	}
	add("contract/assureweave.json", "application/json", ll.ContractRaw)
	add("contract/assureweave.lock.json", "application/json", ll.Bytes)
	add("artifacts/"+prim.ID+"/"+prim.Filename, prim.MediaType, artifactBytes)

	for _, name := range []string{"contract-1.0", "lock-1.0", "result-1.0", "capsule-manifest-1.0", "validation-1.0"} {
		data := schemaBytes(name)
		add("schemas/"+name+".json", "application/schema+json", data)
	}

	in := report.Input{
		ToolVersion: Version,
		ContractID:  ll.Plan.Contract.ContractID,
		ChangeID:    ll.Plan.Contract.ChangeID,
		Verdict:     verdict,
		Evidence:    evidence,
	}
	resJSON, err := report.JSON(in)
	if err != nil {
		return nil, &CmdError{Code: ExitInternal, Stage: "report", Message: err.Error()}
	}
	add("reports/result.json", "application/json", resJSON)
	add("reports/result.txt", "text/plain", []byte(report.Text(in)))
	htmlB, err := report.HTML(in)
	if err != nil {
		return nil, &CmdError{Code: ExitInternal, Stage: "report", Message: err.Error()}
	}
	add("reports/result.html", "text/html", htmlB)
	add("meta/limitations.md", "text/markdown", []byte(report.Limitations+"\n"))

	// Evidence records and their raw blobs. Raw refs are content-addressed,
	// so two streams with identical bytes (e.g. both empty) share one path.
	seenRaw := map[string]bool{}
	for _, oid := range sortedEvidenceIDs(evidence) {
		ev := evidence[oid]
		b, merr := canon.MarshalCanonical(ev.Value())
		if merr != nil {
			return nil, &CmdError{Code: ExitInternal, Stage: "evidence", Message: merr.Error()}
		}
		add("evidence/"+ev.ID+"/normalized.json", "application/json", b)
		for _, rr := range ev.RawRefs {
			path := "evidence/" + ev.ID + "/raw/" + rr.SHA256
			if seenRaw[path] {
				continue
			}
			seenRaw[path] = true
			raw, berr := st.ReadBlob(rr.SHA256)
			if berr != nil {
				return nil, &CmdError{Code: ExitCorrupt, Stage: "evidence", Message: "raw blob unavailable: " + berr.Error(), Recovery: "re-run verify"}
			}
			add(path, "application/octet-stream", raw)
		}
	}

	// Capsule-level SBOM covering the capsule's own contents.
	sbom, err := capsuleSBOM(entries)
	if err != nil {
		return nil, &CmdError{Code: ExitInternal, Stage: "sbom", Message: err.Error()}
	}
	add("meta/sbom.spdx.json", "application/json", sbom)
	return entries, nil
}

func sortedEvidenceIDs(m map[string]*policy.Evidence) []string {
	var ids []string
	for id := range m {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// ---- check ----

func (g *Global) cmdCheck(args []string) error {
	capsulePath, artifactPath := "", ""
	explain := false
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--artifact" && i+1 < len(args):
			i++
			artifactPath = args[i]
		case args[i] == "--explain":
			explain = true
		case strings.HasPrefix(args[i], "--"):
			return errUsage("check: unknown flag %q", args[i])
		default:
			if capsulePath != "" {
				return errUsage("check accepts one capsule path")
			}
			capsulePath = args[i]
		}
	}
	if capsulePath == "" {
		return errUsage("check requires a capsule path")
	}
	res, err := check.Run(capsulePath, artifactPath, g.At)
	code := ExitOK
	msg := ""
	if err != nil {
		var ce *check.Error
		if errors.As(err, &ce) {
			msg = ce.Msg
			switch ce.Class {
			case check.ClassEvidenceNonPass:
				code = ExitEvidence
			case check.ClassCorrupt:
				code = ExitCorrupt
			case check.ClassUnsupported:
				code = ExitUnsupported
			}
		} else {
			return &CmdError{Code: ExitInternal, Stage: "check", Message: err.Error()}
		}
	}
	doc := map[string]any{
		"schema_version": "1.0",
		"release_pass":   code == ExitOK,
		"class":          codeName[code],
		"message":        msg,
		// State the scope of the verdict in the machine output too, so a
		// consumer cannot read more into release_pass than it establishes.
		"established":                   "internal consistency of this capsule and binding of its evidence to the artifact bytes it carries",
		"not_established":               "authenticity: a capsule is unsigned, so a bearer can rewrite it and reseal",
		"artifact_compared_out_of_band": artifactPath != "",
	}
	if res != nil && res.Verdict != nil {
		doc["verdict"] = res.Verdict.Value()
		doc["artifact_subject"] = res.ArtifactDigest
	}
	if g.JSON {
		if e := g.emitJSON(doc); e != nil {
			return e
		}
	} else {
		if code == ExitOK {
			_, _ = fmt.Fprintf(g.Stdout, "check: RELEASE PASS (artifact %.16s)\n", res.ArtifactDigest)
			if artifactPath == "" {
				_, _ = fmt.Fprintln(g.Stdout, "  established: this capsule is internally consistent and its evidence")
				_, _ = fmt.Fprintln(g.Stdout, "  binds to the artifact bytes it carries.")
				_, _ = fmt.Fprintln(g.Stdout, "  NOT established: that this capsule is the one its issuer produced. A")
				_, _ = fmt.Fprintln(g.Stdout, "  capsule is unsigned; for one obtained from an untrusted source, compare")
				_, _ = fmt.Fprintln(g.Stdout, "  against independently obtained bytes: check CAPSULE --artifact FILE")
			} else {
				_, _ = fmt.Fprintln(g.Stdout, "  established: internal consistency, and the packaged artifact matches")
				_, _ = fmt.Fprintln(g.Stdout, "  the independently supplied bytes byte for byte.")
			}
		} else {
			_, _ = fmt.Fprintf(g.Stdout, "check: NOT PASSING [%s] %s\n", codeName[code], msg)
		}
		if explain && res != nil && res.Verdict != nil {
			for _, f := range res.Verdict.CriticalFailures {
				_, _ = fmt.Fprintf(g.Stdout, "  critical %-16s %-13s %s\n", f.ObligationID, f.State, f.Reason)
			}
		}
	}
	if code != ExitOK {
		return &CmdError{Code: code, Stage: "check", Message: msg, Recovery: "repair the failing obligations and repack", Silent: true}
	}
	return nil
}

// ---- diff ----

func (g *Global) cmdDiff(args []string) error {
	var paths []string
	for _, a := range args {
		if strings.HasPrefix(a, "--") {
			return errUsage("diff: unknown flag %q", a)
		}
		paths = append(paths, a)
	}
	if len(paths) != 2 {
		return errUsage("diff requires OLD and NEW capsule paths")
	}
	res, err := diff.Compare(paths[0], paths[1])
	if err != nil {
		return &CmdError{Code: ExitCorrupt, Stage: "diff", Message: err.Error(), Recovery: "both inputs must be intact capsules"}
	}
	if g.JSON {
		return g.emitJSON(res.Value())
	}
	_, _ = fmt.Fprint(g.Stdout, res.Text())
	return nil
}

// ---- ablate ----

func (g *Global) cmdAblate(args []string) error {
	validationMode := false
	corpusDir, outPath := "", ""
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--validation-mode":
			validationMode = true
		case args[i] == "--corpus" && i+1 < len(args):
			i++
			corpusDir = args[i]
		case args[i] == "--out" && i+1 < len(args):
			i++
			outPath = args[i]
		default:
			return errUsage("ablate: unknown argument %q", args[i])
		}
	}
	if !validationMode {
		return &CmdError{Code: ExitSecurity, Stage: "ablate", Message: "ablate refuses to run without --validation-mode: weakened modes are experiments, never release evidence", Recovery: "pass --validation-mode with a frozen corpus"}
	}
	if corpusDir == "" {
		return errUsage("ablate requires --corpus DIR")
	}
	m, err := ablate.LoadCorpus(corpusDir)
	if err != nil {
		return &CmdError{Code: ExitSecurity, Stage: "ablate", Message: err.Error(), Recovery: "regenerate the corpus with its manifest"}
	}
	study, err := ablate.Run(corpusDir, m, g.At)
	if err != nil {
		return &CmdError{Code: ExitInternal, Stage: "ablate", Message: err.Error()}
	}
	b, merr := canon.MarshalCanonical(study.Value())
	if merr != nil {
		return &CmdError{Code: ExitInternal, Stage: "ablate", Message: merr.Error()}
	}
	if outPath != "" {
		if err := store.WriteFileAtomic(outPath, append(b, '\n'), 0o644); err != nil {
			return &CmdError{Code: ExitInfra, Stage: "write", Message: err.Error()}
		}
	}
	if g.JSON {
		_, _ = fmt.Fprintln(g.Stdout, string(b))
		return nil
	}
	_, _ = fmt.Fprintf(g.Stderr, "ablation study complete: %d case(s) x %d mode(s); output is validation-only\n", len(m.Cases), len(ablate.Modes))
	for _, mode := range ablate.Modes {
		for _, fm := range study.Matrix[mode] {
			_, _ = fmt.Fprintf(g.Stdout, "%-18s %-5s invalid %3d/%3d detected, valid falsely rejected %d/%d\n",
				mode, fm.Family, fm.Detected, fm.Invalid, fm.FalseRejected, fm.Valid)
		}
	}
	return nil
}

// ---- backup / restore ----

func (g *Global) cmdBackup(args []string) error {
	outDir := ""
	stateDir := ""
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--out" && i+1 < len(args):
			i++
			outDir = args[i]
		case args[i] == "--state" && i+1 < len(args):
			i++
			stateDir = args[i]
		default:
			return errUsage("backup: unknown argument %q", args[i])
		}
	}
	if outDir == "" {
		return errUsage("backup requires --out DIR")
	}
	if stateDir == "" {
		stateDir = g.StateDir
	}
	if stateDir == "" {
		return errUsage("backup requires --state DIR or --state-dir")
	}
	st, err := store.Open(stateDir)
	if err != nil {
		return &CmdError{Code: ExitInfra, Stage: "store", Message: err.Error()}
	}
	m, err := st.Backup(outDir)
	if err != nil {
		return &CmdError{Code: ExitInfra, Stage: "backup", Message: err.Error()}
	}
	if g.JSON {
		return g.emitJSON(map[string]any{"schema_version": "1.0", "ok": true, "tree_sha256": m.TreeSHA256, "files": int64(len(m.Files))})
	}
	_, _ = fmt.Fprintf(g.Stdout, "backup complete: %s (%d entries, tree %.16s)\n", outDir, len(m.Files), m.TreeSHA256)
	return nil
}

func (g *Global) cmdRestore(args []string) error {
	from, to := "", ""
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--from" && i+1 < len(args):
			i++
			from = args[i]
		case args[i] == "--to" && i+1 < len(args):
			i++
			to = args[i]
		default:
			return errUsage("restore: unknown argument %q", args[i])
		}
	}
	if from == "" || to == "" {
		return errUsage("restore requires --from DIR and --to DIR")
	}
	if err := store.Restore(from, to); err != nil {
		return &CmdError{Code: ExitCorrupt, Stage: "restore", Message: err.Error(), Recovery: "the backup must verify completely; use another backup"}
	}
	if g.JSON {
		return g.emitJSON(map[string]any{"schema_version": "1.0", "ok": true, "restored_to": to})
	}
	_, _ = fmt.Fprintf(g.Stdout, "restore complete: %s\n", to)
	return nil
}

// ---- clean ----

func (g *Global) cmdClean(args []string) error {
	dryRun := false
	confirm, target, stateDir := "", "", ""
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--dry-run":
			dryRun = true
		case args[i] == "--confirm" && i+1 < len(args):
			i++
			confirm = args[i]
		case args[i] == "--target" && i+1 < len(args):
			i++
			target = args[i]
		case args[i] == "--state" && i+1 < len(args):
			i++
			stateDir = args[i]
		default:
			return errUsage("clean: unknown argument %q", args[i])
		}
	}
	if stateDir == "" {
		stateDir = g.StateDir
	}
	if stateDir == "" {
		return errUsage("clean requires --state DIR or --state-dir")
	}
	if target == "" {
		return errUsage("clean requires an explicit bounded --target PATH (relative to the state root)")
	}
	if err := ceir.ValidRelPath(target); err != nil {
		return &CmdError{Code: ExitSecurity, Stage: "clean", Message: "target outside bounds: " + err.Error(), Recovery: "targets are relative paths inside the state root"}
	}
	full := filepath.Join(stateDir, filepath.FromSlash(target))
	// The deletion plan digest binds the confirmation to the exact target.
	planDoc := map[string]any{"delete": target, "state": stateDir}
	planB, _ := canon.MarshalCanonical(planDoc)
	planDigest := canon.SHA256Hex(planB)[:16]

	if dryRun || confirm == "" {
		if g.JSON {
			return g.emitJSON(map[string]any{"schema_version": "1.0", "dry_run": true, "would_delete": target, "confirm_digest": planDigest})
		}
		_, _ = fmt.Fprintf(g.Stdout, "dry run: would delete %s\nconfirm with: assureweave clean --state %s --target %s --confirm %s\n", full, stateDir, target, planDigest)
		return nil
	}
	if confirm != planDigest {
		return &CmdError{Code: ExitSecurity, Stage: "clean", Message: "confirmation digest does not match the deletion plan", Recovery: "re-run with --dry-run to get the current digest"}
	}
	if _, err := os.Stat(full); err != nil {
		return &CmdError{Code: ExitUsage, Stage: "clean", Message: "target does not exist: " + err.Error()}
	}
	if err := os.RemoveAll(full); err != nil {
		return &CmdError{Code: ExitInfra, Stage: "clean", Message: err.Error()}
	}
	if g.JSON {
		return g.emitJSON(map[string]any{"schema_version": "1.0", "deleted": target})
	}
	_, _ = fmt.Fprintf(g.Stdout, "deleted %s\n", full)
	return nil
}

// ---- version ----

func (g *Global) cmdVersion(args []string) error {
	for _, a := range args {
		if a != "--json" {
			return errUsage("version: unknown argument %q", a)
		}
		g.JSON = true
	}
	doc := map[string]any{
		"schema_version":   "1.0",
		"name":             "assureweave",
		"version":          Version,
		"contract_schema":  ceir.ContractSchemaCurrent,
		"contract_schemas": []any{ceir.ContractSchemaCurrent, ceir.ContractSchemaPrevious},
		"capsule_schema":   ceir.CapsuleSchemaCurrent,
		"go_runtime":       goVersion(),
	}
	if g.JSON {
		return g.emitJSON(doc)
	}
	_, _ = fmt.Fprintf(g.Stdout, "assureweave %s (contract schema %s, capsule schema %s, %s)\n", Version, ceir.ContractSchemaCurrent, ceir.CapsuleSchemaCurrent, goVersion())
	return nil
}
