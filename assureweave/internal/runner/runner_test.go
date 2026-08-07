// SPDX-License-Identifier: Apache-2.0
package runner

import (
	"context"
	"testing"
	"time"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/oci"
)

// fakeEngine simulates engine outcomes for retry and mount assertions
// without a real daemon.
type fakeEngine struct {
	startErrCount int // fail with StartError this many times, then succeed
	calls         int
	lastArgs      oci.RunArgs
	exit          int64
}

func (e *fakeEngine) Run(ctx context.Context, a oci.RunArgs) (oci.RunOutcome, error) {
	e.calls++
	e.lastArgs = a
	if e.calls <= e.startErrCount {
		return oci.RunOutcome{}, &oci.StartError{Msg: "engine warming up"}
	}
	return oci.RunOutcome{ExitCode: e.exit}, nil
}
func (e *fakeEngine) Load(ctx context.Context, p string) (string, error)         { return "img", nil }
func (e *fakeEngine) ResolveImage(ctx context.Context, r string) (string, error) { return r, nil }
func (e *fakeEngine) Info(ctx context.Context) (string, error)                   { return "fake", nil }

func probeOb() *ceir.Obligation {
	return &ceir.Obligation{
		ID: "OB-T", Type: ceir.ObBehavior, ArtifactStage: ceir.StageSource,
		Command: ceir.Command{Argv: []string{"/bin/awtool", "version"}, TimeoutSeconds: 10, MaxOutputBytes: 4096, CPUs: 1, MemoryBytes: 1 << 20, Pids: 8, TmpfsBytes: 1 << 16},
		Oracle:  ceir.Oracle{Type: ceir.OracleExitCode, AllowedExitCodes: []int64{0}},
	}
}

func TestStartRetryTwiceThenSucceed(t *testing.T) {
	var slept []time.Duration
	old := Sleep
	Sleep = func(d time.Duration) { slept = append(slept, d) }
	defer func() { Sleep = old }()

	eng := &fakeEngine{startErrCount: 2, exit: 0}
	spec := Spec{Obligation: probeOb(), Image: "img", SourceDir: t.TempDir(), RunName: "r", WorkPath: t.TempDir()}
	obs, err := Execute(context.Background(), eng, spec)
	if err != nil {
		t.Fatal(err)
	}
	if eng.calls != 3 {
		t.Fatalf("want 3 engine calls (2 retries), got %d", eng.calls)
	}
	if len(slept) != 2 || slept[0] != 100*time.Millisecond || slept[1] != 500*time.Millisecond {
		t.Fatalf("retry delays wrong: %v", slept)
	}
	if obs.StartErr {
		t.Fatal("should have succeeded on third attempt")
	}
}

func TestStartRetryExhausted(t *testing.T) {
	old := Sleep
	Sleep = func(d time.Duration) {}
	defer func() { Sleep = old }()

	eng := &fakeEngine{startErrCount: 99, exit: 0}
	spec := Spec{Obligation: probeOb(), Image: "img", SourceDir: t.TempDir(), RunName: "r", WorkPath: t.TempDir()}
	obs, err := Execute(context.Background(), eng, spec)
	if err != nil {
		t.Fatal(err)
	}
	if eng.calls != 3 {
		t.Fatalf("want exactly 3 attempts (initial + 2 retries), got %d", eng.calls)
	}
	if !obs.StartErr {
		t.Fatal("exhausted retries must be a start error")
	}
}

func TestMandatoryIsolationFlags(t *testing.T) {
	eng := &fakeEngine{exit: 0}
	spec := Spec{Obligation: probeOb(), Image: "img@sha", SourceDir: t.TempDir(), RunName: "r", WorkPath: t.TempDir()}
	if _, err := Execute(context.Background(), eng, spec); err != nil {
		t.Fatal(err)
	}
	a := eng.lastArgs
	// The docker adapter builds the flags; the fake receives structured
	// args, so assert the security-relevant ones are set.
	if a.CPUs != 1 || a.MemoryBytes != 1<<20 || a.Pids != 8 {
		t.Fatalf("resource limits not propagated: %+v", a)
	}
	var srcRO, work bool
	for _, m := range a.Mounts {
		if m.Target == "/src" && m.ReadOnly {
			srcRO = true
		}
		if m.Target == "/work" && m.Type == "tmpfs" {
			work = true
		}
	}
	if !srcRO {
		t.Fatal("source mount must be read-only")
	}
	if !work {
		t.Fatal("work must be a bounded tmpfs")
	}
}

func TestObligationCommandsNeverAutoRetry(t *testing.T) {
	// A clean nonzero exit (not a start error) must not retry.
	eng := &fakeEngine{startErrCount: 0, exit: 7}
	spec := Spec{Obligation: probeOb(), Image: "img", SourceDir: t.TempDir(), RunName: "r", WorkPath: t.TempDir()}
	obs, err := Execute(context.Background(), eng, spec)
	if err != nil {
		t.Fatal(err)
	}
	if eng.calls != 1 {
		t.Fatalf("obligation command must run exactly once, got %d calls", eng.calls)
	}
	if obs.ExitCode != 7 {
		t.Fatalf("exit code = %d", obs.ExitCode)
	}
}
