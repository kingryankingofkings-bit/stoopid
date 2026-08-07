# Reference

Every public surface: commands, flags, exit codes, environment variables,
configuration fields, limits, and evidence states.

## Commands

| Command | Behavior | Exit 0 when |
|---|---|---|
| `assureweave init --example [--dir PATH] [--runner-image ID]` | Writes the deterministic example project. Never overwrites a non-identical existing file. | Files written or already byte-identical |
| `assureweave lint --contract FILE` | Syntax, schema, version, grammar, and limit validation only. | The contract is valid |
| `assureweave compile --contract FILE [--out FILE]` | Builds the typed DAG, checks totality, writes the canonical lock. No execution. | The graph is valid and the lock is written |
| `assureweave verify --lock FILE [--jobs 1..8] [--only IDS] [--fail-fast] [--events FILE]` | Executes source-stage obligations in the constrained runner. | Every selected obligation passed |
| `assureweave pack --lock FILE [--artifact FILE] --out FILE` | Runs package-stage obligations against the exact packaged bytes and writes the capsule. | The capsule was written and release gates pass |
| `assureweave check CAPSULE [--artifact FILE] [--explain]` | Fully offline re-verification. Never executes, loads plugins, or connects. Establishes internal consistency and binding to the bytes the capsule carries; **pass `--artifact` with independently obtained bytes to defeat artifact substitution** for a capsule from an untrusted source. It does not establish authenticity — see [limitations](limitations.md). | `release_pass=true` |
| `assureweave diff OLD NEW` | Typed comparison of two capsules. | The comparison completed (differences do not fail) |
| `assureweave ablate --validation-mode --corpus DIR [--out FILE]` | Validation-only weakened modes on a digest-frozen corpus. | The experiment completed |
| `assureweave doctor [--runner-image REF]` | Diagnoses OS, CPU, workspace, engine, image, and isolation. | Every P0 capability is available |
| `assureweave backup --state DIR --out DIR` | Digest-manifested backup of mutable state. | The backup verified |
| `assureweave restore --from DIR --to DIR` | Verified restore; refuses partial or corrupt backups. | The restore verified |
| `assureweave clean --state DIR --target PATH [--dry-run] [--confirm DIGEST]` | Bounded deletion inside the state root. | The exact planned deletion occurred |
| `assureweave version [--json]` | Version, schemas, and Go runtime. | Always |

## Global flags

| Flag | Effect |
|---|---|
| `--json` | Emit exactly one machine JSON value on stdout. Human progress stays on stderr. |
| `--ci` | Strict mode: an unknown `ASSUREWEAVE_*` environment variable is rejected. |
| `--state-dir DIR` | Explicit state root, overriding `ASSUREWEAVE_STATE_DIR` and the default. |
| `--at RFC3339` | Evaluation instant for freshness rules. Used by release tests for determinism. |

## Exit codes

| Code | Class | Meaning |
|---:|---|---|
| 0 | `OK` | The requested operation and its applicable gates passed. |
| 2 | `CONTRACT_INVALID` | Syntax, schema, graph, path, or bound error. |
| 3 | `EVIDENCE_NONPASS` | Valid execution or capsule contains a non-passing state. |
| 4 | `INFRASTRUCTURE_ERROR` | Engine unavailable, timeout, disk, or interrupted child. |
| 5 | `CAPSULE_CORRUPT` | Digest, path, archive, or manifest inconsistency. |
| 6 | `UNSUPPORTED_VERSION` | Contract, capsule, or adapter version not supported. |
| 7 | `SECURITY_POLICY` | Path, permission, network, secret, or promotion attempt denied. |
| 8 | `USAGE` | CLI arguments invalid. |
| 70 | `INTERNAL_ERROR` | Unexpected invariant failure. Never a pass. |

In `--json` mode every error is one JSON object with `schema_version`,
`code`, `stage`, `entity_id`, `message`, `safe_detail`, `recovery`, and
`diagnostic_id`. Errors never contain raw secret values.

## Environment variables

Exactly five are read. In `--ci` mode any other `ASSUREWEAVE_*` variable is
an error.

| Variable | Effect |
|---|---|
| `ASSUREWEAVE_STATE_DIR` | Default state root. |
| `ASSUREWEAVE_CACHE_DIR` | Cache root. |
| `SOURCE_DATE_EPOCH` | Normalizes evidence and capsule timestamps for reproducible packs. |
| `NO_COLOR` | Suppresses ANSI styling. Verdicts are always words, never color alone. |
| `TMPDIR` | Temporary directory. |

## Evidence states

Exactly eight, exhaustively:

- `pass` — the declared oracle ran and met its threshold.
- `fail` — the oracle ran and the threshold was not met.
- `missing` — no evidence record exists.
- `skipped` — declared execution did not run.
- `stale` — inputs, source, graph, image, or artifact no longer match.
- `invalid` — malformed, ambiguous, wrong-typed, or impermissibly truncated.
- `contradictory` — current suitable results conflict.
- `error` — runner, engine, or infrastructure failure or timeout.

Only `pass` can satisfy a critical obligation, and only when it is fresh,
correctly typed, non-contradicted, and bound to the current artifact subject.

## Oracle types

Closed set. There is no user-supplied verification code.

| Type | Pass rule |
|---|---|
| `exit_code` | Normal exit is in the allowed set and output was not impermissibly truncated. |
| `file_digest` | The declared output file's SHA-256 is in the allowlist. |
| `tree_digest` | The normalized tree Merkle root matches exactly; no undeclared path. |
| `json_pointer` | The pointer resolves exactly once and the closed comparator passes. |
| `text_re2` | Every required RE2 pattern is present and every forbidden pattern is absent. |
| `numeric` | Base-10 integer or fixed-point scaled-integer comparison. No binary floating point. |
| `imported` | Exact adapter and version, correct type and subject, schema valid. |
| `recovery_transition` | Precondition, every declared fault schedule, postcondition, last-good invariant, compensation, and budget all hold. |

## Contract fields

See [`schemas/contract-1.0.json`](../schemas/contract-1.0.json) for the
authoritative machine-readable definition, and `assureweave init --example`
for a complete commented instance.

Top-level: `schema_version`, `contract_id`, `change_id`, `created_at`,
`source`, `runner`, `artifact_plan`, `problems`, `claims`, `requirements`,
`controls`, `modules`, `obligations`, `imports`, `secret_policy`.

## Limits

| Input | Limit |
|---|---:|
| Contract or import JSON | 16 MiB; nesting 32; 500,000 keys; strings 1 MiB |
| Typed entities / edges | 10,000 / 50,000 |
| Obligation argv | 256 items; 8 KiB per item; 64 KiB total |
| Environment allowlist | 128 keys; 128 KiB total |
| Execution output | 1 MiB stdout + 1 MiB stderr per obligation |
| Obligation resources | 2 CPUs; 2 GiB memory; 256 processes; 30 minutes maximum |
| Artifact | 128 MiB each; 16 artifacts |
| Capsule | 256 MiB compressed; 512 MiB expanded; 20,000 entries; depth 16; ratio 100:1 |
| Workers | 1–8 |

## Identity and path grammar

- Entity IDs: `[A-Z][A-Z0-9]*(-[A-Z0-9]+)*`, 1–64 bytes.
- Contract and change IDs: `[A-Za-z0-9][A-Za-z0-9._-]*`, ≤128 bytes.
- Relative paths: slash-separated printable-ASCII components, each 1–128
  bytes, ≤1,024 bytes total. No empty, `.`, `..`, leading slash, backslash,
  colon, control byte, or platform device name.
- Digests: lowercase hex SHA-256. Image digests: `sha256:<64 hex>`.

## Clock domains

Evidence records the clock domain of its timestamps: `observed` (real wall
clock) or `normalized` (`SOURCE_DATE_EPOCH`, used so reproducible packs are
byte-identical). Age-based freshness is evaluated against an instant in the
same domain. Digest-based staleness — source, graph, image, and artifact
subject — applies in both domains and is never relaxed.
