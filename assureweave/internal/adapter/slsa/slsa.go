// SPDX-License-Identifier: Apache-2.0
// Package slsa imports SLSA provenance v1 statements (the predicate defined
// by SLSA v1.2). Provenance establishes where/how an artifact was produced;
// it can satisfy only a provenance-type obligation and never a behavioral
// one (FR-021, TH-06).
package slsa

import (
	"fmt"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/adapter"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/canon"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
)

const (
	StatementType = "https://in-toto.io/Statement/v1"
	PredicateType = "https://slsa.dev/provenance/v1"
	Version       = "provenance-v1"
)

// Import validates a SLSA provenance statement.
func Import(data []byte, expectedSubject string) (*adapter.Result, error) {
	root, err := adapter.DecodeStrictImport(data)
	if err != nil {
		return nil, err
	}
	used := map[string]bool{"_type": true, "subject": true, "predicateType": true, "predicate": true}
	if t := adapter.Str(root, "_type"); t != StatementType {
		return nil, &adapter.InvalidError{Msg: fmt.Sprintf("statement _type %q unsupported", t)}
	}
	if pt := adapter.Str(root, "predicateType"); pt != PredicateType {
		return nil, &adapter.InvalidError{Msg: fmt.Sprintf("predicateType %q unsupported (exact %s)", pt, PredicateType)}
	}
	subjects := adapter.Arr(root, "subject")
	if len(subjects) == 0 {
		return nil, &adapter.InvalidError{Msg: "provenance has no subject"}
	}
	attested := ""
	if so, ok := subjects[0].(*canon.Object); ok {
		if dg := adapter.Obj(so, "digest"); dg != nil {
			attested = adapter.Str(dg, "sha256")
		}
	}
	if attested == "" {
		return nil, &adapter.InvalidError{Msg: "provenance subject lacks sha256 digest"}
	}
	if err := adapter.CheckSubject(attested, expectedSubject); err != nil {
		return nil, err
	}
	pred := adapter.Obj(root, "predicate")
	if pred == nil {
		return nil, &adapter.InvalidError{Msg: "provenance has no predicate"}
	}
	builderID := ""
	if bd := adapter.Obj(pred, "runDetails"); bd != nil {
		if b := adapter.Obj(bd, "builder"); b != nil {
			builderID = adapter.Str(b, "id")
		}
	}
	if bd := adapter.Obj(pred, "buildDefinition"); bd == nil {
		return nil, &adapter.InvalidError{Msg: "provenance predicate lacks buildDefinition"}
	}
	return &adapter.Result{
		EvidenceType:   ceir.EvSLSA,
		AdapterVersion: Version,
		Verdict:        ceir.StatePass,
		Detail:         fmt.Sprintf("slsa provenance v1 for subject %.12s (builder %s)", attested, builderID),
		Subject:        attested,
		Normalized:     map[string]any{"subject_sha256": attested, "builder_id": builderID},
		LossMap:        adapter.LossFromUnused(root, used, ""),
		OriginalSHA256: canon.SHA256Hex(data),
	}, nil
}
