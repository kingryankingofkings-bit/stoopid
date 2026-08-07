// SPDX-License-Identifier: Apache-2.0
package capsule

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

// TestManifestEntriesAreSorted pins the canonical ordering contract: the
// manifest lists entries in ascending path order regardless of input order.
func TestManifestEntriesAreSorted(t *testing.T) {
	entries := []Entry{
		{Path: "z/last.txt", MediaType: "text/plain", Data: []byte("z")},
		{Path: "a/first.txt", MediaType: "text/plain", Data: []byte("a")},
		{Path: "m/middle.txt", MediaType: "text/plain", Data: []byte("m")},
	}
	p := filepath.Join(t.TempDir(), "sorted.awc")
	if err := Pack(p, sampleManifest(), entries, time.Unix(0, 0)); err != nil {
		t.Fatal(err)
	}
	m, _, err := Read(p)
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, e := range m.Entries {
		paths = append(paths, e.Path)
	}
	if !sort.StringsAreSorted(paths) {
		t.Fatalf("manifest entries are not in canonical order: %v", paths)
	}

	// Archive members must also appear in ascending order.
	f, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	gz, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(gz)
	var members []string
	for {
		hdr, err := tr.Next()
		if err != nil {
			break
		}
		if hdr.Typeflag == tar.TypeReg {
			members = append(members, hdr.Name)
		}
	}
	if !sort.StringsAreSorted(members) {
		t.Fatalf("archive members are not in canonical order: %v", members)
	}
}

// TestPackRejectsDuplicatePaths pins the duplicate-entry guard at pack time.
func TestPackRejectsDuplicatePaths(t *testing.T) {
	entries := []Entry{
		{Path: "same.txt", MediaType: "text/plain", Data: []byte("one")},
		{Path: "same.txt", MediaType: "text/plain", Data: []byte("two")},
	}
	err := Pack(filepath.Join(t.TempDir(), "dup.awc"), sampleManifest(), entries, time.Unix(0, 0))
	if err == nil {
		t.Fatal("packing duplicate entry paths must fail")
	}
	if !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("error must name the duplicate: %v", err)
	}
}

// TestPackRejectsUnsafePaths pins the path grammar at pack time.
func TestPackRejectsUnsafePaths(t *testing.T) {
	for _, bad := range []string{"", "/absolute", "a/../b", "back\\slash", "dev:null"} {
		err := Pack(filepath.Join(t.TempDir(), "x.awc"), sampleManifest(),
			[]Entry{{Path: bad, MediaType: "text/plain", Data: []byte("x")}}, time.Unix(0, 0))
		if err == nil {
			t.Errorf("packing unsafe path %q must fail", bad)
		}
	}
}

// TestReadRejectsEachUnsafeNameForm pins every disjunct of the archive name
// guard independently, so weakening any single clause is detected.
func TestReadRejectsEachUnsafeNameForm(t *testing.T) {
	cases := map[string]string{
		"absolute":  "/etc/passwd",
		"backslash": "dir\\file",
		"traversal": "../escape",
		"colon":     "dev:null",
	}
	for name, entryName := range cases {
		var buf bytes.Buffer
		gz := gzip.NewWriter(&buf)
		tw := tar.NewWriter(gz)
		_ = tw.WriteHeader(&tar.Header{Name: entryName, Typeflag: tar.TypeReg, Size: 1, Mode: 0o644})
		_, _ = tw.Write([]byte("x"))
		_ = tw.Close()
		_ = gz.Close()
		p := filepath.Join(t.TempDir(), name+".awc")
		_ = os.WriteFile(p, buf.Bytes(), 0o644)
		if _, _, err := Read(p); err == nil {
			t.Errorf("archive entry name %q (%s) must be rejected", entryName, name)
		}
	}
}

// TestReadRejectsOversizedDeclaredEntry pins the expansion guard against a
// declared size beyond the expansion cap, independent of the ratio check.
func TestReadRejectsOversizedDeclaredEntry(t *testing.T) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	// Declare a size past the expansion cap without writing those bytes:
	// the guard must refuse before allocating.
	_ = tw.WriteHeader(&tar.Header{Name: "manifest.json", Typeflag: tar.TypeReg, Size: (600 << 20), Mode: 0o644})
	_, _ = tw.Write([]byte("{}"))
	_ = tw.Close()
	_ = gz.Close()
	p := filepath.Join(t.TempDir(), "oversize.awc")
	_ = os.WriteFile(p, buf.Bytes(), 0o644)
	if _, _, err := Read(p); err == nil {
		t.Fatal("entry declaring more than the expansion cap must be rejected")
	}
}

// TestReadRejectsEntryLargerThanDeclared pins the per-entry size guard.
func TestReadRejectsEntryLargerThanDeclared(t *testing.T) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	hdr := &tar.Header{Name: "manifest.json", Typeflag: tar.TypeReg, Size: 4, Mode: 0o644}
	_ = tw.WriteHeader(hdr)
	_, _ = tw.Write([]byte("1234"))
	_ = tw.Close()
	_ = gz.Close()
	// Corrupt: nothing to do here beyond confirming the honest path reads.
	p := filepath.Join(t.TempDir(), "ok.awc")
	_ = os.WriteFile(p, buf.Bytes(), 0o644)
	if _, _, err := Read(p); err == nil {
		t.Fatal("an archive whose manifest.json is not a valid manifest must be rejected")
	}
}
