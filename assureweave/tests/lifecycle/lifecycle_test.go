// SPDX-License-Identifier: Apache-2.0
//go:build e2e

// Package lifecycle covers backup, restore, migration, rollback, retention,
// and recovery obligations end to end (G-09, LC-005..LC-009, DR-006).
package lifecycle

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/fixture"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/fstree"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/tests/harness"
)

var env *harness.Env

func TestMain(m *testing.M) {
	env = harness.MustLoad()
	os.Exit(m.Run())
}

// DR-006/LC-007: backup and restore preserve logical state exactly.
func TestBackupRestoreRoundTrip(t *testing.T) {
	p := harness.NewProject(t, env)
	p.Compile()
	p.FullFlow("c.awc")
	state := p.Path(".assureweave")
	backup := p.Path("backup")

	r := p.Run("--json", "backup", "--state", state, "--out", backup)
	if r.Exit != 0 {
		t.Fatalf("backup: %d %s", r.Exit, r.Stderr)
	}
	before, _, err := fstree.Digest(state, []string{"locks", "quarantine", "blobs/tmp"})
	if err != nil {
		t.Fatal(err)
	}

	restored := p.Path("restored")
	if r := p.Run("restore", "--from", backup, "--to", restored); r.Exit != 0 {
		t.Fatalf("restore: %d %s", r.Exit, r.Stderr)
	}
	after, _, err := fstree.Digest(restored, []string{"locks", "quarantine", "blobs/tmp"})
	if err != nil {
		t.Fatal(err)
	}
	if before != after {
		t.Fatalf("restored state differs: %s != %s", before, after)
	}
}

// RL-006: a corrupted backup is rejected and the target is left untouched.
func TestCorruptBackupRejected(t *testing.T) {
	p := harness.NewProject(t, env)
	p.Compile()
	p.FullFlow("c.awc")
	state := p.Path(".assureweave")
	backup := p.Path("backup")
	if r := p.Run("backup", "--state", state, "--out", backup); r.Exit != 0 {
		t.Fatalf("backup: %d %s", r.Exit, r.Stderr)
	}
	// Corrupt one backed-up byte.
	var victim string
	filepath.Walk(filepath.Join(backup, "state"), func(path string, info os.FileInfo, err error) error {
		if err == nil && info != nil && info.Mode().IsRegular() && victim == "" {
			victim = path
		}
		return nil
	})
	if victim == "" {
		t.Fatal("no backed-up file to corrupt")
	}
	data, _ := os.ReadFile(victim)
	os.WriteFile(victim, append(data, 'X'), 0o600)

	target := p.Path("restored-corrupt")
	if r := p.Run("restore", "--from", backup, "--to", target); r.Exit != 5 {
		t.Fatalf("corrupt backup must be CAPSULE_CORRUPT (5), got %d: %s", r.Exit, r.Stderr)
	}
	if _, err := os.Stat(target); err == nil {
		t.Fatal("a rejected restore must not materialize the target")
	}
}

// LC-005/RL-008: a capsule from the previous supported schema still reads.
func TestPreviousSchemaAccepted(t *testing.T) {
	p := harness.NewProject(t, env)
	p.MutateContract(func(d fixture.Doc) { d["schema_version"] = "0.9" })
	if r := p.Run("lint", "--contract", "assureweave.json"); r.Exit != 0 {
		t.Fatalf("previous contract schema must be readable: %d %s", r.Exit, r.Stderr)
	}
	p.MutateContract(func(d fixture.Doc) { d["schema_version"] = "0.1" })
	if r := p.Run("lint", "--contract", "assureweave.json"); r.Exit != 6 {
		t.Fatalf("unsupported schema must exit 6 (UNSUPPORTED_VERSION), got %d", r.Exit)
	}
}

// FR-023/FR-024: recovery transitions run their fault schedules and never
// corrupt last-good state.
func TestRecoveryTransitionContainsFaults(t *testing.T) {
	p := harness.NewRecoveryProject(t, env)
	p.Compile()
	if r := p.Run("verify", "--lock", "assureweave.lock.json", "--only", "OB-RECOVER"); r.Exit != 0 {
		t.Fatalf("recovery obligation must pass: %d %s%s", r.Exit, r.Stdout, r.Stderr)
	}
	// A wrong declared last-good digest must fail closed.
	p.MutateContract(func(d fixture.Doc) {
		rec := fixture.Obligation(d, "OB-RECOVER")["oracle"].(map[string]any)["recovery"].(map[string]any)
		rec["last_good_tree_sha256"] = strings.Repeat("9", 64)
	})
	p.Compile()
	if r := p.Run("verify", "--lock", "assureweave.lock.json", "--only", "OB-RECOVER"); r.Exit != 3 {
		t.Fatalf("wrong last-good digest must be EVIDENCE_NONPASS (3), got %d", r.Exit)
	}
}

// PV-004/DR-005: retention never removes exported capsules.
func TestRetentionPreservesExportedCapsules(t *testing.T) {
	p := harness.NewProject(t, env)
	p.Compile()
	capPath := p.FullFlow("exported.awc")
	before, _, err := fstree.HashFile(capPath)
	if err != nil {
		t.Fatal(err)
	}
	state := p.Path(".assureweave")
	r := p.Run("--json", "clean", "--state", state, "--target", "runs", "--dry-run")
	if r.Exit != 0 {
		t.Fatalf("dry run: %d %s", r.Exit, r.Stderr)
	}
	digest := r.JSON(t)["confirm_digest"].(string)
	if r := p.Run("clean", "--state", state, "--target", "runs", "--confirm", digest); r.Exit != 0 {
		t.Fatalf("clean: %d %s", r.Exit, r.Stderr)
	}
	after, _, err := fstree.HashFile(capPath)
	if err != nil {
		t.Fatal("exported capsule was deleted by retention")
	}
	if before != after {
		t.Fatal("exported capsule bytes changed")
	}
	// The exported capsule still verifies after the mutable state is gone.
	if r := p.Run("check", capPath); r.Exit != 0 {
		t.Fatalf("capsule must remain independently verifiable: %d %s", r.Exit, r.Stderr)
	}
}
