// SPDX-License-Identifier: Apache-2.0
// Package cli implements the assureweave command surface (M-01): stable
// subcommands, documented exit codes, strict environment policy, stdout/
// stderr separation, and the machine error schema. No business decision
// lives in this layer; it wires validated inputs into the core packages.
package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/canon"
)

// Version is the product version, overridden at build time via ldflags.
var Version = "1.0.0-dev"

// Exit codes (12-technical-architecture.md error taxonomy).
const (
	ExitOK          = 0
	ExitContract    = 2
	ExitEvidence    = 3
	ExitInfra       = 4
	ExitCorrupt     = 5
	ExitUnsupported = 6
	ExitSecurity    = 7
	ExitUsage       = 8
	ExitInternal    = 70
)

var codeName = map[int]string{
	ExitOK: "OK", ExitContract: "CONTRACT_INVALID", ExitEvidence: "EVIDENCE_NONPASS",
	ExitInfra: "INFRASTRUCTURE_ERROR", ExitCorrupt: "CAPSULE_CORRUPT",
	ExitUnsupported: "UNSUPPORTED_VERSION", ExitSecurity: "SECURITY_POLICY",
	ExitUsage: "USAGE", ExitInternal: "INTERNAL_ERROR",
}

// CmdError carries a stable class through the CLI.
type CmdError struct {
	Code     int
	Stage    string
	EntityID string
	Message  string
	Recovery string
	// Silent suppresses stdout/stderr rendering: the command already wrote
	// its authoritative machine output (e.g. a non-pass verdict), so fail()
	// only sets the exit code. Keeps stdout to one JSON value (OB-003).
	Silent bool
}

func (e *CmdError) Error() string { return e.Message }

func errUsage(msg string, a ...any) *CmdError {
	return &CmdError{Code: ExitUsage, Stage: "cli", Message: fmt.Sprintf(msg, a...), Recovery: "run 'assureweave help' for command usage"}
}

// allowedEnv is the complete environment surface (configuration policy).
var allowedEnv = map[string]bool{
	"ASSUREWEAVE_STATE_DIR": true,
	"ASSUREWEAVE_CACHE_DIR": true,
	"SOURCE_DATE_EPOCH":     true,
	"NO_COLOR":              true,
	"TMPDIR":                true,
}

// Global holds parsed global flags.
type Global struct {
	JSON     bool
	CI       bool
	StateDir string
	At       time.Time
	Stderr   io.Writer
	Stdout   io.Writer
}

// Main is the entry point; returns the process exit code.
func Main(args []string) int {
	g := &Global{Stderr: os.Stderr, Stdout: os.Stdout, At: time.Now().UTC()}

	rest, err := g.parseGlobal(args)
	if err != nil {
		return g.fail(err)
	}
	if g.CI {
		for _, kv := range os.Environ() {
			k := kv[:strings.IndexByte(kv, '=')]
			if strings.HasPrefix(k, "ASSUREWEAVE_") && !allowedEnv[k] {
				return g.fail(&CmdError{Code: ExitContract, Stage: "environment", Message: fmt.Sprintf("unknown environment variable %s rejected in CI mode", k), Recovery: "remove the variable or use a documented one"})
			}
		}
	}
	if len(rest) == 0 {
		g.printHelp()
		return ExitUsage
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	cmd, cmdArgs := rest[0], rest[1:]
	var cerr error
	switch cmd {
	case "init":
		cerr = g.cmdInit(ctx, cmdArgs)
	case "lint":
		cerr = g.cmdLint(cmdArgs)
	case "compile":
		cerr = g.cmdCompile(cmdArgs)
	case "verify":
		cerr = g.cmdVerify(ctx, cmdArgs)
	case "pack":
		cerr = g.cmdPack(ctx, cmdArgs)
	case "check":
		cerr = g.cmdCheck(cmdArgs)
	case "diff":
		cerr = g.cmdDiff(cmdArgs)
	case "ablate":
		cerr = g.cmdAblate(cmdArgs)
	case "doctor":
		cerr = g.cmdDoctor(ctx, cmdArgs)
	case "backup":
		cerr = g.cmdBackup(cmdArgs)
	case "restore":
		cerr = g.cmdRestore(cmdArgs)
	case "clean":
		cerr = g.cmdClean(cmdArgs)
	case "version":
		cerr = g.cmdVersion(cmdArgs)
	case "help", "-h", "--help":
		g.printHelp()
		return ExitOK
	default:
		cerr = errUsage("unknown command %q", cmd)
	}
	if cerr != nil {
		return g.fail(cerr)
	}
	return ExitOK
}

func (g *Global) parseGlobal(args []string) ([]string, error) {
	var rest []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--json":
			g.JSON = true
		case "--ci":
			g.CI = true
		case "--state-dir":
			if i+1 >= len(args) {
				return nil, errUsage("--state-dir requires a value")
			}
			i++
			g.StateDir = args[i]
		case "--at":
			if i+1 >= len(args) {
				return nil, errUsage("--at requires an RFC 3339 timestamp")
			}
			i++
			t, err := time.Parse(time.RFC3339, args[i])
			if err != nil {
				return nil, errUsage("--at: %v", err)
			}
			g.At = t.UTC()
		default:
			rest = append(rest, args[i])
		}
	}
	if g.StateDir == "" {
		g.StateDir = os.Getenv("ASSUREWEAVE_STATE_DIR")
	}
	return rest, nil
}

// fail renders an error on the correct stream with the machine schema and
// returns the exit code. Errors never contain raw secret values or
// host-absolute source paths beyond what the operator supplied.
func (g *Global) fail(err error) int {
	ce, ok := err.(*CmdError)
	if !ok {
		ce = &CmdError{Code: ExitInternal, Stage: "internal", Message: err.Error(), Recovery: "re-run with --json for the machine error; report a bug if it persists"}
	}
	if ce.Code == ExitOK {
		return ExitOK
	}
	if ce.Silent {
		// The command already emitted its authoritative output; only the
		// exit code carries the failure.
		if !g.JSON && ce.Message != "" {
			_, _ = fmt.Fprintf(g.Stderr, "assureweave: [%s] %s\n", codeName[ce.Code], ce.Message)
		}
		return ce.Code
	}
	diagB, _ := canon.MarshalCanonical(map[string]any{"code": codeName[ce.Code], "stage": ce.Stage, "message": ce.Message})
	doc := map[string]any{
		"schema_version": "1.0",
		"code":           codeName[ce.Code],
		"stage":          ce.Stage,
		"entity_id":      nullable(ce.EntityID),
		"message":        ce.Message,
		"safe_detail":    "",
		"recovery":       ce.Recovery,
		"diagnostic_id":  "DG-" + strings.ToUpper(canon.SHA256Hex(diagB)[:12]),
	}
	if g.JSON {
		b, merr := canon.MarshalCanonical(doc)
		if merr == nil {
			_, _ = fmt.Fprintln(g.Stdout, string(b))
		} else {
			_, _ = fmt.Fprintf(g.Stdout, `{"schema_version":"1.0","code":%q,"message":%q}`+"\n", codeName[ce.Code], ce.Message)
		}
	} else {
		_, _ = fmt.Fprintf(g.Stderr, "assureweave: [%s] %s\n", codeName[ce.Code], ce.Message)
		if ce.Recovery != "" {
			_, _ = fmt.Fprintf(g.Stderr, "  recovery: %s\n", ce.Recovery)
		}
	}
	return ce.Code
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// emitJSON writes the single machine JSON value to stdout.
func (g *Global) emitJSON(v map[string]any) error {
	b, err := canon.MarshalCanonical(v)
	if err != nil {
		return &CmdError{Code: ExitInternal, Stage: "render", Message: err.Error()}
	}
	_, _ = fmt.Fprintln(g.Stdout, string(b))
	return nil
}

func (g *Global) printHelp() {
	cmds := map[string]string{
		"init --example [--dir PATH]":                              "create the deterministic example project (non-destructive)",
		"lint --contract FILE":                                     "validate contract syntax, schema, limits, and grammar",
		"compile --contract FILE [--out FILE]":                     "compile the typed graph and write the canonical lock",
		"verify --lock FILE [--jobs N] [--only IDS] [--fail-fast]": "execute source-stage obligations in the constrained runner",
		"pack --lock FILE [--artifact FILE] --out FILE":            "run package-stage obligations against exact bytes and write the capsule",
		"check CAPSULE [--artifact FILE]":                          "verify a capsule fully offline; exit 0 only on release pass",
		"diff OLD NEW":                                             "typed comparison of two capsules",
		"ablate --validation-mode --corpus DIR [--out FILE]":       "run validation-only weakened modes on the frozen corpus",
		"doctor":                      "diagnose OS, engine, and workspace capabilities",
		"backup --out DIR":            "digest-manifested backup of mutable state",
		"restore --from DIR --to DIR": "verified restore of a backup",
		"clean [--dry-run] [--confirm DIGEST] --target PATH": "bounded deletion inside the state root",
		"version": "print version and build identity",
	}
	_, _ = fmt.Fprintln(g.Stderr, "assureweave — executable change-evidence compiler")
	_, _ = fmt.Fprintln(g.Stderr, "\nglobal flags: --json --ci --state-dir DIR --at RFC3339\n\ncommands:")
	var keys []string
	for k := range cmds {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		_, _ = fmt.Fprintf(g.Stderr, "  %-60s %s\n", k, cmds[k])
	}
	_, _ = fmt.Fprintln(g.Stderr, "\nexit codes: 0 OK, 2 CONTRACT_INVALID, 3 EVIDENCE_NONPASS, 4 INFRASTRUCTURE_ERROR,")
	_, _ = fmt.Fprintln(g.Stderr, "            5 CAPSULE_CORRUPT, 6 UNSUPPORTED_VERSION, 7 SECURITY_POLICY, 8 USAGE, 70 INTERNAL_ERROR")
}
