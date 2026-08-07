// SPDX-License-Identifier: Apache-2.0
package adapter_test

import (
	"strings"
	"testing"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/adapter/intoto"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/adapter/sarif"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/adapter/slsa"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/adapter/spdx"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
)

const subj = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

func TestSARIFExactVersion(t *testing.T) {
	ok := `{"version":"2.1.0","runs":[{"tool":{"driver":{"name":"scan"}},"results":[]}]}`
	r, err := sarif.Import([]byte(ok), "")
	if err != nil || r.Verdict != ceir.StatePass || r.EvidenceType != ceir.EvSARIF {
		t.Fatalf("valid sarif: %v %+v", err, r)
	}
	// error-level result → fail.
	withErr := `{"version":"2.1.0","runs":[{"tool":{"driver":{"name":"scan"}},"results":[{"level":"error","ruleId":"R1","message":{"text":"bad"}}]}]}`
	r, err = sarif.Import([]byte(withErr), "")
	if err != nil || r.Verdict != ceir.StateFail {
		t.Fatalf("error-level sarif must fail: %v %+v", err, r)
	}
	// wrong version rejected.
	if _, err := sarif.Import([]byte(`{"version":"2.0.0","runs":[]}`), ""); err == nil {
		t.Fatal("sarif 2.0.0 must be rejected")
	}
}

func TestInTotoSubjectAndResult(t *testing.T) {
	doc := `{"_type":"https://in-toto.io/Statement/v1","predicateType":"https://in-toto.io/attestation/test-result/v0.1","subject":[{"name":"pkg","digest":{"sha256":"` + subj + `"}}],"predicate":{"result":"PASSED"}}`
	r, err := intoto.Import([]byte(doc), subj)
	if err != nil || r.Verdict != ceir.StatePass || r.Subject != subj {
		t.Fatalf("valid in-toto: %v %+v", err, r)
	}
	// Wrong subject rejected.
	if _, err := intoto.Import([]byte(doc), strings.Repeat("b", 64)); err == nil {
		t.Fatal("wrong subject must be rejected")
	}
	// FAILED result.
	fail := strings.Replace(doc, "PASSED", "FAILED", 1)
	r, _ = intoto.Import([]byte(fail), subj)
	if r.Verdict != ceir.StateFail {
		t.Fatal("FAILED must map to fail")
	}
}

func TestSLSAProvenance(t *testing.T) {
	doc := `{"_type":"https://in-toto.io/Statement/v1","predicateType":"https://slsa.dev/provenance/v1","subject":[{"name":"a","digest":{"sha256":"` + subj + `"}}],"predicate":{"buildDefinition":{"buildType":"x"},"runDetails":{"builder":{"id":"b"}}}}`
	r, err := slsa.Import([]byte(doc), subj)
	if err != nil || r.EvidenceType != ceir.EvSLSA {
		t.Fatalf("valid slsa: %v %+v", err, r)
	}
	// wrong predicate type rejected.
	bad := strings.Replace(doc, "slsa.dev/provenance/v1", "slsa.dev/provenance/v0.2", 1)
	if _, err := slsa.Import([]byte(bad), subj); err == nil {
		t.Fatal("wrong slsa predicate must be rejected")
	}
}

func TestSPDXImportAndGenerate(t *testing.T) {
	doc := `{"@context":"https://spdx.org/rdf/3.0.1/spdx-context.jsonld","@graph":[{"type":"CreationInfo","spdxId":"_:c"},{"type":"software_Package","spdxId":"urn:p","creationInfo":"_:c"}]}`
	r, err := spdx.Import([]byte(doc), "")
	if err != nil || r.EvidenceType != ceir.EvSPDX {
		t.Fatalf("valid spdx: %v %+v", err, r)
	}
	if _, err := spdx.Import([]byte(`{"@context":"wrong","@graph":[]}`), ""); err == nil {
		t.Fatal("wrong context must be rejected")
	}
	sbom, err := spdx.Generate("prod", "1.0.0", "Apache-2.0", "1970-01-01T00:00:00Z", []spdx.FileRecord{{Path: "a", SHA256: subj, Scope: "runtime"}})
	if err != nil || len(sbom) == 0 {
		t.Fatalf("generate: %v", err)
	}
	// Round-trip: generated SBOM must import cleanly.
	if _, err := spdx.Import(sbom, ""); err != nil {
		t.Fatalf("generated SBOM must be valid on import: %v", err)
	}
}

func TestMalformedImportsRejected(t *testing.T) {
	for _, bad := range []string{`{"version":"2.1.0","runs":{"a":1,"a":2}}`, `not json`, `[]`} {
		if _, err := sarif.Import([]byte(bad), ""); err == nil {
			t.Errorf("malformed sarif accepted: %q", bad)
		}
	}
}
