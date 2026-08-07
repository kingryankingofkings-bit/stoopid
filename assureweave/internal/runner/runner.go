// SPDX-License-Identifier: Apache-2.0
// Package runner executes compiled obligations in the constrained local OCI
// container (M-05): direct argv, no shell, network denied, nonroot, caps
// dropped, read-only source, resource and output limits, timeout
// process-tree kill, and the narrow two-retry engine-start policy (RL-007).
// There is no host execution fallback.
//
// Writable mounts: the /work tmpfs is size-bounded (Command.TmpfsBytes); the
// /out and /state bind mounts are not disk-quota'd, so a pinned image can fill
// the host filesystem there. A produced artifact is size-checked at collection
// (MaxArtifactBytes), but the raw mount is not, which is a documented
// limitation rather than an enforced bound.
package runner

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/oci"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/oracle"
)

// startRetryDelays are the only permitted automatic retries: engine start
// failures before a child exists, at fixed deterministic delays.
var startRetryDelays = []time.Duration{100 * time.Millisecond, 500 * time.Millisecond}

// interruptedBySignal marks an obligation whose child was terminated by an
// operator signal cancelling the parent context (not a timeout).
const interruptedBySignal = "interrupted by operator signal"

// Sleep is swapped in tests for a virtual clock.
var Sleep = time.Sleep

// Spec is everything needed to run one obligation.
type Spec struct {
	Obligation *ceir.Obligation
	Image      string // pinned engine image ID (sha256:...)
	SourceDir  string // validated absolute host path, mounted ro at /src
	InputsDir  string // optional host dir mounted ro at /in (per-dependency subdirs)
	OutputsDir string // host dir mounted rw at /out (fresh, bounded)
	PackageDir string // optional extracted package dir mounted ro at /pkg
	StateDir   string // optional recovery state dir mounted rw at /state
	RunName    string // unique container name
	WorkPath   string // host scratch for stream capture
}

// boundedFile captures a stream to disk up to max bytes and flags overflow.
type boundedFile struct {
	f         *os.File
	remaining int64
	Truncated bool
}

func newBoundedFile(path string, max int64) (*boundedFile, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	return &boundedFile{f: f, remaining: max}, nil
}

func (b *boundedFile) Write(p []byte) (int, error) {
	if b.remaining <= 0 {
		b.Truncated = true
		return len(p), nil // swallow: the process keeps running, capture stops
	}
	n := int64(len(p))
	if n > b.remaining {
		_, _ = b.f.Write(p[:b.remaining])
		b.remaining = 0
		b.Truncated = true
		return len(p), nil
	}
	_, _ = b.f.Write(p)
	b.remaining -= n
	return len(p), nil
}

func (b *boundedFile) Close() error { return b.f.Close() }

// Execute runs one obligation command in the constrained container and
// returns the bounded observation. Timeout kills the container; an engine
// start failure is retried at most twice, then surfaces as StartErr.
func Execute(ctx context.Context, eng oci.Engine, spec Spec) (*oracle.Observation, error) {
	ob := spec.Obligation
	obs := &oracle.Observation{ObligationID: ob.ID}

	stdoutPath := filepath.Join(spec.WorkPath, "stdout")
	stderrPath := filepath.Join(spec.WorkPath, "stderr")
	if err := os.MkdirAll(spec.WorkPath, 0o700); err != nil {
		return nil, err
	}

	mounts := []oci.Mount{
		{Type: "bind", Source: spec.SourceDir, Target: "/src", ReadOnly: true},
		{Type: "tmpfs", Target: "/work", SizeB: ob.Command.TmpfsBytes},
	}
	if spec.InputsDir != "" {
		mounts = append(mounts, oci.Mount{Type: "bind", Source: spec.InputsDir, Target: "/in", ReadOnly: true})
	}
	if spec.OutputsDir != "" {
		mounts = append(mounts, oci.Mount{Type: "bind", Source: spec.OutputsDir, Target: "/out"})
	}
	if spec.PackageDir != "" {
		mounts = append(mounts, oci.Mount{Type: "bind", Source: spec.PackageDir, Target: "/pkg", ReadOnly: true})
	}
	if spec.StateDir != "" {
		mounts = append(mounts, oci.Mount{Type: "bind", Source: spec.StateDir, Target: "/state"})
	}

	env := map[string]string{}
	for k, v := range ob.Command.Env {
		env[k] = v
	}

	timeout := time.Duration(ob.Command.TimeoutSeconds) * time.Second
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	start := time.Now()
	var outcome oci.RunOutcome
	var runErr error
	for attempt := 0; ; attempt++ {
		stdout, err := newBoundedFile(stdoutPath, ob.Command.MaxOutputBytes)
		if err != nil {
			return nil, err
		}
		stderr, err := newBoundedFile(stderrPath, ob.Command.MaxOutputBytes)
		if err != nil {
			_ = stdout.Close()
			return nil, err
		}
		outcome, runErr = eng.Run(runCtx, oci.RunArgs{
			Image:       spec.Image,
			Argv:        ob.Command.Argv,
			Env:         env,
			CPUs:        ob.Command.CPUs,
			MemoryBytes: ob.Command.MemoryBytes,
			Pids:        ob.Command.Pids,
			Mounts:      mounts,
			WorkDir:     "/work",
			Name:        fmt.Sprintf("%s-a%d", spec.RunName, attempt),
			Stdout:      stdout,
			Stderr:      stderr,
		})
		obs.StdoutTruncated = stdout.Truncated
		obs.StderrTruncated = stderr.Truncated
		_ = stdout.Close()
		_ = stderr.Close()

		var se *oci.StartError
		if errors.As(runErr, &se) && attempt < len(startRetryDelays) {
			Sleep(startRetryDelays[attempt])
			continue
		}
		break
	}
	obs.DurationMS = time.Since(start).Milliseconds()
	obs.StdoutPath = stdoutPath
	obs.StderrPath = stderrPath
	obs.OutputsDir = spec.OutputsDir
	obs.PackageDir = spec.PackageDir

	var se *oci.StartError
	switch {
	case errors.As(runErr, &se):
		obs.StartErr = true
		obs.InfraMsg = se.Msg
	case runErr != nil:
		obs.StartErr = true
		obs.InfraMsg = runErr.Error()
	case outcome.Killed && runCtx.Err() != nil && ctx.Err() == nil:
		obs.Executed = true
		obs.TimedOut = true
		obs.ExitCode = outcome.ExitCode
	case outcome.Killed:
		// Parent context canceled (SIGINT/SIGTERM): infrastructure error.
		obs.Executed = true
		obs.TimedOut = false
		obs.StartErr = true
		obs.InfraMsg = interruptedBySignal
		obs.ExitCode = outcome.ExitCode
	default:
		obs.Executed = true
		obs.ExitCode = outcome.ExitCode
	}
	return obs, nil
}

// PrepareWritableDir creates a fresh directory writable by the container's
// nonroot uid. The parent run directory is user-private (0700), so opening
// this leaf to the sandbox uid does not expose it to other users.
func PrepareWritableDir(path string) error {
	if err := os.RemoveAll(path); err != nil {
		return err
	}
	if err := os.MkdirAll(path, 0o777); err != nil {
		return err
	}
	return os.Chmod(path, 0o777)
}

// SanitizeName produces a safe container name fragment.
func SanitizeName(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	out := b.String()
	if len(out) > 60 {
		// Plain truncation collides: entity IDs may be up to 64 bytes
		// (MaxEntityIDBytes), so two ids sharing a 60-char prefix would map to
		// the same container --name, and the second concurrent run would fail
		// with a docker name conflict (exit 125). Keep a prefix and append a
		// short digest of the full input so distinct ids stay distinct.
		sum := sha256.Sum256([]byte(s))
		out = out[:51] + "-" + hex.EncodeToString(sum[:])[:8]
	}
	return out
}
