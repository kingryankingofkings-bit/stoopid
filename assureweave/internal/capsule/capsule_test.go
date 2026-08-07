// SPDX-License-Identifier: Apache-2.0
package capsule

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
)

func sampleManifest() Manifest {
	return Manifest{
		SchemaVersion: ceir.CapsuleSchemaCurrent, ContractID: "c", ChangeID: "chg",
		GraphDigest:     "aa",
		SourceDigest:    "bb",
		ArtifactSubject: "cc",
		ReleasePass:     true, ToolName: "assureweave", ToolVersion: "test",
		CreatedAt: "1970-01-01T00:00:00Z",
	}
}

func TestPackDeterministicAndVerify(t *testing.T) {
	entries := []Entry{
		{Path: "reports/result.txt", MediaType: "text/plain", Data: []byte("hello")},
		{Path: "contract/assureweave.json", MediaType: "application/json", Data: []byte(`{"a":1}`)},
	}
	dir := t.TempDir()
	p1 := filepath.Join(dir, "a.awc")
	p2 := filepath.Join(dir, "b.awc")
	if err := Pack(p1, sampleManifest(), entries, time.Unix(0, 0)); err != nil {
		t.Fatal(err)
	}
	// Reverse entry order: bytes must be identical.
	if err := Pack(p2, sampleManifest(), []Entry{entries[1], entries[0]}, time.Unix(0, 0)); err != nil {
		t.Fatal(err)
	}
	b1, _ := os.ReadFile(p1)
	b2, _ := os.ReadFile(p2)
	if !bytes.Equal(b1, b2) {
		t.Fatal("capsule bytes not deterministic under entry reorder")
	}
	m, files, err := Read(p1)
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyStructure(m, files); err != nil {
		t.Fatalf("structure verify: %v", err)
	}
}

func TestManifestTamperDetected(t *testing.T) {
	entries := []Entry{{Path: "x", MediaType: "text/plain", Data: []byte("data")}}
	dir := t.TempDir()
	p := filepath.Join(dir, "c.awc")
	if err := Pack(p, sampleManifest(), entries, time.Unix(0, 0)); err != nil {
		t.Fatal(err)
	}
	m, files, err := Read(p)
	if err != nil {
		t.Fatal(err)
	}
	// Flip a byte in the packaged file; structure verify must fail.
	files["x"] = []byte("dat!")
	if err := VerifyStructure(m, files); err == nil {
		t.Fatal("byte tamper not detected")
	}
}

func TestArchiveBombRejected(t *testing.T) {
	var buf bytes.Buffer
	gz, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	tw := tar.NewWriter(gz)
	// Highly compressible large entry.
	big := bytes.Repeat([]byte("A"), 600<<20)
	_ = tw.WriteHeader(&tar.Header{Name: "manifest.json", Typeflag: tar.TypeReg, Size: int64(len(big)), Mode: 0o644})
	_, _ = tw.Write(big)
	_ = tw.Close()
	_ = gz.Close()
	p := filepath.Join(t.TempDir(), "bomb.awc")
	_ = os.WriteFile(p, buf.Bytes(), 0o644)
	if _, _, err := Read(p); err == nil {
		t.Fatal("decompression bomb not rejected")
	}
}

func TestTraversalAndLinkRejected(t *testing.T) {
	cases := map[string]func(*tar.Writer){
		"traversal": func(tw *tar.Writer) {
			_ = tw.WriteHeader(&tar.Header{Name: "../escape", Typeflag: tar.TypeReg, Size: 1, Mode: 0o644})
			_, _ = tw.Write([]byte("x"))
		},
		"symlink": func(tw *tar.Writer) {
			_ = tw.WriteHeader(&tar.Header{Name: "link", Typeflag: tar.TypeSymlink, Linkname: "/etc/passwd", Mode: 0o644})
		},
		"absolute": func(tw *tar.Writer) {
			_ = tw.WriteHeader(&tar.Header{Name: "/abs", Typeflag: tar.TypeReg, Size: 1, Mode: 0o644})
			_, _ = tw.Write([]byte("x"))
		},
	}
	for name, build := range cases {
		var buf bytes.Buffer
		gz := gzip.NewWriter(&buf)
		tw := tar.NewWriter(gz)
		build(tw)
		_ = tw.Close()
		_ = gz.Close()
		p := filepath.Join(t.TempDir(), name+".awc")
		_ = os.WriteFile(p, buf.Bytes(), 0o644)
		if _, _, err := Read(p); err == nil {
			t.Errorf("%s not rejected", name)
		}
	}
}

func TestDuplicateEntryRejected(t *testing.T) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for i := 0; i < 2; i++ {
		_ = tw.WriteHeader(&tar.Header{Name: "dup", Typeflag: tar.TypeReg, Size: 1, Mode: 0o644})
		_, _ = tw.Write([]byte("x"))
	}
	_ = tw.Close()
	_ = gz.Close()
	p := filepath.Join(t.TempDir(), "dup.awc")
	_ = os.WriteFile(p, buf.Bytes(), 0o644)
	if _, _, err := Read(p); err == nil {
		t.Fatal("duplicate entry not rejected")
	}
}
