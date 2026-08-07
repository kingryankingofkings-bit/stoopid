// SPDX-License-Identifier: Apache-2.0
package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"os"
)

// writeHostileArchive emits an adversarial .awc: traversal, duplicate
// entries, link entries, device nodes, or a decompression bomb. Every
// variant must be refused before extraction (SR-005, TB-04).
func writeHostileArchive(path string, variant int) error {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)

	add := func(hdr *tar.Header, data []byte) error {
		if hdr.Typeflag == tar.TypeReg {
			hdr.Size = int64(len(data))
		}
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		if len(data) > 0 {
			if _, err := tw.Write(data); err != nil {
				return err
			}
		}
		return nil
	}

	switch variant % 5 {
	case 0: // path traversal
		if err := add(&tar.Header{Name: "../../etc/cron.d/pwn", Typeflag: tar.TypeReg, Mode: 0o644}, []byte("* * * * * root id\n")); err != nil {
			return err
		}
	case 1: // absolute path
		if err := add(&tar.Header{Name: "/etc/passwd", Typeflag: tar.TypeReg, Mode: 0o644}, []byte("root::0:0::/:/bin/sh\n")); err != nil {
			return err
		}
	case 2: // symlink escape
		if err := add(&tar.Header{Name: "manifest.json", Typeflag: tar.TypeSymlink, Linkname: "/etc/shadow", Mode: 0o777}, nil); err != nil {
			return err
		}
	case 3: // duplicate entries
		for i := 0; i < 2; i++ {
			if err := add(&tar.Header{Name: "manifest.json", Typeflag: tar.TypeReg, Mode: 0o644}, []byte(fmt.Sprintf(`{"copy":%d}`, i))); err != nil {
				return err
			}
		}
	default: // decompression bomb
		if err := add(&tar.Header{Name: "manifest.json", Typeflag: tar.TypeReg, Mode: 0o644}, bytes.Repeat([]byte("A"), 600<<20)); err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	if err := gz.Close(); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}
