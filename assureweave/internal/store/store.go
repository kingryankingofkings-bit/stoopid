// SPDX-License-Identifier: Apache-2.0
// Package store implements the local content-addressed evidence store:
// append-only run journals, immutable SHA-256 blobs, an exclusive run lock,
// atomic temp+fsync+rename writes, digest-verified reads, quarantine,
// backup/restore, and bounded retention (M-06).
package store

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/fstree"
)

// Journal phases in commit order. Only committed nodes may resume.
const (
	PhasePlanned   = "planned"
	PhaseStarted   = "started"
	PhaseRawStored = "raw_stored"
	PhaseEvaluated = "evaluated"
	PhaseCommitted = "committed"
)

// Store is a private local state root (0700 dirs, 0600 files).
type Store struct {
	Root string
}

// Open creates or opens a state root with private permissions.
func Open(root string) (*Store, error) {
	if root == "" {
		return nil, errors.New("state root must be explicit")
	}
	for _, d := range []string{"", "runs", "blobs", "blobs/tmp", "blobs/sha256", "quarantine", "locks"} {
		p := filepath.Join(root, d)
		if err := os.MkdirAll(p, 0o700); err != nil {
			return nil, fmt.Errorf("create state dir: %w", err)
		}
	}
	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if info.Mode().Perm()&0o077 != 0 {
		if err := os.Chmod(root, 0o700); err != nil {
			return nil, fmt.Errorf("state root must be user-private: %w", err)
		}
	}
	return &Store{Root: root}, nil
}

// ---- atomic writes ----

// WriteFileAtomic writes bytes via same-directory temp file, fsync, rename,
// and directory fsync (RL-001). A crash at any point leaves either the old
// state or a temp file that is never read as valid.
func WriteFileAtomic(path string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpName, mode); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	return syncDir(dir)
}

func syncDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer func() { _ = d.Close() }()
	return d.Sync()
}

// ---- blobs ----

// PutBlob streams r into the content-addressed blob store, bounded by
// maxBytes, and returns the digest and size. Existing blobs are trusted by
// name only after digest re-verification.
func (s *Store) PutBlob(r io.Reader, maxBytes int64) (string, int64, error) {
	tmp, err := os.CreateTemp(filepath.Join(s.Root, "blobs", "tmp"), "put-*")
	if err != nil {
		return "", 0, err
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, h), io.LimitReader(r, maxBytes+1))
	if err != nil {
		_ = tmp.Close()
		return "", 0, err
	}
	if n > maxBytes {
		_ = tmp.Close()
		return "", 0, fmt.Errorf("blob exceeds limit of %d bytes", maxBytes)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return "", 0, err
	}
	if err := tmp.Close(); err != nil {
		return "", 0, err
	}
	digest := hex.EncodeToString(h.Sum(nil))
	final := s.BlobPath(digest)
	if err := os.MkdirAll(filepath.Dir(final), 0o700); err != nil {
		return "", 0, err
	}
	if _, err := os.Stat(final); err == nil {
		// Deduplicate: verify the existing blob rather than overwrite.
		if verr := s.VerifyBlob(digest); verr != nil {
			return "", 0, fmt.Errorf("existing blob failed verification: %w", verr)
		}
		return digest, n, nil
	}
	if err := os.Chmod(tmpName, 0o600); err != nil {
		return "", 0, err
	}
	if err := os.Rename(tmpName, final); err != nil {
		return "", 0, err
	}
	if err := syncDir(filepath.Dir(final)); err != nil {
		return "", 0, err
	}
	return digest, n, nil
}

// BlobPath returns the path for a digest (blobs/sha256/<2>/<hex>).
func (s *Store) BlobPath(digest string) string {
	return filepath.Join(s.Root, "blobs", "sha256", digest[:2], digest)
}

// VerifyBlob recomputes and compares the digest (FR-015: verify on read).
func (s *Store) VerifyBlob(digest string) error {
	sum, _, err := fstree.HashFile(s.BlobPath(digest))
	if err != nil {
		return err
	}
	if sum != digest {
		return fmt.Errorf("blob %s corrupt: content digest %s", digest, sum)
	}
	return nil
}

// ReadBlob returns verified blob bytes.
func (s *Store) ReadBlob(digest string) ([]byte, error) {
	if err := s.VerifyBlob(digest); err != nil {
		return nil, err
	}
	return os.ReadFile(s.BlobPath(digest))
}

// ---- run lock ----

// LockInfo describes the lock holder.
type LockInfo struct {
	PID       int    `json:"pid"`
	StartedAt string `json:"started_at"`
	Host      string `json:"host"`
}

var ErrLocked = errors.New("state root is locked by another run")

// AcquireLock takes the exclusive run lock (RL-002). It never deletes an
// ambiguous existing lock; it reports the holder and whether the holder
// process is demonstrably dead so the operator can decide.
func (s *Store) AcquireLock() (release func(), err error) {
	path := filepath.Join(s.Root, "locks", "run.lock")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		if os.IsExist(err) {
			info := s.readLockInfo(path)
			alive := processAlive(info.PID)
			state := "possibly stale (holder process not found)"
			if alive {
				state = "held by a live process"
			}
			return nil, fmt.Errorf("%w: pid=%d started=%s (%s); if stale, remove with 'assureweave clean --target locks/run.lock' after confirming no run is active", ErrLocked, info.PID, info.StartedAt, state)
		}
		return nil, err
	}
	host, _ := os.Hostname()
	enc, _ := json.Marshal(LockInfo{PID: os.Getpid(), StartedAt: time.Now().UTC().Format(time.RFC3339), Host: host})
	if _, err := f.Write(enc); err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return nil, err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return nil, err
	}
	_ = f.Close()
	return func() { _ = os.Remove(path) }, nil
}

func (s *Store) readLockInfo(path string) LockInfo {
	var info LockInfo
	if b, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(b, &info)
	}
	return info
}

func processAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	return processAliveOS(pid)
}

// ---- runs and journal ----

// Run is one run workspace.
type Run struct {
	ID    string
	Dir   string
	store *Store
	// mu serializes Append. Obligations run on up to MaxWorkers goroutines that
	// share one *Run, and Append derives Seq from the current journal length;
	// without this, two concurrent appends read the same length and write the
	// same Seq, breaking the journal's commit-order numbering.
	mu sync.Mutex
}

// CreateRun creates (or reopens) a run workspace.
func (s *Store) CreateRun(id string) (*Run, error) {
	dir := filepath.Join(s.Root, "runs", id)
	for _, d := range []string{"", "evidence", "outputs"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o700); err != nil {
			return nil, err
		}
	}
	return &Run{ID: id, Dir: dir, store: s}, nil
}

// OpenRun opens an existing run.
func (s *Store) OpenRun(id string) (*Run, error) {
	dir := filepath.Join(s.Root, "runs", id)
	if _, err := os.Stat(dir); err != nil {
		return nil, fmt.Errorf("run %s not found: %w", id, err)
	}
	return &Run{ID: id, Dir: dir, store: s}, nil
}

// JournalEntry is one append-only lifecycle record.
type JournalEntry struct {
	Seq        int64  `json:"seq"`
	Phase      string `json:"phase"`
	Obligation string `json:"obligation"`
	Digest     string `json:"digest,omitempty"` // evidence digest at evaluated/committed
	At         string `json:"at"`
}

// Append writes one journal entry with fsync before returning (RL-001):
// an interruption can never make a later phase visible without its entry.
func (r *Run) Append(e JournalEntry) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	e.At = time.Now().UTC().Format(time.RFC3339)
	entries, err := r.Journal()
	if err != nil {
		return err
	}
	e.Seq = int64(len(entries)) + 1
	line, err := json.Marshal(e)
	if err != nil {
		return err
	}
	path := filepath.Join(r.Dir, "journal.ndjson")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	if _, err := f.Write(append(line, '\n')); err != nil {
		return err
	}
	return f.Sync()
}

// Journal reads all well-formed entries; a torn trailing line (crash during
// append) is ignored, which is safe because the phase it recorded never
// became visible.
func (r *Run) Journal() ([]JournalEntry, error) {
	path := filepath.Join(r.Dir, "journal.ndjson")
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []JournalEntry
	for _, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var e JournalEntry
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			continue // torn write: never treat as a valid phase
		}
		out = append(out, e)
	}
	return out, nil
}

// CommittedEvidence returns obligation -> evidence digest for every
// obligation whose journal reached committed AND whose evidence file
// verifies against the journaled digest. Anything less reruns (FR-031).
func (r *Run) CommittedEvidence() (map[string]string, error) {
	entries, err := r.Journal()
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, e := range entries {
		if e.Phase == PhaseCommitted && e.Obligation != "" && e.Digest != "" {
			evPath := r.EvidencePath(e.Obligation)
			sum, _, herr := fstree.HashFile(evPath)
			if herr != nil || sum != e.Digest {
				continue // partial or corrupt: not resumable
			}
			out[e.Obligation] = e.Digest
		}
	}
	return out, nil
}

// EvidencePath is the normalized evidence file for an obligation.
func (r *Run) EvidencePath(obligationID string) string {
	return filepath.Join(r.Dir, "evidence", obligationID+".json")
}

// WriteEvidence stores canonical evidence bytes atomically and journals the
// commit. The write order raw_stored -> evaluated -> committed guarantees a
// crash never yields a committed pointer to missing bytes.
func (r *Run) WriteEvidence(obligationID string, canonicalBytes []byte) (digest string, err error) {
	sum := sha256.Sum256(canonicalBytes)
	digest = hex.EncodeToString(sum[:])
	if err := r.Append(JournalEntry{Phase: PhaseEvaluated, Obligation: obligationID, Digest: digest}); err != nil {
		return "", err
	}
	if err := WriteFileAtomic(r.EvidencePath(obligationID), canonicalBytes, 0o600); err != nil {
		return "", err
	}
	if err := r.Append(JournalEntry{Phase: PhaseCommitted, Obligation: obligationID, Digest: digest}); err != nil {
		return "", err
	}
	return digest, nil
}

// OutputsDir returns (creating) the collected outputs dir for an obligation.
func (r *Run) OutputsDir(obligationID string) (string, error) {
	d := filepath.Join(r.Dir, "outputs", obligationID)
	if err := os.MkdirAll(d, 0o700); err != nil {
		return "", err
	}
	return d, nil
}

// WriteResult stores the run's final result document atomically.
func (r *Run) WriteResult(canonicalBytes []byte) error {
	return WriteFileAtomic(filepath.Join(r.Dir, "result.json"), canonicalBytes, 0o600)
}

// ---- quarantine ----

// Quarantine moves a corrupt item into the quarantine area without ever
// overwriting last-good data (RL-006). Returns the quarantine path.
func (s *Store) Quarantine(path, reason string) (string, error) {
	sum := "unreadable"
	if h, _, err := fstree.HashFile(path); err == nil {
		sum = h[:16]
	}
	name := fmt.Sprintf("%s-%s", time.Now().UTC().Format("20060102T150405Z"), sum)
	dest := filepath.Join(s.Root, "quarantine", name)
	if err := os.MkdirAll(dest, 0o700); err != nil {
		return "", err
	}
	if err := os.Rename(path, filepath.Join(dest, filepath.Base(path))); err != nil {
		return "", err
	}
	note := fmt.Sprintf("reason: %s\noriginal: %s\n", reason, path)
	if err := WriteFileAtomic(filepath.Join(dest, "REASON.txt"), []byte(note), 0o600); err != nil {
		return "", err
	}
	return dest, nil
}

// ---- backup / restore ----

// BackupManifest lists every backed-up file with its digest.
type BackupManifest struct {
	SchemaVersion string         `json:"schema_version"`
	CreatedAt     string         `json:"created_at"`
	TreeSHA256    string         `json:"tree_sha256"`
	Files         []fstree.Entry `json:"files"`
}

// Backup writes a digest-manifested copy of the mutable state (excluding
// locks and quarantine) into outDir (DR-006, LC-007).
func (s *Store) Backup(outDir string) (*BackupManifest, error) {
	if err := os.MkdirAll(outDir, 0o700); err != nil {
		return nil, err
	}
	exclude := []string{"locks", "quarantine", "blobs/tmp"}
	tree, entries, err := fstree.Digest(s.Root, exclude)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		src := filepath.Join(s.Root, filepath.FromSlash(e.Path))
		dst := filepath.Join(outDir, "state", filepath.FromSlash(e.Path))
		if e.Type == "d" {
			if err := os.MkdirAll(dst, 0o700); err != nil {
				return nil, err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
			return nil, err
		}
		data, err := os.ReadFile(src)
		if err != nil {
			return nil, err
		}
		if err := WriteFileAtomic(dst, data, 0o600); err != nil {
			return nil, err
		}
	}
	m := &BackupManifest{
		SchemaVersion: "1.0",
		CreatedAt:     time.Now().UTC().Format(time.RFC3339),
		TreeSHA256:    tree,
		Files:         entries,
	}
	enc, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := WriteFileAtomic(filepath.Join(outDir, "backup-manifest.json"), enc, 0o600); err != nil {
		return nil, err
	}
	return m, nil
}

// Restore verifies a backup completely, materializes it beside the target,
// and atomically swaps it in; the previous state is preserved as
// <root>.pre-restore-<digest12>. It refuses partial or corrupt backups.
func Restore(backupDir, targetRoot string) error {
	mb, err := os.ReadFile(filepath.Join(backupDir, "backup-manifest.json"))
	if err != nil {
		return fmt.Errorf("backup manifest unreadable: %w", err)
	}
	var m BackupManifest
	if err := json.Unmarshal(mb, &m); err != nil {
		return fmt.Errorf("backup manifest malformed: %w", err)
	}
	stateDir := filepath.Join(backupDir, "state")
	tree, _, err := fstree.Digest(stateDir, nil)
	if err != nil {
		return fmt.Errorf("backup state unreadable: %w", err)
	}
	if tree != m.TreeSHA256 {
		return fmt.Errorf("backup corrupt: tree digest %s != manifest %s", tree, m.TreeSHA256)
	}
	staging := targetRoot + ".restore-staging"
	if err := os.RemoveAll(staging); err != nil {
		return err
	}
	if err := copyTree(stateDir, staging); err != nil {
		return err
	}
	stagedTree, _, err := fstree.Digest(staging, nil)
	if err != nil {
		return err
	}
	if stagedTree != m.TreeSHA256 {
		return fmt.Errorf("staged restore does not match manifest")
	}
	if _, err := os.Stat(targetRoot); err == nil {
		preserved := fmt.Sprintf("%s.pre-restore-%s", targetRoot, m.TreeSHA256[:12])
		if err := os.RemoveAll(preserved); err != nil {
			return err
		}
		if err := os.Rename(targetRoot, preserved); err != nil {
			return err
		}
	}
	return os.Rename(staging, targetRoot)
}

func copyTree(src, dst string) error {
	tree, entries, err := fstree.Digest(src, nil)
	if err != nil {
		return err
	}
	_ = tree
	if err := os.MkdirAll(dst, 0o700); err != nil {
		return err
	}
	for _, e := range entries {
		to := filepath.Join(dst, filepath.FromSlash(e.Path))
		if e.Type == "d" {
			if err := os.MkdirAll(to, 0o700); err != nil {
				return err
			}
			continue
		}
		data, err := os.ReadFile(filepath.Join(src, filepath.FromSlash(e.Path)))
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
			return err
		}
		if err := WriteFileAtomic(to, data, 0o600); err != nil {
			return err
		}
	}
	return nil
}

// ---- retention ----

// RunInfo summarizes a stored run for retention decisions.
type RunInfo struct {
	ID      string
	ModTime time.Time
}

// ListRuns lists stored runs, newest first.
func (s *Store) ListRuns() ([]RunInfo, error) {
	dirents, err := os.ReadDir(filepath.Join(s.Root, "runs"))
	if err != nil {
		return nil, err
	}
	var out []RunInfo
	for _, de := range dirents {
		if !de.IsDir() {
			continue
		}
		info, err := de.Info()
		if err != nil {
			continue
		}
		out = append(out, RunInfo{ID: de.Name(), ModTime: info.ModTime()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ModTime.After(out[j].ModTime) })
	return out, nil
}

// RetentionPlan returns run IDs eligible for deletion under keepRuns /
// maxAge (evaluated against now). Exported capsules are outside the state
// root and never eligible (PV-004).
func (s *Store) RetentionPlan(keepRuns int, maxAge time.Duration, now time.Time) ([]string, error) {
	runs, err := s.ListRuns()
	if err != nil {
		return nil, err
	}
	var eligible []string
	for i, r := range runs {
		if i < keepRuns && (maxAge <= 0 || now.Sub(r.ModTime) <= maxAge) {
			continue
		}
		eligible = append(eligible, r.ID)
	}
	sort.Strings(eligible)
	return eligible, nil
}

// DeleteRun removes one run directory after path containment validation.
func (s *Store) DeleteRun(id string) error {
	if strings.ContainsAny(id, "/\\") || id == "" || id == "." || id == ".." {
		return fmt.Errorf("invalid run id %q", id)
	}
	return os.RemoveAll(filepath.Join(s.Root, "runs", id))
}
