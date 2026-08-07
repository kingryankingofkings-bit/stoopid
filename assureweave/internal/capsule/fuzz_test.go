// SPDX-License-Identifier: Apache-2.0
package capsule

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// FuzzCapsuleRead must never panic, hang, or OOM on arbitrary archive bytes.
func FuzzCapsuleRead(f *testing.F) {
	// Seed with a valid capsule.
	dir := f.TempDir()
	p := filepath.Join(dir, "seed.awc")
	_ = Pack(p, sampleManifest(), []Entry{{Path: "a", MediaType: "text/plain", Data: []byte("x")}}, time.Unix(0, 0))
	if b, err := os.ReadFile(p); err == nil {
		f.Add(b)
	}
	f.Add([]byte("not a gzip"))
	f.Add([]byte{0x1f, 0x8b, 0x08, 0x00})
	// One reusable path per worker process, not a fresh directory per input.
	// t.TempDir() inside the fuzz function created and then cleaned up a
	// directory for every single execution; at the rate CI reached (105,116
	// execs in 30s, roughly 3x this machine) that is thousands of directory
	// operations a second, and the worker became slow enough answering the
	// coordinator that the run ended in "context deadline exceeded" with no
	// reproducer recorded -- a failure of the harness, not a finding.
	//
	// Reuse is safe: Go runs each worker as its own process and executes
	// iterations sequentially within it, so no two writers share this path,
	// and each process gets its own f.TempDir(). Less time in the filesystem
	// also means more of the budget spent in the code actually under test.
	fp := filepath.Join(dir, "fuzz.awc")
	f.Fuzz(func(t *testing.T, data []byte) {
		if err := os.WriteFile(fp, data, 0o644); err != nil {
			t.Skip()
		}
		m, files, err := Read(fp)
		if err != nil {
			return
		}
		// If it read, structure verify must be self-consistent (no panic).
		_ = VerifyStructure(m, files)
	})
}
