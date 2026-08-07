// SPDX-License-Identifier: Apache-2.0
package policy

import (
	"testing"
	"time"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/fixture"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/graph"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/oracle"
)

func testPlan(t *testing.T) *graph.Plan {
	t.Helper()
	c, err := ceir.ParseContract(fixture.Marshal(fixture.BaseContract("")))
	if err != nil {
		t.Fatal(err)
	}
	p, err := graph.Compile(c)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func passEvidence(p *graph.Plan, obligationID, subject string) *Evidence {
	ob := p.Contract.ObligationByID(obligationID)
	return &Evidence{
		SchemaVersion: "1.0", ID: "EV-" + obligationID, ObligationID: obligationID,
		State: ceir.StatePass, EvidenceType: ob.ExpectedEvidenceType,
		StartedAt: "2026-08-07T00:00:00Z", EndedAt: "2026-08-07T00:00:01Z",
		SourceDigest: "src", GraphDigest: p.GraphDigest, ImageDigest: p.Contract.Runner.ImageDigest,
		ArtifactSubject: subject,
	}
}

func identity(p *graph.Plan, subject string) Identity {
	return Identity{SourceDigest: "src", GraphDigest: p.GraphDigest, ImageDigest: p.Contract.Runner.ImageDigest, ArtifactSubject: subject, At: mustTime("2026-08-07T00:10:00Z")}
}

func mustTime(s string) time.Time {
	tm, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return tm
}

func fullEvidence(p *graph.Plan, subject string) map[string]*Evidence {
	m := map[string]*Evidence{}
	for _, ob := range p.Contract.Obligations {
		sub := ""
		if ob.ArtifactStage == ceir.StagePackage {
			sub = subject
		}
		m[ob.ID] = passEvidence(p, ob.ID, sub)
	}
	return m
}

func TestReleasePassHappyPath(t *testing.T) {
	p := testPlan(t)
	v := Evaluate(p, fullEvidence(p, "artifactdigest"), identity(p, "artifactdigest"))
	if !v.ReleasePass {
		t.Fatalf("want release pass, failures: %+v", v.CriticalFailures)
	}
	if v.Counts[ceir.StatePass] != 4 {
		t.Fatalf("counts: %+v", v.Counts)
	}
}

func TestDecisionTableEveryNonPassStateBlocks(t *testing.T) {
	p := testPlan(t)
	for _, state := range []string{ceir.StateFail, ceir.StateSkipped, ceir.StateStale, ceir.StateInvalid, ceir.StateContradictory, ceir.StateError} {
		ev := fullEvidence(p, "a")
		ev["OB-TRANSFORM"].State = state
		v := Evaluate(p, ev, identity(p, "a"))
		if v.ReleasePass {
			t.Errorf("state %s must block release", state)
		}
		if v.Counts[state] != 1 {
			t.Errorf("state %s not counted: %+v", state, v.Counts)
		}
	}
	// Missing record.
	ev := fullEvidence(p, "a")
	delete(ev, "OB-TRANSFORM")
	v := Evaluate(p, ev, identity(p, "a"))
	if v.ReleasePass || v.Counts[ceir.StateMissing] != 1 {
		t.Fatalf("missing must block: %+v", v.Counts)
	}
}

func TestTypeCoercionRefused(t *testing.T) {
	p := testPlan(t)
	ev := fullEvidence(p, "a")
	ev["OB-TRANSFORM"].EvidenceType = ceir.EvSARIF // wrong type, still "pass"
	v := Evaluate(p, ev, identity(p, "a"))
	if v.ReleasePass {
		t.Fatal("wrong evidence type must not satisfy obligation")
	}
	found := false
	for _, f := range v.CriticalFailures {
		if f.ObligationID == "OB-TRANSFORM" && f.State == ceir.StateInvalid {
			found = true
		}
	}
	if !found {
		t.Fatalf("want invalid state for type confusion: %+v", v.CriticalFailures)
	}
}

func TestAblationCanNeverSatisfy(t *testing.T) {
	p := testPlan(t)
	ev := fullEvidence(p, "a")
	ev["OB-TRANSFORM"].EvidenceType = ceir.EvAblation
	v := Evaluate(p, ev, identity(p, "a"))
	if v.ReleasePass {
		t.Fatal("ablation evidence must never satisfy an obligation")
	}
}

func TestStaleness(t *testing.T) {
	p := testPlan(t)

	ev := fullEvidence(p, "a")
	ev["OB-TRANSFORM"].SourceDigest = "olddigest"
	if v := Evaluate(p, ev, identity(p, "a")); v.ReleasePass || v.Counts[ceir.StateStale] != 1 {
		t.Fatal("source drift must be stale")
	}

	ev = fullEvidence(p, "a")
	ev["OB-TRANSFORM"].GraphDigest = "oldgraph"
	if v := Evaluate(p, ev, identity(p, "a")); v.ReleasePass {
		t.Fatal("graph drift must be stale")
	}

	// Artifact substitution: package evidence bound to old artifact.
	ev = fullEvidence(p, "a")
	if v := Evaluate(p, ev, identity(p, "DIFFERENT")); v.ReleasePass {
		t.Fatal("artifact substitution must be stale")
	}

	// Age-based staleness.
	p2 := testPlan(t)
	p2.Contract.ObligationByID("OB-TRANSFORM").Freshness.MaxAgeSeconds = 60
	ev = fullEvidence(p2, "a")
	id := identity(p2, "a")
	id.At = mustTime("2026-08-07T02:00:00Z")
	if v := Evaluate(p2, ev, id); v.ReleasePass {
		t.Fatal("aged-out evidence must be stale")
	}
}

func TestNoncriticalCannotOverrideCritical(t *testing.T) {
	p := testPlan(t)
	// Make OB-NETDENY noncritical in claim terms: keep evidence failing on
	// the critical transform; extra noncritical passes must not rescue it.
	ev := fullEvidence(p, "a")
	ev["OB-TRANSFORM"].State = ceir.StateFail
	v := Evaluate(p, ev, identity(p, "a"))
	if v.ReleasePass {
		t.Fatal("critical failure with other passes must still block")
	}
	if len(v.CriticalFailures) == 0 {
		t.Fatal("critical failure must be listed individually")
	}
}

func TestNoArtifactNoRelease(t *testing.T) {
	p := testPlan(t)
	v := Evaluate(p, fullEvidence(p, ""), Identity{SourceDigest: "src", GraphDigest: p.GraphDigest, ImageDigest: p.Contract.Runner.ImageDigest, At: mustTime("2026-08-07T00:10:00Z")})
	if v.ReleasePass {
		t.Fatal("release without artifact subject must fail")
	}
}

func TestContradictionMarking(t *testing.T) {
	a := &Evidence{ID: "EV-A", ObligationID: "OB-X", State: ceir.StatePass, SourceDigest: "s", GraphDigest: "g", InputDigest: "i"}
	b := &Evidence{ID: "EV-B", ObligationID: "OB-X", State: ceir.StateFail, SourceDigest: "s", GraphDigest: "g", InputDigest: "i"}
	c := &Evidence{ID: "EV-C", ObligationID: "OB-Y", State: ceir.StatePass, SourceDigest: "s", GraphDigest: "g", InputDigest: "i"}
	MarkContradictions([]*Evidence{a, b, c})
	if len(a.Contradicts) != 1 || a.Contradicts[0] != "EV-B" {
		t.Fatalf("a.Contradicts = %v", a.Contradicts)
	}
	if len(b.Contradicts) != 1 || b.Contradicts[0] != "EV-A" {
		t.Fatalf("b.Contradicts = %v", b.Contradicts)
	}
	if len(c.Contradicts) != 0 {
		t.Fatalf("c must be unaffected: %v", c.Contradicts)
	}
}

func TestDeriveState(t *testing.T) {
	cases := []struct {
		obs  oracle.Observation
		res  oracle.Result
		want string
	}{
		{oracle.Observation{StartErr: true}, oracle.Result{}, ceir.StateError},
		{oracle.Observation{Executed: true, TimedOut: true}, oracle.Result{}, ceir.StateError},
		{oracle.Observation{Executed: true}, oracle.Result{Invalid: true}, ceir.StateInvalid},
		{oracle.Observation{Executed: true}, oracle.Result{Pass: true}, ceir.StatePass},
		{oracle.Observation{Executed: true}, oracle.Result{}, ceir.StateFail},
	}
	for i, c := range cases {
		if got := DeriveState(&c.obs, c.res); got != c.want {
			t.Errorf("case %d: got %s want %s", i, got, c.want)
		}
	}
}
