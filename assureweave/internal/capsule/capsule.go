// SPDX-License-Identifier: Apache-2.0
// Package capsule creates and validates the deterministic .awc archive
// (M-07): tar+gzip with sorted paths, fixed metadata, SOURCE_DATE_EPOCH
// timestamps, a two-phase self-digested manifest, and streaming validation
// with path/duplicate/bomb controls (TB-04, SR-005).
package capsule

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/canon"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
)

// Entry is one packaged file.
type Entry struct {
	Path      string
	MediaType string
	Data      []byte
}

// Manifest is the capsule's authoritative inventory. SelfDigest is computed
// over the canonical manifest bytes with self_digest set to "" (phase one),
// then embedded (phase two); the checksums file covers the finalized
// manifest, so verification has no circular ambiguity.
type Manifest struct {
	SchemaVersion   string
	ContractID      string
	ChangeID        string
	GraphDigest     string
	SourceDigest    string
	ArtifactSubject string
	ReleasePass     bool
	ToolName        string
	ToolVersion     string
	CreatedAt       string
	Entries         []ManifestEntry
	SelfDigest      string
}

// ManifestEntry describes one archived file.
type ManifestEntry struct {
	Path      string `json:"path"`
	MediaType string `json:"media_type"`
	Size      int64  `json:"size"`
	SHA256    string `json:"sha256"`
}

func (m *Manifest) value(selfDigest string) map[string]any {
	entries := make([]any, 0, len(m.Entries))
	for _, e := range m.Entries {
		entries = append(entries, map[string]any{
			"path": e.Path, "media_type": e.MediaType, "size": e.Size, "sha256": e.SHA256,
		})
	}
	return map[string]any{
		"schema_version":   m.SchemaVersion,
		"contract_id":      m.ContractID,
		"change_id":        m.ChangeID,
		"graph_digest":     m.GraphDigest,
		"source_digest":    m.SourceDigest,
		"artifact_subject": m.ArtifactSubject,
		"release_pass":     m.ReleasePass,
		"tool":             map[string]any{"name": m.ToolName, "version": m.ToolVersion},
		"created_at":       m.CreatedAt,
		"entries":          entries,
		"self_digest":      selfDigest,
	}
}

// Pack writes the deterministic capsule to outPath. entries must not
// include manifest.json or meta/checksums.sha256 — both are derived here.
func Pack(outPath string, m Manifest, entries []Entry, epoch time.Time) error {
	sort.Slice(entries, func(i, j int) bool { return entries[i].Path < entries[j].Path })
	seen := map[string]bool{}
	m.Entries = nil
	for _, e := range entries {
		if err := ceir.ValidRelPath(e.Path); err != nil {
			return fmt.Errorf("entry path %q: %w", e.Path, err)
		}
		if seen[e.Path] {
			return fmt.Errorf("duplicate entry path %q", e.Path)
		}
		seen[e.Path] = true
		m.Entries = append(m.Entries, ManifestEntry{
			Path: e.Path, MediaType: e.MediaType, Size: int64(len(e.Data)), SHA256: canon.SHA256Hex(e.Data),
		})
	}

	// Phase one: canonical manifest with blank self digest.
	phase1, err := canon.MarshalCanonical(m.value(""))
	if err != nil {
		return err
	}
	self := canon.SHA256Hex(phase1)
	// Phase two: final manifest embeds the digest.
	manifestBytes, err := canon.MarshalCanonical(m.value(self))
	if err != nil {
		return err
	}

	// Checksums cover every entry plus the finalized manifest.
	var sums strings.Builder
	fmt.Fprintf(&sums, "%s  manifest.json\n", canon.SHA256Hex(manifestBytes))
	for _, me := range m.Entries {
		fmt.Fprintf(&sums, "%s  %s\n", me.SHA256, me.Path)
	}
	checksums := []byte(sums.String())

	all := append([]Entry{}, entries...)
	all = append(all,
		Entry{Path: "manifest.json", MediaType: "application/json", Data: manifestBytes},
		Entry{Path: "meta/checksums.sha256", MediaType: "text/plain", Data: checksums},
	)
	sort.Slice(all, func(i, j int) bool { return all[i].Path < all[j].Path })

	var buf bytes.Buffer
	gz, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return err
	}
	tw := tar.NewWriter(gz)
	dirSeen := map[string]bool{}
	for _, e := range all {
		dir := filepath.Dir(e.Path)
		var parents []string
		for dir != "." {
			parents = append([]string{dir}, parents...)
			dir = filepath.Dir(dir)
		}
		for _, p := range parents {
			if !dirSeen[p] {
				dirSeen[p] = true
				if err := tw.WriteHeader(&tar.Header{
					Name: p + "/", Typeflag: tar.TypeDir, Mode: 0o755, ModTime: epoch,
					Uid: 0, Gid: 0, Uname: "", Gname: "",
				}); err != nil {
					return err
				}
			}
		}
		if err := tw.WriteHeader(&tar.Header{
			Name: e.Path, Typeflag: tar.TypeReg, Mode: 0o644, Size: int64(len(e.Data)),
			ModTime: epoch, Uid: 0, Gid: 0, Uname: "", Gname: "",
		}); err != nil {
			return err
		}
		if _, err := tw.Write(e.Data); err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	if err := gz.Close(); err != nil {
		return err
	}
	if buf.Len() > ceir.MaxCapsuleComp {
		return fmt.Errorf("capsule exceeds %d compressed bytes", ceir.MaxCapsuleComp)
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	return os.WriteFile(outPath, buf.Bytes(), 0o644)
}

// CorruptError marks structural capsule failure (exit 5).
type CorruptError struct{ Msg string }

func (e *CorruptError) Error() string { return "capsule corrupt: " + e.Msg }

func corrupt(format string, a ...any) error { return &CorruptError{Msg: fmt.Sprintf(format, a...)} }

// Read streams and validates a capsule under hard limits, returning the
// parsed manifest and every file's bytes. It never extracts to disk before
// path and size checks, never follows links, and never executes anything.
func Read(path string) (*Manifest, map[string][]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, nil, err
	}
	if info.Size() > ceir.MaxCapsuleComp {
		return nil, nil, corrupt("compressed size %d exceeds %d", info.Size(), ceir.MaxCapsuleComp)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = f.Close() }()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return nil, nil, corrupt("gzip: %v", err)
	}
	tr := tar.NewReader(gz)

	files := map[string][]byte{}
	var expanded int64
	entryCount := 0
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, nil, corrupt("tar: %v", err)
		}
		entryCount++
		if entryCount > ceir.MaxCapsuleEntries {
			return nil, nil, corrupt("more than %d entries", ceir.MaxCapsuleEntries)
		}
		name := strings.TrimSuffix(hdr.Name, "/")
		if name == "" || strings.HasPrefix(name, "/") || strings.Contains(name, "\\") {
			return nil, nil, corrupt("unsafe entry name %q", hdr.Name)
		}
		if err := ceir.ValidRelPath(name); err != nil {
			return nil, nil, corrupt("entry name %q: %v", hdr.Name, err)
		}
		if strings.Count(name, "/") >= ceir.MaxCapsuleDepth {
			return nil, nil, corrupt("entry %q exceeds depth %d", name, ceir.MaxCapsuleDepth)
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			continue
		case tar.TypeReg:
			if _, dup := files[name]; dup {
				return nil, nil, corrupt("duplicate entry %q", name)
			}
			if hdr.Size < 0 || expanded+hdr.Size > ceir.MaxCapsuleExpand {
				return nil, nil, corrupt("expanded size exceeds %d", ceir.MaxCapsuleExpand)
			}
			data := make([]byte, 0, min64(hdr.Size, 1<<20))
			buf := make([]byte, 64<<10)
			var got int64
			for {
				n, rerr := tr.Read(buf)
				if n > 0 {
					got += int64(n)
					if got > hdr.Size {
						return nil, nil, corrupt("entry %q larger than declared", name)
					}
					expanded += int64(n)
					if expanded > ceir.MaxCapsuleExpand {
						return nil, nil, corrupt("expanded size exceeds %d", ceir.MaxCapsuleExpand)
					}
					if expanded > info.Size()*ceir.MaxCompressRatio {
						return nil, nil, corrupt("compression ratio exceeds %d:1", ceir.MaxCompressRatio)
					}
					data = append(data, buf[:n]...)
				}
				if rerr == io.EOF {
					break
				}
				if rerr != nil {
					return nil, nil, corrupt("read %q: %v", name, rerr)
				}
			}
			files[name] = data
		default:
			return nil, nil, corrupt("entry %q has unsupported type %d (symlink/hardlink/device rejected)", hdr.Name, hdr.Typeflag)
		}
	}

	manifestBytes, ok := files["manifest.json"]
	if !ok {
		return nil, nil, corrupt("manifest.json missing")
	}
	m, err := parseManifest(manifestBytes)
	if err != nil {
		return nil, nil, err
	}
	return m, files, nil
}

// VerifyStructure checks the manifest against the actual files: exact
// entry set, sizes, digests, checksums file, and the two-phase self digest.
func VerifyStructure(m *Manifest, files map[string][]byte) error {
	// Self digest: recompute with blank field.
	phase1, err := canon.MarshalCanonical(m.value(""))
	if err != nil {
		return err
	}
	if canon.SHA256Hex(phase1) != m.SelfDigest {
		return corrupt("manifest self digest mismatch")
	}

	expected := map[string]ManifestEntry{}
	for _, e := range m.Entries {
		expected[e.Path] = e
	}
	for path, data := range files {
		if path == "manifest.json" || path == "meta/checksums.sha256" {
			continue
		}
		e, ok := expected[path]
		if !ok {
			return corrupt("file %q not listed in manifest", path)
		}
		if int64(len(data)) != e.Size {
			return corrupt("file %q size %d != manifest %d", path, len(data), e.Size)
		}
		if canon.SHA256Hex(data) != e.SHA256 {
			return corrupt("file %q digest mismatch", path)
		}
	}
	for path := range expected {
		if _, ok := files[path]; !ok {
			return corrupt("manifest entry %q missing from archive", path)
		}
	}

	sums, ok := files["meta/checksums.sha256"]
	if !ok {
		return corrupt("meta/checksums.sha256 missing")
	}
	manifestBytes := files["manifest.json"]
	wantLines := map[string]string{"manifest.json": canon.SHA256Hex(manifestBytes)}
	for _, e := range m.Entries {
		wantLines[e.Path] = e.SHA256
	}
	gotLines := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(sums)), "\n") {
		parts := strings.SplitN(line, "  ", 2)
		if len(parts) != 2 {
			return corrupt("checksums line malformed: %q", line)
		}
		gotLines[parts[1]] = parts[0]
	}
	if len(gotLines) != len(wantLines) {
		return corrupt("checksums cover %d paths, manifest implies %d", len(gotLines), len(wantLines))
	}
	for p, d := range wantLines {
		if gotLines[p] != d {
			return corrupt("checksum mismatch for %q", p)
		}
	}
	return nil
}

func parseManifest(data []byte) (*Manifest, error) {
	val, err := canon.DecodeStrict(data, canon.ContractLimits())
	if err != nil {
		return nil, corrupt("manifest: %v", err)
	}
	obj, _ := val.(*canon.Object)
	m := &Manifest{}
	str := func(k string) string {
		if v, ok := obj.Get(k); ok {
			if s, ok := v.(string); ok {
				return s
			}
		}
		return ""
	}
	m.SchemaVersion = str("schema_version")
	if m.SchemaVersion != ceir.CapsuleSchemaCurrent && m.SchemaVersion != ceir.CapsuleSchemaPrevious {
		return nil, &UnsupportedVersionError{Version: m.SchemaVersion}
	}
	m.ContractID = str("contract_id")
	m.ChangeID = str("change_id")
	m.GraphDigest = str("graph_digest")
	m.SourceDigest = str("source_digest")
	m.ArtifactSubject = str("artifact_subject")
	m.CreatedAt = str("created_at")
	m.SelfDigest = str("self_digest")
	if v, ok := obj.Get("release_pass"); ok {
		if b, ok := v.(bool); ok {
			m.ReleasePass = b
		}
	}
	if v, ok := obj.Get("tool"); ok {
		if to, ok := v.(*canon.Object); ok {
			if n, ok := to.Get("name"); ok {
				m.ToolName, _ = n.(string)
			}
			if n, ok := to.Get("version"); ok {
				m.ToolVersion, _ = n.(string)
			}
		}
	}
	if v, ok := obj.Get("entries"); ok {
		arr, ok := v.([]canon.Value)
		if !ok {
			return nil, corrupt("manifest entries not an array")
		}
		for i, item := range arr {
			eo, ok := item.(*canon.Object)
			if !ok {
				return nil, corrupt("manifest entry %d not an object", i)
			}
			var e ManifestEntry
			if s, ok := eo.Get("path"); ok {
				e.Path, _ = s.(string)
			}
			if s, ok := eo.Get("media_type"); ok {
				e.MediaType, _ = s.(string)
			}
			if s, ok := eo.Get("sha256"); ok {
				e.SHA256, _ = s.(string)
			}
			if s, ok := eo.Get("size"); ok {
				if n, ok := s.(interface{ Int64() (int64, error) }); ok {
					e.Size, _ = n.Int64()
				}
			}
			if err := ceir.ValidRelPath(e.Path); err != nil {
				return nil, corrupt("manifest entry path %q: %v", e.Path, err)
			}
			if !ceir.ValidHexDigest(e.SHA256) {
				return nil, corrupt("manifest entry %q digest malformed", e.Path)
			}
			m.Entries = append(m.Entries, e)
		}
	}
	return m, nil
}

// UnsupportedVersionError maps to exit 6.
type UnsupportedVersionError struct{ Version string }

func (e *UnsupportedVersionError) Error() string {
	return fmt.Sprintf("unsupported capsule schema_version %q", e.Version)
}

func min64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}
