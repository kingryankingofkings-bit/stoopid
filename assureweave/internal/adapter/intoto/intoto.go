// SPDX-License-Identifier: Apache-2.0
// Package intoto imports in-toto Statement v1 documents carrying the
// test-result predicate. Exact subject and predicate-type checks apply
// (IN-004); the imported verdict follows predicate.result.
package intoto

import (
	"fmt"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/adapter"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/canon"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
)

const (
	StatementType = "https://in-toto.io/Statement/v1"
	PredicateType = "https://in-toto.io/attestation/test-result/v0.1"
	Version       = "v1/test-result-v0.1"
)

// Import validates an in-toto test-result statement.
func Import(data []byte, expectedSubject string) (*adapter.Result, error) {
	root, err := adapter.DecodeStrictImport(data)
	if err != nil {
		return nil, err
	}
	used := map[string]bool{"_type": true, "subject": true, "predicateType": true, "predicate": true}
	if t := adapter.Str(root, "_type"); t != StatementType {
		return nil, &adapter.InvalidError{Msg: fmt.Sprintf("statement _type %q unsupported (exact %s)", t, StatementType)}
	}
	if pt := adapter.Str(root, "predicateType"); pt != PredicateType {
		return nil, &adapter.InvalidError{Msg: fmt.Sprintf("predicateType %q unsupported (exact %s)", pt, PredicateType)}
	}
	subjects := adapter.Arr(root, "subject")
	if len(subjects) == 0 {
		return nil, &adapter.InvalidError{Msg: "statement has no subject"}
	}
	attested := ""
	subjectName := ""
	if so, ok := subjects[0].(*canon.Object); ok {
		subjectName = adapter.Str(so, "name")
		if dg := adapter.Obj(so, "digest"); dg != nil {
			attested = adapter.Str(dg, "sha256")
		}
	}
	if attested == "" {
		return nil, &adapter.InvalidError{Msg: "subject lacks sha256 digest"}
	}
	if err := adapter.CheckSubject(attested, expectedSubject); err != nil {
		return nil, err
	}
	pred := adapter.Obj(root, "predicate")
	if pred == nil {
		return nil, &adapter.InvalidError{Msg: "statement has no predicate"}
	}
	result := adapter.Str(pred, "result")
	verdict := ceir.StateFail
	switch result {
	case "PASSED":
		verdict = ceir.StatePass
	case "FAILED", "ERRORED", "TIMEOUT":
		verdict = ceir.StateFail
	default:
		return nil, &adapter.InvalidError{Msg: fmt.Sprintf("predicate result %q not recognized", result)}
	}
	return &adapter.Result{
		EvidenceType:   ceir.EvInToto,
		AdapterVersion: Version,
		Verdict:        verdict,
		Detail:         fmt.Sprintf("in-toto test-result: %s for subject %s", result, subjectName),
		Subject:        attested,
		Normalized:     map[string]any{"result": result, "subject_name": subjectName, "subject_sha256": attested},
		LossMap:        adapter.LossFromUnused(root, used, ""),
		OriginalSHA256: canon.SHA256Hex(data),
	}, nil
}
