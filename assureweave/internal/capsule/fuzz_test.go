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
	f.Fuzz(func(t *testing.T, data []byte) {
		fp := filepath.Join(t.TempDir(), "fuzz.awc")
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
