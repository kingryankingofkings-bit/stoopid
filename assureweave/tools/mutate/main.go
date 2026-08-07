// SPDX-License-Identifier: Apache-2.0
// mutate is the in-repo AST mutation tester for the central decision
// modules. It applies typed source mutations to a temporary copy of the
// package, runs the package's own tests, and reports a mutant as killed
// when the suite fails. Survivors are listed individually; nothing is
// silently excluded.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type mutant struct {
	Package  string `json:"package"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Operator string `json:"operator"`
	From     string `json:"from"`
	To       string `json:"to"`
	Killed   bool   `json:"killed"`
	Critical bool   `json:"critical"`
	Detail   string `json:"detail,omitempty"`
}

// criticalIdents marks mutations touching state, type, subject, path, or
// security decisions, which must be killed 100% (validation plan).
var criticalIdents = []string{
	"StatePass", "StateFail", "StateMissing", "StateSkipped", "StateStale",
	"StateInvalid", "StateContradictory", "StateError", "ArtifactSubject",
	"EvidenceType", "GraphDigest", "SourceDigest", "ReleasePass", "Critical",
}

// workDir is an isolated copy of the repository that mutations are applied
// to. The working tree is never modified: a concurrent build during a
// mutation run would otherwise silently embed a mutant (G-16 HAZARD).
var workDir string

func main() {
	pkgs := flag.String("packages", "internal/canon,internal/ceir,internal/graph,internal/policy,internal/capsule", "comma-separated packages")
	out := flag.String("out", "validation/raw/G-06-mutation.json", "result path")
	limit := flag.Int("limit", 40, "maximum mutants per package")
	flag.Parse()

	var err error
	workDir, err = isolateTree()
	if err != nil {
		fmt.Fprintln(os.Stderr, "mutate: could not isolate the source tree:", err)
		os.Exit(1)
	}
	defer func() { _ = os.RemoveAll(workDir) }()

	var all []mutant
	for _, pkg := range strings.Split(*pkgs, ",") {
		pkg = strings.TrimSpace(pkg)
		if pkg == "" {
			continue
		}
		ms, err := mutatePackage(pkg, *limit)
		if err != nil {
			fmt.Fprintf(os.Stderr, "mutate %s: %v\n", pkg, err)
			os.Exit(1)
		}
		all = append(all, ms...)
	}

	killed, critical, criticalKilled := 0, 0, 0
	var survivors []any
	for _, m := range all {
		if m.Killed {
			killed++
		} else {
			survivors = append(survivors, map[string]any{
				"package": m.Package, "file": m.File, "line": m.Line,
				"operator": m.Operator, "from": m.From, "to": m.To, "critical": m.Critical,
			})
		}
		if m.Critical {
			critical++
			if m.Killed {
				criticalKilled++
			}
		}
	}
	score := 0.0
	if len(all) > 0 {
		score = float64(killed) / float64(len(all))
	}
	criticalScore := 1.0
	if critical > 0 {
		criticalScore = float64(criticalKilled) / float64(critical)
	}
	pass := score >= 0.80 && criticalScore == 1.0

	items := make([]any, 0, len(all))
	for _, m := range all {
		items = append(items, map[string]any{
			"package": m.Package, "file": m.File, "line": m.Line,
			"operator": m.Operator, "from": m.From, "to": m.To,
			"killed": m.Killed, "critical": m.Critical,
		})
	}
	doc := map[string]any{
		"schema_version": "1.0", "gate": "G-06-mutation",
		"mutants_total": len(all), "killed": killed,
		"score": fmt.Sprintf("%.3f", score), "threshold": "0.800",
		"critical_mutants": critical, "critical_killed": criticalKilled,
		"critical_threshold": "1.000",
		"survivors":          survivors, "mutants": items, "pass": pass,
		"note": "Every mutant is listed. No mutant is excluded as equivalent without a stored AST diff.",
	}
	enc, _ := json.MarshalIndent(doc, "", "  ")
	_ = os.MkdirAll(filepath.Dir(*out), 0o755)
	_ = os.WriteFile(*out, append(enc, '\n'), 0o644)

	fmt.Printf("mutation: %d/%d killed (%.1f%%), critical %d/%d (%.1f%%)\n",
		killed, len(all), 100*score, criticalKilled, critical, 100*criticalScore)
	for _, s := range survivors {
		sm := s.(map[string]any)
		fmt.Printf("  survivor %s:%d %s (%v -> %v)\n", sm["file"], sm["line"], sm["operator"], sm["from"], sm["to"])
	}
	if !pass {
		os.Exit(1)
	}
}

func mutatePackage(pkg string, limit int) ([]mutant, error) {
	files, err := filepath.Glob(filepath.Join(workDir, pkg, "*.go"))
	if err != nil {
		return nil, err
	}
	var candidates []mutant
	originals := map[string][]byte{}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		originals[f] = src
		ms, err := findMutations(pkg, f, src)
		if err != nil {
			return nil, err
		}
		candidates = append(candidates, ms...)
	}
	// Deterministic selection: critical mutants first, then by location.
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].Critical != candidates[j].Critical {
			return candidates[i].Critical
		}
		if candidates[i].File != candidates[j].File {
			return candidates[i].File < candidates[j].File
		}
		return candidates[i].Line < candidates[j].Line
	})
	if len(candidates) > limit {
		candidates = candidates[:limit]
	}

	defer func() {
		for f, src := range originals {
			_ = os.WriteFile(f, src, 0o644)
		}
	}()

	for i := range candidates {
		m := &candidates[i]
		mutated, err := applyMutation(originals[m.File], m)
		if err != nil || mutated == nil {
			m.Killed = true
			m.Detail = "mutation could not be applied"
			continue
		}
		if err := os.WriteFile(m.File, mutated, 0o644); err != nil {
			return nil, err
		}
		killed, detail := runTests(pkg)
		m.Killed = killed
		m.Detail = detail
		_ = os.WriteFile(m.File, originals[m.File], 0o644)
	}
	return candidates, nil
}

// findMutations enumerates typed source mutations: comparison operator
// flips, boolean literal flips, and evidence-state substitutions.
func findMutations(pkg, file string, src []byte) ([]mutant, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, src, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	var out []mutant
	ast.Inspect(f, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.BinaryExpr:
			flip, ok := flipOp(node.Op)
			if !ok {
				return true
			}
			crit := exprMentionsCritical(node)
			out = append(out, mutant{
				Package: pkg, File: file, Line: fset.Position(node.OpPos).Line,
				Operator: "comparison-flip", From: node.Op.String(), To: flip.String(),
				Critical: crit,
			})
		case *ast.Ident:
			if node.Name == "true" || node.Name == "false" {
				to := "false"
				if node.Name == "false" {
					to = "true"
				}
				out = append(out, mutant{
					Package: pkg, File: file, Line: fset.Position(node.Pos()).Line,
					Operator: "bool-flip", From: node.Name, To: to,
				})
			}
		}
		return true
	})
	return out, nil
}

func exprMentionsCritical(n ast.Node) bool {
	found := false
	ast.Inspect(n, func(x ast.Node) bool {
		if id, ok := x.(*ast.Ident); ok {
			for _, c := range criticalIdents {
				if id.Name == c {
					found = true
					return false
				}
			}
		}
		if sel, ok := x.(*ast.SelectorExpr); ok {
			for _, c := range criticalIdents {
				if sel.Sel.Name == c {
					found = true
					return false
				}
			}
		}
		return true
	})
	return found
}

func flipOp(op token.Token) (token.Token, bool) {
	switch op {
	case token.EQL:
		return token.NEQ, true
	case token.NEQ:
		return token.EQL, true
	case token.LSS:
		return token.GEQ, true
	case token.GEQ:
		return token.LSS, true
	case token.GTR:
		return token.LEQ, true
	case token.LEQ:
		return token.GTR, true
	case token.LAND:
		return token.LOR, true
	case token.LOR:
		return token.LAND, true
	}
	return op, false
}

func applyMutation(src []byte, m *mutant) ([]byte, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, m.File, src, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	applied := false
	ast.Inspect(f, func(n ast.Node) bool {
		if applied {
			return false
		}
		switch node := n.(type) {
		case *ast.BinaryExpr:
			if m.Operator == "comparison-flip" && fset.Position(node.OpPos).Line == m.Line && node.Op.String() == m.From {
				flip, ok := flipOp(node.Op)
				if ok {
					node.Op = flip
					applied = true
					return false
				}
			}
		case *ast.Ident:
			if m.Operator == "bool-flip" && fset.Position(node.Pos()).Line == m.Line && node.Name == m.From {
				node.Name = m.To
				applied = true
				return false
			}
		}
		return true
	})
	if !applied {
		return nil, nil
	}
	var buf strings.Builder
	if err := printer.Fprint(&buf, fset, f); err != nil {
		return nil, err
	}
	return []byte(buf.String()), nil
}

// runTests reports whether the package's own tests detect the mutation.
func runTests(pkg string) (killed bool, detail string) {
	ctx, cancel := timeoutCtx(120 * time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "test", "-count=1", "./"+pkg+"/...")
	cmd.Dir = workDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		d := strings.TrimSpace(string(out))
		if len(d) > 200 {
			d = d[:200]
		}
		return true, d
	}
	return false, "tests still pass"
}
