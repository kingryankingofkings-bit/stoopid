// SPDX-License-Identifier: Apache-2.0
// Package spdx imports and emits SPDX 3.0.1 JSON documents (IN-005,
// SR-011). Import validates the 3.0.1 context and element structure;
// Generate emits the release SBOM.
package spdx

import (
	"fmt"
	"sort"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/adapter"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/canon"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
)

const (
	Context = "https://spdx.org/rdf/3.0.1/spdx-context.jsonld"
	Version = "3.0.1"
)

// Import validates an SPDX 3.0.1 JSON document.
func Import(data []byte, expectedSubject string) (*adapter.Result, error) {
	root, err := adapter.DecodeStrictImport(data)
	if err != nil {
		return nil, err
	}
	used := map[string]bool{"@context": true, "@graph": true}
	if c := adapter.Str(root, "@context"); c != Context {
		return nil, &adapter.InvalidError{Msg: fmt.Sprintf("@context %q unsupported (exact %s)", c, Context)}
	}
	graph := adapter.Arr(root, "@graph")
	if len(graph) == 0 {
		return nil, &adapter.InvalidError{Msg: "@graph is empty"}
	}
	elements := 0
	hasCreation := false
	for i, gv := range graph {
		go2, ok := gv.(*canon.Object)
		if !ok {
			return nil, &adapter.InvalidError{Msg: fmt.Sprintf("@graph[%d] is not an object", i)}
		}
		typ := adapter.Str(go2, "type")
		id := adapter.Str(go2, "spdxId")
		if typ == "" || id == "" {
			return nil, &adapter.InvalidError{Msg: fmt.Sprintf("@graph[%d] lacks type or spdxId", i)}
		}
		if typ == "CreationInfo" || go2.Has("creationInfo") {
			hasCreation = true
		}
		elements++
	}
	if !hasCreation {
		return nil, &adapter.InvalidError{Msg: "document lacks creation info"}
	}
	// SPDX 3.0.1 SBOMs describe packages rather than attesting one subject
	// digest; the declared expected subject is carried through unchanged and
	// enforced at the obligation-binding level.
	return &adapter.Result{
		EvidenceType:   ceir.EvSPDX,
		AdapterVersion: Version,
		Verdict:        ceir.StatePass,
		Detail:         fmt.Sprintf("spdx 3.0.1: %d element(s)", elements),
		Subject:        expectedSubject,
		Normalized:     map[string]any{"elements": elements},
		LossMap:        adapter.LossFromUnused(root, used, ""),
		OriginalSHA256: canon.SHA256Hex(data),
	}, nil
}

// FileRecord describes one packaged file for SBOM generation.
type FileRecord struct {
	Path   string
	SHA256 string
	Scope  string // "runtime" | "build-tool" | "test-tool" | "documentation"
}

// Generate emits a deterministic SPDX 3.0.1 JSON SBOM for the release.
func Generate(productName, productVersion, license, epoch string, files []FileRecord) ([]byte, error) {
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	creation := map[string]any{
		"type":        "CreationInfo",
		"spdxId":      "_:creationinfo",
		"specVersion": Version,
		"created":     epoch,
		"createdBy":   []any{"urn:assureweave:agent"},
	}
	graph := []any{
		map[string]any{
			"type":         "SoftwareAgent",
			"spdxId":       "urn:assureweave:agent",
			"name":         productName + " build tooling",
			"creationInfo": "_:creationinfo",
		},
		map[string]any{
			"type":                              "software_Package",
			"spdxId":                            "urn:assureweave:package",
			"name":                              productName,
			"software_packageVersion":           productVersion,
			"simplelicensing_licenseExpression": license,
			"creationInfo":                      "_:creationinfo",
		},
	}
	for _, f := range files {
		graph = append(graph, map[string]any{
			"type":                       "software_File",
			"spdxId":                     "urn:assureweave:file:" + f.SHA256[:16],
			"name":                       f.Path,
			"verifiedUsing":              []any{map[string]any{"type": "Hash", "algorithm": "sha256", "hashValue": f.SHA256}},
			"software_additionalPurpose": f.Scope,
			"creationInfo":               "_:creationinfo",
		})
	}
	doc := map[string]any{
		"@context": Context,
		"@graph":   append([]any{creation}, graph...),
	}
	b, err := canon.MarshalCanonical(doc)
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// EvidenceState maps a valid import to its evidence state constant.
func EvidenceState() string { return ceir.EvSPDX }
