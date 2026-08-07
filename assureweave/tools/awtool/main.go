// SPDX-License-Identifier: Apache-2.0
// awtool is the single static binary inside the AssureWeave runner image.
// It provides closed deterministic primitives for obligation commands,
// example projects, recovery fixtures, and adversarial tests. It is part of
// the product source tree, Apache-2.0, with no third-party dependencies.
package main

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/canon"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/fstree"
)

const version = "1.0.0"

// Modes for anything this tool creates inside the sandbox. Deliberately
// permissive, because unlinking a file requires write permission on its
// parent directory rather than on the file: a 0755 directory owned by the
// container's uid 65532 cannot be cleaned up by the host user who owns the
// run workspace, which is how CI failed as uid 1001 while a root developer
// saw nothing. umask(0) in main keeps these requests from being masked back
// down to 0755/0644.
//
// This widens nothing: the run workspace is already 0700 on the host, the
// same rationale openTreeToSandbox states for opening the tree on the way in.
// Retained evidence is copied out separately at 0600 (TB-05).
const (
	sandboxDirMode  = 0o777
	sandboxFileMode = 0o666
)

// Exit codes: 0 ok; 2 usage; 3 operation failed; 12 network unreachable.

func main() {
	// Anything this process creates must stay removable by the host user who
	// owns the run workspace. The container runs as uid 65532 (a mandated
	// isolation flag), so a directory it creates under the default 022 umask
	// is 0755 and owned by 65532 -- and unlinking a file needs write on its
	// parent directory, not on the file. The host user therefore cannot clean
	// up its own run state. Running the suite as root hides this completely;
	// CI caught it as uid 1001.
	//
	// The same reasoning as openTreeToSandbox applies: the run workspace is
	// already 0700 on the host, so widening modes inside it exposes nothing
	// to other host users. Retained evidence is unaffected -- it is copied out
	// with copyDirPrivate at 0600 (TB-05).
	//
	// Permission bits are not part of any tree digest (internal/fstree hashes
	// type, path and content only), so this cannot move a postcondition hash.
	syscall.Umask(0)
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: awtool <command> [args]")
		return 2
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "version":
		fmt.Printf("awtool %s\n", version)
		return 0
	case "echo":
		fmt.Println(strings.Join(rest, " "))
		return 0
	case "exit":
		if len(rest) != 1 {
			return 2
		}
		n, err := strconv.Atoi(rest[0])
		if err != nil {
			return 2
		}
		return n
	case "sleep-ms":
		if len(rest) != 1 {
			return 2
		}
		n, err := strconv.Atoi(rest[0])
		if err != nil {
			return 2
		}
		time.Sleep(time.Duration(n) * time.Millisecond)
		return 0
	case "write":
		if len(rest) != 2 {
			return 2
		}
		if err := os.MkdirAll(filepath.Dir(rest[0]), sandboxDirMode); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 3
		}
		if err := os.WriteFile(rest[0], []byte(rest[1]), sandboxFileMode); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 3
		}
		return 0
	case "cat":
		if len(rest) != 1 {
			return 2
		}
		data, err := os.ReadFile(rest[0])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 3
		}
		_, _ = os.Stdout.Write(data)
		return 0
	case "sha256":
		if len(rest) != 1 {
			return 2
		}
		sum, _, err := fstree.HashFile(rest[0])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 3
		}
		fmt.Println(sum)
		return 0
	case "tree":
		if len(rest) != 1 {
			return 2
		}
		sum, _, err := fstree.Digest(rest[0], nil)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 3
		}
		fmt.Println(sum)
		return 0
	case "jsoncanon":
		return jsonCanon(rest)
	case "jsonget":
		return jsonGet(rest)
	case "pack":
		if len(rest) != 2 {
			return 2
		}
		if err := packDir(rest[0], rest[1]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 3
		}
		return 0
	case "unpack":
		if len(rest) != 2 {
			return 2
		}
		if err := unpackTo(rest[0], rest[1]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 3
		}
		return 0
	case "restore":
		return restore(rest)
	case "revert":
		if len(rest) != 1 {
			return 2
		}
		_ = os.RemoveAll(filepath.Join(filepath.Dir(rest[0]), ".restore-tmp"))
		return 0
	case "corrupt":
		if len(rest) != 1 {
			return 2
		}
		data, err := os.ReadFile(rest[0])
		if err != nil || len(data) == 0 {
			fmt.Fprintln(os.Stderr, "unreadable or empty")
			return 3
		}
		data[0] ^= 0xff
		if err := os.WriteFile(rest[0], data, sandboxFileMode); err != nil {
			return 3
		}
		return 0
	case "netprobe":
		if len(rest) != 1 {
			return 2
		}
		conn, err := net.DialTimeout("tcp", rest[0], 3*time.Second)
		if err != nil {
			fmt.Fprintf(os.Stderr, "unreachable: %v\n", err)
			return 12
		}
		_ = conn.Close()
		fmt.Println("connected")
		return 0
	case "alloc":
		if len(rest) != 1 {
			return 2
		}
		mib, err := strconv.Atoi(rest[0])
		if err != nil {
			return 2
		}
		var chunks [][]byte
		for i := 0; i < mib; i++ {
			chunk := make([]byte, 1<<20)
			for j := 0; j < len(chunk); j += 4096 {
				chunk[j] = byte(i)
			}
			chunks = append(chunks, chunk)
		}
		fmt.Printf("allocated %d MiB\n", len(chunks))
		return 0
	case "spawn":
		if len(rest) != 1 {
			return 2
		}
		n, err := strconv.Atoi(rest[0])
		if err != nil {
			return 2
		}
		var procs []*exec.Cmd
		for i := 0; i < n; i++ {
			c := exec.Command("/proc/self/exe", "sleep-ms", "5000")
			if err := c.Start(); err != nil {
				fmt.Fprintf(os.Stderr, "spawn %d failed: %v\n", i, err)
				return 3
			}
			procs = append(procs, c)
		}
		fmt.Printf("spawned %d\n", len(procs))
		for _, c := range procs {
			_ = c.Wait()
		}
		return 0
	case "flood":
		// Emit unbounded output for the output-cap adversarial test.
		line := strings.Repeat("A", 1024)
		for i := 0; i < 1<<20; i++ {
			fmt.Println(line)
		}
		return 0
	case "writesrc":
		// Attempt to mutate the read-only source mount (must fail).
		if len(rest) != 1 {
			return 2
		}
		if err := os.WriteFile(rest[0], []byte("mutated"), sandboxFileMode); err != nil {
			fmt.Fprintf(os.Stderr, "denied: %v\n", err)
			return 13
		}
		fmt.Println("wrote (SOURCE NOT PROTECTED)")
		return 0
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", cmd)
		return 2
	}
}

func jsonCanon(rest []string) int {
	if len(rest) != 2 {
		return 2
	}
	data, err := os.ReadFile(rest[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 3
	}
	lim := canon.ImportLimits()
	val, err := canon.DecodeStrict(data, lim)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 3
	}
	out, err := canon.Canonicalize(val)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 3
	}
	if err := os.MkdirAll(filepath.Dir(rest[1]), sandboxDirMode); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 3
	}
	if err := os.WriteFile(rest[1], out, sandboxFileMode); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 3
	}
	return 0
}

func jsonGet(rest []string) int {
	if len(rest) != 2 {
		return 2
	}
	data, err := os.ReadFile(rest[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 3
	}
	val, err := canon.DecodeStrict(data, canon.ImportLimits())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 3
	}
	cur := val
	ptr := rest[1]
	if ptr != "" {
		if !strings.HasPrefix(ptr, "/") {
			fmt.Fprintln(os.Stderr, "pointer must start with /")
			return 2
		}
		for _, tok := range strings.Split(ptr[1:], "/") {
			tok = strings.ReplaceAll(strings.ReplaceAll(tok, "~1", "/"), "~0", "~")
			switch node := cur.(type) {
			case *canon.Object:
				v, ok := node.Get(tok)
				if !ok {
					fmt.Fprintf(os.Stderr, "member %q not found\n", tok)
					return 3
				}
				cur = v
			case []canon.Value:
				idx, err := strconv.Atoi(tok)
				if err != nil || idx < 0 || idx >= len(node) {
					fmt.Fprintf(os.Stderr, "index %q out of range\n", tok)
					return 3
				}
				cur = node[idx]
			default:
				fmt.Fprintf(os.Stderr, "cannot descend into %T\n", cur)
				return 3
			}
		}
	}
	out, err := canon.Canonicalize(cur)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 3
	}
	fmt.Println(string(out))
	return 0
}

// packDir writes a deterministic tar.gz of dir: sorted paths, zero
// uid/gid/mtime, fixed modes, no gzip metadata.
func packDir(dir, out string) error {
	_, entries, err := fstree.Digest(dir, nil)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(out), sandboxDirMode); err != nil {
		return err
	}
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	gz, err := gzip.NewWriterLevel(f, gzip.BestCompression)
	if err != nil {
		return err
	}
	tw := tar.NewWriter(gz)
	sort.Slice(entries, func(i, j int) bool { return entries[i].Path < entries[j].Path })
	for _, e := range entries {
		hdr := &tar.Header{
			Name:    e.Path,
			ModTime: time.Unix(0, 0),
			Uname:   "", Gname: "",
		}
		if e.Type == "d" {
			hdr.Typeflag = tar.TypeDir
			hdr.Name += "/"
			hdr.Mode = 0o755
			if err := tw.WriteHeader(hdr); err != nil {
				return err
			}
			continue
		}
		hdr.Typeflag = tar.TypeReg
		hdr.Mode = 0o644
		hdr.Size = e.Size
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(e.Path)))
		if err != nil {
			return err
		}
		if _, err := tw.Write(data); err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return gz.Close()
}

// unpackTo safely extracts a tar.gz: no absolute paths, traversal,
// links, or devices; bounded expansion.
func unpackTo(archive, dir string) error {
	f, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	var total int64
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		name := strings.TrimSuffix(hdr.Name, "/")
		if name == "" || strings.HasPrefix(name, "/") || strings.Contains(name, "..") {
			return fmt.Errorf("unsafe path %q", hdr.Name)
		}
		dest := filepath.Join(dir, filepath.FromSlash(name))
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(dest, sandboxDirMode); err != nil {
				return err
			}
		case tar.TypeReg:
			total += hdr.Size
			if total > 512<<20 {
				return fmt.Errorf("expansion limit exceeded")
			}
			if err := os.MkdirAll(filepath.Dir(dest), sandboxDirMode); err != nil {
				return err
			}
			out, err := os.Create(dest)
			if err != nil {
				return err
			}
			if _, err := io.Copy(out, io.LimitReader(tr, hdr.Size)); err != nil {
				_ = out.Close()
				return err
			}
			_ = out.Close()
		default:
			return fmt.Errorf("unsupported entry type in %q", hdr.Name)
		}
	}
	return nil
}

// restore unpacks backup fully into a staging dir, optionally sleeping to
// widen the interruption window (--slow-ms), then swaps it in atomically.
// A failure or kill before the final swap leaves the target untouched.
func restore(rest []string) int {
	slowMS := 0
	var args []string
	for i := 0; i < len(rest); i++ {
		if rest[i] == "--slow-ms" && i+1 < len(rest) {
			slowMS, _ = strconv.Atoi(rest[i+1])
			i++
			continue
		}
		args = append(args, rest[i])
	}
	if len(args) != 2 {
		return 2
	}
	backup, target := args[0], args[1]
	staging := filepath.Join(filepath.Dir(target), ".restore-tmp")
	_ = os.RemoveAll(staging)
	if err := unpackTo(backup, staging); err != nil {
		fmt.Fprintf(os.Stderr, "restore aborted, target untouched: %v\n", err)
		_ = os.RemoveAll(staging)
		return 3
	}
	if slowMS > 0 {
		time.Sleep(time.Duration(slowMS) * time.Millisecond)
	}
	prev := target + ".prev"
	_ = os.RemoveAll(prev)
	if err := os.Rename(target, prev); err != nil {
		fmt.Fprintln(os.Stderr, err)
		_ = os.RemoveAll(staging)
		return 3
	}
	if err := os.Rename(staging, target); err != nil {
		// Roll the previous state back into place.
		_ = os.Rename(prev, target)
		fmt.Fprintln(os.Stderr, err)
		return 3
	}
	_ = os.RemoveAll(prev)
	return 0
}
