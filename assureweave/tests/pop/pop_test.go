// SPDX-License-Identifier: Apache-2.0
//go:build e2e

// Package pop is the Phase-A proof of principle: the 16-fixture critical
// slice that must demonstrate deterministic canonical/evidence/capsule
// bytes, package substitution failure, fail-closed non-positive states,
// isolation, recovery containment, and predicted ablation degradation
// before the full product may proceed (build prompt §6 Phase A).
//
// Requirements: AW_BIN (built assureweave), docker engine with the runner
// image loaded (tag assureweave-runner:dev or AW_IMAGE env).
package pop

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ablate"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/canon"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/capsule"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/fixture"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/oci"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/policy"
)

var (
	awBin   string
	awImage string
)

func TestMain(m *testing.M) {
	awBin = os.Getenv("AW_BIN")
	if awBin == "" {
		fmt.Fprintln(os.Stderr, "AW_BIN must point at the built assureweave binary")
		os.Exit(2)
	}
	awImage = os.Getenv("AW_IMAGE")
	if awImage == "" {
		eng := oci.NewDockerEngine()
		id, err := eng.ResolveImage(context.Background(), "assureweave-runner:dev")
		if err != nil {
			fmt.Fprintln(os.Stderr, "runner image not loaded (assureweave-runner:dev); set AW_IMAGE or load it")
			os.Exit(2)
		}
		awImage = id
	}
	os.Exit(m.Run())
}

type cmdResult struct {
	exit   int
	stdout string
	stderr string
}

func run(t *testing.T, dir string, env []string, args ...string) cmdResult {
	t.Helper()
	cmd := exec.Command(awBin, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err := cmd.Run()
	exit := 0
	if ee, ok := err.(*exec.ExitError); ok {
		exit = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("exec %v: %v", args, err)
	}
	return cmdResult{exit: exit, stdout: out.String(), stderr: errb.String()}
}

// setupExample initializes and compiles the example in a fresh dir.
func setupExample(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	r := run(t, dir, nil, "init", "--example", "--dir", ".", "--runner-image", awImage)
	if r.exit != 0 {
		t.Fatalf("init: exit %d: %s%s", r.exit, r.stdout, r.stderr)
	}
	r = run(t, dir, nil, "compile", "--contract", "assureweave.json", "--out", "assureweave.lock.json")
	if r.exit != 0 {
		t.Fatalf("compile: exit %d: %s%s", r.exit, r.stdout, r.stderr)
	}
	return dir
}

func mutateContract(t *testing.T, dir string, mutate func(fixture.Doc)) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "assureweave.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc fixture.Doc
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	mutate(doc)
	if err := os.WriteFile(filepath.Join(dir, "assureweave.json"), fixture.Marshal(doc), 0o644); err != nil {
		t.Fatal(err)
	}
}

func fullFlow(t *testing.T, dir string, env []string) string {
	t.Helper()
	r := run(t, dir, env, "verify", "--lock", "assureweave.lock.json")
	if r.exit != 0 {
		t.Fatalf("verify: exit %d: %s%s", r.exit, r.stdout, r.stderr)
	}
	r = run(t, dir, env, "pack", "--lock", "assureweave.lock.json", "--out", "example.awc")
	if r.exit != 0 {
		t.Fatalf("pack: exit %d: %s%s", r.exit, r.stdout, r.stderr)
	}
	r = run(t, dir, env, "check", "example.awc")
	if r.exit != 0 {
		t.Fatalf("check: exit %d: %s%s", r.exit, r.stdout, r.stderr)
	}
	return filepath.Join(dir, "example.awc")
}

// F01: a semantically identical permutation of the contract yields
// byte-identical canonical lock and graph digest.
func TestF01CanonicalPermutation(t *testing.T) {
	dir := setupExample(t)
	orig, _ := os.ReadFile(filepath.Join(dir, "assureweave.lock.json"))

	// Permute entity order and object key order.
	data, _ := os.ReadFile(filepath.Join(dir, "assureweave.json"))
	var doc map[string]any
	json.Unmarshal(data, &doc)
	obs := doc["obligations"].([]any)
	for i, j := 0, len(obs)-1; i < j; i, j = i+1, j-1 {
		obs[i], obs[j] = obs[j], obs[i]
	}
	cls := doc["claims"].([]any)
	for i, j := 0, len(cls)-1; i < j; i, j = i+1, j-1 {
		cls[i], cls[j] = cls[j], cls[i]
	}
	perm, _ := json.MarshalIndent(doc, "", "    ") // different indentation too
	os.WriteFile(filepath.Join(dir, "assureweave.json"), perm, 0o644)

	r := run(t, dir, nil, "compile", "--contract", "assureweave.json", "--out", "lock2.json")
	if r.exit != 0 {
		t.Fatalf("compile permuted: %d %s%s", r.exit, r.stdout, r.stderr)
	}
	lock2, _ := os.ReadFile(filepath.Join(dir, "lock2.json"))
	if !bytes.Equal(orig, lock2) {
		t.Fatal("canonical lock bytes differ under semantic-preserving permutation")
	}
}

// F00 (partner to F01): three complete clean runs produce byte-identical
// lock, evidence records, and capsule (EP-06 core, with SOURCE_DATE_EPOCH).
func TestF00DeterminismThreeCleanRuns(t *testing.T) {
	env := []string{"SOURCE_DATE_EPOCH=0"}
	type snap struct {
		lock    []byte
		capsule []byte
		evid    map[string]string // path under evidence/ -> digest
	}
	var snaps []snap
	for i := 0; i < 3; i++ {
		dir := setupExample(t)
		capPath := fullFlow(t, dir, env)
		lock, _ := os.ReadFile(filepath.Join(dir, "assureweave.lock.json"))
		capBytes, _ := os.ReadFile(capPath)
		_, files, err := capsule.Read(capPath)
		if err != nil {
			t.Fatal(err)
		}
		evid := map[string]string{}
		for p, d := range files {
			if strings.HasPrefix(p, "evidence/") {
				evid[p] = canon.SHA256Hex(d)
			}
		}
		snaps = append(snaps, snap{lock: lock, capsule: capBytes, evid: evid})
	}
	for i := 1; i < 3; i++ {
		if !bytes.Equal(snaps[0].lock, snaps[i].lock) {
			t.Fatalf("run %d lock differs", i)
		}
		if !bytes.Equal(snaps[0].capsule, snaps[i].capsule) {
			t.Fatalf("run %d capsule bytes differ", i)
		}
		if len(snaps[0].evid) != len(snaps[i].evid) {
			t.Fatalf("run %d evidence set differs", i)
		}
		for p, d := range snaps[0].evid {
			if snaps[i].evid[p] != d {
				t.Fatalf("run %d evidence %s differs", i, p)
			}
		}
	}
}

// F02: packing without any verify run fails closed (missing evidence).
func TestF02MissingEvidence(t *testing.T) {
	dir := setupExample(t)
	r := run(t, dir, nil, "pack", "--lock", "assureweave.lock.json", "--out", "x.awc")
	if r.exit != 3 {
		t.Fatalf("pack without evidence: exit %d want 3: %s%s", r.exit, r.stdout, r.stderr)
	}
}

// F03: a failing dependency records the dependent as skipped, never run.
func TestF03SkippedDependency(t *testing.T) {
	dir := setupExample(t)
	mutateContract(t, dir, func(doc fixture.Doc) {
		fixture.Obligation(doc, "OB-TRANSFORM")["oracle"] = fixture.Doc{
			"type": "file_digest", "path": "app.json",
			"sha256_any_of": []any{strings.Repeat("0", 64)},
		}
	})
	r := run(t, dir, nil, "compile", "--contract", "assureweave.json", "--out", "assureweave.lock.json")
	if r.exit != 0 {
		t.Fatalf("compile: %d", r.exit)
	}
	r = run(t, dir, nil, "--json", "verify", "--lock", "assureweave.lock.json")
	if r.exit != 3 {
		t.Fatalf("verify: exit %d want 3", r.exit)
	}
	var res map[string]any
	if err := json.Unmarshal([]byte(r.stdout), &res); err != nil {
		t.Fatalf("verify stdout not one JSON value: %v", err)
	}
	counts := res["counts"].(map[string]any)
	if counts["fail"].(float64) != 1 || counts["skipped"].(float64) != 1 {
		t.Fatalf("counts = %v, want fail=1 skipped=1", counts)
	}
}

// F04: mutating the source after compile is a stale identity, refused.
func TestF04StaleSourceIdentity(t *testing.T) {
	dir := setupExample(t)
	os.WriteFile(filepath.Join(dir, "src", "data", "input.json"), []byte(`{"tampered":true}`), 0o644)
	r := run(t, dir, nil, "verify", "--lock", "assureweave.lock.json")
	if r.exit != 2 {
		t.Fatalf("verify on stale source: exit %d want 2", r.exit)
	}
	if !strings.Contains(r.stderr, "stale") {
		t.Fatalf("stderr must explain staleness: %s", r.stderr)
	}
}

// F05: two current suitable records with conflicting verdicts are
// contradictory and fail closed.
func TestF05Contradictory(t *testing.T) {
	dir := setupExample(t)
	capPath := fullFlow(t, dir, []string{"SOURCE_DATE_EPOCH=0"})
	m, files, err := capsule.Read(capPath)
	if err != nil {
		t.Fatal(err)
	}
	// Find OB-SMOKE's record; add a conflicting duplicate under a new id.
	var smokeRec *policy.Evidence
	for p, d := range files {
		if strings.HasPrefix(p, "evidence/") && strings.HasSuffix(p, "/normalized.json") {
			ev, derr := policy.DecodeEvidence(d)
			if derr == nil && ev.ObligationID == "OB-SMOKE" {
				smokeRec = ev
			}
		}
	}
	if smokeRec == nil {
		t.Fatal("no OB-SMOKE evidence in capsule")
	}
	dup := *smokeRec
	dup.ID = "EV-CONFLICT000000000000000"
	dup.State = "fail"
	dup.Detail = "conflicting rerun"
	dupBytes, _ := canon.MarshalCanonical(dup.Value())

	var entries []capsule.Entry
	for p, d := range files {
		if p == "manifest.json" || p == "meta/checksums.sha256" {
			continue
		}
		entries = append(entries, capsule.Entry{Path: p, MediaType: "application/octet-stream", Data: d})
	}
	entries = append(entries, capsule.Entry{Path: "evidence/" + dup.ID + "/normalized.json", MediaType: "application/json", Data: dupBytes})
	out := filepath.Join(dir, "conflict.awc")
	m2 := *m
	if err := capsule.Pack(out, m2, entries, time.Unix(0, 0)); err != nil {
		t.Fatal(err)
	}
	r := run(t, dir, nil, "check", out)
	if r.exit != 3 && r.exit != 5 {
		t.Fatalf("contradictory capsule: exit %d want 3 or 5: %s%s", r.exit, r.stdout, r.stderr)
	}
	// The verdict must be non-pass; the capsule cannot be promoted.
	if strings.Contains(r.stdout, "RELEASE PASS") {
		t.Fatal("contradictory evidence must never pass")
	}
}

// F06/F07/F08: dangling reference, cycle, illegal edge each refuse compile.
func TestF06F07F08GraphRejections(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(fixture.Doc)
		expect string
	}{
		{"dangling", func(d fixture.Doc) {
			fixture.Claim(d, "CLM-TRANSFORM")["problem_ids"] = []any{"PRB-MISSING"}
		}, "DANGLING_REFERENCE"},
		{"cycle", func(d fixture.Doc) {
			fixture.Obligation(d, "OB-TRANSFORM")["depends_on"] = []any{"OB-PACKAGE"}
		}, "GRAPH_CYCLE"},
		{"illegal-edge", func(d fixture.Doc) {
			fixture.Claim(d, "CLM-TRANSFORM")["problem_ids"] = []any{"MOD-APP"}
		}, "ILLEGAL_EDGE"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := setupExample(t)
			mutateContract(t, dir, tc.mutate)
			r := run(t, dir, nil, "compile", "--contract", "assureweave.json", "--out", "x.json")
			if r.exit != 2 {
				t.Fatalf("exit %d want 2", r.exit)
			}
			if !strings.Contains(r.stderr, tc.expect) {
				t.Fatalf("stderr lacks %s: %s", tc.expect, r.stderr)
			}
		})
	}
}

// F09: shell metacharacters in argv stay literal — no injection.
func TestF09ArgvInjectionStaysLiteral(t *testing.T) {
	dir := setupExample(t)
	payload := "hello; rm -rf /out && echo pwned > /out/pwned.txt | $(id)"
	mutateContract(t, dir, func(doc fixture.Doc) {
		ob := fixture.Obligation(doc, "OB-NETDENY")
		ob["command"].(fixture.Doc)["argv"] = []any{"/bin/awtool", "echo", payload}
		ob["oracle"] = fixture.Doc{
			"type": "text_re2", "stream": "stdout",
			"required_patterns":  []any{`rm -rf /out && echo pwned`},
			"forbidden_patterns": []any{},
		}
	})
	r := run(t, dir, nil, "compile", "--contract", "assureweave.json", "--out", "assureweave.lock.json")
	if r.exit != 0 {
		t.Fatalf("compile: %d %s", r.exit, r.stderr)
	}
	r = run(t, dir, nil, "verify", "--lock", "assureweave.lock.json", "--only", "OB-NETDENY")
	if r.exit != 0 {
		t.Fatalf("verify: exit %d — metacharacters must remain literal argv: %s%s", r.exit, r.stdout, r.stderr)
	}
	// No side-effect file may exist in the collected outputs.
	matches, _ := filepath.Glob(filepath.Join(dir, ".assureweave", "runs", "*", "outputs", "OB-NETDENY", "pwned.txt"))
	if len(matches) != 0 {
		t.Fatal("injection side effect materialized")
	}
}

// F10: one-byte artifact substitution fails, both externally and in-capsule.
func TestF10ArtifactSubstitution(t *testing.T) {
	dir := setupExample(t)
	capPath := fullFlow(t, dir, []string{"SOURCE_DATE_EPOCH=0"})

	// External substitution: flip one byte of a copy of the artifact.
	m, files, err := capsule.Read(capPath)
	if err != nil {
		t.Fatal(err)
	}
	_ = m
	art := files["artifacts/APP-TAR/app.tar.gz"]
	tampered := append([]byte(nil), art...)
	tampered[len(tampered)-1] ^= 0xff
	extPath := filepath.Join(dir, "tampered.tar.gz")
	os.WriteFile(extPath, tampered, 0o644)
	r := run(t, dir, nil, "check", capPath, "--artifact", extPath)
	if r.exit != 3 {
		t.Fatalf("external substitution: exit %d want 3: %s%s", r.exit, r.stdout, r.stderr)
	}
	if !strings.Contains(r.stdout+r.stderr, "substitution") {
		t.Fatalf("diagnostic must name substitution: %s%s", r.stdout, r.stderr)
	}

	// In-capsule substitution: artifact bytes replaced, manifest stale.
	var entries []capsule.Entry
	for p, d := range files {
		if p == "manifest.json" || p == "meta/checksums.sha256" {
			continue
		}
		if p == "artifacts/APP-TAR/app.tar.gz" {
			d = tampered
		}
		entries = append(entries, capsule.Entry{Path: p, MediaType: "application/octet-stream", Data: d})
	}
	// Repack with the ORIGINAL manifest subject (the attack: swap bytes,
	// keep claims). capsule.Pack recomputes entry digests honestly, so this
	// simulates an attacker regenerating checksums but not the subject
	// binding or evidence.
	badPath := filepath.Join(dir, "substituted.awc")
	if err := capsule.Pack(badPath, *m, entries, time.Unix(0, 0)); err != nil {
		t.Fatal(err)
	}
	r = run(t, dir, nil, "check", badPath)
	if r.exit == 0 {
		t.Fatal("in-capsule substitution passed check")
	}
}

// F11: a contract whose critical claims never reach package-stage evidence
// is rejected at compile (source-only testing refused).
func TestF11SourceOnlyRefused(t *testing.T) {
	dir := setupExample(t)
	mutateContract(t, dir, func(doc fixture.Doc) {
		arts := doc["artifact_plan"].(map[string]any)["artifacts"].([]any)
		arts[0].(map[string]any)["smoke_obligations"] = []any{}
		// Remove OB-SMOKE entirely.
		var kept []any
		for _, o := range doc["obligations"].([]any) {
			if o.(map[string]any)["id"] != "OB-SMOKE" {
				kept = append(kept, o)
			}
		}
		doc["obligations"] = kept
	})
	r := run(t, dir, nil, "compile", "--contract", "assureweave.json", "--out", "x.json")
	if r.exit != 2 {
		t.Fatalf("exit %d want 2", r.exit)
	}
	if !strings.Contains(r.stderr, "BROKEN_PATH") {
		t.Fatalf("must diagnose broken final-artifact path: %s", r.stderr)
	}
}

// F12: imported evidence of the wrong exact version is invalid, and a
// wrong-type import cannot satisfy a different obligation type.
func TestF12WrongImport(t *testing.T) {
	dir := setupExample(t)
	// SARIF 2.0.0 (unsupported) declared for a sarif obligation.
	sarifOld := `{"version":"2.0.0","runs":[{"tool":{"driver":{"name":"scanner"}},"results":[]}]}`
	os.MkdirAll(filepath.Join(dir, "imports"), 0o755)
	os.WriteFile(filepath.Join(dir, "imports", "scan.sarif.json"), []byte(sarifOld), 0o644)
	mutateContract(t, dir, func(doc fixture.Doc) {
		doc["obligations"] = append(doc["obligations"].([]any), fixture.Doc{
			"id": "OB-STATIC", "type": "security", "criticality": "critical",
			"requirement_ids": []any{"REQ-NETDENY"}, "depends_on": []any{},
			"artifact_stage": "source", "inputs_from": []any{}, "produces_artifact": "",
			"command":                fixture.Doc{"argv": []any{"/bin/awtool", "version"}, "env": fixture.Doc{}, "timeout_seconds": int64(30), "max_output_bytes": int64(4096), "cpus": int64(1), "memory_bytes": int64(33554432), "pids": int64(8), "tmpfs_bytes": int64(65536)},
			"oracle":                 fixture.Doc{"type": "imported", "adapter": "sarif", "adapter_version": "2.1.0"},
			"expected_evidence_type": "imported_sarif", "cacheable": false,
			"freshness": fixture.Doc{"max_age_seconds": int64(0)},
		})
		doc["imports"] = []any{fixture.Doc{
			"id": "IMP-SCAN", "adapter": "sarif", "version": "2.1.0",
			"file": "imports/scan.sarif.json", "obligation_id": "OB-STATIC", "expected_subject": "",
		}}
	})
	r := run(t, dir, nil, "compile", "--contract", "assureweave.json", "--out", "assureweave.lock.json")
	if r.exit != 0 {
		t.Fatalf("compile: %d %s", r.exit, r.stderr)
	}
	r = run(t, dir, nil, "--json", "verify", "--lock", "assureweave.lock.json", "--only", "OB-STATIC")
	if r.exit != 3 {
		t.Fatalf("wrong-version import: exit %d want 3", r.exit)
	}
	var res map[string]any
	json.Unmarshal([]byte(r.stdout), &res)
	if res["counts"].(map[string]any)["invalid"].(float64) != 1 {
		t.Fatalf("wrong version must be invalid, got %v", res["counts"])
	}

	// Cross-type coercion refused at parse time.
	dir2 := setupExample(t)
	mutateContract(t, dir2, func(doc fixture.Doc) {
		fixture.Obligation(doc, "OB-NETDENY")["expected_evidence_type"] = "imported_sarif"
	})
	r = run(t, dir2, nil, "lint", "--contract", "assureweave.json")
	if r.exit != 2 {
		t.Fatalf("cross-type declaration: exit %d want 2", r.exit)
	}
}

// F13: an interrupted run resumes only digest-verified committed nodes.
func TestF13InterruptedResume(t *testing.T) {
	dir := setupExample(t)
	// Make the transform slow so we can interrupt while it runs; NETDENY
	// and PACKAGE order: netprobe fast (commits), transform slow (killed).
	mutateContract(t, dir, func(doc fixture.Doc) {
		ob := fixture.Obligation(doc, "OB-TRANSFORM")
		ob["command"].(fixture.Doc)["argv"] = []any{"/bin/awtool", "sleep-ms", "15000"}
		ob["oracle"] = fixture.Doc{"type": "exit_code", "allowed_exit_codes": []any{int64(0)}}
	})
	r := run(t, dir, nil, "compile", "--contract", "assureweave.json", "--out", "assureweave.lock.json")
	if r.exit != 0 {
		t.Fatalf("compile: %d", r.exit)
	}

	cmd := exec.Command(awBin, "verify", "--lock", "assureweave.lock.json", "--jobs", "2")
	cmd.Dir = dir
	var errb bytes.Buffer
	cmd.Stderr = &errb
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	// Wait until the fast obligation has committed, then interrupt
	// gracefully (SIGTERM). Graceful shutdown releases the run lock and
	// preserves committed evidence; the in-flight slow node is left
	// uncommitted so it reruns.
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(errb.String(), "pass    OB-NETDENY") {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	cmd.Process.Signal(syscall.SIGTERM)
	cmd.Wait()

	// Resume the same lock (identity preserved). OB-NETDENY must be reused
	// from committed evidence; the interrupted OB-TRANSFORM reruns.
	cmd2 := exec.Command(awBin, "verify", "--lock", "assureweave.lock.json", "--jobs", "2")
	cmd2.Dir = dir
	var errb2, outb2 bytes.Buffer
	cmd2.Stderr = &errb2
	cmd2.Stdout = &outb2
	if err := cmd2.Run(); err != nil {
		if _, ok := err.(*exec.ExitError); !ok {
			t.Fatal(err)
		}
	}
	if !strings.Contains(errb2.String(), "reuse   OB-NETDENY") {
		t.Fatalf("committed node must resume without re-execution:\n%s", errb2.String())
	}
	if strings.Contains(errb2.String(), "reuse   OB-TRANSFORM") {
		t.Fatal("interrupted node must not resume from a partial state")
	}
}

// F14: recovery obligation passes with fault containment; F15: a wrong
// declared postcondition fails closed.
func TestF14F15Recovery(t *testing.T) {
	files, err := fixture.RecoveryProject(awImage)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for p, d := range files {
		full := filepath.Join(dir, filepath.FromSlash(p))
		os.MkdirAll(filepath.Dir(full), 0o755)
		if err := os.WriteFile(full, d, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r := run(t, dir, nil, "compile", "--contract", "assureweave.json", "--out", "assureweave.lock.json")
	if r.exit != 0 {
		t.Fatalf("compile: %d %s", r.exit, r.stderr)
	}
	r = run(t, dir, nil, "verify", "--lock", "assureweave.lock.json", "--only", "OB-RECOVER")
	if r.exit != 0 {
		t.Fatalf("F14 recovery verify: exit %d: %s%s", r.exit, r.stdout, r.stderr)
	}

	// F15: tamper the declared postcondition; recompile; must fail.
	mutateContract(t, dir, func(doc fixture.Doc) {
		ob := fixture.Obligation(doc, "OB-RECOVER")
		rec := ob["oracle"].(map[string]any)["recovery"].(map[string]any)
		rec["expected_post_tree_sha256"] = strings.Repeat("1", 64)
	})
	r = run(t, dir, nil, "compile", "--contract", "assureweave.json", "--out", "assureweave.lock.json")
	if r.exit != 0 {
		t.Fatalf("recompile: %d", r.exit)
	}
	r = run(t, dir, nil, "verify", "--lock", "assureweave.lock.json", "--only", "OB-RECOVER")
	if r.exit != 3 {
		t.Fatalf("F15 wrong postcondition: exit %d want 3: %s", r.exit, r.stderr)
	}
}

// F16: ablation modes degrade exactly where predicted on a mini corpus.
func TestF16AblationDegradation(t *testing.T) {
	dir := setupExample(t)
	capPath := fullFlow(t, dir, []string{"SOURCE_DATE_EPOCH=0"})
	m, files, err := capsule.Read(capPath)
	if err != nil {
		t.Fatal(err)
	}

	corpus := t.TempDir()
	writeCase := func(name string, data []byte) string {
		p := filepath.Join(corpus, name)
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
		return name
	}
	good, _ := os.ReadFile(capPath)

	// Invalid P-03: in-capsule artifact substitution.
	art := files["artifacts/APP-TAR/app.tar.gz"]
	tampered := append([]byte(nil), art...)
	tampered[len(tampered)-1] ^= 0xff
	var entries []capsule.Entry
	for p, d := range files {
		if p == "manifest.json" || p == "meta/checksums.sha256" {
			continue
		}
		if p == "artifacts/APP-TAR/app.tar.gz" {
			d = tampered
		}
		entries = append(entries, capsule.Entry{Path: p, MediaType: "application/octet-stream", Data: d})
	}
	subPath := filepath.Join(corpus, "substituted.awc")
	if err := capsule.Pack(subPath, *m, entries, time.Unix(0, 0)); err != nil {
		t.Fatal(err)
	}

	// Invalid P-01: smoke evidence removed entirely (missing, not failed).
	var entries2 []capsule.Entry
	for p, d := range files {
		if p == "manifest.json" || p == "meta/checksums.sha256" {
			continue
		}
		if strings.HasPrefix(p, "evidence/") {
			ev, derr := policy.DecodeEvidence(files[p])
			if derr == nil && ev.ObligationID == "OB-SMOKE" {
				continue
			}
			if strings.Contains(p, "/raw/") {
				// keep raw blobs; only the normalized record is dropped
			}
		}
		entries2 = append(entries2, capsule.Entry{Path: p, MediaType: "application/octet-stream", Data: d})
	}
	missPath := filepath.Join(corpus, "missing-evidence.awc")
	if err := capsule.Pack(missPath, *m, entries2, time.Unix(0, 0)); err != nil {
		t.Fatal(err)
	}

	// Invalid P-02: broken link contract.
	broken := fixture.BaseContract(awImage)
	fixture.Claim(broken, "CLM-TRANSFORM")["problem_ids"] = []any{"PRB-NOPE"}
	brokenName := writeCase("broken-link.json", fixture.Marshal(broken))

	goodName := writeCase("good.awc", good)

	cases := []ablate.Case{
		{ID: "CASE-GOOD", Family: "P-03", Kind: "valid", Critical: false, Class: "canonical-example", Path: goodName},
		{ID: "CASE-SUBST", Family: "P-03", Kind: "invalid", Critical: true, Class: "artifact-substitution", Path: "substituted.awc"},
		{ID: "CASE-MISSING", Family: "P-01", Kind: "invalid", Critical: true, Class: "absent-obligation-evidence", Path: "missing-evidence.awc"},
		{ID: "CASE-BROKENLINK", Family: "P-02", Kind: "invalid", Critical: true, Class: "dangling-id", Path: brokenName},
	}
	writeCorpusManifest(t, corpus, cases)

	r := run(t, dir, nil, "--json", "ablate", "--validation-mode", "--corpus", corpus)
	if r.exit != 0 {
		t.Fatalf("ablate: exit %d: %s%s", r.exit, r.stdout, r.stderr)
	}
	var study map[string]any
	if err := json.Unmarshal([]byte(r.stdout), &study); err != nil {
		t.Fatal(err)
	}
	if study["type"] != "ablation_result" {
		t.Fatal("study must be domain-separated as ablation_result")
	}
	detected := map[string]map[string]bool{} // mode -> case -> detected
	for _, ov := range study["outcomes"].([]any) {
		o := ov.(map[string]any)
		mode := o["mode"].(string)
		if detected[mode] == nil {
			detected[mode] = map[string]bool{}
		}
		detected[mode][o["case_id"].(string)] = o["detected"].(bool)
	}
	// Full catches every invalid and passes the valid one.
	for _, c := range []string{"CASE-SUBST", "CASE-MISSING", "CASE-BROKENLINK"} {
		if !detected["full"][c] {
			t.Fatalf("full mode missed %s", c)
		}
	}
	if detected["full"]["CASE-GOOD"] {
		t.Fatal("full mode falsely rejected the canonical example")
	}
	// Predicted degradations.
	if detected["ci_only"]["CASE-MISSING"] {
		t.Fatal("ci_only should MISS missing evidence (status collapse)")
	}
	if detected["ci_only"]["CASE-BROKENLINK"] {
		t.Fatal("ci_only should MISS the broken trace link")
	}
	if detected["link_only"]["CASE-SUBST"] {
		t.Fatal("link_only should MISS artifact substitution")
	}
	if detected["unbound_evidence"]["CASE-MISSING"] {
		// unbound still sees missing records; the mode it MUST miss is the
		// substitution with intact evidence — asserted below.
		t.Log("unbound_evidence caught missing evidence (expected: it keeps state checking)")
	}
	if detected["unbound_evidence"]["CASE-SUBST"] {
		t.Fatal("unbound_evidence should MISS substitution (binding removed)")
	}
}

func writeCorpusManifest(t *testing.T, dir string, cases []ablate.Case) {
	t.Helper()
	agg := make([]string, 0, len(cases))
	items := make([]any, 0, len(cases))
	for i := range cases {
		data, err := os.ReadFile(filepath.Join(dir, cases[i].Path))
		if err != nil {
			t.Fatal(err)
		}
		cases[i].SHA256 = canon.SHA256Hex(data)
		agg = append(agg, cases[i].ID+":"+cases[i].SHA256)
		items = append(items, map[string]any{
			"id": cases[i].ID, "family": cases[i].Family, "kind": cases[i].Kind,
			"critical": cases[i].Critical, "class": cases[i].Class,
			"path": cases[i].Path, "sha256": cases[i].SHA256, "expect_hint": cases[i].ExpectHint,
		})
	}
	sort.Strings(agg)
	man := map[string]any{
		"schema_version": "1.0", "seed": int64(1),
		"cases":         items,
		"corpus_digest": canon.SHA256Hex([]byte(strings.Join(agg, "\n"))),
	}
	b, err := canon.MarshalCanonical(man)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "corpus-manifest.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
}
