// SPDX-License-Identifier: Apache-2.0
// Package fstree computes deterministic Merkle-style digests over file trees.
// The digest covers entry type, safe relative path, and content SHA-256 of
// regular files, in lexicographic path order. Symlinks, devices, sockets and
// FIFOs are rejected: they never enter an identity (SR-005, TB-04).
package fstree

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Entry is one digested tree member.
type Entry struct {
	Path   string `json:"path"` // slash-separated relative path
	Type   string `json:"type"` // "f" or "d"
	SHA256 string `json:"sha256,omitempty"`
	Size   int64  `json:"size"`
}

// Digest walks root and returns the tree digest plus the entry list.
// exclude contains slash-relative path prefixes to skip entirely.
func Digest(root string, exclude []string) (string, []Entry, error) {
	var entries []Entry
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, rerr := filepath.Rel(root, p)
		if rerr != nil {
			return rerr
		}
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		for _, ex := range exclude {
			if rel == ex || strings.HasPrefix(rel, ex+"/") {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
		}
		info, ierr := d.Info()
		if ierr != nil {
			return ierr
		}
		switch {
		case info.Mode().IsDir():
			entries = append(entries, Entry{Path: rel, Type: "d"})
		case info.Mode().IsRegular():
			sum, size, herr := hashFile(p)
			if herr != nil {
				return herr
			}
			entries = append(entries, Entry{Path: rel, Type: "f", SHA256: sum, Size: size})
		default:
			return fmt.Errorf("unsupported file type %s at %s (symlink/device/socket/fifo are rejected)", info.Mode().Type(), rel)
		}
		return nil
	})
	if err != nil {
		return "", nil, err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Path < entries[j].Path })
	h := sha256.New()
	for _, e := range entries {
		_, _ = fmt.Fprintf(h, "%s %s %s\n", e.Type, e.Path, e.SHA256)
	}
	return hex.EncodeToString(h.Sum(nil)), entries, nil
}

func hashFile(p string) (string, int64, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", 0, err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

// HashFile returns the lowercase hex SHA-256 and size of one file.
func HashFile(p string) (string, int64, error) { return hashFile(p) }
