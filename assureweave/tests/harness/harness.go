// SPDX-License-Identifier: Apache-2.0
// Package harness provides the shared e2e driver: a real project on disk
// driven through the real binary against the real container engine.
package harness

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/fixture"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/oci"
)

// Env holds the resolved binary and runner image for a suite.
type Env struct {
	Bin   string
	Image string
}

// Load resolves AW_BIN and AW_IMAGE. A suite that cannot find its inputs
// fails rather than silently passing.
func Load() (*Env, error) {
	bin := os.Getenv("AW_BIN")
	if bin == "" {
		return nil, fmt.Errorf("AW_BIN must point at the built assureweave binary")
	}
	img := os.Getenv("AW_IMAGE")
	if img == "" {
		id, err := oci.NewDockerEngine().ResolveImage(context.Background(), "assureweave-runner:dev")
		if err != nil {
			return nil, fmt.Errorf("runner image not resolvable: %w", err)
		}
		img = id
	}
	return &Env{Bin: bin, Image: img}, nil
}

// MustLoad resolves the environment or aborts the suite.
func MustLoad() *Env {
	e, err := Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "harness:", err)
		os.Exit(2)
	}
	return e
}

// Result is one CLI invocation outcome.
type Result struct {
	Exit   int
	Stdout string
	Stderr string
}

// JSON parses stdout as the single machine JSON value (OB-003).
func (r Result) JSON(t *testing.T) map[string]any {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal([]byte(r.Stdout), &doc); err != nil {
		t.Fatalf("stdout is not one JSON value: %v\n%s", err, r.Stdout)
	}
	return doc
}

// Project is a materialized example project.
type Project struct {
	Dir string
	env *Env
	t   *testing.T
}

// NewProject creates the deterministic example in a fresh directory.
func NewProject(t *testing.T, e *Env) *Project {
	t.Helper()
	p := &Project{Dir: t.TempDir(), env: e, t: t}
	if r := p.Run("init", "--example", "--dir", ".", "--runner-image", e.Image); r.Exit != 0 {
		t.Fatalf("init: exit %d: %s%s", r.Exit, r.Stdout, r.Stderr)
	}
	return p
}

// NewRecoveryProject materializes the recovery fixture project.
func NewRecoveryProject(t *testing.T, e *Env) *Project {
	t.Helper()
	files, err := fixture.RecoveryProject(e.Image)
	if err != nil {
		t.Fatal(err)
	}
	p := &Project{Dir: t.TempDir(), env: e, t: t}
	for rel, data := range files {
		full := filepath.Join(p.Dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

// Run invokes the product binary in the project directory.
func (p *Project) Run(args ...string) Result {
	p.t.Helper()
	return p.RunEnv(nil, args...)
}

// RunEnv invokes the product binary with extra environment entries.
func (p *Project) RunEnv(extra []string, args ...string) Result {
	p.t.Helper()
	cmd := exec.Command(p.env.Bin, args...)
	cmd.Dir = p.Dir
	cmd.Env = append(append(os.Environ(), "SOURCE_DATE_EPOCH=0"), extra...)
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err := cmd.Run()
	exit := 0
	if ee, ok := err.(*exec.ExitError); ok {
		exit = ee.ExitCode()
	} else if err != nil {
		p.t.Fatalf("exec %v: %v", args, err)
	}
	return Result{Exit: exit, Stdout: out.String(), Stderr: errb.String()}
}

// Compile compiles the contract, failing the test on error.
func (p *Project) Compile() {
	p.t.Helper()
	if r := p.Run("compile", "--contract", "assureweave.json", "--out", "assureweave.lock.json"); r.Exit != 0 {
		p.t.Fatalf("compile: exit %d: %s%s", r.Exit, r.Stdout, r.Stderr)
	}
}

// MutateContract edits the contract document in place.
func (p *Project) MutateContract(mutate func(fixture.Doc)) {
	p.t.Helper()
	data, err := os.ReadFile(filepath.Join(p.Dir, "assureweave.json"))
	if err != nil {
		p.t.Fatal(err)
	}
	var doc fixture.Doc
	if err := json.Unmarshal(data, &doc); err != nil {
		p.t.Fatal(err)
	}
	mutate(doc)
	if err := os.WriteFile(filepath.Join(p.Dir, "assureweave.json"), fixture.Marshal(doc), 0o644); err != nil {
		p.t.Fatal(err)
	}
}

// Path resolves a project-relative path.
func (p *Project) Path(rel string) string { return filepath.Join(p.Dir, filepath.FromSlash(rel)) }

// FullFlow runs verify, pack and check, requiring each to succeed.
func (p *Project) FullFlow(capsule string) string {
	p.t.Helper()
	if r := p.Run("verify", "--lock", "assureweave.lock.json"); r.Exit != 0 {
		p.t.Fatalf("verify: exit %d: %s%s", r.Exit, r.Stdout, r.Stderr)
	}
	if r := p.Run("pack", "--lock", "assureweave.lock.json", "--out", capsule); r.Exit != 0 {
		p.t.Fatalf("pack: exit %d: %s%s", r.Exit, r.Stdout, r.Stderr)
	}
	if r := p.Run("check", capsule); r.Exit != 0 {
		p.t.Fatalf("check: exit %d: %s%s", r.Exit, r.Stdout, r.Stderr)
	}
	return p.Path(capsule)
}
