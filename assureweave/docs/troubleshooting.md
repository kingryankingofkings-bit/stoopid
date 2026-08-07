# Troubleshooting

Every failure carries a stable exit code and a machine error object. Start
with the code.

## Exit 2 — `CONTRACT_INVALID`

The contract or graph is invalid. Nothing executed and no state changed.

- **`UNKNOWN_FIELD`** — a critical object has a field the schema does not
  define. Unknown fields are rejected rather than ignored so a typo cannot
  silently disable a check.
- **`DANGLING_REFERENCE` / `ILLEGAL_EDGE`** — an ID does not exist or has the
  wrong entity type. The message names both ends of the edge.
- **`GRAPH_CYCLE`** — obligations depend on each other. The message lists the
  residual node set.
- **`BROKEN_PATH`** — a critical claim has no total path to package-stage
  evidence, or the primary artifact has no package-stage smoke obligation.
  This is the totality rule: source-only testing cannot establish a claim
  about released bytes.
- **`stale identity`** — the source tree digest no longer matches the locked
  value. Recompile after an intentional change: `assureweave compile ...`.

## Exit 3 — `EVIDENCE_NONPASS`

Execution or the capsule contains a non-passing state. Run
`assureweave check CAPSULE --explain`, or `assureweave --json verify` and read
`counts` and `failures`. Each state means something specific — see
[reference.md](reference.md#evidence-states).

Common causes:

- `fail` — the oracle ran and the threshold was not met. This is a genuine
  product failure, not a tooling problem.
- `skipped` — a dependency did not pass, so the dependent never ran.
- `stale` — source, graph, image, or artifact drifted from what the evidence
  was bound to.
- `invalid` — output was truncated beyond the cap, malformed, or the wrong
  evidence type for the obligation.
- `contradictory` — two current suitable results disagree. Neither is
  promoted; resolve the conflict.

## Exit 4 — `INFRASTRUCTURE_ERROR`

The engine, disk, or a child process failed. Run `assureweave doctor`.

- **Engine unreachable** — start a Docker-compatible engine. There is no host
  execution fallback; running project commands on the host would defeat the
  isolation the evidence depends on.
- **Image not loaded** — `docker load -i runner-image.oci.tar`.
- **State root unusable** — check that `--state-dir` names a writable
  directory path, not an existing file.
- **Run lock held** — another run is active. If you are certain none is, the
  message reports the holder PID and whether that process still exists;
  remove the lock only after confirming.

## Exit 5 — `CAPSULE_CORRUPT`

The archive, manifest, or a digest is inconsistent. The capsule cannot be
trusted and is not repaired automatically. Re-pack from evidence, or restore
a known-good copy. If a stored blob is corrupt, it is moved to
`quarantine/` rather than overwritten.

## Exit 6 — `UNSUPPORTED_VERSION`

The contract, capsule, or adapter version is outside the supported window
(current and immediately previous). Best-effort parsing is deliberately not
attempted. Use a matching binary or migrate.

## Exit 7 — `SECURITY_POLICY`

A path, permission, promotion, or deletion was denied.

- `clean` without `--confirm`, or with a digest that does not match the
  current deletion plan. Re-run with `--dry-run` for the current digest.
- A target outside the state root.
- `ablate` without `--validation-mode`, or against a corpus whose bytes have
  drifted from its frozen manifest.
- Packaging a path the contract classified as secret.

## Exit 8 — `USAGE`

Invalid arguments. Run `assureweave help`.

## Exit 70 — `INTERNAL_ERROR`

An invariant failed unexpectedly. This is never a pass. Please report it with
the `diagnostic_id` from the JSON error object and the command you ran.

## Diagnostics

```
assureweave --json <command>          # one machine JSON value on stdout
assureweave verify --events run.ndjson  # per-obligation lifecycle events
assureweave check CAPSULE --explain     # every critical non-pass, individually
assureweave doctor --json               # capability table with remedies
```

Human progress goes to stderr; machine output goes to stdout. In `--json`
mode stdout is exactly one JSON value, including on failure.
