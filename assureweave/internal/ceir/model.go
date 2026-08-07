// SPDX-License-Identifier: Apache-2.0
// Package ceir defines the Change Evidence Intermediate Representation:
// the versioned, change-scoped, typed claim/edge/obligation/evidence model
// that the compiler turns into an executable DAG (M-02).
package ceir

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Schema versions supported by this binary. The reader supports the current
// and the immediately previous version (RL-008); anything else exits 6.
const (
	ContractSchemaCurrent  = "1.0"
	ContractSchemaPrevious = "0.9"
	LockSchemaCurrent      = "1.0"
	ResultSchemaCurrent    = "1.0"
	CapsuleSchemaCurrent   = "1.0"
	CapsuleSchemaPrevious  = "0.9"
)

// Evidence states form the exhaustive fail-closed lattice (FR-008). Only a
// fresh, valid, non-contradicted pass of the declared type satisfies a
// critical obligation (FR-009).
const (
	StatePass          = "pass"
	StateFail          = "fail"
	StateMissing       = "missing"
	StateSkipped       = "skipped"
	StateStale         = "stale"
	StateInvalid       = "invalid"
	StateContradictory = "contradictory"
	StateError         = "error"
)

// AllStates lists every evidence state in report order.
var AllStates = []string{StatePass, StateFail, StateMissing, StateSkipped, StateStale, StateInvalid, StateContradictory, StateError}

// Obligation types.
const (
	ObBehavior   = "behavior"
	ObSecurity   = "security"
	ObProvenance = "provenance"
	ObRecovery   = "recovery"
	ObBuild      = "build"
	ObSmoke      = "smoke"
)

var obligationTypes = map[string]bool{ObBehavior: true, ObSecurity: true, ObProvenance: true, ObRecovery: true, ObBuild: true, ObSmoke: true}

// Artifact stages.
const (
	StageSource  = "source"
	StagePackage = "package"
)

// Evidence types. Imported types can never coerce into another type
// (FR-021); ablation output is domain-separated and satisfies nothing.
const (
	EvNative   = "native_execution"
	EvRecovery = "recovery"
	EvSARIF    = "imported_sarif"
	EvInToto   = "imported_intoto"
	EvSLSA     = "imported_slsa"
	EvSPDX     = "imported_spdx"
	EvAblation = "ablation_result"
)

var evidenceTypes = map[string]bool{EvNative: true, EvRecovery: true, EvSARIF: true, EvInToto: true, EvSLSA: true, EvSPDX: true}

// Oracle types are a closed set (no user-supplied code in the verifier).
const (
	OracleExitCode = "exit_code"
	OracleFileDig  = "file_digest"
	OracleTreeDig  = "tree_digest"
	OracleJSONPtr  = "json_pointer"
	OracleTextRE2  = "text_re2"
	OracleNumeric  = "numeric"
	OracleImported = "imported"
	OracleRecovery = "recovery_transition"
)

var oracleTypes = map[string]bool{OracleExitCode: true, OracleFileDig: true, OracleTreeDig: true, OracleJSONPtr: true, OracleTextRE2: true, OracleNumeric: true, OracleImported: true, OracleRecovery: true}

// Hard compiled limits (12-technical-architecture.md "Top-level limits").
const (
	MaxEntities       = 10000
	MaxEdges          = 50000
	MaxArgvItems      = 256
	MaxArgvItemBytes  = 8 << 10
	MaxArgvTotalBytes = 64 << 10
	MaxEnvKeys        = 128
	MaxEnvTotalBytes  = 128 << 10
	MaxStreamBytes    = 1 << 20 // per stdout / per stderr
	MaxArtifactBytes  = 128 << 20
	MaxArtifacts      = 16
	MaxCapsuleComp    = 256 << 20
	MaxCapsuleExpand  = 512 << 20
	MaxCapsuleEntries = 20000
	MaxCapsuleDepth   = 16
	MaxCompressRatio  = 100
	DefaultTimeoutSec = 600
	MaxTimeoutSec     = 1800
	MaxObligationPids = 256
	MaxObligationMem  = 2 << 30
	MaxWorkers        = 8
	MaxDisplayBytes   = 8 << 10
	MaxPathBytes      = 1024
	MaxPathComponent  = 128
	MaxEntityIDBytes  = 64
	MaxScopedIDBytes  = 128
)

// Contract is the parsed, validated assureweave.json.
type Contract struct {
	SchemaVersion string
	ContractID    string
	ChangeID      string
	CreatedAt     string
	Source        SourceSpec
	Runner        RunnerSpec
	ArtifactPlan  ArtifactPlan
	Problems      []Problem
	Claims        []Claim
	Requirements  []Requirement
	Controls      []Control
	Modules       []Module
	Obligations   []Obligation
	Imports       []ImportDecl
	SecretPolicy  SecretPolicy
}

type SourceSpec struct {
	Root   string // relative path from the contract directory
	Digest string // optional pinned tree digest; locked at compile
}

type RunnerSpec struct {
	Engine      string // "docker"
	ImageDigest string // sha256:<64hex> image ID pinned in the engine
}

type ArtifactPlan struct {
	Primary   string
	Artifacts []ArtifactDecl
}

type ArtifactDecl struct {
	ID               string
	Filename         string
	MediaType        string
	MaxBytes         int64
	BuildObligation  string
	SmokeObligations []string
}

type Problem struct {
	ID           string
	Statement    string
	AffectedRole string
	Baseline     string
	Metrics      []string
}

type Claim struct {
	ID          string
	ProblemIDs  []string
	Statement   string
	Criticality string // critical | noncritical
	Freshness   Freshness
}

type Freshness struct {
	MaxAgeSeconds int64 // 0 = digest-identity staleness only
}

type Requirement struct {
	ID            string
	ClaimIDs      []string
	Category      string
	Priority      string // P0 | P1
	ModuleIDs     []string
	PassThreshold string
}

type Control struct {
	ID             string
	Source         string
	Version        string
	Citation       string
	RequirementIDs []string
}

type Module struct {
	ID             string
	Responsibility string
	TrustBoundary  string
	Paths          []string
}

type Command struct {
	Argv           []string
	Env            map[string]string
	TimeoutSeconds int64
	MaxOutputBytes int64
	CPUs           int64
	MemoryBytes    int64
	Pids           int64
	TmpfsBytes     int64
}

type Obligation struct {
	ID                   string
	Type                 string
	Criticality          string
	RequirementIDs       []string
	DependsOn            []string
	ArtifactStage        string
	Command              Command
	InputsFrom           []string // obligation IDs whose outputs mount read-only at /in/<OBID>
	ProducesArtifact     string   // artifact ID collected from /out/<filename>
	Oracle               Oracle
	ExpectedEvidenceType string
	Cacheable            bool
	Freshness            Freshness
}

type Oracle struct {
	Type string
	// exit_code
	AllowedExitCodes []int64
	// file_digest / tree_digest
	Path        string
	SHA256AnyOf []string
	TreeSHA256  string
	// json_pointer / numeric
	File       string // relative under outputs (or package dir for package stage); "" with Stream set reads stream
	Stream     string // "stdout" | "stderr" for text_re2/json_pointer/numeric
	Pointer    string
	Comparator string // eq|ne|lt|le|gt|ge
	Value      string // expected value literal (string form; integers compared numerically)
	Scale      int64  // numeric: scaled-integer decimal places
	// text_re2
	RequiredPatterns  []string
	ForbiddenPatterns []string
	// imported
	Adapter        string
	AdapterVersion string
	// recovery_transition
	Recovery *RecoveryTransition
	// truncation policy
	AllowTruncated bool
}

type RecoveryTransition struct {
	Fixture          string // dir under source root copied to /state
	PreconditionTree string
	ExpectedPostTree string
	LastGoodPath     string // subpath of /state that faults must never corrupt
	LastGoodTree     string
	FaultPoints      []FaultPoint
	Compensation     []string
	BudgetMS         int64
}

type FaultPoint struct {
	ID     string
	Kind   string // interrupt_action | corrupt_input
	Target string // corrupt_input: relative path under /state to corrupt before action
}

var faultKinds = map[string]bool{"interrupt_action": true, "corrupt_input": true}

type ImportDecl struct {
	ID              string
	Adapter         string // sarif | intoto | slsa | spdx
	Version         string
	File            string // relative to contract dir
	ObligationID    string
	ExpectedSubject string // sha256 hex the import must attest, if any
}

var adapterNames = map[string]bool{"sarif": true, "intoto": true, "slsa": true, "spdx": true}

type SecretPolicy struct {
	RedactValuesEnv []string // env var names whose values are redacted wherever seen
	RedactPatterns  []string // RE2 patterns redacted from all stored output
	ClassifiedPaths []string // relative paths that must never enter a capsule
}

// ---- grammar ----

var (
	entityIDRe = regexp.MustCompile(`^[A-Z][A-Z0-9]*(-[A-Z0-9]+)*$`)
	scopedIDRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
	hexRe      = regexp.MustCompile(`^[a-f0-9]{64}$`)
	imgDigRe   = regexp.MustCompile(`^sha256:[a-f0-9]{64}$`)
	rfc3339Re  = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$`)
	envKeyRe   = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)
)

// ValidEntityID reports whether s satisfies the uppercase entity grammar.
func ValidEntityID(s string) bool {
	return len(s) >= 1 && len(s) <= MaxEntityIDBytes && entityIDRe.MatchString(s)
}

// ValidScopedID validates contract/change identifiers.
func ValidScopedID(s string) bool {
	return len(s) >= 1 && len(s) <= MaxScopedIDBytes && scopedIDRe.MatchString(s)
}

// ValidHexDigest validates a bare lowercase hex SHA-256.
func ValidHexDigest(s string) bool { return hexRe.MatchString(s) }

// ValidImageDigest validates a sha256:<hex> image digest.
func ValidImageDigest(s string) bool { return imgDigRe.MatchString(s) }

// ValidTimestamp validates RFC 3339 UTC seconds ("Z").
// ValidTimestamp reports whether s is an RFC 3339 UTC timestamp at seconds
// precision (YYYY-MM-DDTHH:MM:SSZ). The shape regex fixes the exact form --
// UTC "Z", no fractional seconds, no numeric offset -- and time.Parse then
// rejects calendar-impossible values the shape alone would admit, such as
// month 99 or hour 99, which otherwise flowed unparsed into lock and capsule
// documents.
func ValidTimestamp(s string) bool {
	if !rfc3339Re.MatchString(s) {
		return false
	}
	_, err := time.Parse(time.RFC3339, s)
	return err == nil
}

// ValidEnvKey validates an environment allowlist key.
func ValidEnvKey(s string) bool { return len(s) <= 128 && envKeyRe.MatchString(s) }

var deviceNames = map[string]bool{
	"CON": true, "PRN": true, "AUX": true, "NUL": true,
	"COM1": true, "COM2": true, "COM3": true, "COM4": true, "COM5": true, "COM6": true, "COM7": true, "COM8": true, "COM9": true,
	"LPT1": true, "LPT2": true, "LPT3": true, "LPT4": true, "LPT5": true, "LPT6": true, "LPT7": true, "LPT8": true, "LPT9": true,
}

// ValidRelPath enforces the safe relative path grammar: slash-separated
// printable-ASCII components, each 1-128 bytes, total <=1024 bytes, no empty,
// ".", "..", leading slash, backslash, colon, NUL/control, or device names.
func ValidRelPath(p string) error {
	if p == "" {
		return fmt.Errorf("empty path")
	}
	if len(p) > MaxPathBytes {
		return fmt.Errorf("path exceeds %d bytes", MaxPathBytes)
	}
	if strings.HasPrefix(p, "/") || strings.HasPrefix(p, "\\") {
		return fmt.Errorf("absolute path not permitted")
	}
	for _, c := range []byte(p) {
		if c < 0x20 || c == 0x7f {
			return fmt.Errorf("control byte in path")
		}
		if c >= 0x80 {
			return fmt.Errorf("non-ASCII byte in path")
		}
		if c == '\\' || c == ':' {
			return fmt.Errorf("forbidden character %q in path", string(c))
		}
	}
	for _, comp := range strings.Split(p, "/") {
		if comp == "" {
			return fmt.Errorf("empty path component")
		}
		if comp == "." || comp == ".." {
			return fmt.Errorf("path component %q not permitted", comp)
		}
		if len(comp) > MaxPathComponent {
			return fmt.Errorf("path component exceeds %d bytes", MaxPathComponent)
		}
		base := comp
		if i := strings.IndexByte(base, '.'); i >= 0 {
			base = base[:i]
		}
		if deviceNames[strings.ToUpper(base)] {
			return fmt.Errorf("platform device name %q not permitted", comp)
		}
	}
	return nil
}

// ValidDisplayText validates optional Unicode display text (non-identity).
func ValidDisplayText(s string) error {
	if len(s) > MaxDisplayBytes {
		return fmt.Errorf("display text exceeds %d bytes", MaxDisplayBytes)
	}
	return nil
}

// EntityCount returns the total typed-entity count for limit checks.
func (c *Contract) EntityCount() int {
	return len(c.Problems) + len(c.Claims) + len(c.Requirements) + len(c.Controls) +
		len(c.Modules) + len(c.Obligations) + len(c.Imports) + len(c.ArtifactPlan.Artifacts)
}
