// SPDX-License-Identifier: Apache-2.0
package oci

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Engine abstracts the container engine so the runner can be tested with a
// fake and so outage behavior is injectable.
type Engine interface {
	// Run executes a container to completion (or kill on ctx cancel).
	Run(ctx context.Context, args RunArgs) (RunOutcome, error)
	// Load imports an OCI layout tar and returns the engine image ID.
	Load(ctx context.Context, layoutTarPath string) (string, error)
	// ResolveImage returns the engine image ID for a reference.
	ResolveImage(ctx context.Context, ref string) (string, error)
	// Info returns engine version information.
	Info(ctx context.Context) (string, error)
}

// Mount is one bind or tmpfs mount.
type Mount struct {
	Type     string // "bind" | "tmpfs"
	Source   string // host path (bind)
	Target   string // container path
	ReadOnly bool
	SizeB    int64 // tmpfs size
}

// RunArgs is a complete constrained container invocation.
type RunArgs struct {
	Image       string // pinned digest or engine image ID
	Argv        []string
	Env         map[string]string
	CPUs        int64
	MemoryBytes int64
	Pids        int64
	Mounts      []Mount
	WorkDir     string
	Name        string
	Stdout      io.Writer
	Stderr      io.Writer
}

// RunOutcome is the raw engine observation.
type RunOutcome struct {
	ExitCode int64
	Killed   bool // terminated by us (ctx cancel)
}

// StartError marks an infrastructure failure before or around child start
// (engine unreachable, image missing). It is retryable per RL-007 only
// because no child observable side effect can exist yet.
type StartError struct{ Msg string }

func (e *StartError) Error() string { return "engine start error: " + e.Msg }

// DockerEngine shells out to the docker CLI. The command line is always
// constructed as argv — never shell-concatenated (SC-01).
type DockerEngine struct {
	Binary string // "docker"
}

func NewDockerEngine() *DockerEngine { return &DockerEngine{Binary: "docker"} }

// Run maps RunArgs onto the mandated isolation flags (12-technical-
// architecture.md "Isolation and sandbox command"). No flag is optional.
func (d *DockerEngine) Run(ctx context.Context, a RunArgs) (RunOutcome, error) {
	args := []string{
		"run", "--rm",
		"--name", a.Name,
		"--network=none",
		"--user=65532:65532",
		"--cap-drop=ALL",
		"--security-opt=no-new-privileges",
		"--read-only",
		fmt.Sprintf("--pids-limit=%d", a.Pids),
		fmt.Sprintf("--memory=%d", a.MemoryBytes),
		fmt.Sprintf("--cpus=%d", a.CPUs),
	}
	for _, m := range a.Mounts {
		switch m.Type {
		case "bind":
			// Resolve to an absolute path here, at the boundary to the engine.
			// A relative src is accepted by some engine versions and rejected
			// by others: it ran locally on Docker 29.3.1 and failed on CI with
			// Docker 28.0.4 ("invalid mount path"), so whether the product
			// worked depended on the reviewer's Docker build. The daemon also
			// resolves paths in its own namespace, not the client's, so a
			// relative src is ambiguous even where it is accepted.
			src, err := filepath.Abs(m.Source)
			if err != nil {
				return RunOutcome{}, fmt.Errorf("resolve bind source %q: %w", m.Source, err)
			}
			spec := fmt.Sprintf("type=bind,src=%s,dst=%s", src, m.Target)
			if m.ReadOnly {
				spec += ",readonly"
			}
			args = append(args, "--mount", spec)
		case "tmpfs":
			args = append(args, "--mount", fmt.Sprintf("type=tmpfs,dst=%s,tmpfs-size=%d", m.Target, m.SizeB))
		}
	}
	for k, v := range a.Env {
		args = append(args, "--env", k+"="+v)
	}
	if a.WorkDir != "" {
		args = append(args, "--workdir", a.WorkDir)
	}
	args = append(args, a.Image)
	args = append(args, a.Argv...)

	cmd := exec.Command(d.Binary, args...)
	cmd.Stdout = a.Stdout
	var errBuf bytes.Buffer
	cmd.Stderr = io.MultiWriter(a.Stderr, &limitedBuffer{buf: &errBuf, max: 8192})
	if err := cmd.Start(); err != nil {
		return RunOutcome{}, &StartError{Msg: err.Error()}
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	select {
	case <-ctx.Done():
		// Kill the whole container (process tree containment, RL-004).
		killCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = exec.CommandContext(killCtx, d.Binary, "kill", a.Name).Run()
		select {
		case <-done:
		case <-time.After(15 * time.Second):
			_ = cmd.Process.Kill()
			<-done
		}
		return RunOutcome{ExitCode: 137, Killed: true}, nil
	case err := <-done:
		if err == nil {
			return RunOutcome{ExitCode: 0}, nil
		}
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			code := int64(ee.ExitCode())
			// Docker reserves 125 (daemon error), 126 (not executable),
			// 127 (not found). 125 with connectivity text is a start error.
			if code == 125 {
				msg := errBuf.String()
				return RunOutcome{}, &StartError{Msg: strings.TrimSpace(msg)}
			}
			return RunOutcome{ExitCode: code}, nil
		}
		return RunOutcome{}, &StartError{Msg: err.Error()}
	}
}

func (d *DockerEngine) Load(ctx context.Context, layoutTarPath string) (string, error) {
	out, err := exec.CommandContext(ctx, d.Binary, "load", "-i", layoutTarPath).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("docker load: %v: %s", err, out)
	}
	// Output: "Loaded image: <ref>" — resolve the ref to an ID.
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if after, found := strings.CutPrefix(line, "Loaded image: "); found {
			return d.ResolveImage(ctx, after)
		}
		if after, found := strings.CutPrefix(line, "Loaded image ID: "); found {
			return strings.TrimSpace(after), nil
		}
	}
	return "", fmt.Errorf("docker load output unrecognized: %s", out)
}

func (d *DockerEngine) ResolveImage(ctx context.Context, ref string) (string, error) {
	// `docker image inspect <tag>` is unreliable for tag references under
	// the containerd image store (observed on 29.3.1: tag listed but
	// "No such image"); the listing path resolves tags correctly, so use it
	// first and fall back to inspect for sha256: IDs.
	out, err := exec.CommandContext(ctx, d.Binary, "images", ref, "--no-trunc", "--format", "{{.ID}}").Output()
	if err == nil {
		for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "sha256:") {
				return line, nil
			}
		}
	}
	out, err = exec.CommandContext(ctx, d.Binary, "image", "inspect", "--format", "{{.Id}}", ref).Output()
	if err != nil {
		return "", &StartError{Msg: fmt.Sprintf("image %q not resolvable", ref)}
	}
	id := strings.TrimSpace(string(out))
	if id == "" {
		return "", &StartError{Msg: fmt.Sprintf("image %q not resolvable", ref)}
	}
	return id, nil
}

func (d *DockerEngine) Info(ctx context.Context) (string, error) {
	out, err := exec.CommandContext(ctx, d.Binary, "info", "--format", "{{.ServerVersion}}").Output()
	if err != nil {
		return "", &StartError{Msg: "engine unreachable"}
	}
	// An exit status of 0 is not evidence that the daemon answered. Docker
	// 28.0.4 with an unreachable daemon prints its diagnostics to stderr,
	// emits an empty ServerVersion, and still exits 0; 29.3.1 exits non-zero
	// for the same condition. Trusting the exit status alone made `doctor`
	// report DOC-ENGINE as reachable with an empty version string against a
	// socket that does not exist -- a false pass in the one command whose
	// entire job is to tell the user what is missing.
	v := strings.TrimSpace(string(out))
	if v == "" {
		return "", &StartError{Msg: "engine unreachable: no server version reported"}
	}
	return v, nil
}

type limitedBuffer struct {
	buf *bytes.Buffer
	max int
}

func (l *limitedBuffer) Write(p []byte) (int, error) {
	if l.buf.Len() < l.max {
		room := l.max - l.buf.Len()
		if room > len(p) {
			room = len(p)
		}
		l.buf.Write(p[:room])
	}
	return len(p), nil
}
