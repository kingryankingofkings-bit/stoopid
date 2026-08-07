// SPDX-License-Identifier: Apache-2.0
// Package fixture builds deterministic CEIR contract documents and project
// trees for the included example, the proof-of-principle slice, and the
// validation corpus (M-10). All content is generated and Apache-2.0.
package fixture

import (
	"encoding/json"
	"fmt"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/canon"
)

// DummyImage is a syntactically valid image digest for compile-only tests.
const DummyImage = "sha256:0000000000000000000000000000000000000000000000000000000000000000"

// Doc is a mutable JSON document tree (plain maps/slices) that marshals
// deterministically through the canonical encoder.
type Doc = map[string]any

// BaseContract returns the canonical minimal four-obligation contract used
// across tests and as the corpus base. Every content-dependent digest is
// computed from the generated example inputs, so an unmutated base contract
// passes its own oracles against the real example project.
func BaseContract(imageDigest string) Doc {
	if imageDigest == "" {
		imageDigest = DummyImage
	}
	transformDigest, err := TransformDigest([]byte(ExampleInputJSON))
	if err != nil {
		panic("fixture: example input is not canonicalizable: " + err.Error())
	}
	return Doc{
		"schema_version": "1.0",
		"contract_id":    "example-app",
		"change_id":      "chg-0001",
		"created_at":     "2026-08-07T00:00:00Z",
		"source":         Doc{"root": "src", "digest": ""},
		"runner":         Doc{"engine": "docker", "image_digest": imageDigest},
		"artifact_plan": Doc{
			"primary": "APP-TAR",
			"artifacts": []any{Doc{
				"id": "APP-TAR", "filename": "app.tar.gz", "media_type": "application/gzip",
				"max_bytes": int64(1 << 20), "build_obligation": "OB-PACKAGE",
				"smoke_obligations": []any{"OB-SMOKE"},
			}},
		},
		"problems": []any{
			Doc{"id": "PRB-BEHAVIOR", "statement": "Change behavior must be evidenced, not assumed.", "affected_role": "maintainer", "baseline": "ci-status-only", "metrics": []any{"detection"}},
			Doc{"id": "PRB-BINDING", "statement": "Evidence must bind to exact released bytes.", "affected_role": "release-engineer", "baseline": "provenance-only", "metrics": []any{"substitution-detection"}},
		},
		"claims": []any{
			Doc{"id": "CLM-TRANSFORM", "problem_ids": []any{"PRB-BEHAVIOR"}, "statement": "The transform emits the exact expected canonical document.", "criticality": "critical", "freshness": Doc{"max_age_seconds": int64(0)}},
			Doc{"id": "CLM-NETDENY", "problem_ids": []any{"PRB-BEHAVIOR"}, "statement": "Obligation commands cannot reach the network.", "criticality": "critical", "freshness": Doc{"max_age_seconds": int64(0)}},
			Doc{"id": "CLM-PACKAGE", "problem_ids": []any{"PRB-BINDING"}, "statement": "The released package passes smoke against its exact bytes.", "criticality": "critical", "freshness": Doc{"max_age_seconds": int64(0)}},
		},
		"requirements": []any{
			Doc{"id": "REQ-TRANSFORM", "claim_ids": []any{"CLM-TRANSFORM"}, "category": "functional", "priority": "P0", "module_ids": []any{"MOD-APP"}, "pass_threshold": "exact digest match"},
			Doc{"id": "REQ-NETDENY", "claim_ids": []any{"CLM-NETDENY"}, "category": "security", "priority": "P0", "module_ids": []any{"MOD-APP"}, "pass_threshold": "connection denied"},
			Doc{"id": "REQ-PACKAGE", "claim_ids": []any{"CLM-PACKAGE"}, "category": "release", "priority": "P0", "module_ids": []any{"MOD-APP"}, "pass_threshold": "smoke passes on packaged bytes"},
		},
		"controls": []any{
			Doc{"id": "CTL-NETDENY", "source": "local-policy", "version": "1", "citation": "", "requirement_ids": []any{"REQ-NETDENY"}},
		},
		"modules": []any{
			Doc{"id": "MOD-APP", "responsibility": "example data application", "trust_boundary": "container", "paths": []any{"data"}},
		},
		"obligations": []any{
			Doc{
				"id": "OB-TRANSFORM", "type": "behavior", "criticality": "critical",
				"requirement_ids": []any{"REQ-TRANSFORM"}, "depends_on": []any{},
				"artifact_stage": "source", "inputs_from": []any{}, "produces_artifact": "",
				"command":                Doc{"argv": []any{"/bin/awtool", "jsoncanon", "/src/data/input.json", "/out/app.json"}, "env": Doc{}, "timeout_seconds": int64(60), "max_output_bytes": int64(1 << 20), "cpus": int64(1), "memory_bytes": int64(256 << 20), "pids": int64(16), "tmpfs_bytes": int64(1 << 20)},
				"oracle":                 Doc{"type": "file_digest", "path": "app.json", "sha256_any_of": []any{transformDigest}},
				"expected_evidence_type": "native_execution", "cacheable": false,
				"freshness": Doc{"max_age_seconds": int64(0)},
			},
			Doc{
				"id": "OB-NETDENY", "type": "security", "criticality": "critical",
				"requirement_ids": []any{"REQ-NETDENY"}, "depends_on": []any{},
				"artifact_stage": "source", "inputs_from": []any{}, "produces_artifact": "",
				"command":                Doc{"argv": []any{"/bin/awtool", "netprobe", "203.0.113.1:443"}, "env": Doc{}, "timeout_seconds": int64(30), "max_output_bytes": int64(65536), "cpus": int64(1), "memory_bytes": int64(64 << 20), "pids": int64(16), "tmpfs_bytes": int64(65536)},
				"oracle":                 Doc{"type": "exit_code", "allowed_exit_codes": []any{int64(12)}},
				"expected_evidence_type": "native_execution", "cacheable": false,
				"freshness": Doc{"max_age_seconds": int64(0)},
			},
			Doc{
				"id": "OB-PACKAGE", "type": "build", "criticality": "critical",
				"requirement_ids": []any{"REQ-PACKAGE"}, "depends_on": []any{"OB-TRANSFORM"},
				"artifact_stage": "source", "inputs_from": []any{"OB-TRANSFORM"}, "produces_artifact": "APP-TAR",
				"command":                Doc{"argv": []any{"/bin/awtool", "pack", "/in/OB-TRANSFORM", "/out/app.tar.gz"}, "env": Doc{}, "timeout_seconds": int64(60), "max_output_bytes": int64(65536), "cpus": int64(1), "memory_bytes": int64(128 << 20), "pids": int64(16), "tmpfs_bytes": int64(4 << 20)},
				"oracle":                 Doc{"type": "exit_code", "allowed_exit_codes": []any{int64(0)}},
				"expected_evidence_type": "native_execution", "cacheable": false,
				"freshness": Doc{"max_age_seconds": int64(0)},
			},
			Doc{
				"id": "OB-SMOKE", "type": "smoke", "criticality": "critical",
				"requirement_ids": []any{"REQ-PACKAGE"}, "depends_on": []any{"OB-PACKAGE"},
				"artifact_stage": "package", "inputs_from": []any{}, "produces_artifact": "",
				"command":                Doc{"argv": []any{"/bin/awtool", "jsonget", "/pkg/app.json", "/title"}, "env": Doc{}, "timeout_seconds": int64(30), "max_output_bytes": int64(65536), "cpus": int64(1), "memory_bytes": int64(64 << 20), "pids": int64(16), "tmpfs_bytes": int64(65536)},
				"oracle":                 Doc{"type": "text_re2", "stream": "stdout", "required_patterns": []any{"^\"assureweave-example\"$"}, "forbidden_patterns": []any{}},
				"expected_evidence_type": "native_execution", "cacheable": false,
				"freshness": Doc{"max_age_seconds": int64(0)},
			},
		},
		"imports": []any{},
		"secret_policy": Doc{
			"redact_values_env": []any{},
			"redact_patterns":   []any{"AKIA[0-9A-Z]{16}"},
			"classified_paths":  []any{},
		},
	}
}

// Marshal renders a Doc as indented JSON (human companion form).
func Marshal(d Doc) []byte {
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		panic(err) // Doc trees are always marshalable by construction
	}
	return append(b, '\n')
}

// MarshalCanonical renders a Doc as canonical bytes.
func MarshalCanonical(d Doc) ([]byte, error) { return canon.MarshalCanonical(d) }

// Obligations returns the obligation list of a Doc for mutation.
func Obligations(d Doc) []any { return d["obligations"].([]any) }

// Obligation returns the obligation Doc with the given id.
func Obligation(d Doc, id string) Doc {
	for _, o := range Obligations(d) {
		od := o.(Doc)
		if od["id"] == id {
			return od
		}
	}
	panic(fmt.Sprintf("fixture: no obligation %q", id))
}

// Claim returns the claim Doc with the given id.
func Claim(d Doc, id string) Doc {
	for _, c := range d["claims"].([]any) {
		cd := c.(Doc)
		if cd["id"] == id {
			return cd
		}
	}
	panic(fmt.Sprintf("fixture: no claim %q", id))
}

// ExampleInputJSON is the deterministic example source document.
const ExampleInputJSON = `{
  "title": "assureweave-example",
  "version": 3,
  "records": [
    {"id": "r2", "value": 20},
    {"id": "r1", "value": 10}
  ],
  "flags": {"beta": false, "alpha": true}
}
`
