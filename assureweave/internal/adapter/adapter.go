// SPDX-License-Identifier: Apache-2.0
// Package adapter defines the shared strict-import contract (M-09): exact
// supported versions only, original bytes retained by digest, an explicit
// field-loss map, and no type coercion — an imported record can satisfy
// only an obligation that declared its exact adapter and evidence type
// (FR-020..FR-022, SR-006).
package adapter

import (
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/canon"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
)

// LossEntry records one dropped or unmapped field.
type LossEntry struct {
	Pointer string `json:"pointer"`
	Reason  string `json:"reason"`
}

// Result is a validated import.
type Result struct {
	EvidenceType   string // ceir.EvSARIF etc.
	AdapterVersion string
	Verdict        string // ceir.StatePass or ceir.StateFail
	Detail         string
	Subject        string         // attested sha256 hex subject, if any
	Normalized     map[string]any // bounded normalized view
	LossMap        []LossEntry
	OriginalSHA256 string
}

// InvalidError marks a rejected import: unsupported version, malformed
// structure, or wrong subject. It maps to evidence state invalid.
type InvalidError struct{ Msg string }

func (e *InvalidError) Error() string { return "import invalid: " + e.Msg }

// DecodeStrictImport parses import bytes under import limits.
func DecodeStrictImport(data []byte) (*canon.Object, error) {
	val, err := canon.DecodeStrict(data, canon.ImportLimits())
	if err != nil {
		return nil, &InvalidError{Msg: err.Error()}
	}
	obj, ok := val.(*canon.Object)
	if !ok {
		return nil, &InvalidError{Msg: "top-level value is not an object"}
	}
	return obj, nil
}

// LossFromUnused builds loss entries for top-level keys the adapter did not
// map, so nothing disappears silently (FR-022).
func LossFromUnused(o *canon.Object, used map[string]bool, prefix string) []LossEntry {
	var out []LossEntry
	for _, k := range o.SortedKeys() {
		if !used[k] {
			out = append(out, LossEntry{Pointer: prefix + "/" + k, Reason: "field not represented in normalized evidence"})
		}
	}
	return out
}

// LossMapDigest canonicalizes and hashes a loss map.
func LossMapDigest(entries []LossEntry) string {
	items := make([]any, 0, len(entries))
	for _, e := range entries {
		items = append(items, map[string]any{"pointer": e.Pointer, "reason": e.Reason})
	}
	b, err := canon.MarshalCanonical(map[string]any{"losses": items})
	if err != nil {
		return ""
	}
	return canon.SHA256Hex(b)
}

// Str reads a string member.
func Str(o *canon.Object, key string) string {
	if v, ok := o.Get(key); ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// Arr reads an array member.
func Arr(o *canon.Object, key string) []canon.Value {
	if v, ok := o.Get(key); ok {
		if a, ok := v.([]canon.Value); ok {
			return a
		}
	}
	return nil
}

// Obj reads an object member.
func Obj(o *canon.Object, key string) *canon.Object {
	if v, ok := o.Get(key); ok {
		if oo, ok := v.(*canon.Object); ok {
			return oo
		}
	}
	return nil
}

// CheckSubject enforces an expected subject binding when declared.
func CheckSubject(attested, expected string) error {
	if expected == "" {
		return nil
	}
	if attested == "" {
		return &InvalidError{Msg: "import attests no subject but a subject is required"}
	}
	if attested != expected {
		return &InvalidError{Msg: "import subject " + attested[:12] + " does not match expected " + expected[:12]}
	}
	return nil
}

// EvidenceTypeFor maps adapter names to their evidence types; imports can
// never produce any other type.
func EvidenceTypeFor(adapterName string) string {
	switch adapterName {
	case "sarif":
		return ceir.EvSARIF
	case "intoto":
		return ceir.EvInToto
	case "slsa":
		return ceir.EvSLSA
	case "spdx":
		return ceir.EvSPDX
	}
	return ""
}
