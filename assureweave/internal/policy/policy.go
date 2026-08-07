// SPDX-License-Identifier: Apache-2.0
// Package policy derives the eight-state evidence lattice, applies
// freshness/staleness and contradiction rules, and computes the release
// verdict. Only a fresh, valid, right-typed, non-contradicted pass bound to
// the correct subject satisfies a critical obligation (FR-008..FR-010,
// DR-004). Nothing here averages, coerces, or overrides a critical non-pass.
package policy

import (
	"fmt"
	"sort"
	"time"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/canon"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/graph"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/oracle"
)

// Evidence is the normalized, immutable evidence record.
type Evidence struct {
	SchemaVersion   string   `json:"schema_version"`
	ID              string   `json:"id"`
	ObligationID    string   `json:"obligation_id"`
	State           string   `json:"state"`
	EvidenceType    string   `json:"evidence_type"`
	StartedAt       string   `json:"started_at"`
	EndedAt         string   `json:"ended_at"`
	DurationMS      int64    `json:"duration_ms"`
	ExitCode        int64    `json:"exit_code"`
	Truncated       bool     `json:"truncated"`
	SourceDigest    string   `json:"source_digest"`
	GraphDigest     string   `json:"graph_digest"`
	ImageDigest     string   `json:"image_digest"`
	InputDigest     string   `json:"input_digest"`
	EnvDigest       string   `json:"environment_digest"`
	ArtifactSubject string   `json:"artifact_subject"`
	OracleType      string   `json:"oracle_type"`
	Detail          string   `json:"detail"`
	RawRefs         []RawRef `json:"raw_refs"`
	AdapterType     string   `json:"adapter_type"`
	AdapterVersion  string   `json:"adapter_version"`
	OriginalDigest  string   `json:"original_digest"`
	LossMapDigest   string   `json:"loss_map_digest"`
	Contradicts     []string `json:"contradicts"`
	Redactions      int64    `json:"redactions"`
	SkipReason      string   `json:"skip_reason,omitempty"`
	// Clock records which time domain StartedAt/EndedAt belong to:
	// "observed" (real wall clock) or "normalized" (SOURCE_DATE_EPOCH, used
	// so reproducible packs are byte-identical). Age-based freshness must be
	// evaluated against an instant in the same domain; mixing a frozen
	// evidence clock with a live evaluation clock would report every record
	// as stale.
	Clock string `json:"clock"`
	// CacheHit marks a record reused from a digest-verified committed prior
	// run (resume). It is a local annotation, never part of canonical bytes.
	CacheHit bool `json:"-"`
}

// Clock domains for evidence timestamps.
const (
	ClockObserved   = "observed"
	ClockNormalized = "normalized"
)

// RawRef points at an immutable raw blob by content digest.
type RawRef struct {
	Name   string `json:"name"`
	SHA256 string `json:"sha256"`
	Bytes  int64  `json:"bytes"`
}

// Value converts an evidence record to a canonical value tree.
func (e *Evidence) Value() map[string]any {
	raws := make([]any, 0, len(e.RawRefs))
	for _, r := range e.RawRefs {
		raws = append(raws, map[string]any{"name": r.Name, "sha256": r.SHA256, "bytes": r.Bytes})
	}
	contra := make([]any, 0, len(e.Contradicts))
	sorted := append([]string(nil), e.Contradicts...)
	sort.Strings(sorted)
	for _, c := range sorted {
		contra = append(contra, c)
	}
	return map[string]any{
		"schema_version": e.SchemaVersion, "id": e.ID, "obligation_id": e.ObligationID,
		"state": e.State, "evidence_type": e.EvidenceType,
		"started_at": e.StartedAt, "ended_at": e.EndedAt, "duration_ms": e.DurationMS,
		"exit_code": e.ExitCode, "truncated": e.Truncated,
		"source_digest": e.SourceDigest, "graph_digest": e.GraphDigest,
		"image_digest": e.ImageDigest, "input_digest": e.InputDigest,
		"environment_digest": e.EnvDigest, "artifact_subject": e.ArtifactSubject,
		"oracle_type": e.OracleType, "detail": e.Detail, "raw_refs": raws,
		"adapter_type": e.AdapterType, "adapter_version": e.AdapterVersion,
		"original_digest": e.OriginalDigest, "loss_map_digest": e.LossMapDigest,
		"contradicts": contra, "redactions": e.Redactions, "skip_reason": e.SkipReason,
		"clock": e.Clock,
	}
}

// DeriveState converts an observation plus oracle result into the evidence
// state, fail-closed: infrastructure and timeout are error; malformed or
// impermissibly truncated results are invalid; only a clean oracle pass is
// pass.
func DeriveState(obs *oracle.Observation, res oracle.Result) string {
	switch {
	case obs.StartErr:
		return ceir.StateError
	case obs.TimedOut:
		return ceir.StateError
	case !obs.Executed:
		return ceir.StateError
	case res.Invalid:
		return ceir.StateInvalid
	case res.Pass:
		return ceir.StatePass
	default:
		return ceir.StateFail
	}
}

// Identity is the current run/release identity evidence must match.
type Identity struct {
	SourceDigest    string
	GraphDigest     string
	ImageDigest     string
	ArtifactSubject string // final packaged artifact digest ("" before pack)
	// At is the real evaluation instant, used for evidence recorded on the
	// observed clock. NormalizedAt is the frozen instant (SOURCE_DATE_EPOCH
	// or the capsule creation stamp) used for evidence recorded on the
	// normalized clock, so freshness is always measured within one domain.
	At           time.Time
	NormalizedAt time.Time
}

// EffectiveState applies type, staleness, freshness and contradiction rules
// to a stored record for release purposes. The stored state is never
// rewritten; the effective state is a projection (raw truth is preserved).
func EffectiveState(ob *ceir.Obligation, ev *Evidence, id Identity) (state string, reason string) {
	if ev == nil {
		return ceir.StateMissing, "no evidence record exists"
	}
	if ev.State != ceir.StatePass {
		return ev.State, ev.Detail
	}
	if ev.EvidenceType != ob.ExpectedEvidenceType {
		return ceir.StateInvalid, fmt.Sprintf("evidence type %q cannot satisfy declared type %q", ev.EvidenceType, ob.ExpectedEvidenceType)
	}
	if ev.EvidenceType == ceir.EvAblation {
		return ceir.StateInvalid, "ablation results can never satisfy an obligation"
	}
	if ev.GraphDigest != id.GraphDigest {
		return ceir.StateStale, fmt.Sprintf("evidence bound to graph %.12s, current %.12s", ev.GraphDigest, id.GraphDigest)
	}
	if ev.SourceDigest != id.SourceDigest {
		return ceir.StateStale, fmt.Sprintf("evidence bound to source %.12s, current %.12s", ev.SourceDigest, id.SourceDigest)
	}
	if ev.ImageDigest != "" && id.ImageDigest != "" && ev.ImageDigest != id.ImageDigest {
		return ceir.StateStale, "evidence bound to a different runner image"
	}
	if ob.ArtifactStage == ceir.StagePackage {
		if ev.ArtifactSubject == "" {
			return ceir.StateInvalid, "package-stage evidence lacks an artifact subject"
		}
		if id.ArtifactSubject == "" {
			return ceir.StateStale, "no current packaged artifact to bind against"
		}
		if ev.ArtifactSubject != id.ArtifactSubject {
			return ceir.StateStale, fmt.Sprintf("evidence bound to artifact %.12s, current %.12s", ev.ArtifactSubject, id.ArtifactSubject)
		}
	}
	maxAge := ob.Freshness.MaxAgeSeconds
	if maxAge > 0 {
		ended, err := time.Parse(time.RFC3339, ev.EndedAt)
		if err != nil {
			return ceir.StateInvalid, "evidence end timestamp unparsable"
		}
		evalAt := id.At
		if ev.Clock == ClockNormalized {
			// Reproducible mode: compare within the frozen domain. Digest
			// staleness above still binds this record to the exact source,
			// graph, image and artifact, so identity drift is never masked.
			evalAt = id.NormalizedAt
			if evalAt.IsZero() {
				return ceir.StateInvalid, "normalized-clock evidence has no normalized evaluation instant"
			}
		}
		if evalAt.Sub(ended) > time.Duration(maxAge)*time.Second {
			return ceir.StateStale, fmt.Sprintf("evidence older than freshness limit %ds", maxAge)
		}
	}
	if len(ev.Contradicts) > 0 {
		return ceir.StateContradictory, fmt.Sprintf("conflicting current results: %v", ev.Contradicts)
	}
	return ceir.StatePass, ""
}

// MarkContradictions finds current suitable records for the same obligation
// and identity with conflicting verdict classes and marks both records
// (FR-010). Records list is mutated in place.
func MarkContradictions(records []*Evidence) {
	byKey := map[string][]*Evidence{}
	for _, ev := range records {
		key := ev.ObligationID + "|" + ev.SourceDigest + "|" + ev.GraphDigest + "|" + ev.InputDigest + "|" + ev.ArtifactSubject
		byKey[key] = append(byKey[key], ev)
	}
	for _, group := range byKey {
		hasPass, hasFail := false, false
		for _, ev := range group {
			switch ev.State {
			case ceir.StatePass:
				hasPass = true
			case ceir.StateFail:
				hasFail = true
			}
		}
		if hasPass && hasFail {
			for _, ev := range group {
				if ev.State != ceir.StatePass && ev.State != ceir.StateFail {
					continue
				}
				for _, other := range group {
					if other.ID != ev.ID && (other.State == ceir.StatePass || other.State == ceir.StateFail) {
						ev.Contradicts = append(ev.Contradicts, other.ID)
					}
				}
			}
		}
	}
}

// ObligationVerdict is the effective per-obligation release view.
type ObligationVerdict struct {
	ObligationID string `json:"obligation_id"`
	Critical     bool   `json:"critical"`
	State        string `json:"state"`
	Reason       string `json:"reason"`
	EvidenceID   string `json:"evidence_id"`
	Stage        string `json:"artifact_stage"`
}

// ClaimVerdict aggregates a claim's obligations.
type ClaimVerdict struct {
	ClaimID  string `json:"claim_id"`
	Critical bool   `json:"critical"`
	Pass     bool   `json:"pass"`
	Blocking string `json:"blocking_obligation,omitempty"`
}

// Verdict is the complete release decision.
type Verdict struct {
	ReleasePass      bool                `json:"release_pass"`
	Counts           map[string]int64    `json:"counts"`
	Obligations      []ObligationVerdict `json:"obligations"`
	Claims           []ClaimVerdict      `json:"claims"`
	CriticalFailures []ObligationVerdict `json:"critical_failures"`
	ArtifactSubject  string              `json:"artifact_subject"`
	GraphDigest      string              `json:"graph_digest"`
	SourceDigest     string              `json:"source_digest"`
}

// Evaluate computes the release verdict for a plan given the newest
// evidence per obligation. Every critical obligation must reach effective
// pass; a noncritical non-pass is reported but cannot be hidden — and a
// noncritical pass can never compensate for a critical non-pass.
func Evaluate(p *graph.Plan, evidence map[string]*Evidence, id Identity) *Verdict {
	v := &Verdict{
		Counts:          map[string]int64{},
		ArtifactSubject: id.ArtifactSubject,
		GraphDigest:     id.GraphDigest,
		SourceDigest:    id.SourceDigest,
	}
	for _, s := range ceir.AllStates {
		v.Counts[s] = 0
	}
	obligationState := map[string]string{}
	var ids []string
	for _, ob := range p.Contract.Obligations {
		ids = append(ids, ob.ID)
	}
	sort.Strings(ids)
	for _, oid := range ids {
		ob := p.Contract.ObligationByID(oid)
		ev := evidence[oid]
		state, reason := EffectiveState(ob, ev, id)
		evID := ""
		if ev != nil {
			evID = ev.ID
		}
		ov := ObligationVerdict{
			ObligationID: oid,
			Critical:     p.CriticalOblig[oid],
			State:        state,
			Reason:       reason,
			EvidenceID:   evID,
			Stage:        ob.ArtifactStage,
		}
		v.Obligations = append(v.Obligations, ov)
		v.Counts[state]++
		obligationState[oid] = state
		if ov.Critical && state != ceir.StatePass {
			v.CriticalFailures = append(v.CriticalFailures, ov)
		}
	}

	for _, cl := range p.Contract.Claims {
		cv := ClaimVerdict{ClaimID: cl.ID, Critical: cl.Criticality == "critical", Pass: true}
		obs := p.ClaimObligations[cl.ID]
		if len(obs) == 0 {
			cv.Pass = false
			cv.Blocking = "(no obligations)"
		}
		for _, oid := range obs {
			if obligationState[oid] != ceir.StatePass {
				cv.Pass = false
				cv.Blocking = oid
				break
			}
		}
		v.Claims = append(v.Claims, cv)
	}
	sort.Slice(v.Claims, func(i, j int) bool { return v.Claims[i].ClaimID < v.Claims[j].ClaimID })

	v.ReleasePass = len(v.CriticalFailures) == 0 && id.ArtifactSubject != ""
	for _, cv := range v.Claims {
		if cv.Critical && !cv.Pass {
			v.ReleasePass = false
		}
	}
	return v
}

// Value converts the verdict to a canonical value tree.
func (v *Verdict) Value() map[string]any {
	counts := map[string]any{}
	for k, c := range v.Counts {
		counts[k] = c
	}
	obs := make([]any, 0, len(v.Obligations))
	for _, o := range v.Obligations {
		obs = append(obs, obligationVerdictValue(o))
	}
	fails := make([]any, 0, len(v.CriticalFailures))
	for _, o := range v.CriticalFailures {
		fails = append(fails, obligationVerdictValue(o))
	}
	claims := make([]any, 0, len(v.Claims))
	for _, c := range v.Claims {
		claims = append(claims, map[string]any{"claim_id": c.ClaimID, "critical": c.Critical, "pass": c.Pass, "blocking_obligation": c.Blocking})
	}
	return map[string]any{
		"release_pass": v.ReleasePass, "counts": counts,
		"obligations": obs, "claims": claims, "critical_failures": fails,
		"artifact_subject": v.ArtifactSubject, "graph_digest": v.GraphDigest,
		"source_digest": v.SourceDigest,
	}
}

func obligationVerdictValue(o ObligationVerdict) map[string]any {
	return map[string]any{
		"obligation_id": o.ObligationID, "critical": o.Critical, "state": o.State,
		"reason": o.Reason, "evidence_id": o.EvidenceID, "artifact_stage": o.Stage,
	}
}

// DecodeEvidence parses a normalized evidence record from canonical bytes.
func DecodeEvidence(data []byte) (*Evidence, error) {
	val, err := canon.DecodeStrict(data, canon.ContractLimits())
	if err != nil {
		return nil, err
	}
	obj, _ := val.(*canon.Object)
	ev := &Evidence{}
	get := func(k string) string {
		if v, ok := obj.Get(k); ok {
			if s, ok := v.(string); ok {
				return s
			}
		}
		return ""
	}
	getI := func(k string) int64 {
		if v, ok := obj.Get(k); ok {
			if n, ok := v.(interface{ Int64() (int64, error) }); ok {
				if i, err := n.Int64(); err == nil {
					return i
				}
			}
		}
		return 0
	}
	getB := func(k string) bool {
		if v, ok := obj.Get(k); ok {
			if b, ok := v.(bool); ok {
				return b
			}
		}
		return false
	}
	ev.SchemaVersion = get("schema_version")
	ev.ID = get("id")
	ev.ObligationID = get("obligation_id")
	ev.State = get("state")
	ev.EvidenceType = get("evidence_type")
	ev.StartedAt = get("started_at")
	ev.EndedAt = get("ended_at")
	ev.DurationMS = getI("duration_ms")
	ev.ExitCode = getI("exit_code")
	ev.Truncated = getB("truncated")
	ev.SourceDigest = get("source_digest")
	ev.GraphDigest = get("graph_digest")
	ev.ImageDigest = get("image_digest")
	ev.InputDigest = get("input_digest")
	ev.EnvDigest = get("environment_digest")
	ev.ArtifactSubject = get("artifact_subject")
	ev.OracleType = get("oracle_type")
	ev.Detail = get("detail")
	ev.AdapterType = get("adapter_type")
	ev.AdapterVersion = get("adapter_version")
	ev.OriginalDigest = get("original_digest")
	ev.LossMapDigest = get("loss_map_digest")
	ev.Redactions = getI("redactions")
	ev.SkipReason = get("skip_reason")
	ev.Clock = get("clock")
	if v, ok := obj.Get("raw_refs"); ok {
		if arr, ok := v.([]canon.Value); ok {
			for _, item := range arr {
				if io2, ok := item.(*canon.Object); ok {
					rr := RawRef{}
					if s, ok := io2.Get("name"); ok {
						rr.Name, _ = s.(string)
					}
					if s, ok := io2.Get("sha256"); ok {
						rr.SHA256, _ = s.(string)
					}
					if s, ok := io2.Get("bytes"); ok {
						if n, ok := s.(interface{ Int64() (int64, error) }); ok {
							rr.Bytes, _ = n.Int64()
						}
					}
					ev.RawRefs = append(ev.RawRefs, rr)
				}
			}
		}
	}
	if v, ok := obj.Get("contradicts"); ok {
		if arr, ok := v.([]canon.Value); ok {
			for _, item := range arr {
				if s, ok := item.(string); ok {
					ev.Contradicts = append(ev.Contradicts, s)
				}
			}
		}
	}
	return ev, nil
}
