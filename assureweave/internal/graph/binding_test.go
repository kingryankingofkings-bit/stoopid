// SPDX-License-Identifier: Apache-2.0
package graph_test

import (
	"testing"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/fixture"
)

// TestSmokeObligationMustBePackageStage pins the artifact-binding edge rule:
// an artifact's smoke obligation that runs at source stage cannot establish
// anything about the packaged bytes and must be rejected.
func TestSmokeObligationMustBePackageStage(t *testing.T) {
	d := fixture.BaseContract("")
	ob := fixture.Obligation(d, "OB-SMOKE")
	ob["artifact_stage"] = "source"
	ob["type"] = "behavior"
	assertDiag(t, d, "ILLEGAL_EDGE")
}

// TestBuildObligationMustBeSourceStage pins the complementary rule: the
// build obligation produces the artifact and therefore precedes packaging.
func TestBuildObligationMustBeSourceStage(t *testing.T) {
	d := fixture.BaseContract("")
	ob := fixture.Obligation(d, "OB-PACKAGE")
	ob["artifact_stage"] = "package"
	assertDiag(t, d, "ILLEGAL_EDGE")
}

// TestBuildObligationMustProduceItsArtifact pins the producer edge.
func TestBuildObligationMustProduceItsArtifact(t *testing.T) {
	d := fixture.BaseContract("")
	fixture.Obligation(d, "OB-PACKAGE")["produces_artifact"] = ""
	assertDiag(t, d, "ILLEGAL_EDGE")
}

// TestBuildObligationMustHaveBuildType pins the type of the producing node.
func TestBuildObligationMustHaveBuildType(t *testing.T) {
	d := fixture.BaseContract("")
	fixture.Obligation(d, "OB-PACKAGE")["type"] = "behavior"
	assertDiag(t, d, "ILLEGAL_EDGE")
}

// TestPrimaryArtifactMustBeDeclared pins the primary-artifact reference.
func TestPrimaryArtifactMustBeDeclared(t *testing.T) {
	d := fixture.BaseContract("")
	d["artifact_plan"].(fixture.Doc)["primary"] = "APP-OTHER"
	assertDiag(t, d, "DANGLING_REFERENCE")
}
