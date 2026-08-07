// SPDX-License-Identifier: Apache-2.0
package oci

import (
	"os"
	"path/filepath"
	"testing"
)

// TestImageLayoutDeterministic checks that building the runner image layout
// from identical inputs yields identical config/manifest/layout digests.
func TestImageLayoutDeterministic(t *testing.T) {
	dir := t.TempDir()
	awtool := filepath.Join(dir, "awtool")
	if err := os.WriteFile(awtool, []byte("#!fake static binary bytes\x00\x01\x02"), 0o755); err != nil {
		t.Fatal(err)
	}
	r1, err := BuildRunnerImageLayout(awtool, filepath.Join(dir, "a.tar"), "assureweave-runner:test")
	if err != nil {
		t.Fatal(err)
	}
	r2, err := BuildRunnerImageLayout(awtool, filepath.Join(dir, "b.tar"), "assureweave-runner:test")
	if err != nil {
		t.Fatal(err)
	}
	if r1.ConfigDigest != r2.ConfigDigest {
		t.Errorf("config digest not deterministic: %s vs %s", r1.ConfigDigest, r2.ConfigDigest)
	}
	if r1.ManifestDigest != r2.ManifestDigest {
		t.Errorf("manifest digest not deterministic")
	}
	if r1.LayoutSHA256 != r2.LayoutSHA256 {
		t.Errorf("layout bytes not deterministic")
	}
	// Different awtool bytes must change the identity.
	awtool2 := filepath.Join(dir, "awtool2")
	_ = os.WriteFile(awtool2, []byte("different"), 0o755)
	r3, err := BuildRunnerImageLayout(awtool2, filepath.Join(dir, "c.tar"), "assureweave-runner:test")
	if err != nil {
		t.Fatal(err)
	}
	if r3.ConfigDigest == r1.ConfigDigest {
		t.Error("different binary must change config digest")
	}
}
