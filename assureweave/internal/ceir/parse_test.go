// SPDX-License-Identifier: Apache-2.0
package ceir_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/fixture"
)

func mustJSON(t *testing.T, d fixture.Doc) []byte {
	t.Helper()
	return fixture.Marshal(d)
}

func TestBaseContractParses(t *testing.T) {
	c, err := ceir.ParseContract(mustJSON(t, fixture.BaseContract("")))
	if err != nil {
		t.Fatalf("base contract must parse: %v", err)
	}
	if len(c.Obligations) != 4 || len(c.Claims) != 3 {
		t.Fatalf("unexpected entity counts: %d obligations %d claims", len(c.Obligations), len(c.Claims))
	}
}

func TestUnsupportedVersion(t *testing.T) {
	d := fixture.BaseContract("")
	d["schema_version"] = "9.9"
	_, err := ceir.ParseContract(mustJSON(t, d))
	var uv *ceir.UnsupportedVersionError
	if !errors.As(err, &uv) {
		t.Fatalf("want UnsupportedVersionError, got %v", err)
	}
}

func TestUnknownCriticalFieldRejected(t *testing.T) {
	d := fixture.BaseContract("")
	d["surprise"] = "x"
	assertIssue(t, d, "UNKNOWN_FIELD")

	d = fixture.BaseContract("")
	fixture.Obligation(d, "OB-SMOKE")["extra"] = true
	assertIssue(t, d, "UNKNOWN_FIELD")

	d = fixture.BaseContract("")
	fixture.Obligation(d, "OB-SMOKE")["oracle"].(fixture.Doc)["bonus"] = 1
	assertIssue(t, d, "UNKNOWN_FIELD")
}

func TestIDGrammar(t *testing.T) {
	bad := []string{"lower-case", "1STARTSDIGIT", "HAS_UNDERSCORE", "TRAILING-", "-LEADING", "DOUBLE--DASH", strings.Repeat("A", 65)}
	for _, id := range bad {
		if ceir.ValidEntityID(id) {
			t.Errorf("id %q must be invalid", id)
		}
	}
	good := []string{"A", "OB-1", "CLM-TRANSFORM", "X9-Y8-Z7"}
	for _, id := range good {
		if !ceir.ValidEntityID(id) {
			t.Errorf("id %q must be valid", id)
		}
	}
	d := fixture.BaseContract("")
	fixture.Claim(d, "CLM-TRANSFORM")["id"] = "bad_id"
	assertIssue(t, d, "BAD_ID")
}

func TestPathGrammar(t *testing.T) {
	bad := []string{"", "/abs", "a/../b", "a//b", "a\\b", "a:b", "con/x", "NUL.txt", "a\x00b", strings.Repeat("p/", 600) + "x"}
	for _, p := range bad {
		if err := ceir.ValidRelPath(p); err == nil {
			t.Errorf("path %q must be invalid", p)
		}
	}
	good := []string{"a", "a/b.txt", "dist/app.tar.gz", "console/x"}
	for _, p := range good {
		if err := ceir.ValidRelPath(p); err != nil {
			t.Errorf("path %q must be valid: %v", p, err)
		}
	}
}

func TestArgvLimits(t *testing.T) {
	d := fixture.BaseContract("")
	cmd := fixture.Obligation(d, "OB-SMOKE")["command"].(fixture.Doc)
	var huge []any
	for i := 0; i < ceir.MaxArgvItems+1; i++ {
		huge = append(huge, "x")
	}
	cmd["argv"] = huge
	assertIssue(t, d, "LIMIT")

	d = fixture.BaseContract("")
	cmd = fixture.Obligation(d, "OB-SMOKE")["command"].(fixture.Doc)
	cmd["argv"] = []any{strings.Repeat("y", ceir.MaxArgvItemBytes+1)}
	assertIssue(t, d, "LIMIT")

	d = fixture.BaseContract("")
	cmd = fixture.Obligation(d, "OB-SMOKE")["command"].(fixture.Doc)
	cmd["timeout_seconds"] = int64(ceir.MaxTimeoutSec + 1)
	assertIssue(t, d, "LIMIT")
}

func TestDuplicateSetEntryRejected(t *testing.T) {
	d := fixture.BaseContract("")
	fixture.Claim(d, "CLM-TRANSFORM")["problem_ids"] = []any{"PRB-BEHAVIOR", "PRB-BEHAVIOR"}
	assertIssue(t, d, "DUPLICATE_SET_ENTRY")
}

func TestOracleValidation(t *testing.T) {
	d := fixture.BaseContract("")
	fixture.Obligation(d, "OB-NETDENY")["oracle"] = fixture.Doc{"type": "nonsense"}
	assertIssue(t, d, "BAD_ENUM")

	d = fixture.BaseContract("")
	fixture.Obligation(d, "OB-NETDENY")["oracle"] = fixture.Doc{"type": "exit_code", "allowed_exit_codes": []any{}}
	assertIssue(t, d, "MISSING_FIELD")

	d = fixture.BaseContract("")
	fixture.Obligation(d, "OB-TRANSFORM")["oracle"] = fixture.Doc{"type": "file_digest", "path": "../escape", "sha256_any_of": []any{strings.Repeat("a", 64)}}
	assertIssue(t, d, "BAD_PATH")

	d = fixture.BaseContract("")
	fixture.Obligation(d, "OB-TRANSFORM")["oracle"] = fixture.Doc{"type": "file_digest", "path": "ok", "sha256_any_of": []any{"UPPERCASE"}}
	assertIssue(t, d, "BAD_DIGEST")

	d = fixture.BaseContract("")
	fixture.Obligation(d, "OB-SMOKE")["oracle"] = fixture.Doc{"type": "json_pointer", "file": "a.json", "stream": "stdout", "pointer": "/x", "comparator": "eq", "value": "1"}
	assertIssue(t, d, "BAD_COMBINATION")
}

func TestEvidenceTypeCoherence(t *testing.T) {
	d := fixture.BaseContract("")
	fixture.Obligation(d, "OB-SMOKE")["expected_evidence_type"] = "imported_sarif"
	assertIssue(t, d, "BAD_COMBINATION")

	d = fixture.BaseContract("")
	fixture.Obligation(d, "OB-SMOKE")["expected_evidence_type"] = "ablation_result"
	assertIssue(t, d, "BAD_ENUM")
}

func TestRecoveryCoherence(t *testing.T) {
	d := fixture.BaseContract("")
	ob := fixture.Obligation(d, "OB-NETDENY")
	ob["type"] = "recovery"
	assertIssue(t, d, "BAD_COMBINATION")
}

func assertIssue(t *testing.T, d fixture.Doc, code string) {
	t.Helper()
	_, err := ceir.ParseContract(fixture.Marshal(d))
	if err == nil {
		t.Fatalf("want issue %s, contract accepted", code)
	}
	var pe *ceir.ParseError
	if !errors.As(err, &pe) {
		t.Fatalf("want ParseError with %s, got %T %v", code, err, err)
	}
	for _, is := range pe.Issues {
		if is.Code == code {
			return
		}
	}
	t.Fatalf("issue %s not found in %v", code, pe.Issues)
}
