// SPDX-License-Identifier: Apache-2.0
package report

import (
	"strings"
	"testing"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/policy"
)

func sampleInput(pass bool) Input {
	v := &policy.Verdict{
		ReleasePass: pass,
		Counts:      map[string]int64{},
		GraphDigest: "graphdigest", SourceDigest: "srcdigest", ArtifactSubject: "artdigest",
		Claims: []policy.ClaimVerdict{{ClaimID: "CLM-A", Critical: true, Pass: pass}},
	}
	for _, s := range ceir.AllStates {
		v.Counts[s] = 0
	}
	v.Counts[ceir.StatePass] = 3
	if !pass {
		v.Counts[ceir.StateFail] = 1
		v.CriticalFailures = []policy.ObligationVerdict{{ObligationID: "OB-X", State: "fail", Reason: "bad", Critical: true}}
	}
	return Input{ToolVersion: "test", ContractID: "c", ChangeID: "chg", Verdict: v, Evidence: map[string]*policy.Evidence{}}
}

func TestThreeFormatsAgree(t *testing.T) {
	in := sampleInput(false)
	jsonB, err := JSON(in)
	if err != nil {
		t.Fatal(err)
	}
	text := Text(in)
	htmlB, err := HTML(in)
	if err != nil {
		t.Fatal(err)
	}
	// Every format must state the verdict and the critical failure.
	for name, body := range map[string]string{"json": string(jsonB), "text": text, "html": string(htmlB)} {
		if !strings.Contains(body, "OB-X") {
			t.Errorf("%s omits the critical failure", name)
		}
	}
	if strings.Contains(text, "RELEASE PASS") {
		t.Error("text must not claim pass on a failing verdict")
	}
}

func TestHTMLEscapesAndNoScript(t *testing.T) {
	in := sampleInput(false)
	in.Verdict.CriticalFailures[0].Reason = `<script>alert(1)</script>`
	htmlB, _ := HTML(in)
	body := string(htmlB)
	if strings.Contains(body, "<script>alert(1)</script>") {
		t.Fatal("HTML did not escape injected markup")
	}
	if strings.Contains(strings.ToLower(body), "http://") || strings.Contains(strings.ToLower(body), "https://") {
		t.Fatal("static report must not embed remote resources")
	}
}

func TestLimitationsAlwaysPresent(t *testing.T) {
	in := sampleInput(true)
	jsonB, _ := JSON(in)
	if !strings.Contains(string(jsonB), "trademark-cleared") {
		t.Fatal("limitations must be embedded in the result")
	}
	if !strings.Contains(Text(in), "WCAG") {
		t.Fatal("text limitations must mention WCAG non-conformance")
	}
	htmlB, _ := HTML(in)
	if !strings.Contains(string(htmlB), "WCAG") {
		t.Fatal("HTML report must carry the limitations text")
	}
}

func TestNoColorLabelsAreWords(t *testing.T) {
	// Text output must label state in words, not rely on color.
	in := sampleInput(true)
	if !strings.Contains(Text(in), "RELEASE PASS") {
		t.Fatal("pass must be a text label")
	}
}
