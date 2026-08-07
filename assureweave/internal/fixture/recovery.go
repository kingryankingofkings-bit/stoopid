// SPDX-License-Identifier: Apache-2.0
package fixture

import (
	"archive/tar"
	"bytes"
	"compress/gzip"

	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/fstree"
)

// RecoveryProject generates a project whose contract adds a real recovery
// obligation (WF-04): a live state directory, a deterministic backup
// archive, an interruptible restore action, corrupt-input and interrupt
// fault points, and a compensation. All tree digests are computed exactly.
func RecoveryProject(imageDigest string) (map[string][]byte, error) {
	liveData := []byte("{\"version\":1,\"records\":[\"alpha\",\"beta\"]}\n")
	newData := []byte("{\"version\":2,\"records\":[\"alpha\",\"beta\",\"gamma\"]}\n")

	backup, err := deterministicTarGz(map[string][]byte{"data.json": newData})
	if err != nil {
		return nil, err
	}

	fixtureFiles := map[string][]byte{
		"state-fixture/live/data.json": liveData,
		"state-fixture/backup.tar.gz":  backup,
	}
	pre, err := digestOfTree(fixtureFiles, "state-fixture")
	if err != nil {
		return nil, err
	}
	lastGood, err := digestOfTree(map[string][]byte{"live/data.json": liveData}, "live")
	if err != nil {
		return nil, err
	}
	// Post state: live replaced by backup contents; backup still present.
	postFiles := map[string][]byte{
		"state-fixture/live/data.json": newData,
		"state-fixture/backup.tar.gz":  backup,
	}
	post, err := digestOfTree(postFiles, "state-fixture")
	if err != nil {
		return nil, err
	}

	doc := BaseContract(imageDigest)
	doc["contract_id"] = "example-recovery"
	doc["change_id"] = "chg-0002"
	doc["problems"] = append(doc["problems"].([]any), Doc{
		"id": "PRB-RECOVERY", "statement": "Recovery obligations must be executable release evidence.",
		"affected_role": "operator", "baseline": "untested-runbook", "metrics": []any{"containment"},
	})
	doc["claims"] = append(doc["claims"].([]any), Doc{
		"id": "CLM-RECOVERY", "problem_ids": []any{"PRB-RECOVERY"},
		"statement":   "State restore succeeds, contains faults, and never corrupts last-good state.",
		"criticality": "critical", "freshness": Doc{"max_age_seconds": int64(0)},
	})
	doc["requirements"] = append(doc["requirements"].([]any), Doc{
		"id": "REQ-RECOVERY", "claim_ids": []any{"CLM-RECOVERY"}, "category": "reliability",
		"priority": "P0", "module_ids": []any{"MOD-APP"}, "pass_threshold": "all schedules within budget; last-good intact",
	})
	doc["obligations"] = append(doc["obligations"].([]any), Doc{
		"id": "OB-RECOVER", "type": "recovery", "criticality": "critical",
		"requirement_ids": []any{"REQ-RECOVERY"}, "depends_on": []any{},
		"artifact_stage": "source", "inputs_from": []any{}, "produces_artifact": "",
		"command": Doc{
			"argv": []any{"/bin/awtool", "restore", "--slow-ms", "1500", "/state/backup.tar.gz", "/state/live"},
			"env":  Doc{}, "timeout_seconds": int64(60), "max_output_bytes": int64(65536),
			"cpus": int64(1), "memory_bytes": int64(64 << 20), "pids": int64(16), "tmpfs_bytes": int64(1 << 20),
		},
		"oracle": Doc{"type": "recovery_transition", "recovery": Doc{
			"fixture":                   "state-fixture",
			"precondition_tree_sha256":  pre,
			"expected_post_tree_sha256": post,
			"last_good_path":            "live",
			"last_good_tree_sha256":     lastGood,
			"fault_points": []any{
				Doc{"id": "FP-CORRUPT-BACKUP", "kind": "corrupt_input", "target": "backup.tar.gz"},
				Doc{"id": "FP-INTERRUPT", "kind": "interrupt_action"},
			},
			"compensation": []any{"/bin/awtool", "revert", "/state/live"},
			"budget_ms":    int64(30000),
		}},
		"expected_evidence_type": "recovery", "cacheable": false,
		"freshness": Doc{"max_age_seconds": int64(0)},
	})

	// Pin the transform digest exactly, as the base example does.
	input := []byte(ExampleInputJSON)
	trans, err := TransformDigest(input)
	if err != nil {
		return nil, err
	}
	Obligation(doc, "OB-TRANSFORM")["oracle"] = Doc{
		"type": "file_digest", "path": "app.json", "sha256_any_of": []any{trans},
	}

	files := map[string][]byte{
		"assureweave.json":    Marshal(doc),
		"src/data/input.json": input,
	}
	for p, d := range fixtureFiles {
		files["src/"+p] = d
	}
	return files, nil
}

// digestOfTree writes files (keyed by slash paths) under a temp dir rooted
// at prefix and digests that subtree.
func digestOfTree(files map[string][]byte, prefix string) (string, error) {
	dir, err := os.MkdirTemp("", "aw-fixture-*")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	for p, d := range files {
		if prefix != "" && !hasPathPrefix(p, prefix) {
			continue
		}
		rel := p
		if prefix != "" {
			rel = p[len(prefix)+1:]
		}
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(full, d, 0o644); err != nil {
			return "", err
		}
	}
	sum, _, err := fstree.Digest(dir, nil)
	return sum, err
}

func hasPathPrefix(p, prefix string) bool {
	return p == prefix || (len(p) > len(prefix) && p[:len(prefix)] == prefix && p[len(prefix)] == '/')
}

// deterministicTarGz mirrors awtool's pack: sorted paths, zero metadata.
func deterministicTarGz(files map[string][]byte) ([]byte, error) {
	var names []string
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	var buf bytes.Buffer
	gz, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return nil, err
	}
	tw := tar.NewWriter(gz)
	for _, n := range names {
		if err := tw.WriteHeader(&tar.Header{
			Name: n, Typeflag: tar.TypeReg, Mode: 0o644,
			Size: int64(len(files[n])), ModTime: time.Unix(0, 0),
		}); err != nil {
			return nil, err
		}
		if _, err := tw.Write(files[n]); err != nil {
			return nil, err
		}
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	if err := gz.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
