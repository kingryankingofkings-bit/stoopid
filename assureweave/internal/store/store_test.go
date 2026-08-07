// SPDX-License-Identifier: Apache-2.0
package store

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func open(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "state"))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestBlobRoundTripAndCorruptionDetection(t *testing.T) {
	s := open(t)
	digest, n, err := s.PutBlob(bytes.NewReader([]byte("hello evidence")), 1<<20)
	if err != nil || n != 14 {
		t.Fatalf("put: %v n=%d", err, n)
	}
	data, err := s.ReadBlob(digest)
	if err != nil || string(data) != "hello evidence" {
		t.Fatalf("read: %v %q", err, data)
	}
	// Flip one byte: read must fail, never silently repair (FR-015).
	p := s.BlobPath(digest)
	_ = os.Chmod(p, 0o600)
	raw, _ := os.ReadFile(p)
	raw[0] ^= 0xff
	_ = os.WriteFile(p, raw, 0o600)
	if _, err := s.ReadBlob(digest); err == nil {
		t.Fatal("corrupt blob must be detected on read")
	}
}

func TestBlobSizeLimit(t *testing.T) {
	s := open(t)
	if _, _, err := s.PutBlob(bytes.NewReader(make([]byte, 100)), 10); err == nil {
		t.Fatal("oversized blob must be rejected")
	}
}

func TestRunLockExclusive(t *testing.T) {
	s := open(t)
	release, err := s.AcquireLock()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AcquireLock(); err == nil {
		t.Fatal("second acquire must fail")
	} else if !strings.Contains(err.Error(), "held by a live process") {
		t.Fatalf("lock diagnosis must identify live holder: %v", err)
	}
	release()
	release2, err := s.AcquireLock()
	if err != nil {
		t.Fatalf("reacquire after release: %v", err)
	}
	release2()
}

func TestJournalCommittedOnly(t *testing.T) {
	s := open(t)
	r, err := s.CreateRun("run1")
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Append(JournalEntry{Phase: PhasePlanned, Obligation: "OB-A"}); err != nil {
		t.Fatal(err)
	}
	if err := r.Append(JournalEntry{Phase: PhaseStarted, Obligation: "OB-A"}); err != nil {
		t.Fatal(err)
	}
	// OB-A never commits; OB-B commits fully.
	if _, err := r.WriteEvidence("OB-B", []byte(`{"ok":true}`)); err != nil {
		t.Fatal(err)
	}
	committed, err := r.CommittedEvidence()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := committed["OB-A"]; ok {
		t.Fatal("uncommitted node must not resume")
	}
	if _, ok := committed["OB-B"]; !ok {
		t.Fatal("committed node must resume")
	}
}

func TestCommittedEntryWithTamperedEvidenceNotResumable(t *testing.T) {
	s := open(t)
	r, _ := s.CreateRun("run2")
	if _, err := r.WriteEvidence("OB-A", []byte(`{"state":"pass"}`)); err != nil {
		t.Fatal(err)
	}
	// Tamper with the evidence file after commit.
	if err := os.WriteFile(r.EvidencePath("OB-A"), []byte(`{"state":"tampered"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	committed, _ := r.CommittedEvidence()
	if _, ok := committed["OB-A"]; ok {
		t.Fatal("tampered committed evidence must not resume")
	}
}

func TestTornJournalLineIgnored(t *testing.T) {
	s := open(t)
	r, _ := s.CreateRun("run3")
	if _, err := r.WriteEvidence("OB-A", []byte(`{"a":1}`)); err != nil {
		t.Fatal(err)
	}
	// Simulate crash mid-append: torn garbage line.
	f, _ := os.OpenFile(filepath.Join(r.Dir, "journal.ndjson"), os.O_APPEND|os.O_WRONLY, 0o600)
	_, _ = f.WriteString(`{"seq":99,"phase":"comm`)
	_ = f.Close()
	entries, err := r.Journal()
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Seq == 99 {
			t.Fatal("torn line must be ignored")
		}
	}
	committed, _ := r.CommittedEvidence()
	if _, ok := committed["OB-A"]; !ok {
		t.Fatal("intact commits must survive a torn tail")
	}
}

func TestQuarantineNeverOverwrites(t *testing.T) {
	s := open(t)
	victim := filepath.Join(s.Root, "runs", "bad.json")
	_ = os.MkdirAll(filepath.Dir(victim), 0o700)
	_ = os.WriteFile(victim, []byte("corrupt"), 0o600)
	dest, err := s.Quarantine(victim, "test corruption")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(victim); !os.IsNotExist(err) {
		t.Fatal("victim must be moved, not copied")
	}
	if _, err := os.Stat(filepath.Join(dest, "bad.json")); err != nil {
		t.Fatal("quarantined content must exist")
	}
}

func TestBackupRestoreRoundTrip(t *testing.T) {
	s := open(t)
	r, _ := s.CreateRun("runX")
	_, _ = r.WriteEvidence("OB-A", []byte(`{"x":1}`))
	_, _, _ = s.PutBlob(bytes.NewReader([]byte("blobdata")), 1<<20)

	backupDir := filepath.Join(t.TempDir(), "backup")
	m, err := s.Backup(backupDir)
	if err != nil {
		t.Fatal(err)
	}
	if m.TreeSHA256 == "" || len(m.Files) == 0 {
		t.Fatal("manifest incomplete")
	}

	target := filepath.Join(t.TempDir(), "restored")
	if err := Restore(backupDir, target); err != nil {
		t.Fatal(err)
	}
	s2, err := Open(target)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := s2.OpenRun("runX")
	if err != nil {
		t.Fatal(err)
	}
	committed, _ := r2.CommittedEvidence()
	if _, ok := committed["OB-A"]; !ok {
		t.Fatal("restored state must contain committed evidence")
	}
}

func TestRestoreRejectsCorruptBackup(t *testing.T) {
	s := open(t)
	_, _ = s.CreateRun("runY")
	backupDir := filepath.Join(t.TempDir(), "backup")
	if _, err := s.Backup(backupDir); err != nil {
		t.Fatal(err)
	}
	// Corrupt one backed-up byte.
	var victim string
	_ = filepath.Walk(filepath.Join(backupDir, "state"), func(p string, info os.FileInfo, err error) error {
		if err == nil && info != nil && info.Mode().IsRegular() && victim == "" {
			victim = p
		}
		return nil
	})
	if victim == "" {
		// No regular file in state (only dirs): inject one then corrupt manifest instead.
		_ = os.WriteFile(filepath.Join(backupDir, "state", "x"), []byte("z"), 0o600)
	} else {
		data, _ := os.ReadFile(victim)
		data = append(data, 'X')
		_ = os.WriteFile(victim, data, 0o600)
	}
	if err := Restore(backupDir, filepath.Join(t.TempDir(), "t")); err == nil {
		t.Fatal("corrupt backup must be rejected")
	}
}

func TestRetentionPlan(t *testing.T) {
	s := open(t)
	for _, id := range []string{"r1", "r2", "r3"} {
		_, _ = s.CreateRun(id)
	}
	// Make r1 old.
	old := time.Now().Add(-40 * 24 * time.Hour)
	_ = os.Chtimes(filepath.Join(s.Root, "runs", "r1"), old, old)
	plan, err := s.RetentionPlan(2, 30*24*time.Hour, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(plan) != 1 || plan[0] != "r1" {
		t.Fatalf("retention plan = %v, want [r1]", plan)
	}
}

func TestAtomicWriteNoPartialVisible(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "out.json")
	if err := WriteFileAtomic(p, []byte("complete"), 0o600); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(p)
	if string(data) != "complete" {
		t.Fatal("content mismatch")
	}
	// Temp files must not linger.
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("stray temp files: %v", entries)
	}
}
