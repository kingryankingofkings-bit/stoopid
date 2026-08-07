// SPDX-License-Identifier: Apache-2.0
// Package ablate implements the validation-only weakened evaluation modes
// (FR-027, WF-06): CI-only, link-only, provenance-only, and unbound-
// evidence, runnable exclusively against a digest-frozen corpus. Output is
// domain-separated ("ablation_result") and can never satisfy, import into,
// or issue release evidence (FR-028, SC-13).
package ablate

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/canon"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/capsule"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/check"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/graph"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/policy"
)

// Modes is the closed list of weakened evaluators.
var Modes = []string{"full", "ci_only", "link_only", "provenance_only", "unbound_evidence"}

// Case is one corpus case as listed in the corpus manifest.
type Case struct {
	ID         string `json:"id"`
	Family     string `json:"family"` // P-01..P-04
	Kind       string `json:"kind"`   // invalid | valid
	Critical   bool   `json:"critical"`
	Class      string `json:"class"` // mutation class label
	Path       string `json:"path"`  // relative: capsule (.awc) or contract (.json)
	SHA256     string `json:"sha256"`
	ExpectHint string `json:"expect_hint"`
}

// CorpusManifest freezes the corpus (M-10).
type CorpusManifest struct {
	SchemaVersion string `json:"schema_version"`
	Seed          int64  `json:"seed"`
	Cases         []Case `json:"cases"`
	CorpusDigest  string `json:"corpus_digest"`
}

// LoadCorpus reads and digest-verifies a corpus directory. Any byte drift
// from the manifest refuses to run (FR-027 "restricted to the frozen
// corpus digest").
func LoadCorpus(dir string) (*CorpusManifest, error) {
	data, err := os.ReadFile(filepath.Join(dir, "corpus-manifest.json"))
	if err != nil {
		return nil, fmt.Errorf("corpus manifest unreadable: %w", err)
	}
	val, err := canon.DecodeStrict(data, canon.ContractLimits())
	if err != nil {
		return nil, fmt.Errorf("corpus manifest malformed: %w", err)
	}
	obj := val.(*canon.Object)
	m := &CorpusManifest{}
	if v, ok := obj.Get("schema_version"); ok {
		m.SchemaVersion, _ = v.(string)
	}
	if v, ok := obj.Get("seed"); ok {
		if n, ok := v.(interface{ Int64() (int64, error) }); ok {
			m.Seed, _ = n.Int64()
		}
	}
	if v, ok := obj.Get("corpus_digest"); ok {
		m.CorpusDigest, _ = v.(string)
	}
	if v, ok := obj.Get("cases"); ok {
		arr, _ := v.([]canon.Value)
		for _, cv := range arr {
			co, ok := cv.(*canon.Object)
			if !ok {
				continue
			}
			var c Case
			get := func(k string) string {
				if vv, ok := co.Get(k); ok {
					if s, ok := vv.(string); ok {
						return s
					}
				}
				return ""
			}
			c.ID, c.Family, c.Kind, c.Class, c.Path, c.SHA256, c.ExpectHint =
				get("id"), get("family"), get("kind"), get("class"), get("path"), get("sha256"), get("expect_hint")
			if vv, ok := co.Get("critical"); ok {
				c.Critical, _ = vv.(bool)
			}
			m.Cases = append(m.Cases, c)
		}
	}
	// Verify every case file digest and the aggregate corpus digest.
	agg := make([]string, 0, len(m.Cases))
	for _, c := range m.Cases {
		p := filepath.Join(dir, filepath.FromSlash(c.Path))
		raw, err := os.ReadFile(p)
		if err != nil {
			return nil, fmt.Errorf("corpus case %s unreadable: %w", c.ID, err)
		}
		sum := canon.SHA256Hex(raw)
		if sum != c.SHA256 {
			return nil, fmt.Errorf("corpus case %s drifted: digest %s != manifest %s (ablation refuses unfrozen input)", c.ID, sum[:12], c.SHA256[:12])
		}
		agg = append(agg, c.ID+":"+sum)
	}
	sort.Strings(agg)
	aggDigest := canon.SHA256Hex([]byte(strings.Join(agg, "\n")))
	if aggDigest != m.CorpusDigest {
		return nil, fmt.Errorf("corpus digest %s != manifest %s (ablation refuses unfrozen corpus)", aggDigest[:12], m.CorpusDigest[:12])
	}
	return m, nil
}

// CaseOutcome is one mode's decision on one case.
type CaseOutcome struct {
	CaseID   string `json:"case_id"`
	Mode     string `json:"mode"`
	Detected bool   `json:"detected"` // mode decided "not passing"
	Detail   string `json:"detail"`
}

// FamilyMatrix is the per-family confusion summary for one mode.
type FamilyMatrix struct {
	Family        string `json:"family"`
	Invalid       int64  `json:"invalid_cases"`
	Detected      int64  `json:"invalid_detected"`
	Valid         int64  `json:"valid_cases"`
	FalseRejected int64  `json:"valid_false_rejected"`
}

// Study is the complete domain-separated ablation result.
type Study struct {
	Type         string                    `json:"type"` // always "ablation_result"
	CorpusDigest string                    `json:"corpus_digest"`
	Outcomes     []CaseOutcome             `json:"outcomes"`
	Matrix       map[string][]FamilyMatrix `json:"matrix"` // mode -> families
}

// Value renders the canonical study document. The type field is the domain
// separator: policy.EffectiveState rejects it and adapters cannot import it.
func (s *Study) Value() map[string]any {
	outs := make([]any, 0, len(s.Outcomes))
	for _, o := range s.Outcomes {
		outs = append(outs, map[string]any{"case_id": o.CaseID, "mode": o.Mode, "detected": o.Detected, "detail": o.Detail})
	}
	matrix := map[string]any{}
	for mode, fams := range s.Matrix {
		fs := make([]any, 0, len(fams))
		for _, f := range fams {
			fs = append(fs, map[string]any{
				"family": f.Family, "invalid_cases": f.Invalid, "invalid_detected": f.Detected,
				"valid_cases": f.Valid, "valid_false_rejected": f.FalseRejected,
			})
		}
		matrix[mode] = fs
	}
	return map[string]any{
		"type":           "ablation_result",
		"schema_version": "1.0",
		"warning":        "validation-only experiment: this document can never satisfy, import into, or issue release evidence",
		"corpus_digest":  s.CorpusDigest,
		"outcomes":       outs,
		"matrix":         matrix,
	}
}

// Run evaluates every corpus case under every mode.
func Run(dir string, m *CorpusManifest, at time.Time) (*Study, error) {
	study := &Study{Type: "ablation_result", CorpusDigest: m.CorpusDigest, Matrix: map[string][]FamilyMatrix{}}
	fam := map[string]map[string]*FamilyMatrix{}
	for _, mode := range Modes {
		fam[mode] = map[string]*FamilyMatrix{}
	}

	for _, c := range m.Cases {
		path := filepath.Join(dir, filepath.FromSlash(c.Path))
		for _, mode := range Modes {
			detected, detail := evaluate(mode, path, at)
			study.Outcomes = append(study.Outcomes, CaseOutcome{CaseID: c.ID, Mode: mode, Detected: detected, Detail: detail})
			fm := fam[mode][c.Family]
			if fm == nil {
				fm = &FamilyMatrix{Family: c.Family}
				fam[mode][c.Family] = fm
			}
			if c.Kind == "invalid" {
				fm.Invalid++
				if detected {
					fm.Detected++
				}
			} else {
				fm.Valid++
				if detected {
					fm.FalseRejected++
				}
			}
		}
	}
	for mode, families := range fam {
		var keys []string
		for k := range families {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			study.Matrix[mode] = append(study.Matrix[mode], *families[k])
		}
	}
	sort.Slice(study.Outcomes, func(i, j int) bool {
		if study.Outcomes[i].CaseID != study.Outcomes[j].CaseID {
			return study.Outcomes[i].CaseID < study.Outcomes[j].CaseID
		}
		return study.Outcomes[i].Mode < study.Outcomes[j].Mode
	})
	return study, nil
}

// evaluate applies one mode to one case file. Contract cases (.json) are
// lint/compile-level; capsule cases (.awc) are check-level.
func evaluate(mode, path string, at time.Time) (detected bool, detail string) {
	if strings.HasSuffix(path, ".json") {
		return evaluateContract(mode, path)
	}
	return evaluateCapsule(mode, path, at)
}

func evaluateContract(mode, path string) (bool, string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return true, "unreadable: " + err.Error()
	}
	c, err := ceir.ParseContract(data)
	if err != nil {
		// Every mode still parses JSON; CI-only ignores CEIR semantics
		// beyond syntax: it accepts anything whose JSON parses.
		if mode == "ci_only" {
			var pe *ceir.ParseError
			if errors.As(err, &pe) {
				for _, is := range pe.Issues {
					if is.Code == "JSON" {
						return true, "syntactically broken"
					}
				}
				return false, "ci_only ignores contract semantics"
			}
			return false, "ci_only ignores contract versions"
		}
		return true, "contract rejected: " + err.Error()
	}
	_, gerr := graph.Compile(c)
	switch mode {
	case "ci_only":
		return false, "ci_only ignores graph totality"
	case "provenance_only":
		return false, "provenance_only ignores graph totality"
	default: // full, link_only, unbound_evidence all keep graph checking
		if gerr != nil {
			return true, "graph rejected: " + gerr.Error()
		}
		return false, "accepted"
	}
}

func evaluateCapsule(mode, path string, at time.Time) (bool, string) {
	switch mode {
	case "full":
		_, err := check.Run(path, "", at)
		if err != nil {
			return true, err.Error()
		}
		return false, "release pass"
	case "ci_only":
		return ciOnly(path)
	case "link_only":
		return linkOnly(path)
	case "provenance_only":
		return provenanceOnly(path)
	case "unbound_evidence":
		return unboundEvidence(path, at)
	}
	return false, "unknown mode"
}

// ciOnly collapses execution states: only an explicit recorded "fail" or
// "error" is noticed; missing, skipped, stale, invalid, contradictory and
// unbound results are silently ignored, and totality is not checked.
func ciOnly(path string) (bool, string) {
	m, files, err := capsule.Read(path)
	if err != nil {
		return true, "archive unreadable"
	}
	_ = m
	for p, data := range files {
		if !strings.HasPrefix(p, "evidence/") || !strings.HasSuffix(p, "/normalized.json") {
			continue
		}
		ev, err := policy.DecodeEvidence(data)
		if err != nil {
			continue
		}
		if ev.State == ceir.StateFail || ev.State == ceir.StateError {
			return true, "recorded failure in " + ev.ObligationID
		}
	}
	return false, "aggregate status green"
}

// linkOnly checks referential graph integrity only; it never looks at
// evidence, freshness, execution, or the packaged subject.
func linkOnly(path string) (bool, string) {
	_, files, err := capsule.Read(path)
	if err != nil {
		return true, "archive unreadable"
	}
	data, ok := files["contract/assureweave.json"]
	if !ok {
		return true, "contract missing"
	}
	c, err := ceir.ParseContract(data)
	if err != nil {
		return true, "contract rejected"
	}
	if _, err := graph.Compile(c); err != nil {
		return true, "graph rejected"
	}
	return false, "links resolve"
}

// provenanceOnly verifies subject/digest structure: the packaged artifact
// matches the manifest subject. Behavior and recovery evidence are ignored.
func provenanceOnly(path string) (bool, string) {
	m, files, err := capsule.Read(path)
	if err != nil {
		return true, "archive unreadable"
	}
	if err := capsule.VerifyStructure(m, files); err != nil {
		return true, "structure invalid"
	}
	data, ok := files["contract/assureweave.json"]
	if !ok {
		return true, "contract missing"
	}
	c, err := ceir.ParseContract(data)
	if err != nil {
		return true, "contract rejected"
	}
	prim := c.ArtifactByID(c.ArtifactPlan.Primary)
	if prim == nil {
		return true, "no primary artifact"
	}
	art, ok := files["artifacts/"+prim.ID+"/"+prim.Filename]
	if !ok {
		return true, "artifact missing"
	}
	if canon.SHA256Hex(art) != m.ArtifactSubject {
		return true, "subject mismatch"
	}
	return false, "provenance/subject valid"
}

// unboundEvidence runs the full policy evaluation with the final-artifact
// edge removed: package-stage evidence is accepted regardless of subject.
func unboundEvidence(path string, at time.Time) (bool, string) {
	m, files, err := capsule.Read(path)
	if err != nil {
		return true, "archive unreadable"
	}
	data, ok := files["contract/assureweave.json"]
	if !ok {
		return true, "contract missing"
	}
	c, err := ceir.ParseContract(data)
	if err != nil {
		return true, "contract rejected"
	}
	plan, err := graph.Compile(c)
	if err != nil {
		return true, "graph rejected"
	}
	evidence := map[string]*policy.Evidence{}
	for p, d := range files {
		if !strings.HasPrefix(p, "evidence/") || !strings.HasSuffix(p, "/normalized.json") {
			continue
		}
		if ev, err := policy.DecodeEvidence(d); err == nil {
			// Unbind: force every record's subject to whatever the current
			// identity expects, erasing the exact-package edge.
			ev.ArtifactSubject = m.ArtifactSubject
			ev.SourceDigest = m.SourceDigest
			evidence[ev.ObligationID] = ev
		}
	}
	id := policy.Identity{
		SourceDigest: m.SourceDigest, GraphDigest: m.GraphDigest,
		ImageDigest: c.Runner.ImageDigest, ArtifactSubject: m.ArtifactSubject, At: at,
	}
	v := policy.Evaluate(plan, evidence, id)
	if !v.ReleasePass {
		return true, "still failing without binding"
	}
	return false, "accepted without exact-package binding"
}
