// SPDX-License-Identifier: Apache-2.0
// gatesummary reads the raw gate results and produces the release summary.
// It may read raw results but never invents or overwrites them: a gate with
// no result file is reported as not run, never as passed.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type gateResult struct {
	Gate        string `json:"gate"`
	Command     string `json:"command"`
	ExitStatus  int    `json:"exit_status"`
	Pass        bool   `json:"pass"`
	DurationSec int    `json:"duration_seconds"`
	StderrTail  string `json:"stderr_tail"`
}

func main() {
	raw := flag.String("raw", "validation/raw", "raw gate result directory")
	out := flag.String("out", "", "write the summary here")
	flag.Parse()

	entries, err := os.ReadDir(*raw)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gatesummary:", err)
		os.Exit(1)
	}
	var results []gateResult
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		if !strings.HasPrefix(e.Name(), "G-") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(*raw, e.Name()))
		if err != nil {
			continue
		}
		var g gateResult
		if err := json.Unmarshal(data, &g); err != nil {
			continue
		}
		if g.Gate == "" {
			g.Gate = strings.TrimSuffix(e.Name(), ".json")
		}
		results = append(results, g)
	}
	sort.Slice(results, func(i, j int) bool { return results[i].Gate < results[j].Gate })

	passed, failed, total := 0, 0, len(results)
	var failures []map[string]any
	for _, g := range results {
		if g.Pass {
			passed++
		} else {
			failed++
			failures = append(failures, map[string]any{
				"gate": g.Gate, "exit_status": g.ExitStatus,
				"stderr_tail": lastLines(g.StderrTail, 5),
			})
		}
	}
	items := make([]any, 0, len(results))
	for _, g := range results {
		items = append(items, map[string]any{
			"gate": g.Gate, "pass": g.Pass, "exit_status": g.ExitStatus,
			"duration_seconds": g.DurationSec, "command": g.Command,
		})
	}
	doc := map[string]any{
		"schema_version": "1.0",
		"gates_total":    total, "gates_passed": passed, "gates_failed": failed,
		"all_pass": failed == 0 && total > 0,
		"gates":    items, "failures": failures,
		"note": "A gate absent from this summary was not run; absence is never a pass.",
	}
	enc, _ := json.MarshalIndent(doc, "", "  ")
	if *out != "" {
		_ = os.WriteFile(*out, append(enc, '\n'), 0o644)
	}
	fmt.Printf("\ngates: %d run, %d passed, %d failed\n", total, passed, failed)
	for _, g := range results {
		mark := "PASS"
		if !g.Pass {
			mark = "FAIL"
		}
		fmt.Printf("  %-4s %-28s %4ds\n", mark, g.Gate, g.DurationSec)
	}
	if failed > 0 {
		os.Exit(1)
	}
}

func lastLines(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}
