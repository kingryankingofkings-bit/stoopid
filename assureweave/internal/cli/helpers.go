// SPDX-License-Identifier: Apache-2.0
package cli

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/adapter/spdx"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/canon"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/capsule"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/schemas"
)

func goVersion() string { return runtime.Version() }

// schemaBytes returns an embedded JSON Schema by name.
func schemaBytes(name string) []byte {
	if b, ok := schemas.Files[name+".json"]; ok {
		return b
	}
	// Missing schema is a build defect; the capsule must still be
	// self-describing, so fail loudly at pack time via empty-entry checks.
	return []byte("{}")
}

// capsuleSBOM emits the SPDX 3.0.1 SBOM for the capsule's own contents.
func capsuleSBOM(entries []capsule.Entry) ([]byte, error) {
	var files []spdx.FileRecord
	for _, e := range entries {
		files = append(files, spdx.FileRecord{
			Path:   e.Path,
			SHA256: canon.SHA256Hex(e.Data),
			Scope:  "runtime",
		})
	}
	return spdx.Generate("assureweave-capsule", Version, "Apache-2.0", "1970-01-01T00:00:00Z", files)
}

// safeExtractTarGz extracts a tar.gz artifact into dir under strict limits:
// no absolute paths, traversal, links, or devices; bounded expansion
// (SR-005 for the packaged artifact surface).
func safeExtractTarGz(data []byte, dir string) error {
	if int64(len(data)) > ceir.MaxArtifactBytes {
		return fmt.Errorf("artifact exceeds %d bytes", ceir.MaxArtifactBytes)
	}
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("gzip: %w", err)
	}
	tr := tar.NewReader(gz)
	var expanded int64
	count := 0
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("tar: %w", err)
		}
		count++
		if count > ceir.MaxCapsuleEntries {
			return fmt.Errorf("more than %d entries", ceir.MaxCapsuleEntries)
		}
		name := strings.TrimSuffix(hdr.Name, "/")
		if name == "" {
			continue
		}
		if err := ceir.ValidRelPath(name); err != nil {
			return fmt.Errorf("entry %q: %w", hdr.Name, err)
		}
		dest := filepath.Join(dir, filepath.FromSlash(name))
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(dest, 0o777); err != nil {
				return err
			}
		case tar.TypeReg:
			expanded += hdr.Size
			if expanded > ceir.MaxCapsuleExpand {
				return fmt.Errorf("expansion exceeds %d bytes", ceir.MaxCapsuleExpand)
			}
			if expanded > int64(len(data))*ceir.MaxCompressRatio {
				return fmt.Errorf("compression ratio exceeds %d:1", ceir.MaxCompressRatio)
			}
			if err := os.MkdirAll(filepath.Dir(dest), 0o777); err != nil {
				return err
			}
			out, err := os.OpenFile(dest, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o666)
			if err != nil {
				return err
			}
			if _, err := io.Copy(out, io.LimitReader(tr, hdr.Size)); err != nil {
				_ = out.Close()
				return err
			}
			_ = out.Close()
		default:
			return fmt.Errorf("entry %q has unsupported type (symlink/hardlink/device rejected)", hdr.Name)
		}
	}
	// Open the extracted tree to the sandbox uid for /pkg mounting.
	return filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return os.Chmod(p, 0o777)
		}
		return os.Chmod(p, 0o666)
	})
}
