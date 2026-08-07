// SPDX-License-Identifier: Apache-2.0
// Package check re-verifies a capsule entirely offline (FR-019): structure,
// digests, graph, evidence states, subject binding, and release gates. It
// never executes commands, loads plugins, or opens a network connection
// (SR-012) — it only reads the capsule and an optional explicit artifact
// file for digest comparison.
package check

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/canon"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/capsule"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/fstree"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/graph"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/policy"
)

// Result is the complete offline check outcome.
type Result struct {
	ReleasePass     bool
	Verdict         *policy.Verdict
	Manifest        *capsule.Manifest
	Plan            *graph.Plan
	ArtifactDigest  string
	Findings        []string // structural observations that were fatal=false
	ManifestClaimed bool     // what the manifest claimed about release_pass
}

// Class distinguishes exit-code classes for the CLI.
type Class int

const (
	ClassOK Class = iota
	ClassEvidenceNonPass
	ClassCorrupt
	ClassUnsupported
)

// Error wraps a check failure with its exit class.
type Error struct {
	Class Class
	Msg   string
}

func (e *Error) Error() string { return e.Msg }

// Run performs the full offline check. externalArtifact, when non-empty,
// must byte-match the packaged subject (tamper comparison).
func Run(capsulePath, externalArtifact string, at time.Time) (*Result, error) {
	m, files, err := capsule.Read(capsulePath)
	if err != nil {
		return nil, classify(err)
	}
	if err := capsule.VerifyStructure(m, files); err != nil {
		return nil, classify(err)
	}

	contractBytes, ok := files["contract/assureweave.json"]
	if !ok {
		return nil, &Error{ClassCorrupt, "capsule lacks contract/assureweave.json"}
	}
	contract, err := ceir.ParseContract(contractBytes)
	if err != nil {
		var uv *ceir.UnsupportedVersionError
		if errors.As(err, &uv) {
			return nil, &Error{ClassUnsupported, uv.Error()}
		}
		return nil, &Error{ClassCorrupt, "packaged contract invalid: " + err.Error()}
	}
	plan, err := graph.Compile(contract)
	if err != nil {
		return nil, &Error{ClassCorrupt, "packaged contract graph invalid: " + err.Error()}
	}
	if plan.GraphDigest != m.GraphDigest {
		return nil, &Error{ClassCorrupt, fmt.Sprintf("recompiled graph digest %.12s != manifest %.12s", plan.GraphDigest, m.GraphDigest)}
	}

	// Recompute the packaged primary artifact digest from exact bytes.
	prim := contract.ArtifactByID(contract.ArtifactPlan.Primary)
	if prim == nil {
		return nil, &Error{ClassCorrupt, "primary artifact not declared in packaged contract"}
	}
	artPath := "artifacts/" + prim.ID + "/" + prim.Filename
	artBytes, ok := files[artPath]
	if !ok {
		return nil, &Error{ClassCorrupt, "packaged artifact missing: " + artPath}
	}
	artifactDigest := canon.SHA256Hex(artBytes)
	if artifactDigest != m.ArtifactSubject {
		return nil, &Error{ClassCorrupt, fmt.Sprintf("packaged artifact digest %.12s != manifest subject %.12s", artifactDigest, m.ArtifactSubject)}
	}
	if externalArtifact != "" {
		extDigest, _, err := fstree.HashFile(externalArtifact)
		if err != nil {
			return nil, &Error{ClassCorrupt, "external artifact unreadable: " + err.Error()}
		}
		if extDigest != artifactDigest {
			return nil, &Error{ClassEvidenceNonPass, fmt.Sprintf("external artifact digest %.12s does not match packaged subject %.12s (substitution)", extDigest, artifactDigest)}
		}
	}

	// Load evidence records (one normalized record per evidence id dir).
	evidence := map[string]*policy.Evidence{}
	for path, data := range files {
		if !strings.HasPrefix(path, "evidence/") || !strings.HasSuffix(path, "/normalized.json") {
			continue
		}
		ev, derr := policy.DecodeEvidence(data)
		if derr != nil {
			return nil, &Error{ClassCorrupt, "evidence record malformed: " + path}
		}
		if prev, dup := evidence[ev.ObligationID]; dup {
			// Two records for one obligation with conflicting verdicts is a
			// contradiction surface; keep both visible via Contradicts.
			ev.Contradicts = append(ev.Contradicts, prev.ID)
			prev.Contradicts = append(prev.Contradicts, ev.ID)
		}
		evidence[ev.ObligationID] = ev
	}

	// A capsule packed in reproducible mode carries normalized timestamps;
	// its own creation stamp is the instant in that same domain.
	normalizedAt, perr := time.Parse(time.RFC3339, m.CreatedAt)
	if perr != nil {
		return nil, &Error{ClassCorrupt, "capsule created_at unparsable"}
	}
	id := policy.Identity{
		SourceDigest:    m.SourceDigest,
		GraphDigest:     m.GraphDigest,
		ImageDigest:     contract.Runner.ImageDigest,
		ArtifactSubject: artifactDigest,
		At:              at,
		NormalizedAt:    normalizedAt,
	}
	verdict := policy.Evaluate(plan, evidence, id)

	// Cross-check the packaged report against the re-derived verdict. The
	// report is a manifest-covered, digest-protected artifact of the pack
	// that issued this capsule; if it disagrees with what re-evaluation
	// produces, the capsule has been edited after issuance and neither
	// answer can be trusted (found by the G-16 independent pass, DEFECT-2).
	if err := crossCheckReport(files, verdict, artifactDigest); err != nil {
		return nil, &Error{ClassCorrupt, err.Error()}
	}

	res := &Result{
		ReleasePass:     verdict.ReleasePass,
		Verdict:         verdict,
		Manifest:        m,
		Plan:            plan,
		ArtifactDigest:  artifactDigest,
		ManifestClaimed: m.ReleasePass,
	}
	// A manifest claiming pass while re-evaluation says otherwise is a
	// tamper/inconsistency signal, not merely a failed check.
	if m.ReleasePass && !verdict.ReleasePass {
		return res, &Error{ClassCorrupt, "manifest claims release_pass=true but re-evaluation disagrees"}
	}
	if !verdict.ReleasePass {
		return res, &Error{ClassEvidenceNonPass, describeFailure(verdict)}
	}
	return res, nil
}

func describeFailure(v *policy.Verdict) string {
	if len(v.CriticalFailures) > 0 {
		f := v.CriticalFailures[0]
		return fmt.Sprintf("critical obligation %s is %s: %s (%d critical failure(s) total)", f.ObligationID, f.State, f.Reason, len(v.CriticalFailures))
	}
	return "release gates not satisfied"
}

func classify(err error) error {
	var ce *capsule.CorruptError
	if errors.As(err, &ce) {
		return &Error{ClassCorrupt, ce.Error()}
	}
	var uv *capsule.UnsupportedVersionError
	if errors.As(err, &uv) {
		return &Error{ClassUnsupported, uv.Error()}
	}
	return &Error{ClassCorrupt, err.Error()}
}

// crossCheckReport compares the packaged reports/result.json against the
// verdict re-derived from the packaged evidence. Any disagreement means the
// capsule was modified after the pack that produced the report.
func crossCheckReport(files map[string][]byte, v *policy.Verdict, artifactDigest string) error {
	data, ok := files["reports/result.json"]
	if !ok {
		return fmt.Errorf("capsule lacks reports/result.json: an issued capsule always carries its report")
	}
	val, err := canon.DecodeStrict(data, canon.ContractLimits())
	if err != nil {
		return fmt.Errorf("packaged report is not strict JSON: %v", err)
	}
	obj, ok := val.(*canon.Object)
	if !ok {
		return fmt.Errorf("packaged report is not an object")
	}
	rv, ok := obj.Get("verdict")
	if !ok {
		return fmt.Errorf("packaged report carries no verdict")
	}
	vo, ok := rv.(*canon.Object)
	if !ok {
		return fmt.Errorf("packaged report verdict is not an object")
	}

	if rp, ok := vo.Get("release_pass"); ok {
		if b, ok := rp.(bool); ok && b != v.ReleasePass {
			return fmt.Errorf("packaged report states release_pass=%v but re-evaluation derives %v: the capsule was modified after it was issued", b, v.ReleasePass)
		}
	}
	if sub, ok := vo.Get("artifact_subject"); ok {
		if s, ok := sub.(string); ok && s != "" && s != artifactDigest {
			return fmt.Errorf("packaged report binds artifact %.12s but the capsule carries %.12s: the artifact was replaced after the report was written", s, artifactDigest)
		}
	}
	if gd, ok := vo.Get("graph_digest"); ok {
		if s, ok := gd.(string); ok && s != "" && s != v.GraphDigest {
			return fmt.Errorf("packaged report binds graph %.12s but the capsule compiles to %.12s", s, v.GraphDigest)
		}
	}
	if sd, ok := vo.Get("source_digest"); ok {
		if s, ok := sd.(string); ok && s != "" && s != v.SourceDigest {
			return fmt.Errorf("packaged report binds source %.12s but the capsule declares %.12s", s, v.SourceDigest)
		}
	}
	// Per-state counts must agree exactly: a single flipped evidence state
	// changes them, and the report cannot be silently partially updated.
	if cv, ok := vo.Get("counts"); ok {
		if co, ok := cv.(*canon.Object); ok {
			for _, state := range ceir.AllStates {
				rvv, ok := co.Get(state)
				if !ok {
					continue
				}
				n, ok := rvv.(interface{ Int64() (int64, error) })
				if !ok {
					continue
				}
				got, err := n.Int64()
				if err != nil {
					continue
				}
				if got != v.Counts[state] {
					return fmt.Errorf("packaged report counts %d %s evidence record(s) but re-evaluation finds %d: the capsule was modified after it was issued", got, state, v.Counts[state])
				}
			}
		}
	}
	return nil
}
