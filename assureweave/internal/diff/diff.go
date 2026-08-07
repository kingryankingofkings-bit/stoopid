// SPDX-License-Identifier: Apache-2.0
// Package diff compares two capsules by typed entity, evidence, and
// artifact identity (FR-026). It never reduces the comparison to a single
// score.
package diff

import (
	"fmt"
	"sort"
	"strings"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/capsule"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/policy"
)

// Change is one typed difference.
type Change struct {
	Kind   string `json:"kind"`   // entity_added|entity_removed|evidence_state|artifact_subject|release_verdict|graph_digest
	Entity string `json:"entity"` // entity/obligation/artifact id
	Old    string `json:"old"`
	New    string `json:"new"`
}

// Result is a complete typed comparison.
type Result struct {
	OldCapsule string
	NewCapsule string
	Changes    []Change
}

// Value renders the canonical diff document.
func (r *Result) Value() map[string]any {
	chs := make([]any, 0, len(r.Changes))
	for _, c := range r.Changes {
		chs = append(chs, map[string]any{"kind": c.Kind, "entity": c.Entity, "old": c.Old, "new": c.New})
	}
	return map[string]any{
		"schema_version": "1.0",
		"old":            r.OldCapsule,
		"new":            r.NewCapsule,
		"changes":        chs,
	}
}

// Text renders the human view.
func (r *Result) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "capsule diff: %s -> %s\n", r.OldCapsule, r.NewCapsule)
	if len(r.Changes) == 0 {
		b.WriteString("no typed differences\n")
		return b.String()
	}
	for _, c := range r.Changes {
		fmt.Fprintf(&b, "  %-16s %-20s %s -> %s\n", c.Kind, c.Entity, short(c.Old), short(c.New))
	}
	return b.String()
}

func short(s string) string {
	if len(s) > 24 {
		return s[:24] + "…"
	}
	if s == "" {
		return "(none)"
	}
	return s
}

// Compare loads two capsules structurally and produces typed differences.
// Comparison succeeds (exit 0) even when differences exist; only unreadable
// or corrupt capsules fail.
func Compare(oldPath, newPath string) (*Result, error) {
	oldM, oldFiles, err := capsule.Read(oldPath)
	if err != nil {
		return nil, fmt.Errorf("old capsule: %w", err)
	}
	if err := capsule.VerifyStructure(oldM, oldFiles); err != nil {
		return nil, fmt.Errorf("old capsule: %w", err)
	}
	newM, newFiles, err := capsule.Read(newPath)
	if err != nil {
		return nil, fmt.Errorf("new capsule: %w", err)
	}
	if err := capsule.VerifyStructure(newM, newFiles); err != nil {
		return nil, fmt.Errorf("new capsule: %w", err)
	}

	res := &Result{OldCapsule: oldPath, NewCapsule: newPath}
	add := func(kind, entity, o, n string) {
		res.Changes = append(res.Changes, Change{Kind: kind, Entity: entity, Old: o, New: n})
	}

	if oldM.GraphDigest != newM.GraphDigest {
		add("graph_digest", oldM.ContractID, oldM.GraphDigest, newM.GraphDigest)
	}
	if oldM.ArtifactSubject != newM.ArtifactSubject {
		add("artifact_subject", "", oldM.ArtifactSubject, newM.ArtifactSubject)
	}
	if oldM.ReleasePass != newM.ReleasePass {
		add("release_verdict", "", fmt.Sprintf("release_pass=%v", oldM.ReleasePass), fmt.Sprintf("release_pass=%v", newM.ReleasePass))
	}

	oldEnts := entityIDs(oldFiles)
	newEnts := entityIDs(newFiles)
	for _, id := range sortedKeys(oldEnts) {
		if _, ok := newEnts[id]; !ok {
			add("entity_removed", id, oldEnts[id], "")
		}
	}
	for _, id := range sortedKeys(newEnts) {
		if _, ok := oldEnts[id]; !ok {
			add("entity_added", id, "", newEnts[id])
		}
	}

	oldEv := evidenceStates(oldFiles)
	newEv := evidenceStates(newFiles)
	for _, ob := range sortedKeys(oldEv) {
		if ns, ok := newEv[ob]; ok && ns != oldEv[ob] {
			add("evidence_state", ob, oldEv[ob], ns)
		}
	}
	return res, nil
}

func entityIDs(files map[string][]byte) map[string]string {
	out := map[string]string{}
	data, ok := files["contract/assureweave.json"]
	if !ok {
		return out
	}
	c, err := ceir.ParseContract(data)
	if err != nil {
		return out
	}
	for _, p := range c.Problems {
		out[p.ID] = "problem"
	}
	for _, cl := range c.Claims {
		out[cl.ID] = "claim"
	}
	for _, r := range c.Requirements {
		out[r.ID] = "requirement"
	}
	for _, ct := range c.Controls {
		out[ct.ID] = "control"
	}
	for _, m := range c.Modules {
		out[m.ID] = "module"
	}
	for _, o := range c.Obligations {
		out[o.ID] = "obligation"
	}
	for _, a := range c.ArtifactPlan.Artifacts {
		out[a.ID] = "artifact"
	}
	return out
}

func evidenceStates(files map[string][]byte) map[string]string {
	out := map[string]string{}
	for path, data := range files {
		if !strings.HasPrefix(path, "evidence/") || !strings.HasSuffix(path, "/normalized.json") {
			continue
		}
		ev, err := policy.DecodeEvidence(data)
		if err != nil {
			continue
		}
		out[ev.ObligationID] = ev.State
	}
	return out
}

func sortedKeys[V any](m map[string]V) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}
