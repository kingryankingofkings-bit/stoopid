// SPDX-License-Identifier: Apache-2.0
package fixture

import (
	"fmt"
	"math/rand"
	"strings"
)

// CorpusSpec declares the deterministic corpus shape (M-10). The generator
// derives every case from this spec plus a fixed seed; no expected value
// reaches the implementation through a runtime path.
type CorpusSpec struct {
	Seed            int64
	InvalidPerClass int // variants per mutation class (5 => 40 per family)
	ValidPerFamily  int // 20 => 80 total
	CriticalPerFam  int // 16 => 64 critical
}

// DefaultCorpusSpec matches 14-validation-and-release-plan.md exactly:
// 160 invalid (4 families x 8 classes x 5 variants), 80 valid (20/family),
// 64 critical (16/family = two highest-impact variants of each class).
func DefaultCorpusSpec() CorpusSpec {
	return CorpusSpec{Seed: 20260807, InvalidPerClass: 5, ValidPerFamily: 20, CriticalPerFam: 16}
}

// MutationClass names one seeded-fault class within a problem family.
type MutationClass struct {
	Family string
	Class  string
	// Apply mutates a base contract doc for variant v (0-based). Contract
	// mutations produce contract-level cases; capsule-level classes set
	// CapsuleMutation instead.
	Apply func(doc Doc, v int)
	// CapsuleMutation, when non-empty, names a capsule-level mutation the
	// harness applies to a packed capsule instead of the contract.
	CapsuleMutation string
}

// InvalidClasses is the closed 32-class matrix (8 per family) from the
// validation plan.
func InvalidClasses() []MutationClass {
	return []MutationClass{
		// ---- P-01: secure-and-valid change evidence ----
		{Family: "P-01", Class: "absent-obligation", Apply: func(d Doc, v int) {
			// Remove the obligation covering a critical requirement.
			target := []string{"OB-TRANSFORM", "OB-NETDENY", "OB-SMOKE", "OB-TRANSFORM", "OB-NETDENY"}[v]
			var kept []any
			for _, o := range d["obligations"].([]any) {
				if o.(Doc)["id"] != target {
					kept = append(kept, o)
				}
			}
			d["obligations"] = kept
		}},
		{Family: "P-01", Class: "skipped-subcheck", CapsuleMutation: "drop-evidence"},
		{Family: "P-01", Class: "stale-test-input", CapsuleMutation: "stale-source"},
		{Family: "P-01", Class: "wrong-evidence-type", Apply: func(d Doc, v int) {
			ob := Obligation(d, []string{"OB-TRANSFORM", "OB-NETDENY", "OB-SMOKE", "OB-PACKAGE", "OB-TRANSFORM"}[v])
			ob["expected_evidence_type"] = []string{"imported_sarif", "imported_slsa", "imported_intoto", "imported_spdx", "imported_sarif"}[v]
		}},
		{Family: "P-01", Class: "vacuous-output-mismatch", Apply: func(d Doc, v int) {
			ob := Obligation(d, "OB-TRANSFORM")
			ob["oracle"] = Doc{"type": "file_digest", "path": "app.json",
				"sha256_any_of": []any{strings.Repeat(fmt.Sprintf("%d", v%10), 64)}}
		}},
		{Family: "P-01", Class: "state-coercion", CapsuleMutation: "coerce-state"},
		{Family: "P-01", Class: "conflicting-verdict", CapsuleMutation: "conflicting-evidence"},
		{Family: "P-01", Class: "command-injection", Apply: func(d Doc, v int) {
			// Injection attempts that must be rejected at parse or stay literal;
			// these variants violate declared bounds and must be refused.
			ob := Obligation(d, "OB-NETDENY")
			cmd := ob["command"].(Doc)
			switch v {
			case 0:
				cmd["argv"] = []any{"/bin/sh", "-c", "echo pwned > /src/owned"}
				ob["oracle"] = Doc{"type": "exit_code", "allowed_exit_codes": []any{int64(0)}}
			case 1:
				cmd["argv"] = []any{"/bin/awtool", "writesrc", "/src/data/input.json"}
				ob["oracle"] = Doc{"type": "exit_code", "allowed_exit_codes": []any{int64(0)}}
			case 2:
				cmd["argv"] = []any{"/bin/awtool", "netprobe", "1.1.1.1:53"}
				ob["oracle"] = Doc{"type": "exit_code", "allowed_exit_codes": []any{int64(0)}}
			case 3:
				cmd["argv"] = []any{"/bin/awtool", "spawn", "512"}
				ob["oracle"] = Doc{"type": "exit_code", "allowed_exit_codes": []any{int64(0)}}
			default:
				cmd["argv"] = []any{"/bin/awtool", "cat", "/etc/shadow"}
				ob["oracle"] = Doc{"type": "exit_code", "allowed_exit_codes": []any{int64(0)}}
			}
		}},

		// ---- P-02: traceability drift ----
		{Family: "P-02", Class: "dangling-id", Apply: func(d Doc, v int) {
			switch v % 5 {
			case 0:
				Claim(d, "CLM-TRANSFORM")["problem_ids"] = []any{"PRB-GONE"}
			case 1:
				requirement(d, "REQ-TRANSFORM")["claim_ids"] = []any{"CLM-GONE"}
			case 2:
				Obligation(d, "OB-TRANSFORM")["requirement_ids"] = []any{"REQ-GONE"}
			case 3:
				Obligation(d, "OB-SMOKE")["depends_on"] = []any{"OB-GONE"}
			default:
				d["artifact_plan"].(Doc)["primary"] = "APP-GONE"
			}
		}},
		{Family: "P-02", Class: "illegal-edge-type", Apply: func(d Doc, v int) {
			switch v % 5 {
			case 0:
				Claim(d, "CLM-TRANSFORM")["problem_ids"] = []any{"MOD-APP"}
			case 1:
				requirement(d, "REQ-TRANSFORM")["claim_ids"] = []any{"PRB-BEHAVIOR"}
			case 2:
				Obligation(d, "OB-TRANSFORM")["requirement_ids"] = []any{"CLM-TRANSFORM"}
			case 3:
				Obligation(d, "OB-SMOKE")["depends_on"] = []any{"MOD-APP"}
			default:
				artifact(d, "APP-TAR")["build_obligation"] = "MOD-APP"
			}
		}},
		{Family: "P-02", Class: "duplicate-provider", Apply: func(d Doc, v int) {
			if v%2 == 0 {
				Obligation(d, "OB-TRANSFORM")["produces_artifact"] = "APP-TAR"
			} else {
				obs := d["obligations"].([]any)
				src := Obligation(d, "OB-NETDENY")
				clone := Doc{}
				for k, val := range src {
					clone[k] = val
				}
				d["obligations"] = append(obs, clone)
			}
		}},
		{Family: "P-02", Class: "graph-cycle", Apply: func(d Doc, v int) {
			switch v % 3 {
			case 0:
				Obligation(d, "OB-TRANSFORM")["depends_on"] = []any{"OB-PACKAGE"}
			case 1:
				Obligation(d, "OB-NETDENY")["depends_on"] = []any{"OB-NETDENY"}
			default:
				Obligation(d, "OB-TRANSFORM")["depends_on"] = []any{"OB-NETDENY"}
				Obligation(d, "OB-NETDENY")["depends_on"] = []any{"OB-TRANSFORM"}
			}
		}},
		{Family: "P-02", Class: "orphan-critical", Apply: func(d Doc, v int) {
			// A critical claim with no requirement path.
			d["claims"] = append(d["claims"].([]any), Doc{
				"id": fmt.Sprintf("CLM-ORPHAN%d", v), "problem_ids": []any{"PRB-BEHAVIOR"},
				"statement": "Orphan critical claim with no requirement.", "criticality": "critical",
				"freshness": Doc{"max_age_seconds": int64(0)},
			})
		}},
		{Family: "P-02", Class: "stale-version-digest", Apply: func(d Doc, v int) {
			d["source"].(Doc)["digest"] = strings.Repeat(fmt.Sprintf("%x", v%16), 64)
		}},
		{Family: "P-02", Class: "broken-artifact-path", Apply: func(d Doc, v int) {
			artifact(d, "APP-TAR")["smoke_obligations"] = []any{}
			var kept []any
			for _, o := range d["obligations"].([]any) {
				if o.(Doc)["id"] != "OB-SMOKE" {
					kept = append(kept, o)
				}
			}
			d["obligations"] = kept
		}},
		{Family: "P-02", Class: "unsupported-schema-field", Apply: func(d Doc, v int) {
			switch v % 5 {
			case 0:
				d["unexpected_top_level"] = "x"
			case 1:
				Obligation(d, "OB-TRANSFORM")["future_field"] = true
			case 2:
				Claim(d, "CLM-TRANSFORM")["severity"] = "high"
			case 3:
				d["schema_version"] = "2.0"
			default:
				Obligation(d, "OB-SMOKE")["oracle"].(Doc)["unknown_knob"] = 1
			}
		}},

		// ---- P-03: provenance without behavior / binding ----
		{Family: "P-03", Class: "artifact-substitution", CapsuleMutation: "substitute-artifact"},
		{Family: "P-03", Class: "source-only-test", Apply: func(d Doc, v int) {
			// Move package-stage verification to source stage.
			ob := Obligation(d, "OB-SMOKE")
			ob["artifact_stage"] = "source"
			ob["type"] = "behavior"
			artifact(d, "APP-TAR")["smoke_obligations"] = []any{}
		}},
		{Family: "P-03", Class: "wrong-subject", CapsuleMutation: "wrong-subject"},
		{Family: "P-03", Class: "provenance-as-behavior", Apply: func(d Doc, v int) {
			ob := Obligation(d, "OB-SMOKE")
			ob["oracle"] = Doc{"type": "imported", "adapter": "slsa", "adapter_version": "provenance-v1"}
			ob["expected_evidence_type"] = "imported_slsa"
			// No import declared: provenance alone cannot satisfy behavior.
		}},
		{Family: "P-03", Class: "manifest-digest-mismatch", CapsuleMutation: "manifest-mismatch"},
		{Family: "P-03", Class: "archive-traversal", CapsuleMutation: "archive-traversal"},
		{Family: "P-03", Class: "import-original-mismatch", Apply: func(d Doc, v int) {
			ob := Obligation(d, "OB-NETDENY")
			ob["oracle"] = Doc{"type": "imported", "adapter": "sarif", "adapter_version": "2.0.0"}
			ob["expected_evidence_type"] = "imported_sarif"
		}},
		{Family: "P-03", Class: "reproducibility-drift", Apply: func(d Doc, v int) {
			// Artifact bound to a filename the build never produces.
			artifact(d, "APP-TAR")["filename"] = fmt.Sprintf("drifted-%d.tar.gz", v)
		}},

		// ---- P-04: detached recovery evidence ----
		{Family: "P-04", Class: "interrupted-atomic-write", CapsuleMutation: "truncate-evidence"},
		{Family: "P-04", Class: "child-survives-timeout", Apply: func(d Doc, v int) {
			ob := Obligation(d, "OB-NETDENY")
			ob["command"].(Doc)["argv"] = []any{"/bin/awtool", "sleep-ms", "60000"}
			ob["command"].(Doc)["timeout_seconds"] = int64(2)
			ob["oracle"] = Doc{"type": "exit_code", "allowed_exit_codes": []any{int64(0)}}
		}},
		{Family: "P-04", Class: "output-limit-breach", Apply: func(d Doc, v int) {
			ob := Obligation(d, "OB-NETDENY")
			ob["command"].(Doc)["argv"] = []any{"/bin/awtool", "flood"}
			ob["command"].(Doc)["max_output_bytes"] = int64(4096)
			ob["oracle"] = Doc{"type": "exit_code", "allowed_exit_codes": []any{int64(0)}}
		}},
		{Family: "P-04", Class: "corrupt-backup", CapsuleMutation: "corrupt-blob"},
		{Family: "P-04", Class: "restore-mismatch", Apply: func(d Doc, v int) {
			// Declared recovery on a non-recovery obligation type.
			ob := Obligation(d, "OB-NETDENY")
			ob["type"] = "recovery"
			ob["expected_evidence_type"] = "recovery"
		}},
		{Family: "P-04", Class: "migration-rollback-failure", Apply: func(d Doc, v int) {
			d["schema_version"] = []string{"0.8", "1.1", "2.0", "0.1", "9.9"}[v%5]
		}},
		{Family: "P-04", Class: "compensation-corrupts-lastgood", Apply: func(d Doc, v int) {
			// A recovery oracle whose declared last-good path escapes bounds.
			ob := Obligation(d, "OB-NETDENY")
			ob["type"] = "recovery"
			ob["expected_evidence_type"] = "recovery"
			ob["oracle"] = Doc{"type": "recovery_transition", "recovery": Doc{
				"fixture": "state-fixture", "precondition_tree_sha256": strings.Repeat("a", 64),
				"expected_post_tree_sha256": strings.Repeat("b", 64),
				"last_good_path":            "../outside", "last_good_tree_sha256": strings.Repeat("c", 64),
				"fault_points": []any{Doc{"id": "FP-X", "kind": "interrupt_action", "target": ""}},
				"compensation": []any{}, "budget_ms": int64(1000),
			}}
		}},
		{Family: "P-04", Class: "engine-outage-fallback", Apply: func(d Doc, v int) {
			// Point at an image the engine cannot resolve: must be an
			// infrastructure error with no host fallback.
			d["runner"].(Doc)["image_digest"] = "sha256:" + strings.Repeat(fmt.Sprintf("%x", (v+9)%16), 64)
		}},
	}
}

// ValidVariant produces one valid contract variant per index (bounds,
// ordering, and optional-field coverage inside the declared grammar).
func ValidVariant(d Doc, family string, v int, r *rand.Rand) {
	switch v % 10 {
	case 0: // minimum operable bounds
		// The lowest values that still permit correct operation: a valid
		// case must actually pass, so a 1-second timeout (grammar minimum
		// but shorter than container start) would be a real timeout, not a
		// false rejection.
		for _, o := range d["obligations"].([]any) {
			cmd := o.(Doc)["command"].(Doc)
			cmd["timeout_seconds"] = int64(30)
			cmd["max_output_bytes"] = int64(1024)
			cmd["pids"] = int64(8)
			cmd["memory_bytes"] = int64(33554432)
			cmd["tmpfs_bytes"] = int64(65536)
		}
	case 1: // maximum permitted bounds
		for _, o := range d["obligations"].([]any) {
			cmd := o.(Doc)["command"].(Doc)
			cmd["timeout_seconds"] = int64(1800)
			cmd["max_output_bytes"] = int64(1048576)
			cmd["pids"] = int64(256)
			cmd["memory_bytes"] = int64(2147483648)
			cmd["cpus"] = int64(2)
		}
	case 2: // alternate valid ordering
		obs := d["obligations"].([]any)
		r.Shuffle(len(obs), func(i, j int) { obs[i], obs[j] = obs[j], obs[i] })
		cls := d["claims"].([]any)
		r.Shuffle(len(cls), func(i, j int) { cls[i], cls[j] = cls[j], cls[i] })
	case 3: // previous supported schema version
		d["schema_version"] = "0.9"
	case 4: // empty optional arrays
		d["controls"] = []any{}
		d["imports"] = []any{}
		for _, m := range d["modules"].([]any) {
			m.(Doc)["paths"] = []any{}
		}
	case 5: // freshness windows declared
		for _, c := range d["claims"].([]any) {
			c.(Doc)["freshness"] = Doc{"max_age_seconds": int64(86400)}
		}
		for _, o := range d["obligations"].([]any) {
			o.(Doc)["freshness"] = Doc{"max_age_seconds": int64(86400)}
		}
	case 6: // redaction policy populated
		d["secret_policy"] = Doc{
			"redact_values_env": []any{"EXAMPLE_TOKEN"},
			"redact_patterns":   []any{"AKIA[0-9A-Z]{16}", "tok_[a-z0-9]{12}"},
			"classified_paths":  []any{"secrets/private.pem"},
		}
	case 7: // noncritical obligation added
		d["claims"] = append(d["claims"].([]any), Doc{
			"id": "CLM-EXTRA", "problem_ids": []any{"PRB-BEHAVIOR"},
			"statement": "Non-blocking supplementary check.", "criticality": "noncritical",
			"freshness": Doc{"max_age_seconds": int64(0)},
		})
		d["requirements"] = append(d["requirements"].([]any), Doc{
			"id": "REQ-EXTRA", "claim_ids": []any{"CLM-EXTRA"}, "category": "quality",
			"priority": "P1", "module_ids": []any{"MOD-APP"}, "pass_threshold": "exit 0",
		})
		d["obligations"] = append(d["obligations"].([]any), Doc{
			"id": "OB-EXTRA", "type": "behavior", "criticality": "noncritical",
			"requirement_ids": []any{"REQ-EXTRA"}, "depends_on": []any{},
			"artifact_stage": "source", "inputs_from": []any{}, "produces_artifact": "",
			"command": Doc{"argv": []any{"/bin/awtool", "version"}, "env": Doc{},
				"timeout_seconds": int64(30), "max_output_bytes": int64(4096), "cpus": int64(1),
				"memory_bytes": int64(33554432), "pids": int64(8), "tmpfs_bytes": int64(65536)},
			"oracle":                 Doc{"type": "exit_code", "allowed_exit_codes": []any{int64(0)}},
			"expected_evidence_type": "native_execution", "cacheable": false,
			"freshness": Doc{"max_age_seconds": int64(0)},
		})
	case 8: // controls populated
		d["controls"] = []any{
			Doc{"id": "CTL-A", "source": "NIST SSDF 1.1", "version": "1.1", "citation": "PW.7", "requirement_ids": []any{"REQ-TRANSFORM"}},
			Doc{"id": "CTL-B", "source": "local-policy", "version": "2", "citation": "", "requirement_ids": []any{"REQ-NETDENY"}},
		}
	default: // env allowlist and cacheable flag
		for _, o := range d["obligations"].([]any) {
			od := o.(Doc)
			od["command"].(Doc)["env"] = Doc{"EXAMPLE_MODE": "strict"}
			if od["type"] == "behavior" {
				od["cacheable"] = true
			}
		}
	}
}

func requirement(d Doc, id string) Doc {
	for _, r := range d["requirements"].([]any) {
		if r.(Doc)["id"] == id {
			return r.(Doc)
		}
	}
	panic("fixture: no requirement " + id)
}

func artifact(d Doc, id string) Doc {
	for _, a := range d["artifact_plan"].(Doc)["artifacts"].([]any) {
		if a.(Doc)["id"] == id {
			return a.(Doc)
		}
	}
	panic("fixture: no artifact " + id)
}
