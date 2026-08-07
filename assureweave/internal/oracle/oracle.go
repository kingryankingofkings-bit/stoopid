// SPDX-License-Identifier: Apache-2.0
// Package oracle evaluates the closed deterministic oracle types against
// bounded observations (M-04). No user-supplied code runs here; policies
// are closed enums and comparators, never scripts.
package oracle

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/canon"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/fstree"
)

// Observation is the bounded raw outcome of one obligation execution.
type Observation struct {
	ObligationID    string
	Executed        bool // a child process ran to completion or was killed
	StartErr        bool // infrastructure failure before/around child start
	InfraMsg        string
	TimedOut        bool
	OOMKilled       bool
	ExitCode        int64
	StdoutPath      string
	StderrPath      string
	StdoutTruncated bool
	StderrTruncated bool
	OutputsDir      string // host path of the obligation's /out
	PackageDir      string // host path of the extracted package (package stage)
	DurationMS      int64
	Recovery        *RecoveryObservation
}

// RecoveryObservation aggregates every executed recovery schedule.
type RecoveryObservation struct {
	Schedules []ScheduleResult
}

// ScheduleResult is one recovery schedule outcome ("NORMAL" or a fault id).
type ScheduleResult struct {
	ID               string `json:"id"`
	Kind             string `json:"kind"`
	ActionExit       int64  `json:"action_exit"`
	ActionTimedOut   bool   `json:"action_timed_out"`
	PostTree         string `json:"post_tree_sha256"`
	LastGoodTree     string `json:"last_good_tree_sha256"`
	CompensationRan  bool   `json:"compensation_ran"`
	CompensationExit int64  `json:"compensation_exit"`
	DurationMS       int64  `json:"duration_ms"`
}

// Result is a closed oracle verdict. Invalid means the observation was
// malformed, ambiguous, wrong-typed, or impermissibly truncated — a
// distinct non-passing state from a clean threshold failure.
type Result struct {
	Pass    bool
	Invalid bool
	Detail  string
}

func fail(format string, a ...any) Result { return Result{Detail: fmt.Sprintf(format, a...)} }
func invalid(format string, a ...any) Result {
	return Result{Invalid: true, Detail: fmt.Sprintf(format, a...)}
}
func pass(format string, a ...any) Result {
	return Result{Pass: true, Detail: fmt.Sprintf(format, a...)}
}

const maxOracleInputBytes = 1 << 20

// Evaluate applies the declared oracle to the observation. Infrastructure
// failures and timeouts are the caller's concern (state=error) and must be
// filtered before evaluation.
func Evaluate(o ceir.Oracle, obs *Observation) Result {
	truncated := obs.StdoutTruncated || obs.StderrTruncated
	if truncated && !o.AllowTruncated {
		return invalid("output truncated and oracle does not permit a bounded prefix")
	}
	switch o.Type {
	case ceir.OracleExitCode:
		for _, c := range o.AllowedExitCodes {
			if obs.ExitCode == c {
				return pass("exit code %d in allowed set", obs.ExitCode)
			}
		}
		return fail("exit code %d not in allowed set %v", obs.ExitCode, o.AllowedExitCodes)

	case ceir.OracleFileDig:
		p, err := boundedJoin(obs.outputRoot(), o.Path)
		if err != nil {
			return invalid("oracle path: %v", err)
		}
		sum, _, err := fstree.HashFile(p)
		if err != nil {
			return fail("declared output file %q not readable: %v", o.Path, err)
		}
		for _, want := range o.SHA256AnyOf {
			if sum == want {
				return pass("file %q digest matches", o.Path)
			}
		}
		return fail("file %q digest %s not in allowlist", o.Path, sum)

	case ceir.OracleTreeDig:
		root := obs.outputRoot()
		if o.Path != "" {
			var err error
			root, err = boundedJoin(root, o.Path)
			if err != nil {
				return invalid("oracle path: %v", err)
			}
		}
		sum, _, err := fstree.Digest(root, nil)
		if err != nil {
			return fail("tree not digestable: %v", err)
		}
		if sum == o.TreeSHA256 {
			return pass("tree digest matches")
		}
		return fail("tree digest %s != expected %s", sum, o.TreeSHA256)

	case ceir.OracleJSONPtr:
		data, res := obs.sourceBytes(o)
		if res != nil {
			return *res
		}
		val, err := canon.DecodeStrict(data, jsonOracleLimits())
		if err != nil {
			return invalid("output is not strict JSON: %v", err)
		}
		got, err := resolvePointer(val, o.Pointer)
		if err != nil {
			return fail("pointer %q: %v", o.Pointer, err)
		}
		return compareJSON(got, o.Comparator, o.Value)

	case ceir.OracleTextRE2:
		data, res := obs.sourceBytes(o)
		if res != nil {
			return *res
		}
		text := string(data)
		for _, p := range o.RequiredPatterns {
			re, err := regexp.Compile("(?m)" + p)
			if err != nil {
				return invalid("required pattern %q does not compile: %v", p, err)
			}
			if !re.MatchString(text) {
				return fail("required pattern %q not found", p)
			}
		}
		for _, p := range o.ForbiddenPatterns {
			re, err := regexp.Compile("(?m)" + p)
			if err != nil {
				return invalid("forbidden pattern %q does not compile: %v", p, err)
			}
			if re.MatchString(text) {
				return fail("forbidden pattern %q present", p)
			}
		}
		return pass("all text rules satisfied")

	case ceir.OracleNumeric:
		data, res := obs.sourceBytes(o)
		if res != nil {
			return *res
		}
		raw := strings.TrimSpace(string(data))
		if o.Pointer != "" {
			val, err := canon.DecodeStrict(data, jsonOracleLimits())
			if err != nil {
				return invalid("output is not strict JSON: %v", err)
			}
			got, err := resolvePointer(val, o.Pointer)
			if err != nil {
				return fail("pointer %q: %v", o.Pointer, err)
			}
			n, ok := got.(json.Number)
			if !ok {
				return invalid("pointer %q is not numeric", o.Pointer)
			}
			raw = n.String()
		}
		gotScaled, err := scaledInt(raw, o.Scale)
		if err != nil {
			return invalid("observed value %q: %v", raw, err)
		}
		wantScaled, err := scaledInt(o.Value, o.Scale)
		if err != nil {
			return invalid("declared value %q: %v", o.Value, err)
		}
		if compareInt(gotScaled, o.Comparator, wantScaled) {
			return pass("numeric %s %s %s", raw, o.Comparator, o.Value)
		}
		return fail("numeric %s not %s %s", raw, o.Comparator, o.Value)

	case ceir.OracleRecovery:
		return evaluateRecovery(o, obs)

	case ceir.OracleImported:
		// Imported evidence is evaluated by the adapter/policy layer; the
		// oracle engine only refuses to treat it as an execution oracle.
		return invalid("imported oracle has no execution observation to evaluate")
	}
	return invalid("unsupported oracle type %q", o.Type)
}

func evaluateRecovery(o ceir.Oracle, obs *Observation) Result {
	rt := o.Recovery
	if rt == nil || obs.Recovery == nil {
		return invalid("recovery transition lacks declaration or observation")
	}
	byID := map[string]ScheduleResult{}
	for _, s := range obs.Recovery.Schedules {
		byID[s.ID] = s
	}
	normal, ok := byID["NORMAL"]
	if !ok {
		return invalid("normal recovery schedule missing")
	}
	if normal.DurationMS > rt.BudgetMS {
		return fail("normal schedule exceeded budget: %d ms > %d ms", normal.DurationMS, rt.BudgetMS)
	}
	if normal.ActionTimedOut {
		return fail("normal schedule action timed out")
	}
	if normal.ActionExit != 0 {
		return fail("normal schedule action exit %d", normal.ActionExit)
	}
	if normal.PostTree != rt.ExpectedPostTree {
		return fail("normal postcondition tree %s != expected %s", normal.PostTree, rt.ExpectedPostTree)
	}
	for _, fp := range rt.FaultPoints {
		s, ok := byID[fp.ID]
		if !ok {
			return invalid("fault schedule %q missing", fp.ID)
		}
		if s.LastGoodTree != rt.LastGoodTree {
			return fail("fault %q corrupted last-good state: %s != %s", fp.ID, s.LastGoodTree, rt.LastGoodTree)
		}
		if len(rt.Compensation) > 0 {
			if !s.CompensationRan {
				return fail("fault %q: declared compensation did not run", fp.ID)
			}
			if s.CompensationExit != 0 {
				return fail("fault %q: compensation exit %d", fp.ID, s.CompensationExit)
			}
		}
		if s.DurationMS > rt.BudgetMS {
			return fail("fault %q exceeded budget: %d ms > %d ms", fp.ID, s.DurationMS, rt.BudgetMS)
		}
	}
	return pass("normal and %d fault schedule(s) satisfied", len(rt.FaultPoints))
}

func (obs *Observation) outputRoot() string {
	if obs.PackageDir != "" {
		return obs.PackageDir
	}
	return obs.OutputsDir
}

// sourceBytes loads the oracle's declared stream or file source, bounded.
func (obs *Observation) sourceBytes(o ceir.Oracle) ([]byte, *Result) {
	var p string
	switch {
	case o.Stream == "stdout":
		p = obs.StdoutPath
	case o.Stream == "stderr":
		p = obs.StderrPath
	case o.File != "":
		var err error
		p, err = boundedJoin(obs.outputRoot(), o.File)
		if err != nil {
			r := invalid("oracle file: %v", err)
			return nil, &r
		}
	default:
		r := invalid("oracle has no source")
		return nil, &r
	}
	info, err := os.Stat(p)
	if err != nil {
		r := fail("oracle source %q not readable: %v", filepath.Base(p), err)
		return nil, &r
	}
	if info.Size() > maxOracleInputBytes {
		r := invalid("oracle source exceeds %d bytes", maxOracleInputBytes)
		return nil, &r
	}
	data, err := os.ReadFile(p)
	if err != nil {
		r := fail("oracle source read: %v", err)
		return nil, &r
	}
	return data, nil
}

// boundedJoin joins a validated relative path beneath root and refuses
// symlink escape by resolving and prefix-checking the result.
func boundedJoin(root, rel string) (string, error) {
	if err := ceir.ValidRelPath(rel); err != nil {
		return "", err
	}
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	p := filepath.Join(rootAbs, filepath.FromSlash(rel))
	resolved, err := filepath.EvalSymlinks(filepath.Dir(p))
	if err == nil {
		p = filepath.Join(resolved, filepath.Base(p))
	}
	rootResolved, err := filepath.EvalSymlinks(rootAbs)
	if err != nil {
		rootResolved = rootAbs
	}
	if p != rootResolved && !strings.HasPrefix(p, rootResolved+string(filepath.Separator)) {
		return "", fmt.Errorf("path escapes declared root")
	}
	// Resolving only the parent above leaves the final component unresolved, so
	// a symlink AT the declared path -- e.g. /out/report.json -> /etc/passwd,
	// planted by the untrusted container into its own writable output mount --
	// passes the prefix check and is then followed by os.Stat/ReadFile/HashFile,
	// reading a host file into evidence. A declared output is always a regular
	// file or directory; a symlink there is never legitimate, so refuse it.
	if fi, lerr := os.Lstat(p); lerr == nil && fi.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("path is a symlink, refused")
	}
	return p, nil
}

func jsonOracleLimits() canon.Limits {
	l := canon.ImportLimits()
	l.MaxBytes = maxOracleInputBytes
	l.TopObjOnly = false
	return l
}

// resolvePointer applies an RFC 6901 JSON pointer to a decoded value.
func resolvePointer(v canon.Value, ptr string) (canon.Value, error) {
	if ptr == "" {
		return v, nil
	}
	if !strings.HasPrefix(ptr, "/") {
		return nil, fmt.Errorf("pointer must start with /")
	}
	cur := v
	for _, tok := range strings.Split(ptr[1:], "/") {
		tok = strings.ReplaceAll(strings.ReplaceAll(tok, "~1", "/"), "~0", "~")
		switch node := cur.(type) {
		case *canon.Object:
			nv, ok := node.Get(tok)
			if !ok {
				return nil, fmt.Errorf("member %q not found", tok)
			}
			cur = nv
		case []canon.Value:
			idx, err := strconv.Atoi(tok)
			if err != nil || idx < 0 || idx >= len(node) {
				return nil, fmt.Errorf("index %q out of range", tok)
			}
			cur = node[idx]
		default:
			return nil, fmt.Errorf("cannot descend into %T", cur)
		}
	}
	return cur, nil
}

func compareJSON(got canon.Value, comparator, want string) Result {
	switch g := got.(type) {
	case string:
		switch comparator {
		case "eq":
			if g == want {
				return pass("string equals %q", want)
			}
			return fail("string %q != %q", g, want)
		case "ne":
			if g != want {
				return pass("string differs from %q", want)
			}
			return fail("string equals forbidden %q", want)
		default:
			return invalid("comparator %q not defined for strings", comparator)
		}
	case bool:
		wb, err := strconv.ParseBool(want)
		if err != nil {
			return invalid("declared value %q is not boolean", want)
		}
		ok := g == wb
		if (comparator == "eq" && ok) || (comparator == "ne" && !ok) {
			return pass("boolean comparison satisfied")
		}
		if comparator != "eq" && comparator != "ne" {
			return invalid("comparator %q not defined for booleans", comparator)
		}
		return fail("boolean %v %s %v not satisfied", g, comparator, wb)
	case json.Number:
		gi, err := strconv.ParseInt(g.String(), 10, 64)
		if err != nil {
			return invalid("observed number %q is not a 64-bit integer", g.String())
		}
		wi, err := strconv.ParseInt(want, 10, 64)
		if err != nil {
			return invalid("declared value %q is not a 64-bit integer", want)
		}
		if compareInt(gi, comparator, wi) {
			return pass("number %d %s %d", gi, comparator, wi)
		}
		return fail("number %d not %s %d", gi, comparator, wi)
	case nil:
		if comparator == "eq" && want == "null" {
			return pass("null equals null")
		}
		return fail("null not %s %q", comparator, want)
	default:
		return invalid("pointer resolved to non-comparable %T", got)
	}
}

func compareInt(a int64, comparator string, b int64) bool {
	switch comparator {
	case "eq":
		return a == b
	case "ne":
		return a != b
	case "lt":
		return a < b
	case "le":
		return a <= b
	case "gt":
		return a > b
	case "ge":
		return a >= b
	}
	return false
}

// scaledInt parses a base-10 integer or fixed-point decimal into an int64
// scaled by 10^scale. Binary floating point never enters the comparison.
func scaledInt(s string, scale int64) (int64, error) {
	neg := false
	if strings.HasPrefix(s, "-") {
		neg = true
		s = s[1:]
	}
	parts := strings.SplitN(s, ".", 2)
	intPart := parts[0]
	fracPart := ""
	if len(parts) == 2 {
		fracPart = parts[1]
	}
	if intPart == "" && fracPart == "" {
		return 0, fmt.Errorf("empty numeric literal")
	}
	if intPart == "" {
		intPart = "0"
	}
	if int64(len(fracPart)) > scale {
		return 0, fmt.Errorf("more fractional digits than declared scale %d", scale)
	}
	for int64(len(fracPart)) < scale {
		fracPart += "0"
	}
	digits := intPart + fracPart
	v, err := strconv.ParseInt(digits, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("not a base-10 fixed-point number: %v", err)
	}
	if neg {
		v = -v
	}
	return v, nil
}
