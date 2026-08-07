// SPDX-License-Identifier: Apache-2.0
package oci

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// fakeDocker writes an executable stub that behaves like the docker CLI for
// one invocation, and returns an engine bound to it.
func fakeDocker(t *testing.T, script string) *DockerEngine {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "docker")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"+script+"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return &DockerEngine{Binary: bin}
}

// A zero exit status is not evidence that the daemon answered. Docker 28.0.4
// with an unreachable daemon prints its diagnostics to stderr, emits an empty
// ServerVersion and still exits 0, where 29.3.1 exits non-zero for the same
// condition. Reading only the exit status made `doctor` report the engine as
// reachable against a socket that does not exist.
func TestInfoRejectsEmptyVersionOnZeroExit(t *testing.T) {
	eng := fakeDocker(t, "exit 0")
	v, err := eng.Info(context.Background())
	if err == nil {
		t.Fatalf("empty server version must be an error, got version %q", v)
	}
	if v != "" {
		t.Fatalf("no version may be reported when the engine did not answer, got %q", v)
	}
	var se *StartError
	if !errors.As(err, &se) {
		t.Fatalf("want a StartError so callers treat it as infrastructure, got %T", err)
	}
}

// Whitespace-only output is the same condition with a trailing newline.
func TestInfoRejectsWhitespaceOnlyVersion(t *testing.T) {
	eng := fakeDocker(t, `printf '  \n'`)
	if _, err := eng.Info(context.Background()); err == nil {
		t.Fatal("whitespace-only server version must be an error")
	}
}

// A genuine answer still succeeds, trimmed.
func TestInfoAcceptsReportedVersion(t *testing.T) {
	eng := fakeDocker(t, `echo '28.0.4'`)
	v, err := eng.Info(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v != "28.0.4" {
		t.Fatalf("want 28.0.4, got %q", v)
	}
}

// A non-zero exit remains an error, as before.
func TestInfoRejectsNonZeroExit(t *testing.T) {
	eng := fakeDocker(t, "exit 1")
	if _, err := eng.Info(context.Background()); err == nil {
		t.Fatal("a non-zero exit must be an error")
	}
}
