// SPDX-License-Identifier: Apache-2.0
package policy

import (
	"testing"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/fixture"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/graph"
)

// TestReleaseRequiresBoundArtifactEvenWithoutCriticalFailures pins the
// conjunction in the release rule: an absent artifact subject blocks release
// on its own, independently of whether any critical obligation failed.
func TestReleaseRequiresBoundArtifactEvenWithoutCriticalFailures(t *testing.T) {
	// A plan whose claims are all noncritical still cannot release without a
	// bound artifact: there is nothing for the evidence to be about.
	d := fixture.BaseContract("")
	for _, c := range d["claims"].([]any) {
		c.(fixture.Doc)["criticality"] = "noncritical"
	}
	for _, o := range d["obligations"].([]any) {
		o.(fixture.Doc)["criticality"] = "noncritical"
	}
	c, err := ceir.ParseContract(fixture.Marshal(d))
	if err != nil {
		t.Fatal(err)
	}
	p, err := graph.Compile(c)
	if err != nil {
		t.Fatal(err)
	}
	ev := map[string]*Evidence{}
	for _, ob := range p.Contract.Obligations {
		ev[ob.ID] = passEvidence(p, ob.ID, "")
	}
	v := Evaluate(p, ev, Identity{
		SourceDigest: "src", GraphDigest: p.GraphDigest,
		ImageDigest: p.Contract.Runner.ImageDigest,
		At:          mustTime("2026-08-07T00:10:00Z"),
	})
	if len(v.CriticalFailures) != 0 {
		t.Fatalf("precondition: expected no critical failures, got %+v", v.CriticalFailures)
	}
	if v.ReleasePass {
		t.Fatal("release must not pass without a bound artifact subject, even with zero critical failures")
	}
}

// TestRunnerImageDriftIsStale pins the image-identity clause: evidence
// produced by a different runner image cannot satisfy the obligation.
func TestRunnerImageDriftIsStale(t *testing.T) {
	p := testPlan(t)
	ev := fullEvidence(p, "a")
	ev["OB-TRANSFORM"].ImageDigest = "sha256:" + "b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0"
	v := Evaluate(p, ev, identity(p, "a"))
	if v.ReleasePass {
		t.Fatal("evidence from a different runner image must not satisfy the obligation")
	}
	found := false
	for _, f := range v.CriticalFailures {
		if f.ObligationID == "OB-TRANSFORM" && f.State == ceir.StateStale {
			found = true
		}
	}
	if !found {
		t.Fatalf("want stale for image drift, got %+v", v.CriticalFailures)
	}
}

// TestPackageEvidenceWithoutSubjectIsInvalid separates the two package-stage
// binding failures: evidence that carries no subject at all is invalid,
// while evidence bound to a different subject is stale.
func TestPackageEvidenceWithoutSubjectIsInvalid(t *testing.T) {
	p := testPlan(t)
	ev := fullEvidence(p, "artifact")
	ev["OB-SMOKE"].ArtifactSubject = ""
	v := Evaluate(p, ev, identity(p, "artifact"))
	if v.ReleasePass {
		t.Fatal("package evidence without a subject must not pass")
	}
	if v.Counts[ceir.StateInvalid] != 1 {
		t.Fatalf("want invalid for subject-less package evidence, counts=%v", v.Counts)
	}

	// And the current-artifact-absent case is stale, not invalid.
	ev2 := fullEvidence(p, "artifact")
	v2 := Evaluate(p, ev2, Identity{
		SourceDigest: "src", GraphDigest: p.GraphDigest,
		ImageDigest: p.Contract.Runner.ImageDigest, ArtifactSubject: "",
		At: mustTime("2026-08-07T00:10:00Z"),
	})
	if v2.Counts[ceir.StateStale] != 1 {
		t.Fatalf("want stale when no artifact is bound, counts=%v", v2.Counts)
	}
}

// TestNormalizedClockNeedsNormalizedInstant pins the clock-domain guard: a
// normalized record evaluated without a normalized instant is invalid, never
// silently fresh.
func TestNormalizedClockNeedsNormalizedInstant(t *testing.T) {
	p := testPlan(t)
	p.Contract.ObligationByID("OB-TRANSFORM").Freshness.MaxAgeSeconds = 3600
	ev := fullEvidence(p, "a")
	ev["OB-TRANSFORM"].Clock = ClockNormalized
	id := identity(p, "a")
	id.NormalizedAt = mustTime("2026-08-07T00:00:00Z")
	if v := Evaluate(p, ev, id); !v.ReleasePass {
		t.Fatalf("normalized evidence within its window must pass: %+v", v.CriticalFailures)
	}
	id.NormalizedAt = mustTime("0001-01-01T00:00:00Z")
	v := Evaluate(p, ev, Identity{
		SourceDigest: id.SourceDigest, GraphDigest: id.GraphDigest,
		ImageDigest: id.ImageDigest, ArtifactSubject: id.ArtifactSubject, At: id.At,
	})
	if v.ReleasePass {
		t.Fatal("normalized evidence with no normalized instant must not pass")
	}
}
