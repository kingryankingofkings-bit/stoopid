// SPDX-License-Identifier: Apache-2.0
package oracle

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/fstree"
)

func obsWithOutputs(t *testing.T, files map[string]string) *Observation {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return &Observation{Executed: true, OutputsDir: dir}
}

func withStdout(t *testing.T, content string) *Observation {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "stdout")
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return &Observation{Executed: true, StdoutPath: p, OutputsDir: dir}
}

func TestExitCodeOracle(t *testing.T) {
	o := ceir.Oracle{Type: ceir.OracleExitCode, AllowedExitCodes: []int64{0, 12}}
	obs := &Observation{Executed: true, ExitCode: 12}
	if r := Evaluate(o, obs); !r.Pass {
		t.Fatalf("want pass: %s", r.Detail)
	}
	obs.ExitCode = 1
	if r := Evaluate(o, obs); r.Pass || r.Invalid {
		t.Fatalf("want clean fail: %+v", r)
	}
}

func TestTruncationInvalidUnlessAllowed(t *testing.T) {
	o := ceir.Oracle{Type: ceir.OracleExitCode, AllowedExitCodes: []int64{0}}
	obs := &Observation{Executed: true, ExitCode: 0, StdoutTruncated: true}
	if r := Evaluate(o, obs); !r.Invalid {
		t.Fatalf("truncation must be invalid: %+v", r)
	}
	o.AllowTruncated = true
	if r := Evaluate(o, obs); !r.Pass {
		t.Fatalf("allowed truncation must pass: %+v", r)
	}
}

func TestFileDigestOracle(t *testing.T) {
	obs := obsWithOutputs(t, map[string]string{"app.json": `{"a":1}`})
	sum, _, _ := fstree.HashFile(filepath.Join(obs.OutputsDir, "app.json"))
	o := ceir.Oracle{Type: ceir.OracleFileDig, Path: "app.json", SHA256AnyOf: []string{sum}}
	if r := Evaluate(o, obs); !r.Pass {
		t.Fatalf("want pass: %s", r.Detail)
	}
	o.SHA256AnyOf = []string{"0000000000000000000000000000000000000000000000000000000000000000"}
	if r := Evaluate(o, obs); r.Pass {
		t.Fatal("want fail on digest mismatch")
	}
	o.Path = "missing.json"
	if r := Evaluate(o, obs); r.Pass || r.Invalid {
		t.Fatalf("missing declared output must be clean fail: %+v", r)
	}
}

func TestTreeDigestOracle(t *testing.T) {
	obs := obsWithOutputs(t, map[string]string{"d/x.txt": "one", "d/y.txt": "two"})
	sum, _, err := fstree.Digest(filepath.Join(obs.OutputsDir, "d"), nil)
	if err != nil {
		t.Fatal(err)
	}
	o := ceir.Oracle{Type: ceir.OracleTreeDig, Path: "d", TreeSHA256: sum}
	if r := Evaluate(o, obs); !r.Pass {
		t.Fatalf("want pass: %s", r.Detail)
	}
	// Undeclared extra path must change the digest and fail.
	_ = os.WriteFile(filepath.Join(obs.OutputsDir, "d", "extra"), []byte("x"), 0o644)
	if r := Evaluate(o, obs); r.Pass {
		t.Fatal("undeclared path must fail tree digest")
	}
}

func TestJSONPointerOracle(t *testing.T) {
	obs := withStdout(t, `{"result":{"count":42,"ok":true,"name":"n"}}`)
	cases := []struct {
		ptr, cmp, val string
		wantPass      bool
	}{
		{"/result/count", "eq", "42", true},
		{"/result/count", "lt", "50", true},
		{"/result/count", "gt", "50", false},
		{"/result/ok", "eq", "true", true},
		{"/result/name", "eq", "n", true},
		{"/result/name", "ne", "m", true},
		{"/result/missing", "eq", "1", false},
	}
	for _, c := range cases {
		o := ceir.Oracle{Type: ceir.OracleJSONPtr, Stream: "stdout", Pointer: c.ptr, Comparator: c.cmp, Value: c.val}
		r := Evaluate(o, obs)
		if r.Pass != c.wantPass {
			t.Errorf("%s %s %s: pass=%v detail=%s", c.ptr, c.cmp, c.val, r.Pass, r.Detail)
		}
	}
	// Malformed JSON is invalid, not fail.
	bad := withStdout(t, `{"a":1,"a":2}`)
	o := ceir.Oracle{Type: ceir.OracleJSONPtr, Stream: "stdout", Pointer: "/a", Comparator: "eq", Value: "1"}
	if r := Evaluate(o, bad); !r.Invalid {
		t.Fatalf("duplicate-key JSON must be invalid: %+v", r)
	}
}

func TestTextRE2Oracle(t *testing.T) {
	obs := withStdout(t, "build ok\nwarnings: 0\n")
	o := ceir.Oracle{Type: ceir.OracleTextRE2, Stream: "stdout", RequiredPatterns: []string{"^build ok$"}, ForbiddenPatterns: []string{"ERROR"}}
	if r := Evaluate(o, obs); !r.Pass {
		t.Fatalf("want pass: %s", r.Detail)
	}
	o.ForbiddenPatterns = []string{"warnings"}
	if r := Evaluate(o, obs); r.Pass {
		t.Fatal("forbidden pattern must fail")
	}
	o = ceir.Oracle{Type: ceir.OracleTextRE2, Stream: "stdout", RequiredPatterns: []string{"("}}
	if r := Evaluate(o, obs); !r.Invalid {
		t.Fatal("non-compiling pattern must be invalid")
	}
}

func TestNumericScaledOracle(t *testing.T) {
	obs := withStdout(t, "12.50")
	o := ceir.Oracle{Type: ceir.OracleNumeric, Stream: "stdout", Comparator: "le", Value: "12.5", Scale: 2}
	if r := Evaluate(o, obs); !r.Pass {
		t.Fatalf("want pass: %s", r.Detail)
	}
	o.Comparator = "lt"
	if r := Evaluate(o, obs); r.Pass {
		t.Fatal("12.50 lt 12.5 must fail")
	}
	bad := withStdout(t, "not-a-number")
	if r := Evaluate(o, bad); !r.Invalid {
		t.Fatal("non-numeric must be invalid")
	}
}

func TestRecoveryOracle(t *testing.T) {
	rt := &ceir.RecoveryTransition{
		ExpectedPostTree: "aa", LastGoodTree: "bb", BudgetMS: 1000,
		FaultPoints:  []ceir.FaultPoint{{ID: "FP-1", Kind: "corrupt_input", Target: "backup"}},
		Compensation: []string{"/bin/awtool", "noop"},
	}
	o := ceir.Oracle{Type: ceir.OracleRecovery, Recovery: rt}
	good := &Observation{Executed: true, Recovery: &RecoveryObservation{Schedules: []ScheduleResult{
		{ID: "NORMAL", ActionExit: 0, PostTree: "aa", DurationMS: 10},
		{ID: "FP-1", ActionExit: 1, LastGoodTree: "bb", CompensationRan: true, CompensationExit: 0, DurationMS: 10},
	}}}
	if r := Evaluate(o, good); !r.Pass {
		t.Fatalf("want pass: %s", r.Detail)
	}
	// Fault corrupting last-good must fail.
	bad := &Observation{Executed: true, Recovery: &RecoveryObservation{Schedules: []ScheduleResult{
		{ID: "NORMAL", ActionExit: 0, PostTree: "aa", DurationMS: 10},
		{ID: "FP-1", ActionExit: 1, LastGoodTree: "CORRUPTED", CompensationRan: true, CompensationExit: 0, DurationMS: 10},
	}}}
	if r := Evaluate(o, bad); r.Pass {
		t.Fatal("last-good corruption must fail")
	}
	// Missing fault schedule is invalid.
	missing := &Observation{Executed: true, Recovery: &RecoveryObservation{Schedules: []ScheduleResult{
		{ID: "NORMAL", ActionExit: 0, PostTree: "aa", DurationMS: 10},
	}}}
	if r := Evaluate(o, missing); !r.Invalid {
		t.Fatal("missing fault schedule must be invalid")
	}
}

func TestPathEscapeRejected(t *testing.T) {
	obs := obsWithOutputs(t, map[string]string{"x": "1"})
	o := ceir.Oracle{Type: ceir.OracleFileDig, Path: "../escape", SHA256AnyOf: []string{"0000000000000000000000000000000000000000000000000000000000000000"}}
	if r := Evaluate(o, obs); !r.Invalid {
		t.Fatalf("traversal must be invalid: %+v", r)
	}
}
