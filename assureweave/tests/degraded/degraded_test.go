// SPDX-License-Identifier: Apache-2.0
//go:build e2e

// Package degraded covers dependency outage and degraded-mode behavior:
// the engine unavailable, a missing image, and an unwritable state root all
// fail closed with no host execution fallback (G-09, RL-005).
package degraded

import (
	"os"
	"strings"
	"testing"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/fixture"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/tests/harness"
)

var env *harness.Env

func TestMain(m *testing.M) {
	env = harness.MustLoad()
	os.Exit(m.Run())
}

// RL-005: an unresolvable runner image is an infrastructure error and the
// product never falls back to executing on the host.
func TestMissingRunnerImageFailsClosed(t *testing.T) {
	p := harness.NewProject(t, env)
	p.MutateContract(func(d fixture.Doc) {
		d["runner"].(fixture.Doc)["image_digest"] = "sha256:" + strings.Repeat("c", 64)
	})
	p.Compile()
	r := p.Run("verify", "--lock", "assureweave.lock.json")
	if r.Exit != 4 {
		t.Fatalf("missing image must be INFRASTRUCTURE_ERROR (4), got %d: %s", r.Exit, r.Stderr)
	}
	if !strings.Contains(r.Stderr, "not loaded in the engine") {
		t.Fatalf("diagnostic must name the missing image: %s", r.Stderr)
	}
	// No evidence may have been produced, and nothing ran on the host.
	if _, err := os.Stat(p.Path(".assureweave/runs")); err == nil {
		entries, _ := os.ReadDir(p.Path(".assureweave/runs"))
		for _, e := range entries {
			evDir := p.Path(".assureweave/runs/" + e.Name() + "/evidence")
			if evs, err := os.ReadDir(evDir); err == nil && len(evs) > 0 {
				t.Fatalf("evidence was produced despite an unavailable engine: %d records", len(evs))
			}
		}
	}
}

// RL-005: an engine that cannot be reached at all is an infrastructure
// error, not a silent pass.
func TestEngineUnreachableFailsClosed(t *testing.T) {
	p := harness.NewProject(t, env)
	p.Compile()
	// Point the engine at a socket that does not exist.
	r := p.RunEnv([]string{"DOCKER_HOST=unix:///nonexistent/docker.sock"},
		"verify", "--lock", "assureweave.lock.json")
	if r.Exit == 0 {
		t.Fatal("an unreachable engine must not yield a passing run")
	}
	if r.Exit != 4 {
		t.Fatalf("want INFRASTRUCTURE_ERROR (4), got %d: %s", r.Exit, r.Stderr)
	}
}

// The doctor command reports missing capabilities rather than guessing.
func TestDoctorReportsMissingEngine(t *testing.T) {
	p := harness.NewProject(t, env)
	r := p.RunEnv([]string{"DOCKER_HOST=unix:///nonexistent/docker.sock"}, "--json", "doctor")
	if r.Exit != 4 {
		t.Fatalf("doctor must fail when a P0 capability is missing, got %d", r.Exit)
	}
	doc := r.JSON(t)
	if doc["all_pass"].(bool) {
		t.Fatal("doctor reported all_pass with an unreachable engine")
	}
	rows := doc["rows"].([]any)
	var engineRow map[string]any
	for _, rv := range rows {
		row := rv.(map[string]any)
		if row["id"] == "DOC-ENGINE" {
			engineRow = row
		}
	}
	if engineRow == nil || engineRow["pass"].(bool) {
		t.Fatalf("engine row must report failure: %+v", engineRow)
	}
	if !strings.Contains(engineRow["remedy"].(string), "no host execution fallback") {
		t.Fatalf("remedy must state there is no host fallback: %v", engineRow["remedy"])
	}
}

// An unusable state root fails before any execution. A plain unwritable
// directory is not a valid probe here because the superuser bypasses mode
// bits; a regular file where a directory must be created is refused by the
// kernel for every user.
func TestUnusableStateRootFailsClosed(t *testing.T) {
	p := harness.NewProject(t, env)
	p.Compile()
	blocker := p.Path("not-a-directory")
	if err := os.WriteFile(blocker, []byte("this is a file"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := p.Run("--state-dir", blocker+"/inner", "verify", "--lock", "assureweave.lock.json")
	if r.Exit == 0 {
		t.Fatal("an unusable state root must not yield a passing run")
	}
	if r.Exit != 4 {
		t.Fatalf("want INFRASTRUCTURE_ERROR (4), got %d: %s", r.Exit, r.Stderr)
	}
}
