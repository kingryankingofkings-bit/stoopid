// SPDX-License-Identifier: Apache-2.0
package ablate

import (
	"os"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/canon"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
)

// Outcome is the recorded result of running the real product pipeline over
// one corpus case. Every evaluation mode reads the same outcome and applies
// its own (weaker or full) acceptance rule, so baselines and ablations see
// identical inputs and identical execution evidence — only the decision
// procedure differs (14-validation-and-release-plan.md "Baselines").
type Outcome struct {
	// Contract stage.
	ParseOK   bool   `json:"parse_ok"`
	CompileOK bool   `json:"compile_ok"`
	StageErr  string `json:"stage_error"`

	// Execution stage: obligation id -> evidence state (eight-state lattice).
	States map[string]string `json:"states"`
	// ExitCodes records the raw process exit per executed obligation, which
	// is all a CI-style aggregate status can observe.
	ExitCodes map[string]int64 `json:"exit_codes"`
	// SourceStage marks which obligations ran at source stage, so the
	// source-only baseline (B-04) can ignore package-stage results.
	SourceStage map[string]bool `json:"source_stage"`

	// Packaging stage.
	Packed          bool   `json:"packed"`
	PackError       string `json:"pack_error"`
	CapsulePath     string `json:"capsule_path"`
	ArtifactSubject string `json:"artifact_subject"`
	ReleasePass     bool   `json:"release_pass"`
}

// Value renders the canonical outcome document.
func (o *Outcome) Value() map[string]any {
	states := map[string]any{}
	for k, v := range o.States {
		states[k] = v
	}
	exits := map[string]any{}
	for k, v := range o.ExitCodes {
		exits[k] = v
	}
	srcStage := map[string]any{}
	for k, v := range o.SourceStage {
		srcStage[k] = v
	}
	return map[string]any{
		"schema_version": "1.0",
		"parse_ok":       o.ParseOK, "compile_ok": o.CompileOK, "stage_error": o.StageErr,
		"states": states, "exit_codes": exits, "source_stage": srcStage,
		"packed": o.Packed, "pack_error": o.PackError,
		"capsule_path": o.CapsulePath, "artifact_subject": o.ArtifactSubject,
		"release_pass": o.ReleasePass,
	}
}

// LoadOutcome reads a recorded pipeline outcome.
func LoadOutcome(path string) (*Outcome, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	val, err := canon.DecodeStrict(data, canon.ContractLimits())
	if err != nil {
		return nil, err
	}
	obj := val.(*canon.Object)
	o := &Outcome{States: map[string]string{}, ExitCodes: map[string]int64{}, SourceStage: map[string]bool{}}
	boolOf := func(k string) bool {
		if v, ok := obj.Get(k); ok {
			if b, ok := v.(bool); ok {
				return b
			}
		}
		return false
	}
	strOf := func(k string) string {
		if v, ok := obj.Get(k); ok {
			if s, ok := v.(string); ok {
				return s
			}
		}
		return ""
	}
	o.ParseOK = boolOf("parse_ok")
	o.CompileOK = boolOf("compile_ok")
	o.Packed = boolOf("packed")
	o.ReleasePass = boolOf("release_pass")
	o.StageErr = strOf("stage_error")
	o.PackError = strOf("pack_error")
	o.CapsulePath = strOf("capsule_path")
	o.ArtifactSubject = strOf("artifact_subject")
	if v, ok := obj.Get("states"); ok {
		if so, ok := v.(*canon.Object); ok {
			for _, k := range so.SortedKeys() {
				if sv, ok := so.Get(k); ok {
					if s, ok := sv.(string); ok {
						o.States[k] = s
					}
				}
			}
		}
	}
	if v, ok := obj.Get("source_stage"); ok {
		if so, ok := v.(*canon.Object); ok {
			for _, k := range so.SortedKeys() {
				if sv, ok := so.Get(k); ok {
					if b, ok := sv.(bool); ok {
						o.SourceStage[k] = b
					}
				}
			}
		}
	}
	if v, ok := obj.Get("exit_codes"); ok {
		if eo, ok := v.(*canon.Object); ok {
			for _, k := range eo.SortedKeys() {
				if ev, ok := eo.Get(k); ok {
					if n, ok := ev.(interface{ Int64() (int64, error) }); ok {
						if i, err := n.Int64(); err == nil {
							o.ExitCodes[k] = i
						}
					}
				}
			}
		}
	}
	return o, nil
}

// hasExecutionFailure reports whether any obligation produced a recorded
// failure or error — the only signal a CI-style aggregate status carries.
func (o *Outcome) hasExecutionFailure() bool {
	for _, s := range o.States {
		if s == ceir.StateFail || s == ceir.StateError {
			return true
		}
	}
	for _, code := range o.ExitCodes {
		if code != 0 {
			// A nonzero exit that the contract declared acceptable is not a
			// CI failure; only exits the runner itself surfaced as failures
			// matter, which the state map already carries. Exit codes are
			// retained for the record.
			_ = code
		}
	}
	return false
}

// hasNonPositiveState reports whether any obligation is in a non-pass state
// other than a plain fail/error — the states a status check collapses.
func (o *Outcome) hasNonPositiveState() bool {
	for _, s := range o.States {
		switch s {
		case ceir.StateMissing, ceir.StateSkipped, ceir.StateStale, ceir.StateInvalid, ceir.StateContradictory:
			return true
		}
	}
	return false
}
