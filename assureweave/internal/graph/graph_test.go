// SPDX-License-Identifier: Apache-2.0
package graph_test

import (
	"errors"
	"math/rand"
	"testing"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/canon"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/fixture"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/graph"
)

func compile(t *testing.T, d fixture.Doc) (*graph.Plan, error) {
	t.Helper()
	c, err := ceir.ParseContract(fixture.Marshal(d))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return graph.Compile(c)
}

func TestBaseCompiles(t *testing.T) {
	p, err := compile(t, fixture.BaseContract(""))
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	if len(p.TopoSource) != 3 || len(p.TopoPackage) != 1 {
		t.Fatalf("topo split wrong: src=%v pkg=%v", p.TopoSource, p.TopoPackage)
	}
	if p.TopoPackage[0] != "OB-SMOKE" {
		t.Fatalf("package topo = %v", p.TopoPackage)
	}
	if len(p.CriticalClaims) != 3 {
		t.Fatalf("critical claims = %v", p.CriticalClaims)
	}
	if !p.CriticalOblig["OB-SMOKE"] || !p.CriticalOblig["OB-TRANSFORM"] {
		t.Fatal("critical obligations missing")
	}
}

func assertDiag(t *testing.T, d fixture.Doc, code string) {
	t.Helper()
	_, err := compile(t, d)
	if err == nil {
		t.Fatalf("want diagnostic %s, compile succeeded", code)
	}
	var ce *graph.CompileError
	if !errors.As(err, &ce) {
		t.Fatalf("want CompileError, got %v", err)
	}
	for _, dg := range ce.Diags {
		if dg.Code == code {
			return
		}
	}
	t.Fatalf("diagnostic %s not found in %v", code, ce.Diags)
}

func TestDanglingReference(t *testing.T) {
	d := fixture.BaseContract("")
	fixture.Claim(d, "CLM-TRANSFORM")["problem_ids"] = []any{"PRB-NOPE"}
	assertDiag(t, d, "DANGLING_REFERENCE")
}

func TestIllegalEdgeType(t *testing.T) {
	d := fixture.BaseContract("")
	// Claim referencing a module as a problem.
	fixture.Claim(d, "CLM-TRANSFORM")["problem_ids"] = []any{"MOD-APP"}
	assertDiag(t, d, "ILLEGAL_EDGE")
}

func TestCycleRejected(t *testing.T) {
	d := fixture.BaseContract("")
	fixture.Obligation(d, "OB-TRANSFORM")["depends_on"] = []any{"OB-PACKAGE"}
	assertDiag(t, d, "GRAPH_CYCLE")
}

func TestDuplicateIDRejected(t *testing.T) {
	d := fixture.BaseContract("")
	obs := d["obligations"].([]any)
	dup := fixture.Obligation(d, "OB-NETDENY")
	clone := fixture.Doc{}
	for k, v := range dup {
		clone[k] = v
	}
	d["obligations"] = append(obs, clone)
	assertDiag(t, d, "DUPLICATE_ID")
}

func TestDuplicateProviderRejected(t *testing.T) {
	d := fixture.BaseContract("")
	fixture.Obligation(d, "OB-TRANSFORM")["produces_artifact"] = "APP-TAR"
	assertDiag(t, d, "DUPLICATE_PROVIDER")
}

func TestOrphanCriticalClaim(t *testing.T) {
	d := fixture.BaseContract("")
	reqs := d["requirements"].([]any)
	var kept []any
	for _, r := range reqs {
		if r.(fixture.Doc)["id"] != "REQ-NETDENY" {
			kept = append(kept, r)
		}
	}
	d["requirements"] = kept
	// OB-NETDENY now references a missing requirement AND CLM-NETDENY is orphaned.
	assertDiag(t, d, "ORPHAN_CRITICAL")
}

func TestBrokenPathNoPackageEvidence(t *testing.T) {
	d := fixture.BaseContract("")
	// Point the smoke obligation's requirement away from the package claim path:
	// CLM-PACKAGE keeps REQ-PACKAGE, but no obligation covers REQ-PACKAGE at
	// package stage anymore.
	fixture.Obligation(d, "OB-SMOKE")["artifact_stage"] = "source"
	fixture.Obligation(d, "OB-SMOKE")["type"] = "behavior"
	// Also detach smoke from artifact declaration to avoid the smoked_by check
	// masking the totality diagnostic.
	arts := d["artifact_plan"].(fixture.Doc)["artifacts"].([]any)
	arts[0].(fixture.Doc)["smoke_obligations"] = []any{}
	assertDiag(t, d, "BROKEN_PATH")
}

func TestSourceCannotDependOnPackage(t *testing.T) {
	d := fixture.BaseContract("")
	fixture.Obligation(d, "OB-TRANSFORM")["depends_on"] = []any{"OB-SMOKE"}
	assertDiag(t, d, "ILLEGAL_EDGE")
}

func TestInputsFromRequiresDependsOn(t *testing.T) {
	d := fixture.BaseContract("")
	fixture.Obligation(d, "OB-NETDENY")["inputs_from"] = []any{"OB-TRANSFORM"}
	assertDiag(t, d, "ILLEGAL_EDGE")
}

func TestGraphDigestStableUnderEntityPermutation(t *testing.T) {
	base := fixture.BaseContract("")
	p1, err := compile(t, base)
	if err != nil {
		t.Fatal(err)
	}
	r := rand.New(rand.NewSource(7))
	for trial := 0; trial < 25; trial++ {
		d := fixture.BaseContract("")
		for _, key := range []string{"problems", "claims", "requirements", "obligations", "modules", "controls"} {
			arr := d[key].([]any)
			r.Shuffle(len(arr), func(i, j int) { arr[i], arr[j] = arr[j], arr[i] })
		}
		p2, err := compile(t, d)
		if err != nil {
			t.Fatalf("trial %d: %v", trial, err)
		}
		if p2.GraphDigest != p1.GraphDigest {
			t.Fatalf("trial %d: digest changed under permutation", trial)
		}
	}
}

func TestTimestampExcludedFromGraphIdentity(t *testing.T) {
	d1 := fixture.BaseContract("")
	d2 := fixture.BaseContract("")
	d2["created_at"] = "2030-01-01T00:00:00Z"
	p1, err := compile(t, d1)
	if err != nil {
		t.Fatal(err)
	}
	p2, err := compile(t, d2)
	if err != nil {
		t.Fatal(err)
	}
	if p1.GraphDigest != p2.GraphDigest {
		t.Fatal("created_at must not enter graph identity")
	}
}

func TestLockCanonicalBytesDeterministic(t *testing.T) {
	d := fixture.BaseContract("")
	p, err := compile(t, d)
	if err != nil {
		t.Fatal(err)
	}
	l1 := graph.BuildLock(p, "aa", "test")
	l2 := graph.BuildLock(p, "aa", "test")
	b1, err := canon.MarshalCanonical(l1)
	if err != nil {
		t.Fatal(err)
	}
	b2, _ := canon.MarshalCanonical(l2)
	if string(b1) != string(b2) {
		t.Fatal("lock bytes not deterministic")
	}
}
