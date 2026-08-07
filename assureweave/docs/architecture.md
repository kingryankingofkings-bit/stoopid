# Architecture

AssureWeave is one stateless static binary plus local content-addressed run
data. There is no daemon, database server, plugin loader, account, or
outbound network path. Project commands execute only inside a separately
constrained local OCI container.

## Modules

| ID | Package | Responsibility |
|---|---|---|
| M-01 | `cmd/assureweave`, `internal/cli` | Subcommands, flags, exit codes, stdout/stderr separation. No business decision lives here. |
| M-02 | `internal/ceir`, `internal/canon` | Bounded duplicate-key JSON decode, strict typed model, canonical form and graph identity. |
| M-03 | `internal/graph` | Typed edges, referential integrity, totality, cycles, coverage, deterministic topological order. |
| M-04 | `internal/oracle`, `internal/policy` | Closed oracle evaluation, the eight-state lattice, contradiction and freshness rules, release verdict. |
| M-05 | `internal/runner`, `internal/oci` | Container command construction, scheduling, resource and process lifecycle, recovery fault orchestration. |
| M-06 | `internal/store`, `internal/redact` | Run journal, content-addressed blobs, locks, atomic writes, backup, restore, quarantine, retention, redaction. |
| M-07 | `internal/capsule`, `internal/check` | Deterministic pack, exact subject binding, archive validation, offline verdict. |
| M-08 | `internal/report`, `internal/diff`, `internal/ablate` | Consistent views, typed comparison, validation-only weakened modes. |
| M-09 | `internal/adapter/*` | Versioned strict normalization with loss maps. |
| M-10 | `internal/fixture`, `testdata/corpus`, `tools/gencorpus`, `tools/corpusgate` | Generated corpus, baselines, benchmark fixtures. |
| M-11 | `Makefile`, `tools/` | Reproducible compile, scan, SBOM, package, validation. |

## Data flow

1. **Load.** One explicit working root is resolved without following an
   external symlink. The contract is streamed, bounded, and decoded into
   immutable typed values. Duplicate JSON keys are rejected by a token-aware
   decoder; the standard library's last-key-wins behavior is not accepted.
2. **Compile.** Adjacency lists are built, the edge-type matrix is validated,
   indegrees and a deterministic topological order are computed, and total
   path coverage is checked. Sorted entities and edges are canonicalized into
   `assureweave.lock.json` and a graph digest.
3. **Plan.** Oracle types and freshness rules are validated. Only pinned
   image digests are resolved, and a diagnostic-safe command specification is
   constructed.
4. **Run.** Ready nodes are scheduled with bounded deterministic parallelism.
   Containers are launched, streams captured under caps, limits enforced, and
   raw observations returned. The journal records each phase atomically.
5. **Evaluate.** The closed oracle implementation derives one of eight
   states. The raw result is preserved regardless of verdict.
6. **Build and bind.** Packaging is itself an obligation. The final artifact
   bytes are ingested under limits, hashed, and the declared package-stage
   obligations run against a fresh extraction of exactly those bytes.
7. **Pack.** Paths are sorted, metadata normalized, and the exact artifact,
   graph, evidence, reports, schemas, limitations, SBOM, and checksums are
   written to the `.awc` archive.
8. **Check and report.** The capsule is re-verified offline; views are
   rendered consistently. Any critical non-pass forces exit 3 and
   `release_pass=false`.

## Trust boundaries

| Boundary | Trusted | Untrusted | Enforcement |
|---|---|---|---|
| TB-01 CLI input | The binary and its embedded schemas | Contract, paths, imported JSON, archives, environment | Parse before use; size, depth, count limits; ASCII identity grammar; unknown-field rejection |
| TB-02 Project execution | Runner controller, pinned image digest | Repository, project commands, dependencies, build outputs | Network off, nonroot, capabilities dropped, no-new-privileges, read-only source, bounded writable mounts and resources |
| TB-03 Evidence | Hash and canonicalization implementation | stdout, stderr, result files, imported evidence | Output caps, content hashes, type and version checks, redaction, immutable blobs |
| TB-04 Archive | Manifest schema and verifier | `.awc`, source, package, OCI archives | Streamed limits, path normalization, duplicate rejection, no link or device extraction, digest before use |
| TB-05 Host | Authorized operator, OS permissions | Other local users and processes | `0700` roots, `0600` mutable files. No multi-user authorization is claimed. |

## Canonical form

Object keys sort by raw UTF-8 byte order. Set-semantics arrays sort;
sequences (argv, compensation) preserve order. Integers only in identity
documents — no binary floating point. Control bytes escape as `\u00xx`.
Wall-clock, host paths, user identity, locale, and map iteration order are
excluded from identity.

## Capsule layout

```
manifest.json
contract/assureweave.json
contract/assureweave.lock.json
schemas/<name>-<version>.json
artifacts/<id>/<filename>
evidence/<evidence-id>/normalized.json
evidence/<evidence-id>/raw/<digest>
reports/result.json
reports/result.txt
reports/result.html
meta/limitations.md
meta/sbom.spdx.json
meta/checksums.sha256
```

The tar+gzip archive uses sorted paths, uid/gid 0, empty owner names, fixed
modes, `SOURCE_DATE_EPOCH` timestamps, and a normalized gzip header. The
manifest's self-digest is computed in two phases — over the canonical
manifest with a blank self-digest field, then embedded — so verification has
no circular ambiguity.

## Concurrency and consistency

Default workers: `min(4, CPUs)`, configurable 1–8. The ready queue is
lexicographically deterministic and results serialize sorted, so completion
timing cannot change identity. One writer per state root. Read-only `check`
runs concurrently because capsules are immutable.

Obligation commands are **never** automatically retried, because side effects
may not be idempotent. Only a container-engine start failure that occurred
before any child existed retries, at most twice, at fixed 100 ms and 500 ms
delays.

Journal phases are `planned → started → raw_stored → evaluated → committed`.
Only `committed` nodes with a digest-verified evidence file resume. An
operator interrupt leaves the in-flight obligation uncommitted so it reruns
rather than resuming as a spurious result.

## Complexity

| Operation | Approach | Bound |
|---|---|---|
| Duplicate-key validation | Streaming token stack with per-object key set | O(bytes + keys) |
| Canonicalization | Schema-aware sorted serialization | O(B + K log K) |
| Graph validation and order | Hash maps, edge-type checks, Kahn's algorithm | O(V+E), V ≤ 10k, E ≤ 50k |
| Total path coverage | Reverse reachability from terminal evidence types | O(V+E) per family |
| Scheduling | Sorted ready queue, bounded worker pool | O((V+E) log V) |
| Content store | Streaming SHA-256, temp file, atomic rename | O(bytes), constant buffer |
| Tree digest | Sorted safe relative paths, hashed type/path/content | O(F log F + bytes) |
| Archive check | Single streaming pass under limits | O(entries + bytes) |
