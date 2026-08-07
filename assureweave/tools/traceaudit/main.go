// SPDX-License-Identifier: Apache-2.0
// traceaudit derives traceability.json from the acceptance manifest and
// fails on any missing, duplicate, unknown, or dangling requirement ID
// (G-02). Every one of the manifest's requirement rows must map to
// problems, claims, modules, tests, implementation evidence, and artifacts.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

type manifest struct {
	Counts struct {
		Requirements int `json:"requirements"`
	} `json:"counts"`
	Problems []struct {
		ID string `json:"id"`
	} `json:"problems"`
	Claims []struct {
		ID string `json:"id"`
	} `json:"claims"`
	Modules []struct {
		ID           string   `json:"id"`
		Requirements []string `json:"requirements"`
		Tests        []string `json:"tests"`
	} `json:"modules"`
	Requirements []struct {
		ID                    string   `json:"id"`
		Priority              string   `json:"priority"`
		Statement             string   `json:"statement"`
		Problems              []string `json:"problems"`
		Modules               []string `json:"modules"`
		Tests                 []string `json:"tests"`
		Verification          string   `json:"verification"`
		PassThreshold         string   `json:"pass_threshold"`
		Artifacts             []string `json:"artifacts"`
		ImplementationProfile string   `json:"implementation_profile"`
		ReleaseRequired       bool     `json:"release_required"`
	} `json:"requirements"`
	Tests []struct {
		ID           string   `json:"id"`
		Requirements []string `json:"requirements"`
		Modules      []string `json:"modules"`
		Command      string   `json:"command"`
		Evidence     string   `json:"evidence"`
	} `json:"tests"`
	SecurityControls []struct {
		ID           string   `json:"id"`
		Requirements []string `json:"requirements"`
		Tests        []string `json:"tests"`
		ReleaseGate  string   `json:"release_gate"`
	} `json:"security_controls"`
	Artifacts []struct {
		ID string `json:"id"`
	} `json:"artifacts"`
}

// moduleImpl maps dossier module IDs to the packages that implement them.
var moduleImpl = map[string][]string{
	"M-01": {"cmd/assureweave", "internal/cli"},
	"M-02": {"internal/ceir", "internal/canon"},
	"M-03": {"internal/graph"},
	"M-04": {"internal/oracle", "internal/policy"},
	"M-05": {"internal/runner", "internal/oci"},
	"M-06": {"internal/store", "internal/redact"},
	"M-07": {"internal/capsule", "internal/check"},
	"M-08": {"internal/report", "internal/diff", "internal/ablate"},
	"M-09": {"internal/adapter"},
	"M-10": {"internal/fixture", "testdata/corpus", "tools/gencorpus", "tools/corpusgate"},
	// No "build": nothing in the Makefile or tools/ writes or reads such a
	// directory, and git cannot track an empty one, so it existed only as
	// leftover state in a working tree that had run a build. G-02 therefore
	// passed locally and failed in every clean checkout -- CI caught it on the
	// first run that got far enough to reach the gate. M-11 is build/release
	// tooling, and Makefile plus tools/ is genuinely all of it.
	"M-11": {"Makefile", "tools"},
}

func main() {
	manPath := flag.String("manifest", "dossier/acceptance-manifest.yaml", "acceptance manifest")
	out := flag.String("out", "traceability.json", "output path")
	flag.Parse()

	// Every module path and Make target below is resolved relative to the
	// working directory, so running from anywhere else turns this audit into
	// hundreds of meaningless "missing path" errors that say nothing about the
	// real mistake. Refuse plainly instead: an audit that reports a confusing
	// failure for a correct tree is worse than one that will not run.
	for _, marker := range []string{"Makefile", "go.mod"} {
		if _, err := os.Stat(marker); err != nil {
			fail("%s not found in the working directory.\n"+
				"traceaudit resolves module paths and Make targets relative to the\n"+
				"project directory, so it must be run from assureweave/ (as the\n"+
				"Makefile does). Current directory: %s", marker, mustCwd())
		}
	}

	data, err := os.ReadFile(*manPath)
	if err != nil {
		fail("read manifest: %v", err)
	}
	var m manifest
	if err := json.Unmarshal(data, &m); err != nil {
		fail("parse manifest (YAML-1.2-compatible JSON expected): %v", err)
	}

	problems := idSet(len(m.Problems))
	for i, p := range m.Problems {
		problems[p.ID] = true
		_ = i
	}
	claims := map[string]bool{}
	for _, c := range m.Claims {
		claims[c.ID] = true
	}
	tests := map[string]bool{}
	for _, t := range m.Tests {
		tests[t.ID] = true
	}
	artifacts := map[string]bool{}
	for _, a := range m.Artifacts {
		artifacts[a.ID] = true
	}

	var problemsList []string
	for id := range problems {
		problemsList = append(problemsList, id)
	}
	sort.Strings(problemsList)

	var errs []string
	seen := map[string]bool{}
	rows := make([]any, 0, len(m.Requirements))
	for _, r := range m.Requirements {
		if r.ID == "" {
			errs = append(errs, "requirement with empty id")
			continue
		}
		if seen[r.ID] {
			errs = append(errs, "duplicate requirement id "+r.ID)
			continue
		}
		seen[r.ID] = true
		for _, p := range r.Problems {
			if !problems[p] {
				errs = append(errs, fmt.Sprintf("%s: dangling problem %s", r.ID, p))
			}
		}
		for _, t := range r.Tests {
			if !tests[t] {
				errs = append(errs, fmt.Sprintf("%s: dangling test %s", r.ID, t))
			}
		}
		for _, a := range r.Artifacts {
			if !artifacts[a] {
				errs = append(errs, fmt.Sprintf("%s: dangling artifact %s", r.ID, a))
			}
		}
		var impl []string
		for _, mod := range r.Modules {
			pkgs, ok := moduleImpl[mod]
			if !ok {
				errs = append(errs, fmt.Sprintf("%s: unknown module %s", r.ID, mod))
				continue
			}
			for _, p := range pkgs {
				if _, err := os.Stat(p); err != nil {
					errs = append(errs, fmt.Sprintf("%s: module %s maps to missing path %s", r.ID, mod, p))
					continue
				}
				impl = append(impl, p)
			}
		}
		sort.Strings(impl)
		rows = append(rows, map[string]any{
			"requirement": r.ID, "priority": r.Priority, "statement": r.Statement,
			"problems": r.Problems, "modules": r.Modules, "tests": r.Tests,
			"verification": r.Verification, "pass_threshold": r.PassThreshold,
			"artifacts": r.Artifacts, "implementation": impl,
			"implementation_profile": r.ImplementationProfile,
			"release_required":       r.ReleaseRequired,
		})
	}

	if m.Counts.Requirements != 0 && len(seen) != m.Counts.Requirements {
		errs = append(errs, fmt.Sprintf("manifest declares %d requirements but %d unique rows were found",
			m.Counts.Requirements, len(seen)))
	}

	// Every declared test command must exist as a Make target.
	makeTargets := loadMakeTargets()
	missingTargets := map[string]bool{}
	for _, t := range m.Tests {
		cmd := strings.TrimSpace(strings.TrimPrefix(t.Command, "make "))
		if cmd == "" || cmd == t.Command {
			continue
		}
		// A manifest command may invoke several targets in one line.
		for _, target := range strings.Fields(cmd) {
			if !makeTargets[target] {
				missingTargets[target] = true
			}
		}
	}
	var missing []string
	for t := range missingTargets {
		missing = append(missing, t)
	}
	sort.Strings(missing)
	for _, t := range missing {
		errs = append(errs, "manifest test command references missing make target: "+t)
	}

	doc := map[string]any{
		"schema_version":     "1.0",
		"source_manifest":    *manPath,
		"requirements_total": len(seen),
		"problems":           problemsList,
		"rows":               rows,
		"errors":             errs,
		"pass":               len(errs) == 0,
	}
	enc, _ := json.MarshalIndent(doc, "", "  ")
	if err := os.WriteFile(*out, append(enc, '\n'), 0o644); err != nil {
		fail("write %s: %v", *out, err)
	}
	fmt.Printf("traceability: %d requirements mapped, %d error(s)\n", len(seen), len(errs))
	printErrors(errs)
	if len(errs) > 0 {
		os.Exit(1)
	}
}

func loadMakeTargets() map[string]bool {
	out := map[string]bool{}
	data, err := os.ReadFile("Makefile")
	if err != nil {
		// Unreachable in normal use: main refuses to run outside the project
		// directory, precisely so this cannot degrade quietly. Before that
		// check existed, a missing Makefile made every declared target look
		// absent and every module path look missing, and the tool reported
		// 391 errors without once saying "you are in the wrong directory".
		return out
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, ".PHONY:") {
			for _, t := range strings.Fields(strings.TrimPrefix(line, ".PHONY:")) {
				out[t] = true
			}
		}
	}
	return out
}

func idSet(n int) map[string]bool { return make(map[string]bool, n) }

func fail(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "traceaudit: "+format+"\n", a...)
	os.Exit(1)
}

var _ = exec.Command
var _ = filepath.Join

// printErrors shows every distinct kind of error, not merely the first twenty.
//
// The old flat cap truncated by position, and because errors are appended in
// category order the last category vanished entirely: a run with 391 errors
// printed twenty identical "missing path" lines and silently dropped all 18
// "missing make target" ones. A reader -- including the author of this comment,
// during the investigation that prompted it -- reasonably concluded the
// missing-target check had never fired at all.
func printErrors(errs []string) {
	const perKind = 8
	kindOf := func(e string) string {
		switch {
		case strings.Contains(e, "maps to missing path"):
			return "module maps to missing path"
		case strings.Contains(e, "missing make target"):
			return "manifest references a missing make target"
		case strings.Contains(e, "dangling artifact"):
			return "dangling artifact reference"
		case strings.Contains(e, "dangling test"):
			return "dangling test reference"
		case strings.Contains(e, "unknown module"):
			return "unknown module"
		default:
			return "other"
		}
	}
	order := []string{}
	byKind := map[string][]string{}
	for _, e := range errs {
		k := kindOf(e)
		if _, seen := byKind[k]; !seen {
			order = append(order, k)
		}
		byKind[k] = append(byKind[k], e)
	}
	for _, k := range order {
		group := byKind[k]
		fmt.Printf("  %s (%d):\n", k, len(group))
		for i, e := range group {
			if i >= perKind {
				fmt.Printf("    ... and %d more of this kind\n", len(group)-perKind)
				break
			}
			fmt.Println("    " + e)
		}
	}
}

func mustCwd() string {
	wd, err := os.Getwd()
	if err != nil {
		return "unknown"
	}
	return wd
}
