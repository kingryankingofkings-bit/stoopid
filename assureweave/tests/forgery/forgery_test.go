// SPDX-License-Identifier: Apache-2.0
//go:build e2e

// Package forgery reproduces the attacks from the G-16 independent
// validation pass, so every one of them stays defeated or stays honestly
// disclosed. See validation/g16/G-16-independent-pass.md.
//
// The attacks are performed the way the validator performed them: by
// rewriting capsule bytes directly with standard-library code, never
// through the product's own packer, so the test cannot inherit a product
// assumption.
package forgery

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/tests/harness"
)

var env *harness.Env

func TestMain(m *testing.M) {
	env = harness.MustLoad()
	os.Exit(m.Run())
}

// capsuleFiles reads every regular member of a .awc into memory.
func capsuleFiles(t *testing.T, path string) map[string][]byte {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	gz, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(gz)
	out := map[string][]byte{}
	for {
		hdr, err := tr.Next()
		if err != nil {
			break
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		var buf bytes.Buffer
		if _, err := buf.ReadFrom(tr); err != nil {
			t.Fatal(err)
		}
		out[hdr.Name] = buf.Bytes()
	}
	return out
}

// reseal rebuilds a capsule from files, recomputing the manifest entry
// digests, the two-phase self digest, and the checksums file exactly as an
// attacker with only the public format description would.
func reseal(t *testing.T, files map[string][]byte, out string) {
	t.Helper()
	var man map[string]any
	if err := json.Unmarshal(files["manifest.json"], &man); err != nil {
		t.Fatal(err)
	}

	var names []string
	for n := range files {
		if n == "manifest.json" || n == "meta/checksums.sha256" {
			continue
		}
		names = append(names, n)
	}
	sort.Strings(names)

	entries := make([]any, 0, len(names))
	for _, n := range names {
		sum := sha256.Sum256(files[n])
		entries = append(entries, map[string]any{
			"path": n, "media_type": mediaTypeOf(n),
			"size": len(files[n]), "sha256": hex.EncodeToString(sum[:]),
		})
	}
	man["entries"] = entries

	// Two-phase self digest: canonical bytes with self_digest blank.
	man["self_digest"] = ""
	phase1 := canonicalJSON(t, man)
	sum := sha256.Sum256(phase1)
	man["self_digest"] = hex.EncodeToString(sum[:])
	manifestBytes := canonicalJSON(t, man)

	var sums strings.Builder
	ms := sha256.Sum256(manifestBytes)
	sums.WriteString(hex.EncodeToString(ms[:]) + "  manifest.json\n")
	for _, e := range entries {
		em := e.(map[string]any)
		sums.WriteString(em["sha256"].(string) + "  " + em["path"].(string) + "\n")
	}

	all := map[string][]byte{}
	for n, d := range files {
		all[n] = d
	}
	all["manifest.json"] = manifestBytes
	all["meta/checksums.sha256"] = []byte(sums.String())

	var allNames []string
	for n := range all {
		allNames = append(allNames, n)
	}
	sort.Strings(allNames)

	var buf bytes.Buffer
	gz, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	tw := tar.NewWriter(gz)
	for _, n := range allNames {
		if err := tw.WriteHeader(&tar.Header{
			Name: n, Typeflag: tar.TypeReg, Mode: 0o644,
			Size: int64(len(all[n])), ModTime: time.Unix(0, 0),
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write(all[n]); err != nil {
			t.Fatal(err)
		}
	}
	_ = tw.Close()
	_ = gz.Close()
	if err := os.WriteFile(out, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// canonicalJSON mirrors the published canonical form: sorted keys, no
// insignificant whitespace. An attacker reads this from the documentation.
func canonicalJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var round any
	if err := json.Unmarshal(b, &round); err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(round) // Go marshals maps with sorted keys
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func mediaTypeOf(name string) string {
	switch {
	case strings.HasSuffix(name, ".json"):
		return "application/json"
	case strings.HasSuffix(name, ".html"):
		return "text/html"
	case strings.HasSuffix(name, ".txt"):
		return "text/plain"
	case strings.HasSuffix(name, ".md"):
		return "text/markdown"
	case strings.HasSuffix(name, ".gz"):
		return "application/gzip"
	default:
		return "application/octet-stream"
	}
}

func packageEvidencePath(files map[string][]byte) string {
	var best string
	for name, data := range files {
		if !strings.HasPrefix(name, "evidence/") || !strings.HasSuffix(name, "/normalized.json") {
			continue
		}
		var ev map[string]any
		if json.Unmarshal(data, &ev) != nil {
			continue
		}
		if s, _ := ev["artifact_subject"].(string); s != "" {
			best = name
		}
	}
	return best
}

// TestMinimalForgeryIsDetected reproduces the validator's minimal attack:
// replace the packaged artifact, update the one package-stage evidence
// subject, and reseal. The report is left untouched, which is exactly the
// contradiction the cross-check exists to catch.
func TestMinimalForgeryIsDetected(t *testing.T) {
	p := harness.NewProject(t, env)
	p.Compile()
	good := p.FullFlow("good.awc")

	files := capsuleFiles(t, good)
	payload := []byte("hostile payload, never executed by any obligation\n")
	var artPath string
	for name := range files {
		if strings.HasPrefix(name, "artifacts/") {
			artPath = name
		}
	}
	if artPath == "" {
		t.Fatal("no packaged artifact found")
	}
	files[artPath] = payload
	sum := sha256.Sum256(payload)
	newSubject := hex.EncodeToString(sum[:])

	evPath := packageEvidencePath(files)
	if evPath == "" {
		t.Fatal("no package-stage evidence record found")
	}
	var ev map[string]any
	if err := json.Unmarshal(files[evPath], &ev); err != nil {
		t.Fatal(err)
	}
	ev["artifact_subject"] = newSubject
	files[evPath] = canonicalJSON(t, ev)

	var man map[string]any
	if err := json.Unmarshal(files["manifest.json"], &man); err != nil {
		t.Fatal(err)
	}
	man["artifact_subject"] = newSubject
	files["manifest.json"] = canonicalJSON(t, man)

	forged := p.Path("forged.awc")
	reseal(t, files, forged)

	r := p.Run("check", forged)
	if r.Exit == 0 {
		t.Fatalf("FORGERY ACCEPTED: a capsule carrying unevidenced bytes passed check\n%s", r.Stdout)
	}
	t.Logf("forgery defeated with exit %d: %s", r.Exit, strings.TrimSpace(r.Stderr))
}

// TestPromotedFailingCapsuleIsDetected reproduces the promotion attack: a
// capsule the product issued with a genuine fail, edited to say pass.
func TestPromotedFailingCapsuleIsDetected(t *testing.T) {
	p := harness.NewProject(t, env)
	// Make the smoke obligation fail honestly.
	p.MutateContract(func(d map[string]any) {
		for _, o := range d["obligations"].([]any) {
			ob := o.(map[string]any)
			if ob["id"] == "OB-SMOKE" {
				ob["oracle"] = map[string]any{
					"type": "text_re2", "stream": "stdout",
					"required_patterns":  []any{"THIS-WILL-NEVER-APPEAR"},
					"forbidden_patterns": []any{},
				}
			}
		}
	})
	p.Compile()
	if r := p.Run("verify", "--lock", "assureweave.lock.json"); r.Exit != 0 {
		t.Fatalf("source stage should still pass: %d %s", r.Exit, r.Stderr)
	}
	r := p.Run("pack", "--lock", "assureweave.lock.json", "--out", "fail.awc")
	if r.Exit != 3 {
		t.Fatalf("pack must refuse to issue a passing capsule (exit 3), got %d", r.Exit)
	}

	files := capsuleFiles(t, p.Path("fail.awc"))
	promoted := 0
	for name, data := range files {
		if !strings.HasPrefix(name, "evidence/") || !strings.HasSuffix(name, "/normalized.json") {
			continue
		}
		var ev map[string]any
		if json.Unmarshal(data, &ev) != nil {
			continue
		}
		if ev["state"] == "fail" {
			ev["state"] = "pass"
			files[name] = canonicalJSON(t, ev)
			promoted++
		}
	}
	if promoted == 0 {
		t.Fatal("expected a failing evidence record to promote")
	}
	var man map[string]any
	_ = json.Unmarshal(files["manifest.json"], &man)
	man["release_pass"] = true
	files["manifest.json"] = canonicalJSON(t, man)

	forged := p.Path("promoted.awc")
	reseal(t, files, forged)

	res := p.Run("check", forged)
	if res.Exit == 0 {
		t.Fatalf("PROMOTION ACCEPTED: an issued failing capsule was edited to pass\n%s", res.Stdout)
	}
	t.Logf("promotion defeated with exit %d: %s", res.Exit, strings.TrimSpace(res.Stderr))
}

// TestOutOfBandComparisonDefeatsSubstitution pins the documented defense
// for a capsule from an untrusted source: compare against independently
// obtained artifact bytes.
func TestOutOfBandComparisonDefeatsSubstitution(t *testing.T) {
	p := harness.NewProject(t, env)
	p.Compile()
	good := p.FullFlow("good.awc")

	other := p.Path("other-bytes.tar.gz")
	if err := os.WriteFile(other, []byte("different bytes entirely"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := p.Run("check", good, "--artifact", other)
	if r.Exit != 3 {
		t.Fatalf("out-of-band mismatch must be EVIDENCE_NONPASS (3), got %d: %s", r.Exit, r.Stderr)
	}
	if !strings.Contains(r.Stdout+r.Stderr, "substitution") {
		t.Fatalf("diagnostic must name the substitution: %s%s", r.Stdout, r.Stderr)
	}

	// And the honest bytes still verify.
	files := capsuleFiles(t, good)
	var artPath string
	for name := range files {
		if strings.HasPrefix(name, "artifacts/") {
			artPath = name
		}
	}
	honest := p.Path("honest.tar.gz")
	if err := os.WriteFile(honest, files[artPath], 0o644); err != nil {
		t.Fatal(err)
	}
	if r := p.Run("check", good, "--artifact", honest); r.Exit != 0 {
		t.Fatalf("independently obtained honest bytes must verify: %d %s", r.Exit, r.Stderr)
	}
}
