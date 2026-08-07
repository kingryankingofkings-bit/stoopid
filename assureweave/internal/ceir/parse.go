// SPDX-License-Identifier: Apache-2.0
package ceir

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/canon"
)

// ParseIssue is one bounded validation failure with a stable location.
type ParseIssue struct {
	Code string `json:"code"`
	Path string `json:"path"`
	Msg  string `json:"message"`
}

// ParseError aggregates bounded validation failures.
type ParseError struct {
	Issues []ParseIssue
}

const maxIssues = 50

func (e *ParseError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "contract invalid: %d issue(s)", len(e.Issues))
	for i, is := range e.Issues {
		if i >= 5 {
			fmt.Fprintf(&b, "; and %d more", len(e.Issues)-5)
			break
		}
		fmt.Fprintf(&b, "; [%s] %s: %s", is.Code, is.Path, is.Msg)
	}
	return b.String()
}

// UnsupportedVersionError distinguishes exit code 6 from exit code 2.
type UnsupportedVersionError struct{ Version string }

func (e *UnsupportedVersionError) Error() string {
	return fmt.Sprintf("unsupported contract schema_version %q (supported: %s, %s)", e.Version, ContractSchemaCurrent, ContractSchemaPrevious)
}

type errs struct{ list []ParseIssue }

func (e *errs) add(code, path, msg string, a ...any) {
	if len(e.list) < maxIssues {
		e.list = append(e.list, ParseIssue{Code: code, Path: path, Msg: fmt.Sprintf(msg, a...)})
	}
}
func (e *errs) err() error {
	if len(e.list) == 0 {
		return nil
	}
	return &ParseError{Issues: e.list}
}

// obj is a strict object reader: every access marks the key used; finish()
// rejects unknown keys (FR-002 unknown critical fields).
type obj struct {
	o    *canon.Object
	path string
	e    *errs
	used map[string]bool
}

func newObj(o *canon.Object, path string, e *errs) *obj {
	return &obj{o: o, path: path, e: e, used: map[string]bool{}}
}

func (r *obj) finish() {
	for _, k := range r.o.Keys() {
		if !r.used[k] {
			r.e.add("UNKNOWN_FIELD", r.path+"/"+k, "unknown field %q in critical object", k)
		}
	}
}

func (r *obj) raw(key string) (canon.Value, bool) {
	r.used[key] = true
	return r.o.Get(key)
}

func (r *obj) str(key string, required bool) string {
	v, ok := r.raw(key)
	if !ok {
		if required {
			r.e.add("MISSING_FIELD", r.path, "required field %q missing", key)
		}
		return ""
	}
	s, ok := v.(string)
	if !ok {
		r.e.add("WRONG_TYPE", r.path+"/"+key, "expected string")
		return ""
	}
	// A present-but-empty required string is not a valid value: it slipped past
	// every grammar/enum/pattern check because those guard on `!= ""`, so an
	// empty id, version, timestamp or criticality was silently accepted and then
	// compiled into the graph (empty topo entries, fail-open criticality). Flag
	// it here, once, for every required string field.
	if required && s == "" {
		r.e.add("EMPTY_FIELD", r.path+"/"+key, "required field %q must not be empty", key)
	}
	return s
}

func (r *obj) i64(key string, required bool, def int64) int64 {
	v, ok := r.raw(key)
	if !ok {
		if required {
			r.e.add("MISSING_FIELD", r.path, "required field %q missing", key)
		}
		return def
	}
	n, ok := v.(json.Number)
	if !ok {
		r.e.add("WRONG_TYPE", r.path+"/"+key, "expected integer")
		return def
	}
	i, err := n.Int64()
	if err != nil {
		r.e.add("WRONG_TYPE", r.path+"/"+key, "expected 64-bit integer: %v", err)
		return def
	}
	return i
}

func (r *obj) boolean(key string, def bool) bool {
	v, ok := r.raw(key)
	if !ok {
		return def
	}
	b, ok := v.(bool)
	if !ok {
		r.e.add("WRONG_TYPE", r.path+"/"+key, "expected boolean")
		return def
	}
	return b
}

func (r *obj) arr(key string, required bool) []canon.Value {
	v, ok := r.raw(key)
	if !ok {
		if required {
			r.e.add("MISSING_FIELD", r.path, "required field %q missing", key)
		}
		return nil
	}
	a, ok := v.([]canon.Value)
	if !ok {
		r.e.add("WRONG_TYPE", r.path+"/"+key, "expected array")
		return nil
	}
	return a
}

func (r *obj) obj(key string, required bool) *obj {
	v, ok := r.raw(key)
	if !ok {
		if required {
			r.e.add("MISSING_FIELD", r.path, "required field %q missing", key)
		}
		return nil
	}
	o, ok := v.(*canon.Object)
	if !ok {
		r.e.add("WRONG_TYPE", r.path+"/"+key, "expected object")
		return nil
	}
	return newObj(o, r.path+"/"+key, r.e)
}

func (r *obj) strArr(key string, required bool) []string {
	a := r.arr(key, required)
	out := make([]string, 0, len(a))
	for i, v := range a {
		s, ok := v.(string)
		if !ok {
			r.e.add("WRONG_TYPE", fmt.Sprintf("%s/%s/%d", r.path, key, i), "expected string")
			continue
		}
		out = append(out, s)
	}
	return out
}

// strArrSet reads a set-semantics string array: duplicates are rejected
// because canonical form sorts these fields (FR-003 set semantics).
func (r *obj) strArrSet(key string, required bool) []string {
	vals := r.strArr(key, required)
	seen := map[string]bool{}
	for i, v := range vals {
		if seen[v] {
			r.e.add("DUPLICATE_SET_ENTRY", fmt.Sprintf("%s/%s/%d", r.path, key, i), "duplicate entry %q in set-semantics array", v)
		}
		seen[v] = true
	}
	return vals
}

func (r *obj) i64Arr(key string, required bool) []int64 {
	a := r.arr(key, required)
	out := make([]int64, 0, len(a))
	for i, v := range a {
		n, ok := v.(json.Number)
		if !ok {
			r.e.add("WRONG_TYPE", fmt.Sprintf("%s/%s/%d", r.path, key, i), "expected integer")
			continue
		}
		iv, err := n.Int64()
		if err != nil {
			r.e.add("WRONG_TYPE", fmt.Sprintf("%s/%s/%d", r.path, key, i), "%v", err)
			continue
		}
		out = append(out, iv)
	}
	return out
}

// ParseContract strictly decodes and validates a contract document.
// It returns *UnsupportedVersionError for out-of-range schema versions and
// *ParseError for every other validation failure.
func ParseContract(data []byte) (*Contract, error) {
	val, err := canon.DecodeStrict(data, canon.ContractLimits())
	if err != nil {
		return nil, &ParseError{Issues: []ParseIssue{{Code: "JSON", Path: "", Msg: err.Error()}}}
	}
	root, _ := val.(*canon.Object)
	e := &errs{}
	r := newObj(root, "", e)

	c := &Contract{}
	c.SchemaVersion = r.str("schema_version", true)
	// Only a present, non-empty, unrecognized version is a version-skew error
	// (the exit-6 class). A missing or empty schema_version is an ordinary
	// missing/empty-field ParseError -- str() has already recorded it -- so fall
	// through and let it surface with the other issues rather than being
	// misreported as an unsupported version of "".
	if c.SchemaVersion != "" && c.SchemaVersion != ContractSchemaCurrent && c.SchemaVersion != ContractSchemaPrevious {
		return nil, &UnsupportedVersionError{Version: c.SchemaVersion}
	}
	c.ContractID = r.str("contract_id", true)
	if c.ContractID != "" && !ValidScopedID(c.ContractID) {
		e.add("BAD_ID", "/contract_id", "invalid contract id grammar")
	}
	c.ChangeID = r.str("change_id", true)
	if c.ChangeID != "" && !ValidScopedID(c.ChangeID) {
		e.add("BAD_ID", "/change_id", "invalid change id grammar")
	}
	c.CreatedAt = r.str("created_at", true)
	if c.CreatedAt != "" && !ValidTimestamp(c.CreatedAt) {
		e.add("BAD_TIMESTAMP", "/created_at", "expected RFC 3339 UTC seconds (YYYY-MM-DDTHH:MM:SSZ)")
	}

	if so := r.obj("source", true); so != nil {
		c.Source.Root = so.str("root", true)
		if c.Source.Root != "" && c.Source.Root != "." {
			if err := ValidRelPath(c.Source.Root); err != nil {
				e.add("BAD_PATH", so.path+"/root", "%v", err)
			}
		}
		c.Source.Digest = so.str("digest", false)
		if c.Source.Digest != "" && !ValidHexDigest(c.Source.Digest) {
			e.add("BAD_DIGEST", so.path+"/digest", "expected lowercase hex sha256")
		}
		so.finish()
	}

	if ro := r.obj("runner", true); ro != nil {
		c.Runner.Engine = ro.str("engine", true)
		if c.Runner.Engine != "" && c.Runner.Engine != "docker" {
			e.add("BAD_ENUM", ro.path+"/engine", "unsupported engine %q", c.Runner.Engine)
		}
		c.Runner.ImageDigest = ro.str("image_digest", true)
		if c.Runner.ImageDigest != "" && !ValidImageDigest(c.Runner.ImageDigest) {
			e.add("BAD_DIGEST", ro.path+"/image_digest", "expected sha256:<64 lowercase hex>")
		}
		ro.finish()
	}

	if ap := r.obj("artifact_plan", true); ap != nil {
		c.ArtifactPlan.Primary = ap.str("primary", true)
		arts := ap.arr("artifacts", true)
		if len(arts) > MaxArtifacts {
			e.add("LIMIT", ap.path+"/artifacts", "more than %d artifacts", MaxArtifacts)
		}
		if len(arts) == 0 {
			e.add("MISSING_FIELD", ap.path+"/artifacts", "artifact plan must declare at least one artifact")
		}
		for i, av := range arts {
			ao, ok := av.(*canon.Object)
			if !ok {
				e.add("WRONG_TYPE", fmt.Sprintf("%s/artifacts/%d", ap.path, i), "expected object")
				continue
			}
			ar := newObj(ao, fmt.Sprintf("%s/artifacts/%d", ap.path, i), e)
			a := ArtifactDecl{
				ID:              ar.str("id", true),
				Filename:        ar.str("filename", true),
				MediaType:       ar.str("media_type", true),
				MaxBytes:        ar.i64("max_bytes", false, MaxArtifactBytes),
				BuildObligation: ar.str("build_obligation", true),
			}
			a.SmokeObligations = ar.strArrSet("smoke_obligations", true)
			if a.ID != "" && !ValidEntityID(a.ID) {
				e.add("BAD_ID", ar.path+"/id", "invalid entity id grammar")
			}
			if a.Filename != "" {
				if err := ValidRelPath(a.Filename); err != nil {
					e.add("BAD_PATH", ar.path+"/filename", "%v", err)
				}
			}
			if a.MaxBytes <= 0 || a.MaxBytes > MaxArtifactBytes {
				e.add("LIMIT", ar.path+"/max_bytes", "artifact max_bytes must be 1..%d", MaxArtifactBytes)
			}
			ar.finish()
			c.ArtifactPlan.Artifacts = append(c.ArtifactPlan.Artifacts, a)
		}
		ap.finish()
	}

	for i, pv := range r.arr("problems", true) {
		po, ok := pv.(*canon.Object)
		if !ok {
			e.add("WRONG_TYPE", fmt.Sprintf("/problems/%d", i), "expected object")
			continue
		}
		pr := newObj(po, fmt.Sprintf("/problems/%d", i), e)
		p := Problem{
			ID:           pr.str("id", true),
			Statement:    pr.str("statement", true),
			AffectedRole: pr.str("affected_role", true),
			Baseline:     pr.str("baseline", true),
			Metrics:      pr.strArrSet("metrics", true),
		}
		checkEntity(e, pr.path, p.ID, p.Statement)
		pr.finish()
		c.Problems = append(c.Problems, p)
	}

	for i, cv := range r.arr("claims", true) {
		co, ok := cv.(*canon.Object)
		if !ok {
			e.add("WRONG_TYPE", fmt.Sprintf("/claims/%d", i), "expected object")
			continue
		}
		cr := newObj(co, fmt.Sprintf("/claims/%d", i), e)
		cl := Claim{
			ID:          cr.str("id", true),
			ProblemIDs:  cr.strArrSet("problem_ids", true),
			Statement:   cr.str("statement", true),
			Criticality: cr.str("criticality", true),
		}
		if fo := cr.obj("freshness", false); fo != nil {
			cl.Freshness.MaxAgeSeconds = fo.i64("max_age_seconds", false, 0)
			if cl.Freshness.MaxAgeSeconds < 0 {
				fo.e.add("LIMIT", fo.path+"/max_age_seconds", "max_age_seconds must be >= 0")
			}
			fo.finish()
		}
		checkEntity(e, cr.path, cl.ID, cl.Statement)
		if cl.Criticality != "" && cl.Criticality != "critical" && cl.Criticality != "noncritical" {
			e.add("BAD_ENUM", cr.path+"/criticality", "expected critical|noncritical")
		}
		if len(cl.ProblemIDs) == 0 {
			e.add("MISSING_EDGE", cr.path+"/problem_ids", "claim must reference at least one problem")
		}
		cr.finish()
		c.Claims = append(c.Claims, cl)
	}

	for i, rv := range r.arr("requirements", true) {
		ro, ok := rv.(*canon.Object)
		if !ok {
			e.add("WRONG_TYPE", fmt.Sprintf("/requirements/%d", i), "expected object")
			continue
		}
		rr := newObj(ro, fmt.Sprintf("/requirements/%d", i), e)
		rq := Requirement{
			ID:            rr.str("id", true),
			ClaimIDs:      rr.strArrSet("claim_ids", true),
			Category:      rr.str("category", true),
			Priority:      rr.str("priority", true),
			ModuleIDs:     rr.strArrSet("module_ids", true),
			PassThreshold: rr.str("pass_threshold", true),
		}
		checkEntity(e, rr.path, rq.ID, rq.PassThreshold)
		if rq.Priority != "" && rq.Priority != "P0" && rq.Priority != "P1" {
			e.add("BAD_ENUM", rr.path+"/priority", "expected P0|P1")
		}
		if len(rq.ClaimIDs) == 0 {
			e.add("MISSING_EDGE", rr.path+"/claim_ids", "requirement must reference at least one claim")
		}
		rr.finish()
		c.Requirements = append(c.Requirements, rq)
	}

	for i, cv := range r.arr("controls", false) {
		co, ok := cv.(*canon.Object)
		if !ok {
			e.add("WRONG_TYPE", fmt.Sprintf("/controls/%d", i), "expected object")
			continue
		}
		cr := newObj(co, fmt.Sprintf("/controls/%d", i), e)
		ct := Control{
			ID:             cr.str("id", true),
			Source:         cr.str("source", true),
			Version:        cr.str("version", true),
			Citation:       cr.str("citation", false),
			RequirementIDs: cr.strArrSet("requirement_ids", true),
		}
		checkEntity(e, cr.path, ct.ID, ct.Source)
		cr.finish()
		c.Controls = append(c.Controls, ct)
	}

	for i, mv := range r.arr("modules", true) {
		mo, ok := mv.(*canon.Object)
		if !ok {
			e.add("WRONG_TYPE", fmt.Sprintf("/modules/%d", i), "expected object")
			continue
		}
		mr := newObj(mo, fmt.Sprintf("/modules/%d", i), e)
		m := Module{
			ID:             mr.str("id", true),
			Responsibility: mr.str("responsibility", true),
			TrustBoundary:  mr.str("trust_boundary", true),
			Paths:          mr.strArrSet("paths", false),
		}
		checkEntity(e, mr.path, m.ID, m.Responsibility)
		for j, p := range m.Paths {
			if err := ValidRelPath(p); err != nil {
				e.add("BAD_PATH", fmt.Sprintf("%s/paths/%d", mr.path, j), "%v", err)
			}
		}
		mr.finish()
		c.Modules = append(c.Modules, m)
	}

	for i, ov := range r.arr("obligations", true) {
		oo, ok := ov.(*canon.Object)
		if !ok {
			e.add("WRONG_TYPE", fmt.Sprintf("/obligations/%d", i), "expected object")
			continue
		}
		or := newObj(oo, fmt.Sprintf("/obligations/%d", i), e)
		c.Obligations = append(c.Obligations, parseObligation(or, e))
	}

	for i, iv := range r.arr("imports", false) {
		io2, ok := iv.(*canon.Object)
		if !ok {
			e.add("WRONG_TYPE", fmt.Sprintf("/imports/%d", i), "expected object")
			continue
		}
		ir := newObj(io2, fmt.Sprintf("/imports/%d", i), e)
		im := ImportDecl{
			ID:              ir.str("id", true),
			Adapter:         ir.str("adapter", true),
			Version:         ir.str("version", true),
			File:            ir.str("file", true),
			ObligationID:    ir.str("obligation_id", true),
			ExpectedSubject: ir.str("expected_subject", false),
		}
		if im.ID != "" && !ValidEntityID(im.ID) {
			e.add("BAD_ID", ir.path+"/id", "invalid entity id grammar")
		}
		if im.Adapter != "" && !adapterNames[im.Adapter] {
			e.add("BAD_ENUM", ir.path+"/adapter", "unsupported adapter %q", im.Adapter)
		}
		if im.File != "" {
			if err := ValidRelPath(im.File); err != nil {
				e.add("BAD_PATH", ir.path+"/file", "%v", err)
			}
		}
		if im.ExpectedSubject != "" && !ValidHexDigest(im.ExpectedSubject) {
			e.add("BAD_DIGEST", ir.path+"/expected_subject", "expected lowercase hex sha256")
		}
		ir.finish()
		c.Imports = append(c.Imports, im)
	}

	if sp := r.obj("secret_policy", false); sp != nil {
		c.SecretPolicy.RedactValuesEnv = sp.strArrSet("redact_values_env", false)
		c.SecretPolicy.RedactPatterns = sp.strArrSet("redact_patterns", false)
		c.SecretPolicy.ClassifiedPaths = sp.strArrSet("classified_paths", false)
		for j, p := range c.SecretPolicy.ClassifiedPaths {
			if err := ValidRelPath(p); err != nil {
				e.add("BAD_PATH", fmt.Sprintf("%s/classified_paths/%d", sp.path, j), "%v", err)
			}
		}
		sp.finish()
	}

	r.finish()

	if c.EntityCount() > MaxEntities {
		e.add("LIMIT", "", "entity count %d exceeds %d", c.EntityCount(), MaxEntities)
	}

	if err := e.err(); err != nil {
		return nil, err
	}
	return c, nil
}

func parseObligation(or *obj, e *errs) Obligation {
	ob := Obligation{
		ID:                   or.str("id", true),
		Type:                 or.str("type", true),
		Criticality:          or.str("criticality", true),
		RequirementIDs:       or.strArrSet("requirement_ids", true),
		DependsOn:            or.strArrSet("depends_on", false),
		ArtifactStage:        or.str("artifact_stage", true),
		InputsFrom:           or.strArrSet("inputs_from", false),
		ProducesArtifact:     or.str("produces_artifact", false),
		ExpectedEvidenceType: or.str("expected_evidence_type", true),
		Cacheable:            or.boolean("cacheable", false),
	}
	if ob.ID != "" && !ValidEntityID(ob.ID) {
		e.add("BAD_ID", or.path+"/id", "invalid entity id grammar")
	}
	if ob.Type != "" && !obligationTypes[ob.Type] {
		e.add("BAD_ENUM", or.path+"/type", "unsupported obligation type %q", ob.Type)
	}
	if ob.Criticality != "" && ob.Criticality != "critical" && ob.Criticality != "noncritical" {
		e.add("BAD_ENUM", or.path+"/criticality", "expected critical|noncritical")
	}
	if ob.ArtifactStage != "" && ob.ArtifactStage != StageSource && ob.ArtifactStage != StagePackage {
		e.add("BAD_ENUM", or.path+"/artifact_stage", "expected source|package")
	}
	if ob.ExpectedEvidenceType != "" && !evidenceTypes[ob.ExpectedEvidenceType] {
		e.add("BAD_ENUM", or.path+"/expected_evidence_type", "unsupported evidence type %q (ablation results can never be expected)", ob.ExpectedEvidenceType)
	}
	if len(ob.RequirementIDs) == 0 {
		e.add("MISSING_EDGE", or.path+"/requirement_ids", "obligation must reference at least one requirement")
	}
	if fo := or.obj("freshness", false); fo != nil {
		ob.Freshness.MaxAgeSeconds = fo.i64("max_age_seconds", false, 0)
		if ob.Freshness.MaxAgeSeconds < 0 {
			fo.e.add("LIMIT", fo.path+"/max_age_seconds", "max_age_seconds must be >= 0")
		}
		fo.finish()
	}

	if co := or.obj("command", true); co != nil {
		ob.Command.Argv = co.strArr("argv", true)
		if n := len(ob.Command.Argv); n == 0 {
			e.add("MISSING_FIELD", co.path+"/argv", "argv must not be empty")
		} else if n > MaxArgvItems {
			e.add("LIMIT", co.path+"/argv", "argv items exceed %d", MaxArgvItems)
		}
		total := 0
		for j, a := range ob.Command.Argv {
			if len(a) > MaxArgvItemBytes {
				e.add("LIMIT", fmt.Sprintf("%s/argv/%d", co.path, j), "argv item exceeds %d bytes", MaxArgvItemBytes)
			}
			total += len(a)
		}
		if total > MaxArgvTotalBytes {
			e.add("LIMIT", co.path+"/argv", "argv total exceeds %d bytes", MaxArgvTotalBytes)
		}
		if eo := co.obj("env", false); eo != nil {
			ob.Command.Env = map[string]string{}
			keys := eo.o.Keys()
			if len(keys) > MaxEnvKeys {
				e.add("LIMIT", eo.path, "env keys exceed %d", MaxEnvKeys)
			}
			envTotal := 0
			for _, k := range keys {
				eo.used[k] = true
				v, _ := eo.o.Get(k)
				s, ok := v.(string)
				if !ok {
					e.add("WRONG_TYPE", eo.path+"/"+k, "env value must be string")
					continue
				}
				if !ValidEnvKey(k) {
					e.add("BAD_ID", eo.path+"/"+k, "invalid env key grammar")
				}
				envTotal += len(k) + len(s)
				ob.Command.Env[k] = s
			}
			if envTotal > MaxEnvTotalBytes {
				e.add("LIMIT", eo.path, "env total exceeds %d bytes", MaxEnvTotalBytes)
			}
		}
		ob.Command.TimeoutSeconds = co.i64("timeout_seconds", false, DefaultTimeoutSec)
		if ob.Command.TimeoutSeconds < 1 || ob.Command.TimeoutSeconds > MaxTimeoutSec {
			e.add("LIMIT", co.path+"/timeout_seconds", "timeout must be 1..%d seconds", MaxTimeoutSec)
		}
		ob.Command.MaxOutputBytes = co.i64("max_output_bytes", false, MaxStreamBytes)
		if ob.Command.MaxOutputBytes < 1 || ob.Command.MaxOutputBytes > MaxStreamBytes {
			e.add("LIMIT", co.path+"/max_output_bytes", "max_output_bytes must be 1..%d", MaxStreamBytes)
		}
		ob.Command.CPUs = co.i64("cpus", false, 2)
		if ob.Command.CPUs < 1 || ob.Command.CPUs > 2 {
			e.add("LIMIT", co.path+"/cpus", "cpus must be 1..2")
		}
		ob.Command.MemoryBytes = co.i64("memory_bytes", false, MaxObligationMem)
		if ob.Command.MemoryBytes < 1<<20 || ob.Command.MemoryBytes > MaxObligationMem {
			e.add("LIMIT", co.path+"/memory_bytes", "memory_bytes must be 1MiB..%d", MaxObligationMem)
		}
		ob.Command.Pids = co.i64("pids", false, MaxObligationPids)
		if ob.Command.Pids < 1 || ob.Command.Pids > MaxObligationPids {
			e.add("LIMIT", co.path+"/pids", "pids must be 1..%d", MaxObligationPids)
		}
		ob.Command.TmpfsBytes = co.i64("tmpfs_bytes", false, 64<<20)
		if ob.Command.TmpfsBytes < 1<<16 || ob.Command.TmpfsBytes > 1<<30 {
			e.add("LIMIT", co.path+"/tmpfs_bytes", "tmpfs_bytes must be 64KiB..1GiB")
		}
		co.finish()
	}

	if oo := or.obj("oracle", true); oo != nil {
		ob.Oracle = parseOracle(oo, e)
	}

	// Cross-field coherence.
	if ob.Type == ObRecovery && ob.Oracle.Type != "" && ob.Oracle.Type != OracleRecovery {
		e.add("BAD_COMBINATION", or.path, "recovery obligation requires recovery_transition oracle")
	}
	if ob.Oracle.Type == OracleRecovery && ob.Type != ObRecovery {
		e.add("BAD_COMBINATION", or.path, "recovery_transition oracle requires recovery obligation type")
	}
	if ob.Type == ObSmoke && ob.ArtifactStage != StagePackage {
		e.add("BAD_COMBINATION", or.path, "smoke obligation must be package stage")
	}
	if ob.Oracle.Type == OracleImported && ob.ExpectedEvidenceType == EvNative {
		e.add("BAD_COMBINATION", or.path, "imported oracle cannot expect native evidence")
	}
	if ob.Oracle.Type != OracleImported && ob.ExpectedEvidenceType != "" &&
		ob.ExpectedEvidenceType != EvNative && ob.ExpectedEvidenceType != EvRecovery {
		e.add("BAD_COMBINATION", or.path, "imported evidence type requires imported oracle")
	}
	if ob.Type == ObRecovery && ob.ExpectedEvidenceType != "" && ob.ExpectedEvidenceType != EvRecovery {
		e.add("BAD_COMBINATION", or.path, "recovery obligation requires recovery evidence type")
	}
	or.finish()
	return ob
}

func parseOracle(oo *obj, e *errs) Oracle {
	o := Oracle{Type: oo.str("type", true)}
	if o.Type != "" && !oracleTypes[o.Type] {
		e.add("BAD_ENUM", oo.path+"/type", "unsupported oracle type %q", o.Type)
		oo.finish()
		return o
	}
	o.AllowTruncated = oo.boolean("allow_truncated", false)
	switch o.Type {
	case OracleExitCode:
		o.AllowedExitCodes = oo.i64Arr("allowed_exit_codes", true)
		if len(o.AllowedExitCodes) == 0 {
			e.add("MISSING_FIELD", oo.path, "allowed_exit_codes must not be empty")
		}
	case OracleFileDig:
		o.Path = oo.str("path", true)
		if o.Path != "" {
			if err := ValidRelPath(o.Path); err != nil {
				e.add("BAD_PATH", oo.path+"/path", "%v", err)
			}
		}
		o.SHA256AnyOf = oo.strArrSet("sha256_any_of", true)
		for j, d := range o.SHA256AnyOf {
			if !ValidHexDigest(d) {
				e.add("BAD_DIGEST", fmt.Sprintf("%s/sha256_any_of/%d", oo.path, j), "expected lowercase hex sha256")
			}
		}
		if len(o.SHA256AnyOf) == 0 {
			e.add("MISSING_FIELD", oo.path, "sha256_any_of must not be empty")
		}
	case OracleTreeDig:
		o.Path = oo.str("path", false)
		if o.Path != "" {
			if err := ValidRelPath(o.Path); err != nil {
				e.add("BAD_PATH", oo.path+"/path", "%v", err)
			}
		}
		o.TreeSHA256 = oo.str("tree_sha256", true)
		if o.TreeSHA256 != "" && !ValidHexDigest(o.TreeSHA256) {
			e.add("BAD_DIGEST", oo.path+"/tree_sha256", "expected lowercase hex sha256")
		}
	case OracleJSONPtr:
		o.File = oo.str("file", false)
		o.Stream = oo.str("stream", false)
		o.Pointer = oo.str("pointer", true)
		o.Comparator = oo.str("comparator", true)
		o.Value = oo.str("value", true)
		validateSourceRef(oo, e, o.File, o.Stream)
		if o.Comparator != "" && !validComparator(o.Comparator) {
			e.add("BAD_ENUM", oo.path+"/comparator", "expected eq|ne|lt|le|gt|ge")
		}
	case OracleTextRE2:
		o.File = oo.str("file", false)
		o.Stream = oo.str("stream", false)
		o.RequiredPatterns = oo.strArrSet("required_patterns", false)
		o.ForbiddenPatterns = oo.strArrSet("forbidden_patterns", false)
		validateSourceRef(oo, e, o.File, o.Stream)
		if len(o.RequiredPatterns)+len(o.ForbiddenPatterns) == 0 {
			e.add("MISSING_FIELD", oo.path, "text_re2 oracle needs at least one pattern")
		}
	case OracleNumeric:
		o.File = oo.str("file", false)
		o.Stream = oo.str("stream", false)
		o.Pointer = oo.str("pointer", false)
		o.Comparator = oo.str("comparator", true)
		o.Value = oo.str("value", true)
		o.Scale = oo.i64("scale", false, 0)
		validateSourceRef(oo, e, o.File, o.Stream)
		if o.Comparator != "" && !validComparator(o.Comparator) {
			e.add("BAD_ENUM", oo.path+"/comparator", "expected eq|ne|lt|le|gt|ge")
		}
		if o.Scale < 0 || o.Scale > 9 {
			e.add("LIMIT", oo.path+"/scale", "scale must be 0..9")
		}
	case OracleImported:
		o.Adapter = oo.str("adapter", true)
		o.AdapterVersion = oo.str("adapter_version", true)
		if o.Adapter != "" && !adapterNames[o.Adapter] {
			e.add("BAD_ENUM", oo.path+"/adapter", "unsupported adapter %q", o.Adapter)
		}
	case OracleRecovery:
		if ro := oo.obj("recovery", true); ro != nil {
			rt := &RecoveryTransition{
				Fixture:          ro.str("fixture", true),
				PreconditionTree: ro.str("precondition_tree_sha256", true),
				ExpectedPostTree: ro.str("expected_post_tree_sha256", true),
				LastGoodPath:     ro.str("last_good_path", true),
				LastGoodTree:     ro.str("last_good_tree_sha256", true),
				Compensation:     ro.strArr("compensation", false),
				BudgetMS:         ro.i64("budget_ms", false, 30000),
			}
			if rt.Fixture != "" {
				if err := ValidRelPath(rt.Fixture); err != nil {
					e.add("BAD_PATH", ro.path+"/fixture", "%v", err)
				}
			}
			for _, f := range []struct{ n, v string }{
				{"precondition_tree_sha256", rt.PreconditionTree},
				{"expected_post_tree_sha256", rt.ExpectedPostTree},
				{"last_good_tree_sha256", rt.LastGoodTree},
			} {
				if f.v != "" && !ValidHexDigest(f.v) {
					e.add("BAD_DIGEST", ro.path+"/"+f.n, "expected lowercase hex sha256")
				}
			}
			if rt.LastGoodPath != "" {
				if err := ValidRelPath(rt.LastGoodPath); err != nil {
					e.add("BAD_PATH", ro.path+"/last_good_path", "%v", err)
				}
			}
			if rt.BudgetMS < 100 || rt.BudgetMS > 600000 {
				e.add("LIMIT", ro.path+"/budget_ms", "budget_ms must be 100..600000")
			}
			seenFault := map[string]bool{}
			for j, fv := range ro.arr("fault_points", true) {
				fo, ok := fv.(*canon.Object)
				if !ok {
					e.add("WRONG_TYPE", fmt.Sprintf("%s/fault_points/%d", ro.path, j), "expected object")
					continue
				}
				fr := newObj(fo, fmt.Sprintf("%s/fault_points/%d", ro.path, j), e)
				fp := FaultPoint{ID: fr.str("id", true), Kind: fr.str("kind", true), Target: fr.str("target", false)}
				if fp.ID != "" && !ValidEntityID(fp.ID) {
					e.add("BAD_ID", fr.path+"/id", "invalid entity id grammar")
				}
				// Fault-point IDs key the schedule-result map the recovery oracle
				// evaluates; a duplicate would silently mask another schedule's
				// observation (last write wins), and "NORMAL" is reserved for the
				// unfaulted schedule, so a collision there would shadow it.
				if fp.ID != "" {
					if fp.ID == "NORMAL" {
						e.add("BAD_ID", fr.path+"/id", "fault point id %q is reserved for the normal schedule", fp.ID)
					} else if seenFault[fp.ID] {
						e.add("DUPLICATE_SET_ENTRY", fr.path+"/id", "duplicate fault point id %q", fp.ID)
					}
					seenFault[fp.ID] = true
				}
				if fp.Kind != "" && !faultKinds[fp.Kind] {
					e.add("BAD_ENUM", fr.path+"/kind", "expected interrupt_action|corrupt_input")
				}
				if fp.Kind == "corrupt_input" {
					if fp.Target == "" {
						e.add("MISSING_FIELD", fr.path, "corrupt_input fault requires target")
					} else if err := ValidRelPath(fp.Target); err != nil {
						e.add("BAD_PATH", fr.path+"/target", "%v", err)
					}
				}
				fr.finish()
				rt.FaultPoints = append(rt.FaultPoints, fp)
			}
			ro.finish()
			o.Recovery = rt
		}
	}
	oo.finish()
	return o
}

func validateSourceRef(oo *obj, e *errs, file, stream string) {
	if file == "" && stream == "" {
		e.add("MISSING_FIELD", oo.path, "oracle needs file or stream source")
		return
	}
	if file != "" && stream != "" {
		e.add("BAD_COMBINATION", oo.path, "oracle cannot use both file and stream")
	}
	if file != "" {
		if err := ValidRelPath(file); err != nil {
			e.add("BAD_PATH", oo.path+"/file", "%v", err)
		}
	}
	if stream != "" && stream != "stdout" && stream != "stderr" {
		e.add("BAD_ENUM", oo.path+"/stream", "expected stdout|stderr")
	}
}

func validComparator(c string) bool {
	switch c {
	case "eq", "ne", "lt", "le", "gt", "ge":
		return true
	}
	return false
}

func checkEntity(e *errs, path, id, text string) {
	if id != "" && !ValidEntityID(id) {
		e.add("BAD_ID", path+"/id", "invalid entity id grammar")
	}
	if err := ValidDisplayText(text); err != nil {
		e.add("BAD_TEXT", path, "%v", err)
	}
}

// SortedObligationIDs returns obligation IDs in lexicographic order.
func (c *Contract) SortedObligationIDs() []string {
	ids := make([]string, 0, len(c.Obligations))
	for _, o := range c.Obligations {
		ids = append(ids, o.ID)
	}
	sort.Strings(ids)
	return ids
}

// ObligationByID returns the obligation with the given ID.
func (c *Contract) ObligationByID(id string) *Obligation {
	for i := range c.Obligations {
		if c.Obligations[i].ID == id {
			return &c.Obligations[i]
		}
	}
	return nil
}

// ArtifactByID returns the declared artifact with the given ID.
func (c *Contract) ArtifactByID(id string) *ArtifactDecl {
	for i := range c.ArtifactPlan.Artifacts {
		if c.ArtifactPlan.Artifacts[i].ID == id {
			return &c.ArtifactPlan.Artifacts[i]
		}
	}
	return nil
}
