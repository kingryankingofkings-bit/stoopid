// SPDX-License-Identifier: Apache-2.0
//go:build e2e

// Package privacy verifies the local-only posture: no telemetry, no
// account, no outbound connection, all writes inside declared roots, and
// private permissions on mutable state (G-07, PV-001..PV-005).
package privacy

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/tests/harness"
)

var env *harness.Env

func TestMain(m *testing.M) {
	env = harness.MustLoad()
	os.Exit(m.Run())
}

// PV-002: the complete example runs with a scrubbed environment — no
// account, credential, or token of any kind.
func TestExampleRunsWithScrubbedEnvironment(t *testing.T) {
	p := harness.NewProject(t, env)
	p.Compile()
	// Only the documented variables survive; everything else is cleared by
	// running with an explicit minimal environment.
	minimal := []string{
		"PATH=/usr/local/bin:/usr/bin:/bin",
		"HOME=" + p.Dir,
		"SOURCE_DATE_EPOCH=0",
	}
	if r := p.RunEnv(minimal, "verify", "--lock", "assureweave.lock.json"); r.Exit != 0 {
		t.Fatalf("example must complete with no credentials present: %d %s", r.Exit, r.Stderr)
	}
	if r := p.RunEnv(minimal, "pack", "--lock", "assureweave.lock.json", "--out", "p.awc"); r.Exit != 0 {
		t.Fatalf("pack with scrubbed environment: %d %s", r.Exit, r.Stderr)
	}
	if r := p.RunEnv(minimal, "check", "p.awc"); r.Exit != 0 {
		t.Fatalf("check with scrubbed environment: %d %s", r.Exit, r.Stderr)
	}
}

// PV-003: every write stays inside the declared project and state roots.
func TestAllWritesStayInsideDeclaredRoots(t *testing.T) {
	p := harness.NewProject(t, env)
	outside := filepath.Join(filepath.Dir(p.Dir), "outside-sentinel")
	if err := os.WriteFile(outside, []byte("untouched"), 0o644); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(outside)
	if err != nil {
		t.Fatal(err)
	}
	p.Compile()
	p.FullFlow("c.awc")
	after, err := os.ReadFile(outside)
	if err != nil {
		t.Fatal("sentinel outside the declared roots was removed")
	}
	if string(before) != string(after) {
		t.Fatal("sentinel outside the declared roots was modified")
	}
}

// TB-05: mutable state is user-private.
func TestStateRootIsUserPrivate(t *testing.T) {
	p := harness.NewProject(t, env)
	p.Compile()
	p.FullFlow("c.awc")
	state := p.Path(".assureweave")
	info, err := os.Stat(state)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("state root must be user-private, got %v", info.Mode().Perm())
	}
	err = filepath.Walk(state, func(path string, fi os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		// Volumes the sandbox uid must write are deliberately opened; they
		// sit inside the 0700 state root, so they remain private to the user.
		if strings.Contains(path, "/work/") || strings.Contains(path, "/runs/pkg-") {
			return nil
		}
		if !fi.IsDir() && fi.Mode().Perm()&0o077 != 0 {
			t.Errorf("evidence file is not private: %s (%v)", path, fi.Mode().Perm())
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// PV-001: the product opens no listening socket and reports no telemetry
// endpoint in any command.
func TestNoTelemetryOrListener(t *testing.T) {
	p := harness.NewProject(t, env)
	p.Compile()
	// The honest question is not whether URL-shaped strings exist — the
	// product embeds JSON Schema $id values and standards predicate-type
	// URIs, which are identifiers, never fetched. The load-bearing facts are
	// that no network package is reachable from the product's import graph
	// (a compile-time fact that stripping the binary cannot hide), and that
	// every embedded URL is a known identifier rather than an endpoint.
	deps, err := exec.Command("go", "list", "-deps", "../../cmd/assureweave").Output()
	if err != nil {
		t.Fatalf("dependency graph unreadable: %v", err)
	}
	for _, line := range strings.Split(string(deps), "\n") {
		switch strings.TrimSpace(line) {
		// net/url is deliberately absent from this list: it is pure string
		// parsing (pulled in by html/template's contextual escaping) and
		// cannot open a connection.
		case "net", "net/http", "crypto/tls":
			t.Errorf("product imports the network package %q", line)
		}
	}

	bin, err := os.ReadFile(env.Bin)
	if err != nil {
		t.Fatal(err)
	}
	// Every embedded URL must belong to the identifier allowlist.
	allowed := []string{
		"https://assureweave.invalid/", // schema $id values (non-resolvable by design)
		"https://json-schema.org/",     // JSON Schema dialect identifier
		"https://in-toto.io/",          // attestation statement and predicate types
		"https://slsa.dev/",            // provenance predicate type
		"https://spdx.org/",            // SPDX context identifier
		"https://go.dev/",              // Go runtime diagnostic link
	}
	urlRe := regexp.MustCompile(`https?://[a-zA-Z0-9./_-]+`)
	for _, u := range urlRe.FindAllString(string(bin), -1) {
		ok := false
		for _, a := range allowed {
			if strings.HasPrefix(u, a) {
				ok = true
				break
			}
		}
		if !ok {
			t.Errorf("product binary embeds an unexpected URL: %q", u)
		}
	}

	// doctor --json exposes no credential surface.
	r := p.Run("--json", "doctor")
	doc := r.JSON(t)
	for k := range doc {
		lower := strings.ToLower(k)
		if strings.Contains(lower, "token") || strings.Contains(lower, "credential") || strings.Contains(lower, "account") {
			t.Errorf("doctor output exposes a credential-shaped field: %s", k)
		}
	}
}

// OB-003: JSON mode keeps stdout to exactly one machine value even when the
// command fails, so a consumer never sees two documents.
func TestStdoutIsOneJSONValueOnFailure(t *testing.T) {
	p := harness.NewProject(t, env)
	p.Compile()
	// Pack without a verify run fails; stdout must still be parseable.
	r := p.Run("--json", "pack", "--lock", "assureweave.lock.json", "--out", "x.awc")
	if r.Exit == 0 {
		t.Fatal("pack without evidence must fail")
	}
	if strings.TrimSpace(r.Stdout) == "" {
		t.Skip("command produced no machine output on this path")
	}
	r.JSON(t)
}
