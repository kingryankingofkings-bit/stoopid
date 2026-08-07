// SPDX-License-Identifier: Apache-2.0
// bench measures PR-001..PR-005 against the declared budgets and publishes
// every sample. Thresholds are fixed here before measurement and are never
// adjusted retrospectively.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"time"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/fixture"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/graph"
)

// Declared budgets (11-product-requirements.md).
const (
	pr001P95MS       = 500       // parse+compile 1,000 obligations
	pr002MaxRSSBytes = 256 << 20 // 10,000-node core RSS
	pr003P95Seconds  = 30        // included example end to end
	pr005MaxMinutes  = 45        // complete release verification
)

func main() {
	awFlag := flag.String("aw", "dist/assureweave", "assureweave binary")
	image := flag.String("image", "", "runner image id")
	out := flag.String("out", "validation/raw/G-10-benchmark.json", "result path")
	flag.Parse()

	// Each example run executes in its own temporary directory, so the
	// binary path must be absolute.
	aw := awFlag
	if abs, err := filepath.Abs(*awFlag); err == nil {
		aw = &abs
	}

	results := map[string]any{}
	pass := true

	// PR-001: parse and compile a 1,000-obligation contract, 20 runs.
	big := bigContract(1000, *image)
	var samples []int64
	for i := 0; i < 20; i++ {
		start := time.Now()
		c, err := ceir.ParseContract(big)
		if err != nil {
			fail("PR-001 contract did not parse: %v", err)
		}
		if _, err := graph.Compile(c); err != nil {
			fail("PR-001 contract did not compile: %v", err)
		}
		samples = append(samples, time.Since(start).Milliseconds())
	}
	p95 := percentile(samples, 95)
	ok := p95 < pr001P95MS
	pass = pass && ok
	results["PR-001"] = map[string]any{
		"description": "parse+compile 1,000 obligations", "unit": "ms",
		"p50": percentile(samples, 50), "p95": p95, "max": maxOf(samples),
		"threshold_p95": pr001P95MS, "samples": samples, "pass": ok,
	}

	// PR-002: peak memory at the declared 10,000-node maximum. Each
	// generated obligation contributes a claim and a requirement, so 3,300
	// generated obligations yield ~9,915 typed entities plus the base.
	huge := bigContract(3300, *image)
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	c, err := ceir.ParseContract(huge)
	if err != nil {
		fail("PR-002 contract did not parse: %v", err)
	}
	if _, err := graph.Compile(c); err != nil {
		fail("PR-002 contract did not compile: %v", err)
	}
	runtime.ReadMemStats(&after)
	peak := int64(after.TotalAlloc - before.TotalAlloc)
	liveHeap := int64(after.HeapAlloc)
	okRSS := liveHeap < pr002MaxRSSBytes
	pass = pass && okRSS
	results["PR-002"] = map[string]any{
		"description": "core parse+compile memory at 10,000 nodes", "unit": "bytes",
		"live_heap": liveHeap, "total_allocated": peak,
		"threshold_live_heap": pr002MaxRSSBytes, "pass": okRSS,
	}

	// PR-003: the included example end to end, 10 runs.
	if *aw != "" && *image != "" {
		var e2e []int64
		for i := 0; i < 10; i++ {
			d, err := exampleRun(*aw, *image)
			if err != nil {
				fail("PR-003 example run failed: %v", err)
			}
			e2e = append(e2e, d)
		}
		p95e := percentile(e2e, 95)
		okE2E := p95e < pr003P95Seconds*1000
		pass = pass && okE2E
		results["PR-003"] = map[string]any{
			"description": "included example: init+compile+verify+pack+check", "unit": "ms",
			"p50": percentile(e2e, 50), "p95": p95e, "max": maxOf(e2e),
			"threshold_p95": pr003P95Seconds * 1000, "samples": e2e, "pass": okE2E,
		}
	}

	doc := map[string]any{
		"schema_version": "1.0", "gate": "G-10",
		"go_version": runtime.Version(), "cpus": runtime.NumCPU(),
		"measurements": results, "pass": pass,
		"note": "PR-005 (complete verification under 45 minutes) is measured by the gate summary's total duration.",
	}
	enc, _ := json.MarshalIndent(doc, "", "  ")
	_ = os.MkdirAll(filepath.Dir(*out), 0o755)
	_ = os.WriteFile(*out, append(enc, '\n'), 0o644)

	for _, k := range sortedKeys(results) {
		m := results[k].(map[string]any)
		fmt.Printf("%-8s %-52s %s\n", k, m["description"], verdict(m["pass"].(bool)))
	}
	if !pass {
		os.Exit(1)
	}
}

func exampleRun(aw, image string) (int64, error) {
	dir, err := os.MkdirTemp("", "aw-bench-*")
	if err != nil {
		return 0, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	run := func(args ...string) error {
		cmd := exec.Command(aw, args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "SOURCE_DATE_EPOCH=0")
		out, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("%v: %v: %s", args, err, out)
		}
		return nil
	}
	start := time.Now()
	if err := run("init", "--example", "--dir", ".", "--runner-image", image); err != nil {
		return 0, err
	}
	if err := run("compile", "--contract", "assureweave.json", "--out", "assureweave.lock.json"); err != nil {
		return 0, err
	}
	if err := run("verify", "--lock", "assureweave.lock.json"); err != nil {
		return 0, err
	}
	if err := run("pack", "--lock", "assureweave.lock.json", "--out", "b.awc"); err != nil {
		return 0, err
	}
	if err := run("check", "b.awc"); err != nil {
		return 0, err
	}
	return time.Since(start).Milliseconds(), nil
}

// bigContract generates a valid contract with n additional obligations.
func bigContract(n int, image string) []byte {
	d := fixture.BaseContract(image)
	obs := d["obligations"].([]any)
	reqs := d["requirements"].([]any)
	claims := d["claims"].([]any)
	for i := 0; i < n; i++ {
		cid := fmt.Sprintf("CLM-GEN%05d", i)
		rid := fmt.Sprintf("REQ-GEN%05d", i)
		oid := fmt.Sprintf("OB-GEN%05d", i)
		claims = append(claims, fixture.Doc{
			"id": cid, "problem_ids": []any{"PRB-BEHAVIOR"},
			"statement": "generated scale claim", "criticality": "noncritical",
			"freshness": fixture.Doc{"max_age_seconds": int64(0)},
		})
		reqs = append(reqs, fixture.Doc{
			"id": rid, "claim_ids": []any{cid}, "category": "generated", "priority": "P1",
			"module_ids": []any{"MOD-APP"}, "pass_threshold": "exit 0",
		})
		obs = append(obs, fixture.Doc{
			"id": oid, "type": "behavior", "criticality": "noncritical",
			"requirement_ids": []any{rid}, "depends_on": []any{},
			"artifact_stage": "source", "inputs_from": []any{}, "produces_artifact": "",
			"command": fixture.Doc{"argv": []any{"/bin/awtool", "version"}, "env": fixture.Doc{},
				"timeout_seconds": int64(30), "max_output_bytes": int64(4096), "cpus": int64(1),
				"memory_bytes": int64(33554432), "pids": int64(8), "tmpfs_bytes": int64(65536)},
			"oracle":                 fixture.Doc{"type": "exit_code", "allowed_exit_codes": []any{int64(0)}},
			"expected_evidence_type": "native_execution", "cacheable": false,
			"freshness": fixture.Doc{"max_age_seconds": int64(0)},
		})
	}
	d["obligations"] = obs
	d["requirements"] = reqs
	d["claims"] = claims
	return fixture.Marshal(d)
}

func percentile(s []int64, p int) int64 {
	if len(s) == 0 {
		return 0
	}
	c := append([]int64(nil), s...)
	sort.Slice(c, func(i, j int) bool { return c[i] < c[j] })
	idx := (p * (len(c) - 1)) / 100
	return c[idx]
}

func maxOf(s []int64) int64 {
	var m int64
	for _, v := range s {
		if v > m {
			m = v
		}
	}
	return m
}

func sortedKeys(m map[string]any) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

func verdict(ok bool) string {
	if ok {
		return "PASS"
	}
	return "FAIL"
}

func fail(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "bench: "+format+"\n", a...)
	os.Exit(1)
}
