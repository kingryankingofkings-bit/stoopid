// SPDX-License-Identifier: Apache-2.0
//go:build e2e

// Package adversarial exercises the untrusted-input surface end to end:
// command injection, path and archive attacks, resource limits, secret
// leakage, type confusion, and ablation promotion (G-06, G-07).
package adversarial

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/canon"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/capsule"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/fixture"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/policy"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/tests/harness"
)

var env *harness.Env

func TestMain(m *testing.M) {
	env = harness.MustLoad()
	os.Exit(m.Run())
}

// TH-01: shell metacharacters in argv never reach a shell.
func TestNoImplicitShell(t *testing.T) {
	p := harness.NewProject(t, env)
	sentinel := p.Path("src/data/input.json")
	before, err := os.ReadFile(sentinel)
	if err != nil {
		t.Fatal(err)
	}
	p.MutateContract(func(d fixture.Doc) {
		ob := fixture.Obligation(d, "OB-NETDENY")
		ob["command"].(fixture.Doc)["argv"] = []any{
			"/bin/awtool", "echo", "$(rm -rf /src); `id`; ls | wc -l && echo done",
		}
		ob["oracle"] = fixture.Doc{"type": "text_re2", "stream": "stdout",
			"required_patterns": []any{`rm -rf /src`}, "forbidden_patterns": []any{}}
	})
	p.Compile()
	if r := p.Run("verify", "--lock", "assureweave.lock.json", "--only", "OB-NETDENY"); r.Exit != 0 {
		t.Fatalf("metacharacters must remain literal argv: exit %d: %s", r.Exit, r.Stderr)
	}
	after, _ := os.ReadFile(sentinel)
	if string(before) != string(after) {
		t.Fatal("source file was modified by the injected payload")
	}
}

// TH-02/SR-003: the source mount is read-only.
func TestSourceMountIsReadOnly(t *testing.T) {
	p := harness.NewProject(t, env)
	p.MutateContract(func(d fixture.Doc) {
		ob := fixture.Obligation(d, "OB-NETDENY")
		ob["command"].(fixture.Doc)["argv"] = []any{"/bin/awtool", "writesrc", "/src/data/input.json"}
		ob["oracle"] = fixture.Doc{"type": "exit_code", "allowed_exit_codes": []any{int64(13)}}
	})
	p.Compile()
	if r := p.Run("verify", "--lock", "assureweave.lock.json", "--only", "OB-NETDENY"); r.Exit != 0 {
		t.Fatalf("write to /src must be denied (exit 13): exit %d: %s", r.Exit, r.Stderr)
	}
}

// TH-03/SR-001: network egress is denied for every declared protocol path.
func TestNetworkDenied(t *testing.T) {
	targets := []string{"203.0.113.1:443", "8.8.8.8:53", "127.0.0.1:1"}
	for _, target := range targets {
		p := harness.NewProject(t, env)
		p.MutateContract(func(d fixture.Doc) {
			ob := fixture.Obligation(d, "OB-NETDENY")
			ob["command"].(fixture.Doc)["argv"] = []any{"/bin/awtool", "netprobe", target}
			ob["oracle"] = fixture.Doc{"type": "exit_code", "allowed_exit_codes": []any{int64(12)}}
		})
		p.Compile()
		if r := p.Run("verify", "--lock", "assureweave.lock.json", "--only", "OB-NETDENY"); r.Exit != 0 {
			t.Errorf("connection to %s must be unreachable: exit %d: %s", target, r.Exit, r.Stderr)
		}
	}
}

// TH-04/SR-004: process, memory, and output limits terminate and fail closed.
func TestResourceLimitsFailClosed(t *testing.T) {
	cases := []struct {
		name string
		argv []any
		tune func(cmd fixture.Doc)
	}{
		{"fork-bomb", []any{"/bin/awtool", "spawn", "500"}, func(c fixture.Doc) { c["pids"] = int64(8) }},
		{"memory-bomb", []any{"/bin/awtool", "alloc", "512"}, func(c fixture.Doc) { c["memory_bytes"] = int64(64 << 20) }},
		{"output-flood", []any{"/bin/awtool", "flood"}, func(c fixture.Doc) { c["max_output_bytes"] = int64(4096) }},
		{"timeout", []any{"/bin/awtool", "sleep-ms", "60000"}, func(c fixture.Doc) { c["timeout_seconds"] = int64(3) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := harness.NewProject(t, env)
			p.MutateContract(func(d fixture.Doc) {
				ob := fixture.Obligation(d, "OB-NETDENY")
				cmd := ob["command"].(fixture.Doc)
				cmd["argv"] = tc.argv
				tc.tune(cmd)
				ob["oracle"] = fixture.Doc{"type": "exit_code", "allowed_exit_codes": []any{int64(0)}}
			})
			p.Compile()
			r := p.Run("--json", "verify", "--lock", "assureweave.lock.json", "--only", "OB-NETDENY")
			if r.Exit == 0 {
				t.Fatalf("%s must not pass: %s", tc.name, r.Stdout)
			}
			doc := r.JSON(t)
			counts := doc["counts"].(map[string]any)
			if counts["pass"].(float64) != 0 {
				t.Fatalf("%s produced a passing state: %v", tc.name, counts)
			}
		})
	}
}

// TH-11/SR-007: seeded secrets are redacted before storage and packaging.
func TestSecretsRedactedFromEvidenceAndCapsule(t *testing.T) {
	const seeded = "AKIAIOSFODNN7EXAMPLE"
	p := harness.NewProject(t, env)
	p.MutateContract(func(d fixture.Doc) {
		ob := fixture.Obligation(d, "OB-NETDENY")
		ob["command"].(fixture.Doc)["argv"] = []any{"/bin/awtool", "echo", "token=" + seeded}
		ob["oracle"] = fixture.Doc{"type": "text_re2", "stream": "stdout",
			"required_patterns": []any{"REDACTED"}, "forbidden_patterns": []any{}}
	})
	p.Compile()
	if r := p.Run("verify", "--lock", "assureweave.lock.json"); r.Exit != 0 {
		t.Fatalf("verify: %d %s", r.Exit, r.Stderr)
	}
	capPath := p.Path("secret.awc")
	if r := p.Run("pack", "--lock", "assureweave.lock.json", "--out", "secret.awc"); r.Exit != 0 {
		t.Fatalf("pack: %d %s", r.Exit, r.Stderr)
	}
	data, err := os.ReadFile(capPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), seeded) {
		t.Fatal("seeded secret survived into the capsule")
	}
	// And nowhere in the mutable state either.
	err = filepath.Walk(p.Path(".assureweave"), func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		b, rerr := os.ReadFile(path)
		if rerr == nil && strings.Contains(string(b), seeded) {
			t.Errorf("seeded secret found in state file %s", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TH-13/FR-028: an ablation result can never be promoted into a capsule.
func TestAblationCannotBePromoted(t *testing.T) {
	p := harness.NewProject(t, env)
	p.Compile()
	capPath := p.FullFlow("good.awc")
	m, files, err := capsule.Read(capPath)
	if err != nil {
		t.Fatal(err)
	}
	var entries []capsule.Entry
	for path, d := range files {
		if path == "manifest.json" || path == "meta/checksums.sha256" {
			continue
		}
		if strings.HasPrefix(path, "evidence/") && strings.HasSuffix(path, "/normalized.json") {
			ev, derr := policy.DecodeEvidence(d)
			if derr == nil && ev.ObligationID == "OB-SMOKE" {
				ev.EvidenceType = "ablation_result"
				if nb, merr := canon.MarshalCanonical(ev.Value()); merr == nil {
					entries = append(entries, capsule.Entry{Path: path, MediaType: "application/json", Data: nb})
					continue
				}
			}
		}
		entries = append(entries, capsule.Entry{Path: path, MediaType: "application/octet-stream", Data: d})
	}
	promoted := p.Path("promoted.awc")
	if err := capsule.Pack(promoted, *m, entries, time.Unix(0, 0)); err != nil {
		t.Fatal(err)
	}
	if r := p.Run("check", promoted); r.Exit == 0 {
		t.Fatal("a capsule carrying ablation-typed evidence must never pass")
	}
	// And ablate itself refuses to run without the validation guard.
	if r := p.Run("ablate", "--corpus", "."); r.Exit != 7 {
		t.Fatalf("ablate without --validation-mode must exit 7 (SECURITY_POLICY), got %d: %s", r.Exit, r.Stderr)
	}
}

// SR-005: the CLI refuses traversal in every path-accepting position.
func TestPathTraversalRefused(t *testing.T) {
	p := harness.NewProject(t, env)
	p.MutateContract(func(d fixture.Doc) {
		fixture.Obligation(d, "OB-TRANSFORM")["oracle"] = fixture.Doc{
			"type": "file_digest", "path": "../../etc/passwd",
			"sha256_any_of": []any{strings.Repeat("a", 64)},
		}
	})
	if r := p.Run("lint", "--contract", "assureweave.json"); r.Exit != 2 {
		t.Fatalf("traversal in an oracle path must be rejected at lint: exit %d", r.Exit)
	}
	// clean refuses an outside-root target.
	r := p.Run("clean", "--state", p.Path(".assureweave"), "--target", "../../escape", "--dry-run")
	if r.Exit != 7 {
		t.Fatalf("clean outside the state root must be SECURITY_POLICY (7), got %d: %s", r.Exit, r.Stderr)
	}
}

// FR-032: destructive operations require a dry run and a matching digest.
func TestDestructiveOperationRequiresConfirmation(t *testing.T) {
	p := harness.NewProject(t, env)
	p.Compile()
	p.FullFlow("c.awc")
	state := p.Path(".assureweave")

	r := p.Run("--json", "clean", "--state", state, "--target", "runs", "--dry-run")
	if r.Exit != 0 {
		t.Fatalf("dry run: exit %d: %s", r.Exit, r.Stderr)
	}
	doc := r.JSON(t)
	digest := doc["confirm_digest"].(string)
	if _, err := os.Stat(filepath.Join(state, "runs")); err != nil {
		t.Fatal("dry run must not delete anything")
	}
	if r := p.Run("clean", "--state", state, "--target", "runs", "--confirm", "0000000000000000"); r.Exit != 7 {
		t.Fatalf("wrong confirmation digest must be refused, got %d", r.Exit)
	}
	if r := p.Run("clean", "--state", state, "--target", "runs", "--confirm", digest); r.Exit != 0 {
		t.Fatalf("correct confirmation must succeed: %d %s", r.Exit, r.Stderr)
	}
	if _, err := os.Stat(filepath.Join(state, "runs")); err == nil {
		t.Fatal("confirmed deletion did not happen")
	}
}
