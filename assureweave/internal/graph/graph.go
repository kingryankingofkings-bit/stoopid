// SPDX-License-Identifier: Apache-2.0
// Package graph compiles a parsed CEIR contract into a deterministic typed
// DAG, enforcing referential integrity, edge-type legality, acyclicity,
// duplicate-provider rejection, orphan-critical detection, and total typed
// paths from every critical claim to exact final-artifact evidence (M-03).
package graph

import (
	"fmt"
	"sort"
	"strings"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/canon"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
)

// Edge is one typed graph edge.
type Edge struct {
	Type string `json:"type"` // covers|satisfies|evidences|depends_on|governs|implemented_in|built_by|smoked_by|imports_for|produces
	From string `json:"from"`
	To   string `json:"to"`
}

// Diagnostic is one stable compile failure.
type Diagnostic struct {
	Code     string `json:"code"`
	EntityID string `json:"entity_id"`
	Msg      string `json:"message"`
}

// CompileError aggregates graph diagnostics; any P0 diagnostic prevents
// all execution.
type CompileError struct{ Diags []Diagnostic }

func (e *CompileError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "graph invalid: %d diagnostic(s)", len(e.Diags))
	for i, d := range e.Diags {
		if i >= 8 {
			fmt.Fprintf(&b, "; and %d more", len(e.Diags)-8)
			break
		}
		fmt.Fprintf(&b, "; [%s] %s: %s", d.Code, d.EntityID, d.Msg)
	}
	return b.String()
}

// Plan is the compiled execution plan.
type Plan struct {
	Contract       *ceir.Contract
	Edges          []Edge
	TopoSource     []string // source-stage obligations in deterministic order
	TopoPackage    []string // package-stage obligations in deterministic order
	CriticalClaims []string
	CriticalOblig  map[string]bool
	GraphDigest    string
	// ClaimObligations maps every claim to its transitively reachable
	// obligation set (via requirements), sorted.
	ClaimObligations map[string][]string
}

type kind int

const (
	kProblem kind = iota
	kClaim
	kRequirement
	kControl
	kModule
	kObligation
	kImport
	kArtifact
)

var kindName = map[kind]string{kProblem: "problem", kClaim: "claim", kRequirement: "requirement", kControl: "control", kModule: "module", kObligation: "obligation", kImport: "import", kArtifact: "artifact"}

// Compile validates the typed graph and produces a deterministic plan.
func Compile(c *ceir.Contract) (*Plan, error) {
	var diags []Diagnostic
	add := func(code, id, msg string, a ...any) {
		diags = append(diags, Diagnostic{Code: code, EntityID: id, Msg: fmt.Sprintf(msg, a...)})
	}

	// Global ID namespace.
	ids := map[string]kind{}
	reg := func(id string, k kind) {
		if id == "" {
			return
		}
		if prev, dup := ids[id]; dup {
			add("DUPLICATE_ID", id, "id already declared as %s", kindName[prev])
			return
		}
		ids[id] = k
	}
	for _, p := range c.Problems {
		reg(p.ID, kProblem)
	}
	for _, cl := range c.Claims {
		reg(cl.ID, kClaim)
	}
	for _, r := range c.Requirements {
		reg(r.ID, kRequirement)
	}
	for _, ct := range c.Controls {
		reg(ct.ID, kControl)
	}
	for _, m := range c.Modules {
		reg(m.ID, kModule)
	}
	for _, o := range c.Obligations {
		reg(o.ID, kObligation)
	}
	for _, im := range c.Imports {
		reg(im.ID, kImport)
	}
	for _, a := range c.ArtifactPlan.Artifacts {
		reg(a.ID, kArtifact)
	}

	var edges []Edge
	ref := func(edgeType, from, to string, want kind) {
		if to == "" || from == "" {
			return
		}
		k, ok := ids[to]
		if !ok {
			add("DANGLING_REFERENCE", from, "%s edge references unknown id %q", edgeType, to)
			return
		}
		if k != want {
			add("ILLEGAL_EDGE", from, "%s edge must reference a %s; %q is a %s", edgeType, kindName[want], to, kindName[k])
			return
		}
		edges = append(edges, Edge{Type: edgeType, From: from, To: to})
	}

	for _, cl := range c.Claims {
		for _, pid := range cl.ProblemIDs {
			ref("covers", cl.ID, pid, kProblem)
		}
	}
	for _, r := range c.Requirements {
		for _, cid := range r.ClaimIDs {
			ref("satisfies", r.ID, cid, kClaim)
		}
		for _, mid := range r.ModuleIDs {
			ref("implemented_in", r.ID, mid, kModule)
		}
	}
	for _, ct := range c.Controls {
		for _, rid := range ct.RequirementIDs {
			ref("governs", ct.ID, rid, kRequirement)
		}
	}
	obByID := map[string]*ceir.Obligation{}
	for i := range c.Obligations {
		o := &c.Obligations[i]
		obByID[o.ID] = o
		for _, rid := range o.RequirementIDs {
			ref("evidences", o.ID, rid, kRequirement)
		}
		for _, dep := range o.DependsOn {
			if dep == o.ID {
				add("GRAPH_CYCLE", o.ID, "obligation depends on itself")
				continue
			}
			ref("depends_on", o.ID, dep, kObligation)
		}
		for _, in := range o.InputsFrom {
			ref("inputs_from", o.ID, in, kObligation)
			found := false
			for _, dep := range o.DependsOn {
				if dep == in {
					found = true
					break
				}
			}
			if !found {
				add("ILLEGAL_EDGE", o.ID, "inputs_from %q must also be declared in depends_on", in)
			}
		}
		if o.ProducesArtifact != "" {
			ref("produces", o.ID, o.ProducesArtifact, kArtifact)
		}
	}
	for _, im := range c.Imports {
		ref("imports_for", im.ID, im.ObligationID, kObligation)
		if ob := obByID[im.ObligationID]; ob != nil {
			if ob.Oracle.Type != ceir.OracleImported {
				add("ILLEGAL_EDGE", im.ID, "import targets obligation %q whose oracle is %q, not imported", im.ObligationID, ob.Oracle.Type)
			} else if ob.Oracle.Adapter != im.Adapter {
				add("ILLEGAL_EDGE", im.ID, "import adapter %q does not match obligation adapter %q", im.Adapter, ob.Oracle.Adapter)
			}
		}
	}

	// Artifact plan coherence and duplicate providers.
	producers := map[string][]string{}
	for _, o := range c.Obligations {
		if o.ProducesArtifact != "" {
			producers[o.ProducesArtifact] = append(producers[o.ProducesArtifact], o.ID)
		}
	}
	for aid, provs := range producers {
		if len(provs) > 1 {
			sort.Strings(provs)
			add("DUPLICATE_PROVIDER", aid, "artifact has multiple producing obligations: %s", strings.Join(provs, ", "))
		}
	}
	if c.ArtifactPlan.Primary != "" {
		if k, ok := ids[c.ArtifactPlan.Primary]; !ok || k != kArtifact {
			add("DANGLING_REFERENCE", c.ArtifactPlan.Primary, "primary artifact is not declared")
		}
	}
	for _, a := range c.ArtifactPlan.Artifacts {
		if a.BuildObligation != "" {
			ref("built_by", a.ID, a.BuildObligation, kObligation)
			if ob := obByID[a.BuildObligation]; ob != nil {
				if ob.Type != ceir.ObBuild {
					add("ILLEGAL_EDGE", a.ID, "build_obligation %q has type %q, expected build", a.BuildObligation, ob.Type)
				}
				if ob.ProducesArtifact != a.ID {
					add("ILLEGAL_EDGE", a.ID, "build_obligation %q does not produce this artifact", a.BuildObligation)
				}
				if ob.ArtifactStage != ceir.StageSource {
					add("ILLEGAL_EDGE", a.ID, "build obligation must run at source stage")
				}
			}
		}
		for _, sid := range a.SmokeObligations {
			ref("smoked_by", a.ID, sid, kObligation)
			if ob := obByID[sid]; ob != nil && ob.ArtifactStage != ceir.StagePackage {
				add("ILLEGAL_EDGE", a.ID, "smoke obligation %q must run at package stage", sid)
			}
		}
	}

	// Package obligations may depend on source obligations, never the reverse.
	for _, o := range c.Obligations {
		if o.ArtifactStage == ceir.StageSource {
			for _, dep := range o.DependsOn {
				if d := obByID[dep]; d != nil && d.ArtifactStage == ceir.StagePackage {
					add("ILLEGAL_EDGE", o.ID, "source-stage obligation cannot depend on package-stage %q", dep)
				}
			}
		}
	}

	if len(edges) > ceir.MaxEdges {
		add("LIMIT", "", "edge count %d exceeds %d", len(edges), ceir.MaxEdges)
	}

	// Reverse coverage indexes.
	claimReqs := map[string][]string{}
	for _, r := range c.Requirements {
		for _, cid := range r.ClaimIDs {
			claimReqs[cid] = append(claimReqs[cid], r.ID)
		}
	}
	reqObs := map[string][]string{}
	for _, o := range c.Obligations {
		for _, rid := range o.RequirementIDs {
			reqObs[rid] = append(reqObs[rid], o.ID)
		}
	}

	// Orphans and totality.
	var criticalClaims []string
	claimObs := map[string][]string{}
	criticalOb := map[string]bool{}
	for _, cl := range c.Claims {
		obSet := map[string]bool{}
		for _, rid := range claimReqs[cl.ID] {
			for _, oid := range reqObs[rid] {
				obSet[oid] = true
			}
		}
		var obs []string
		for oid := range obSet {
			obs = append(obs, oid)
		}
		sort.Strings(obs)
		claimObs[cl.ID] = obs
		if cl.Criticality != "critical" {
			continue
		}
		criticalClaims = append(criticalClaims, cl.ID)
		if len(claimReqs[cl.ID]) == 0 {
			add("ORPHAN_CRITICAL", cl.ID, "critical claim has no requirement")
			continue
		}
		for _, rid := range claimReqs[cl.ID] {
			if len(reqObs[rid]) == 0 {
				add("BROKEN_PATH", cl.ID, "requirement %q on critical path has no obligation", rid)
			}
		}
		for _, oid := range obs {
			criticalOb[oid] = true
		}
	}
	sort.Strings(criticalClaims)

	// Final-artifact evidence totality (FR-007): the release binding chain
	// must be intact — a declared primary artifact, produced by an evidenced
	// build obligation, verified by at least one package-stage smoke
	// obligation whose evidence binds to the exact packaged bytes. Every
	// critical claim's pass verdict is conditional on this chain at release
	// evaluation, so a missing chain is a compile-time totality failure.
	if len(criticalClaims) > 0 {
		if c.ArtifactPlan.Primary == "" || len(c.ArtifactPlan.Artifacts) == 0 {
			add("BROKEN_PATH", c.ArtifactPlan.Primary, "critical claims require a declared primary artifact")
		} else {
			var prim *ceir.ArtifactDecl
			for i := range c.ArtifactPlan.Artifacts {
				if c.ArtifactPlan.Artifacts[i].ID == c.ArtifactPlan.Primary {
					prim = &c.ArtifactPlan.Artifacts[i]
				}
			}
			if prim != nil {
				pkgSmoke := 0
				for _, sid := range prim.SmokeObligations {
					if ob := obByID[sid]; ob != nil && ob.ArtifactStage == ceir.StagePackage {
						pkgSmoke++
						criticalOb[sid] = true
					}
				}
				if pkgSmoke == 0 {
					add("BROKEN_PATH", prim.ID, "primary artifact has no package-stage smoke obligation: no total path to exact final-artifact evidence")
				}
				if prim.BuildObligation != "" {
					criticalOb[prim.BuildObligation] = true
				}
			}
		}
	}
	// A critical obligation is also one declared critical directly.
	for _, o := range c.Obligations {
		if o.Criticality == "critical" {
			criticalOb[o.ID] = true
		}
	}

	// Deterministic topological order per stage (Kahn, lexicographic ready set).
	topo, cyc := topoSort(c.Obligations)
	if len(cyc) > 0 {
		sort.Strings(cyc)
		add("GRAPH_CYCLE", cyc[0], "dependency cycle among obligations: %s", strings.Join(cyc, ", "))
	}
	var topoSrc, topoPkg []string
	for _, oid := range topo {
		if obByID[oid].ArtifactStage == ceir.StagePackage {
			topoPkg = append(topoPkg, oid)
		} else {
			topoSrc = append(topoSrc, oid)
		}
	}

	if len(diags) > 0 {
		sort.Slice(diags, func(i, j int) bool {
			if diags[i].EntityID != diags[j].EntityID {
				return diags[i].EntityID < diags[j].EntityID
			}
			return diags[i].Code < diags[j].Code
		})
		return nil, &CompileError{Diags: diags}
	}

	sort.Slice(edges, func(i, j int) bool {
		a, b := edges[i], edges[j]
		if a.Type != b.Type {
			return a.Type < b.Type
		}
		if a.From != b.From {
			return a.From < b.From
		}
		return a.To < b.To
	})

	digest, err := graphDigest(c, edges)
	if err != nil {
		return nil, fmt.Errorf("graph digest: %w", err)
	}

	return &Plan{
		Contract:         c,
		Edges:            edges,
		TopoSource:       topoSrc,
		TopoPackage:      topoPkg,
		CriticalClaims:   criticalClaims,
		CriticalOblig:    criticalOb,
		GraphDigest:      digest,
		ClaimObligations: claimObs,
	}, nil
}

// topoSort runs Kahn's algorithm over obligation depends_on edges with a
// lexicographically sorted ready set so completion order is deterministic.
// It returns the order and, when a cycle exists, the residual node set.
func topoSort(obs []ceir.Obligation) (order []string, cycle []string) {
	indeg := map[string]int{}
	next := map[string][]string{}
	for _, o := range obs {
		if _, ok := indeg[o.ID]; !ok {
			indeg[o.ID] = 0
		}
		for _, dep := range o.DependsOn {
			if dep == o.ID {
				continue
			}
			indeg[o.ID]++
			next[dep] = append(next[dep], o.ID)
		}
	}
	var ready []string
	for id, d := range indeg {
		if d == 0 {
			ready = append(ready, id)
		}
	}
	sort.Strings(ready)
	for len(ready) > 0 {
		id := ready[0]
		ready = ready[1:]
		order = append(order, id)
		changed := false
		for _, n := range next[id] {
			indeg[n]--
			if indeg[n] == 0 {
				ready = append(ready, n)
				changed = true
			}
		}
		if changed {
			sort.Strings(ready)
		}
	}
	if len(order) != len(indeg) {
		seen := map[string]bool{}
		for _, id := range order {
			seen[id] = true
		}
		for id := range indeg {
			if !seen[id] {
				cycle = append(cycle, id)
			}
		}
	}
	return order, cycle
}

// graphDigest hashes the canonical contract (minus the created_at
// observation) plus the sorted edge list. Wall-clock never enters identity
// (DR-002).
func graphDigest(c *ceir.Contract, edges []Edge) (string, error) {
	doc := map[string]any{
		"contract": CanonicalContractValue(c, false),
		"edges":    edges,
	}
	b, err := canon.MarshalCanonical(doc)
	if err != nil {
		return "", err
	}
	return canon.SHA256Hex(b), nil
}

// CanonicalContractValue converts a validated contract back into a plain
// value tree for canonical serialization. Entity arrays and every
// set-semantics field are sorted so semantically identical contracts yield
// byte-identical canonical form (FR-003). Sequences (argv, compensation)
// preserve order. withTimestamp controls whether created_at (an
// observation, excluded from identity) is included.
func CanonicalContractValue(c *ceir.Contract, withTimestamp bool) map[string]any {
	arts := make([]any, 0, len(c.ArtifactPlan.Artifacts))
	for _, a := range sortedBy(c.ArtifactPlan.Artifacts, func(a ceir.ArtifactDecl) string { return a.ID }) {
		arts = append(arts, map[string]any{
			"id": a.ID, "filename": a.Filename, "media_type": a.MediaType,
			"max_bytes": a.MaxBytes, "build_obligation": a.BuildObligation,
			"smoke_obligations": setList(a.SmokeObligations),
		})
	}
	probs := make([]any, 0, len(c.Problems))
	for _, p := range sortedBy(c.Problems, func(p ceir.Problem) string { return p.ID }) {
		probs = append(probs, map[string]any{"id": p.ID, "statement": p.Statement, "affected_role": p.AffectedRole, "baseline": p.Baseline, "metrics": setList(p.Metrics)})
	}
	claims := make([]any, 0, len(c.Claims))
	for _, cl := range sortedBy(c.Claims, func(cl ceir.Claim) string { return cl.ID }) {
		claims = append(claims, map[string]any{"id": cl.ID, "problem_ids": setList(cl.ProblemIDs), "statement": cl.Statement, "criticality": cl.Criticality, "freshness": map[string]any{"max_age_seconds": cl.Freshness.MaxAgeSeconds}})
	}
	reqs := make([]any, 0, len(c.Requirements))
	for _, r := range sortedBy(c.Requirements, func(r ceir.Requirement) string { return r.ID }) {
		reqs = append(reqs, map[string]any{"id": r.ID, "claim_ids": setList(r.ClaimIDs), "category": r.Category, "priority": r.Priority, "module_ids": setList(r.ModuleIDs), "pass_threshold": r.PassThreshold})
	}
	ctrls := make([]any, 0, len(c.Controls))
	for _, ct := range sortedBy(c.Controls, func(ct ceir.Control) string { return ct.ID }) {
		ctrls = append(ctrls, map[string]any{"id": ct.ID, "source": ct.Source, "version": ct.Version, "citation": ct.Citation, "requirement_ids": setList(ct.RequirementIDs)})
	}
	mods := make([]any, 0, len(c.Modules))
	for _, m := range sortedBy(c.Modules, func(m ceir.Module) string { return m.ID }) {
		mods = append(mods, map[string]any{"id": m.ID, "responsibility": m.Responsibility, "trust_boundary": m.TrustBoundary, "paths": setList(m.Paths)})
	}
	obs := make([]any, 0, len(c.Obligations))
	for _, o := range sortedBy(c.Obligations, func(o ceir.Obligation) string { return o.ID }) {
		env := map[string]any{}
		for k, v := range o.Command.Env {
			env[k] = v
		}
		om := map[string]any{
			"id": o.ID, "type": o.Type, "criticality": o.Criticality,
			"requirement_ids": setList(o.RequirementIDs), "depends_on": setList(o.DependsOn),
			"artifact_stage": o.ArtifactStage, "inputs_from": setList(o.InputsFrom),
			"produces_artifact": o.ProducesArtifact,
			"command": map[string]any{
				"argv": strList(o.Command.Argv), "env": env,
				"timeout_seconds": o.Command.TimeoutSeconds, "max_output_bytes": o.Command.MaxOutputBytes,
				"cpus": o.Command.CPUs, "memory_bytes": o.Command.MemoryBytes, "pids": o.Command.Pids,
				"tmpfs_bytes": o.Command.TmpfsBytes,
			},
			"oracle":                 oracleValue(o.Oracle),
			"expected_evidence_type": o.ExpectedEvidenceType,
			"cacheable":              o.Cacheable,
			"freshness":              map[string]any{"max_age_seconds": o.Freshness.MaxAgeSeconds},
		}
		obs = append(obs, om)
	}
	imps := make([]any, 0, len(c.Imports))
	for _, im := range sortedBy(c.Imports, func(im ceir.ImportDecl) string { return im.ID }) {
		imps = append(imps, map[string]any{"id": im.ID, "adapter": im.Adapter, "version": im.Version, "file": im.File, "obligation_id": im.ObligationID, "expected_subject": im.ExpectedSubject})
	}
	doc := map[string]any{
		"schema_version": c.SchemaVersion,
		"contract_id":    c.ContractID,
		"change_id":      c.ChangeID,
		"source":         map[string]any{"root": c.Source.Root, "digest": c.Source.Digest},
		"runner":         map[string]any{"engine": c.Runner.Engine, "image_digest": c.Runner.ImageDigest},
		"artifact_plan":  map[string]any{"primary": c.ArtifactPlan.Primary, "artifacts": arts},
		"problems":       probs,
		"claims":         claims,
		"requirements":   reqs,
		"controls":       ctrls,
		"modules":        mods,
		"obligations":    obs,
		"imports":        imps,
		"secret_policy": map[string]any{
			"redact_values_env": setList(c.SecretPolicy.RedactValuesEnv),
			"redact_patterns":   setList(c.SecretPolicy.RedactPatterns),
			"classified_paths":  setList(c.SecretPolicy.ClassifiedPaths),
		},
	}
	if withTimestamp {
		doc["created_at"] = c.CreatedAt
	}
	return doc
}

func oracleValue(o ceir.Oracle) map[string]any {
	m := map[string]any{"type": o.Type, "allow_truncated": o.AllowTruncated}
	switch o.Type {
	case ceir.OracleExitCode:
		sorted := append([]int64(nil), o.AllowedExitCodes...)
		sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
		codes := make([]any, 0, len(sorted))
		for _, cd := range sorted {
			codes = append(codes, cd)
		}
		m["allowed_exit_codes"] = codes
	case ceir.OracleFileDig:
		m["path"] = o.Path
		m["sha256_any_of"] = setList(o.SHA256AnyOf)
	case ceir.OracleTreeDig:
		m["path"] = o.Path
		m["tree_sha256"] = o.TreeSHA256
	case ceir.OracleJSONPtr:
		m["file"], m["stream"], m["pointer"], m["comparator"], m["value"] = o.File, o.Stream, o.Pointer, o.Comparator, o.Value
	case ceir.OracleTextRE2:
		m["file"], m["stream"] = o.File, o.Stream
		m["required_patterns"] = setList(o.RequiredPatterns)
		m["forbidden_patterns"] = setList(o.ForbiddenPatterns)
	case ceir.OracleNumeric:
		m["file"], m["stream"], m["pointer"], m["comparator"], m["value"] = o.File, o.Stream, o.Pointer, o.Comparator, o.Value
		m["scale"] = o.Scale
	case ceir.OracleImported:
		m["adapter"], m["adapter_version"] = o.Adapter, o.AdapterVersion
	case ceir.OracleRecovery:
		if o.Recovery != nil {
			fps := make([]any, 0, len(o.Recovery.FaultPoints))
			for _, fp := range o.Recovery.FaultPoints {
				fps = append(fps, map[string]any{"id": fp.ID, "kind": fp.Kind, "target": fp.Target})
			}
			m["recovery"] = map[string]any{
				"fixture":                   o.Recovery.Fixture,
				"precondition_tree_sha256":  o.Recovery.PreconditionTree,
				"expected_post_tree_sha256": o.Recovery.ExpectedPostTree,
				"last_good_path":            o.Recovery.LastGoodPath,
				"last_good_tree_sha256":     o.Recovery.LastGoodTree,
				"fault_points":              fps,
				"compensation":              strList(o.Recovery.Compensation),
				"budget_ms":                 o.Recovery.BudgetMS,
			}
		}
	}
	return m
}

func strList(s []string) []any {
	out := make([]any, 0, len(s))
	for _, v := range s {
		out = append(out, v)
	}
	return out
}

// setList sorts a set-semantics string list for canonical form.
func setList(s []string) []any {
	sorted := append([]string(nil), s...)
	sort.Strings(sorted)
	return strList(sorted)
}

// sortedBy returns a copy of items sorted by the key function.
func sortedBy[T any](items []T, key func(T) string) []T {
	out := append([]T(nil), items...)
	sort.Slice(out, func(i, j int) bool { return key(out[i]) < key(out[j]) })
	return out
}

// Lock is the canonical compile output (assureweave.lock.json).
type Lock struct {
	SchemaVersion  string
	ContractID     string
	ChangeID       string
	CreatedAt      string
	GraphDigest    string
	SourceDigest   string
	RunnerImage    string
	TopoSource     []string
	TopoPackage    []string
	CriticalClaims []string
	Edges          []Edge
	CanonicalDoc   map[string]any // full canonical contract with timestamp
}

// BuildLock assembles the lock document value tree.
func BuildLock(p *Plan, sourceDigest, productVersion string) map[string]any {
	edges := make([]any, 0, len(p.Edges))
	for _, e := range p.Edges {
		edges = append(edges, map[string]any{"type": e.Type, "from": e.From, "to": e.To})
	}
	return map[string]any{
		"schema_version":  ceir.LockSchemaCurrent,
		"contract_id":     p.Contract.ContractID,
		"change_id":       p.Contract.ChangeID,
		"created_at":      p.Contract.CreatedAt,
		"graph_digest":    p.GraphDigest,
		"source_digest":   sourceDigest,
		"runner_image":    p.Contract.Runner.ImageDigest,
		"topo_source":     strList(p.TopoSource),
		"topo_package":    strList(p.TopoPackage),
		"critical_claims": strList(p.CriticalClaims),
		"edges":           edges,
		"contract":        CanonicalContractValue(p.Contract, true),
		"compiled_by":     map[string]any{"product": "assureweave", "version": productVersion},
	}
}
