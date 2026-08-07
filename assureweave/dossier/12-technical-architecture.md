# Technical architecture

## Architecture decision summary

AssureWeave is one stateless, static CLI plus local content-addressed run data. It has no daemon, database server, browser runtime, plugin loader, account, or outbound network path. Project commands execute only in a separately constrained local OCI container. This is the minimum architecture that can create executable evidence without making the host the trust boundary.

## Inspected build baseline and dependency policy

| Component | Pinned baseline | Role | License/provenance disposition |
|---|---|---|---|
| Go toolchain | **Go 1.26.5** | Compile, test, fuzz, race, vet, benchmark; current stable patch shown in official release history when inspected 2026-08-07 [S-069, S-070]. | Go BSD-style license; record exact downloaded artifact/checksum at build start. |
| Go runtime modules | **Standard library only** | JSON, hashing, tar/gzip, regexp, process execution, filesystem, HTTP-free local logic. | No third-party runtime modules; `go.mod` declares the toolchain, and `go.sum` is present even if empty by design. |
| `govulncheck` | **v1.1.4** | Development/release vulnerability analysis; version verified from official `golang/vuln` releases [S-071]. | Go project licensing recorded in tool lock/notices; not linked or redistributed unless license audit permits. |
| `golangci-lint` | **v2.12.2** | Pinned development lint aggregator; version verified from official releases [S-072]. | GPL-3.0 tool-only, not linked into or redistributed with binary; exact sub-linters/config recorded. If policy rejects tool use, replace before freeze rather than leave unknown. |
| `@playwright/test` + official browser image | **1.62.0** + `mcr.microsoft.com/playwright:v1.62.0-noble`, pinned by resolved digest at lock creation | Test-only Chromium/Firefox/WebKit checks for the supporting static report. Official docs require matching package/image versions and recommend version pinning [S-074, S-075]. | Apache-2.0 package; image components inventoried in build-tool SBOM. Not linked into product or needed at runtime. |
| `axe-core` | **4.13.0** | Test-only machine-detectable accessibility checks inside Playwright [S-076]. | MPL-2.0; unmodified test dependency, not linked/distributed. Notices and file-level obligations verified before freeze. |
| OCI runtime interface | Docker-compatible local CLI/API, exact implementation/version recorded by `doctor`; release tests pin the runner image by SHA-256 digest. | Isolate untrusted project obligation commands. OCI is an open container standard [S-073]. | Docker/Podman installation is environment-provided, not bundled. No floating image tag is accepted. |
| Structured standards | SARIF 2.1.0, SLSA v1.2 provenance, in-toto TestResult current inspected form, SPDX 3.0.1 JSON. | Versioned adapter inputs/output [S-023, S-027, S-034, S-043]. | Specifications/examples copied only where their redistribution terms permit; otherwise generated minimal fixtures reference the specs. |

The G-01 gate must probe every pin above. Because one table row can carry more
than one distinct pin — the `@playwright/test` row pins a package version, an
image digest, and an engine set — the required set is stated here explicitly so
that a declaration cannot quietly drop one and report conformance over a
smaller universe:

    Required G-01 pin ids: go, golangci-lint, govulncheck, playwright-test,
    axe-core, playwright-image, browser-engines

`docs/declared-pins.json` must declare exactly this set. Changing it is a
change to the architecture baseline and belongs in review, not in a data file.

No other exact dependency version is asserted. Claude Code must verify any replacement/addition against its official release record and license before changing the lock. A build tool is not silently treated as a runtime dependency.

## System context and trust boundaries

```mermaid
flowchart TD
    U["Authorized repository maintainer"] -->|contract and command| CLI["AssureWeave static CLI"]
    CLI -->|read-only source plus bounded config| OCI["Local OCI runner"]
    OCI -->|bounded raw result| STORE["Local evidence store"]
    CLI --> STORE
    STORE --> PACK["Deterministic capsule packer"]
    PACK --> CHECK["Offline verifier"]
    CHECK --> OUT["Artifact, capsule, reports"]
```

| Boundary | Trusted | Untrusted | Enforcement |
|---|---|---|---|
| TB-01 CLI input | Program binary and embedded schema/version table. | Contract, paths, imported JSON, archive, environment. | Strict parse-before-use, sizes/depth/counts, ASCII identity grammar, unknown-field rejection. |
| TB-02 project execution | Runner controller and pinned OCI image digest. | Repository, project commands, dependencies, build outputs. | Network off, nonroot, capabilities dropped, no-new-privileges, read-only source, bounded writable mounts/resources. |
| TB-03 evidence boundary | Hash/canonicalization implementation. | stdout/stderr/result files and imported evidence. | Output caps, content hashes, type/version checks, redaction, immutable blob store. |
| TB-04 archive boundary | Manifest schema and verifier. | `.awc`, OCI/source/package archives. | Streamed limits, path normalization, duplicate rejection, no symlink/device extraction, digest-before-use. |
| TB-05 host owner | Authorized operator and OS filesystem permissions. | Other local users/processes. | User-private mode `0700` roots and `0600` mutable evidence; no multi-user auth claim. |

## Modules and responsibilities

| ID | Package/command responsibility | Inputs | Outputs | Failure containment |
|---|---|---|---|---|
| M-01 | `cmd/assureweave`, `internal/cli`: subcommands, flags, exit codes, stdout/stderr separation. | argv/env/stdin only where declared. | JSON/text/NDJSON and process exit. | No business decision in formatting layer; panic recovery converts unexpected internal fault to error code without pass. |
| M-02 | `internal/ceir`, `internal/canon`: bounded JSON decode, schema/version, canonical form and graph identity. | `assureweave.json`, imported native result. | typed immutable model, canonical bytes/digest. | Parse fully before writes/exec; unsupported/unknown is invalid. |
| M-03 | `internal/graph`: typed edges, referential integrity, totality, cycles, coverage, deterministic topo order. | typed model. | compiled plan/coverage/diagnostics. | Any P0 graph error prevents all execution. |
| M-04 | `internal/oracle`, `internal/policy`: objective oracle evaluation, evidence-state lattice, contradiction and freshness. | plan, normalized execution/import. | typed evidence/verdict. | No user-supplied code inside verifier; policies are closed enums/comparators, not general scripts. |
| M-05 | `internal/runner`, `internal/oci`: container command builder, scheduling, resource/process lifecycle, recovery fault orchestration. | compiled obligation, pinned image digest, read-only source. | bounded raw result. | No host fallback; timeouts kill process tree; runner outage=`error`. |
| M-06 | `internal/store`: run journal, content-addressed blobs, locks, atomic writes, backup/restore/quarantine/retention. | raw/normalized results. | verified local state. | Same-filesystem temp+fsync+rename; digest check on read; no silent repair. |
| M-07 | `internal/capsule`, `internal/check`: deterministic pack, exact subject, archive validation, offline verdict. | graph/evidence/final artifact bytes. | `.awc`, check result. | Check never executes, loads plugin, or connects; all critical non-pass fails. |
| M-08 | `internal/report`, `internal/diff`, `internal/ablate`: consistent views, comparison, validation-only weakened modes. | normalized manifest/results. | JSON/text/static HTML, ablation record. | Templates escape all text; ablation evidence has disjoint type and cannot import/promote. |
| M-09 | `internal/adapter/{sarif,intoto,slsa,spdx}`: versioned strict normalization and loss map. | bounded original bytes. | normalized evidence + immutable original. | Wrong version/type/subject invalid; no heuristic version guessing. |
| M-10 | `internal/fixture`, `testdata`: generated valid/invalid corpus, baselines, benchmark/mutants. | fixed seeds/spec. | reproducible corpus and expected verdicts. | Corpus digest frozen; generator changes require reviewed manifest update. |
| M-11 | `build/`, `tools/`, `Makefile`: reproducible compile, scan, SBOM, package, clean validation. | pinned toolchain/tool lock. | A-01–A-12. | Runs in clean OCI build; preserves raw exit/output; stops on any gate. |

## Data and control flow

1. **Load:** M-01 resolves one explicit working root without following an external symlink. M-02 streams/bounds/decodes the contract and produces immutable typed values.
2. **Compile:** M-03 constructs adjacency lists, validates edge-type matrix, computes indegrees/topological order and total path coverage. M-02 canonicalizes sorted entities/edges into `assureweave.lock.json` and a graph digest.
3. **Plan:** M-04 validates oracle type and freshness rules. M-05 resolves only pinned image digests and constructs a diagnostic-safe command specification.
4. **Run:** M-05 schedules ready nodes, launches containers, captures bounded streams, terminates on limit, and returns raw observations. M-06 journals start/end atomically.
5. **Evaluate:** M-04 applies the closed oracle implementation and derives one of eight evidence states. Raw result is preserved regardless of verdict.
6. **Build/bind:** project packaging is itself an obligation. M-07 ingests final artifact bytes only after limits, hashes them, then M-05 runs declared package-stage smoke/recovery in a fresh extraction.
7. **Pack:** M-07 sorts paths, normalizes metadata, includes exact permitted artifact bytes, graph, evidence, reports, schemas, limitation record, and hashes in `.awc`.
8. **Check/report:** M-07 re-verifies offline; M-08 renders consistent views. Any critical non-pass forces exit 3 and `release_pass=false`.

## Filesystem/state model

Default root is `$XDG_STATE_HOME/assureweave` or an explicit `--state-dir`; when XDG is absent, a documented user-local platform path is used without inventing `$HOME`-relative deletion targets.

```text
project/
  assureweave.json
  assureweave.lock.json
  .assureweave/
    runs/<run-id>/journal.ndjson
    runs/<run-id>/result.json
    blobs/sha256/<two>/<digest>
    quarantine/<timestamp>-<digest>/
    locks/run.lock
dist/
  <artifact>
  <change-id>.awc
  validation-result.json
```

`run-id = sha256(graph_digest || source_digest || runner_plan_digest || attempt_nonce)`. The nonce prevents concurrent attempt collision but is excluded from deterministic evidence identity; resumed runs reuse the recorded ID. Blob filenames are full lower-case hexadecimal SHA-256. Mutable directories are `0700`, files `0600`; exported artifacts may be `0644`.

## CEIR and file contracts

### Identity/path grammar

- IDs: `[A-Z][A-Z0-9]*(?:-[A-Z0-9]+)*`, 1–64 bytes for entity IDs; contract/change IDs may additionally contain lowercase but remain ASCII and ≤128 bytes.
- Relative artifact/source paths: slash-separated ASCII components, each 1–128 bytes, total ≤1,024 bytes; no empty, `.`, `..`, leading slash/backslash, colon, NUL/control, or platform device name.
- Display text: valid UTF-8, ≤8 KiB each, excluded from identity after exact-byte hashing; no automatic Unicode normalization.

### Top-level limits

| Input | Limit |
|---|---:|
| Contract/import JSON | 16 MiB each; nesting 32; 10,000 entities; 50,000 edges; strings 1 MiB unless stricter field limit. |
| Obligation command | 256 argv items; 8 KiB/item; 64 KiB total; environment allowlist 128 keys/128 KiB. |
| Execution output | 1 MiB stdout + 1 MiB stderr per obligation; truncation sets `invalid` unless oracle explicitly permits bounded prefix. |
| Artifact | 128 MiB each; 16 artifacts; final selected artifact required. |
| Capsule | 256 MiB compressed and 512 MiB expanded; 20,000 entries; nesting 16; compression ratio ≤100:1. |
| Evidence blobs | 128 MiB total per run by default; configurable lower, never above compiled hard maximum 512 MiB. |

### Canonical JSON

- UTF-8; object keys sorted by raw UTF-8 byte order; arrays sorted only where schema declares set semantics; integer-only numeric fields within signed 64-bit; no floating point in identity; lowercase hexadecimal digests; LF line endings; no insignificant whitespace; JSON strings escaped deterministically.
- Timestamps use RFC 3339 UTC seconds in observations but are removed from canonical identity or replaced by `SOURCE_DATE_EPOCH` for build metadata.
- Duplicate JSON keys are rejected by a token-aware decoder; the normal `encoding/json` overwrite behavior is not accepted.

### Capsule layout

```text
manifest.json
contract/assureweave.json
contract/assureweave.lock.json
schemas/<name>-<version>.json
artifacts/<id>/<filename>
evidence/<evidence-id>/normalized.json
evidence/<evidence-id>/raw/<digest>
imports/<adapter>/<digest>
reports/result.json
reports/result.txt
reports/result.html
meta/limitations.md
meta/sbom.spdx.json
meta/checksums.sha256
```

The tar+gzip archive uses sorted paths, uid/gid 0, empty owner names, modes fixed by type, timestamp `SOURCE_DATE_EPOCH`, no PAX host metadata, normalized gzip header with no filename/comment and deterministic compression level. The manifest lists every entry's path/media type/size/digest. The manifest's own digest uses a defined blank self-digest field; checksums cover the finalized manifest externally and inside a terminal checksum entry with a documented two-phase construction. Implementation must prove no circular ambiguity via known-answer tests.

## Obligation and oracle contract

| Oracle type | Inputs | Objective pass rule |
|---|---|---|
| `exit_code` | actual exit/signal; allowed integer set. | normal exit in allowed set and output not truncated when disallowed. |
| `file_digest` | bounded relative output file; SHA-256 allowlist. | exact digest match. |
| `tree_digest` | normalized file tree excluding declared metadata. | exact Merkle-root match; no undeclared path. |
| `json_pointer` | bounded JSON output/file; pointer; comparison enum/value. | pointer resolves exactly once and closed comparator passes. |
| `text_re2` | bounded UTF-8 output/file; Go RE2 regexp; required/forbidden. | compile succeeds; required found; forbidden absent. |
| `numeric` | parsed base-10 integer/rational-as-scaled-integer. | declared `<,≤,=,≥,>` threshold; no binary float ambiguity. |
| `imported` | adapter/version/original digest/subject/type. | schema valid, right type/subject/freshness, imported verdict satisfies policy. |
| `recovery_transition` | pre/post tree or JSON state, action, faults, compensation, duration. | precondition and every required fault schedule meet post/last-good/compensation/budget. |

Oracles are conjunctions by default. Disjunction must be explicit, list every branch, and cannot combine different evidence types to bypass a critical type. User-supplied scripts are permitted only as the obligation command inside the isolated container; the pass oracle remains one of the closed forms.

## CLI/API contract

| Command | Core behavior | Success exit |
|---|---|---:|
| `assureweave init --example [--dir PATH]` | Non-destructive deterministic example/config creation. | 0 |
| `assureweave lint --contract FILE` | Syntax/schema/limit validation only. | 0 |
| `assureweave compile --contract FILE --out FILE` | Graph/totality/canonical lock; no execution. | 0 |
| `assureweave verify --lock FILE [--jobs 1..8]` | Isolated execute/evaluate/store; cannot package absent artifact. | 0 only if all selected obligations pass |
| `assureweave pack --lock FILE --run ID --artifact FILE --out FILE` | Exact bytes, package-stage obligations, deterministic capsule. | 0 only when capsule structurally created; release verdict remains explicit |
| `assureweave check CAPSULE [--json]` | Offline non-executing validation and release verdict. | 0 only `release_pass=true` |
| `assureweave diff OLD NEW` | Typed differences and evidence changes. | 0 for successful comparison, regardless of differences |
| `assureweave ablate --validation-mode --corpus PATH` | Validation-only baselines; cannot release. | 0 when experiment completes, not when baseline “passes” |
| `assureweave doctor [--json]` | Capability/resource/config diagnosis. | 0 only all P0 capabilities available |
| `assureweave backup|restore ...` | Digest-verified local mutable-state lifecycle. | 0 on verified completion |
| `assureweave clean --dry-run|--confirm DIGEST --target PATH` | Bounded retention/deletion. | 0 on exact target plan/action |
| `assureweave version --json` | Version, commit, toolchain, schemas, build digest. | 0 |

### Error taxonomy

| Exit | Stable class | Example |
|---:|---|---|
| 0 | `OK` | Requested operation and its applicable gates passed. |
| 2 | `CONTRACT_INVALID` | Syntax, unsupported version, graph, path, bound error. |
| 3 | `EVIDENCE_NONPASS` | Valid execution/capsule contains fail/missing/skipped/stale/invalid/contradictory. |
| 4 | `INFRASTRUCTURE_ERROR` | Container unavailable, timeout, disk full, interrupted child. |
| 5 | `CAPSULE_CORRUPT` | Digest/path/archive/manifest inconsistency. |
| 6 | `UNSUPPORTED_VERSION` | Contract, capsule, or adapter version not supported. |
| 7 | `SECURITY_POLICY` | Path, permission, network, secret, or promotion attempt denied. |
| 8 | `USAGE` | CLI arguments invalid. |
| 70 | `INTERNAL_ERROR` | Unexpected invariant failure; never a pass. |

JSON errors contain `schema_version`, `code`, `stage`, `entity_id` (nullable only before entity parse), `message`, `safe_detail`, `recovery`, and `diagnostic_id`. They never contain raw secret values or host-absolute source paths.

## Algorithms and complexity

| Operation | Algorithm | Complexity / bound |
|---|---|---|
| Duplicate-key JSON validation | Streaming token stack with per-object key set, then strict typed decode. | O(input bytes + keys), bounded by 16 MiB/depth 32. |
| Canonicalization | Schema-aware sorted object/entity serialization. | O(B + K log K), where B bytes and K keys/entities. |
| Graph validation/topological order | ID hash maps + edge-type checks + Kahn algorithm; DFS only for diagnostic cycle path. | O(V+E) time, O(V+E) memory; V≤10k, E≤50k. |
| Total path/coverage | Reverse reachability from valid evidence/artifact terminal types with bitsets by critical claim. | O(V+E) per terminal family; hard graph limits prevent blowup. |
| Scheduling | Min-heap or sorted ready queue by obligation ID; bounded worker pool. | O((V+E) log V); execution dominates. |
| Content store | Streaming SHA-256, temp file, atomic link/rename. | O(bytes), constant buffer. |
| Tree digest | Lexicographically sorted safe relative paths; hash type/mode/path/content digest. | O(F log F + bytes); F bounded. |
| Contradiction detection | Group by obligation/type/subject/input/environment/freshness window, compare normalized verdicts. | O(N log N); N≤10k. |
| Archive check | Single streaming pass to bounded temp/quarantine plus manifest reconciliation. | O(entries + bytes); never unpack before path/size checks. |

## Concurrency and consistency

- Default workers: `min(4, detected CPU)`, configured 1–8. Ready queue is lexicographically deterministic; result serialization is sorted, so completion timing cannot change identity.
- Only one writer per state root/run lock. Read-only `check` can run concurrently because capsules are immutable.
- Independent obligations may continue after a non-pass to collect evidence; dependents never run. `--fail-fast` may stop independent work but stopped obligations remain non-passing and no release passes.
- Commands are never automatically retried because side effects may be non-idempotent. Only a container-engine start that failed before a child exists may retry twice at 100 ms and 500 ms deterministic delays.
- Writes use journal `planned → started → raw_stored → evaluated → committed`; only `committed` nodes resume. A crash at any earlier phase reruns or fails according to the explicit idempotency flag, never assumes pass.
- Logical consistency is per graph/source/artifact digest. Evidence from different identities cannot be merged except as explicit contradictory imported records.

## Caching and resource budgets

Caching is local and content-addressed. A result may be reused only when contract/obligation, declared input set, source tree, runner image, argv/environment, oracle, tool version, and artifact subject digests match and freshness has not expired. Recovery and security obligations default `cacheable=false`. Cache hit/miss reason is evidence. Default retention is 20 mutable runs/30 days; exported capsules are never auto-deleted.

Hard first-release budgets: 2 CPU and 2 GiB per obligation container, 256 processes, 10-minute default/30-minute compiled maximum per obligation, 1 MiB per stream, 128 MiB artifact, 256 MiB compressed capsule/512 MiB expanded, <8 GiB total build workspace, no GPU, and ≤45 minutes complete product verification. Project-specific lower limits are allowed; higher compiled limits require a new release decision.

## Authentication, authorization, and secrets

There is no product authentication because the declared topology is a single-user local CLI. Authorization is the invoking OS user plus restrictive filesystem modes and explicit project/state roots. This is not a multi-user server. Secrets are not required by core. If project tests need secrets, they are outside the declared release-validation corpus and must be passed through an explicit environment allowlist, redacted, excluded from capsules, and cannot support a core product claim. Network remains disabled.

## Isolation and sandbox command

M-05 constructs, never shell-concatenates, an equivalent of:

```text
docker run --rm --network=none --user=65532:65532
  --cap-drop=ALL --security-opt=no-new-privileges
  --read-only --pids-limit=256 --memory=2g --cpus=2
  --mount type=bind,src=<validated-source>,dst=/src,readonly
  --mount type=tmpfs,dst=/work,tmpfs-size=<bounded>
  --workdir=/work <image@sha256:digest> <argv...>
```

Exact flags are runtime-adapter contracts and are verified by inspection plus adversarial fixtures. If an engine cannot enforce them, `doctor` fails. Rootless operation is preferred and tested. The design does not assert that containers are perfect isolation; the threat model treats the engine/kernel as a trusted computing base and recommends a disposable VM for hostile third-party repositories.

## Provenance and audit trail

- Compiler records binary/version/commit/Go toolchain/schema table and its own artifact checksum.
- Each obligation records runner engine/version, image digest, normalized command/environment keys, resource caps, source/input/oracle digests, raw/normalized result digests, and subject.
- Final artifacts have SHA-256 and package-smoke evidence. Build is repeated three times; identical output is an observed release gate, never inferred from tooling.
- SPDX SBOM covers distributed binary/archive/OCI contents and separately labels development tools.
- The `.awc` capsule may later be signed/embedded in Evidence Pack or transparency systems, but signature/identity is optional and cannot change the behavioral verdict.

## Configuration policy

Precedence is `built-in secure defaults < contract < explicit CLI flags`; environment variables may only set `ASSUREWEAVE_STATE_DIR`, `ASSUREWEAVE_CACHE_DIR`, `SOURCE_DATE_EPOCH`, `NO_COLOR`, and `TMPDIR`. Unknown `ASSUREWEAVE_*` variables are rejected in strict CI mode. Paths are resolved/validated before use. There is no remote configuration, dynamic plugin, `eval`, template expression, or secret file in core.

## Versioning and migrations

- Product versions use semantic versioning; CEIR/capsule schemas use independent integer major/minor strings.
- Reader supports current and immediately previous schema. A major schema mismatch exits 6; no best-effort parse.
- Migration writes a new capsule/state beside old, validates logical equivalence/digests, and switches an atomic pointer only after pass. Old remains until explicit retention.
- Downgrade/rollback checks compatibility before binary replacement. Unknown fields in critical objects force a new reader rather than being dropped.
- Adapter versions are independent and exact; a new upstream standard version requires new golden/adversarial fixtures and cannot reuse the old version label.

## Failure containment matrix

| Failure | Timeout/retry/circuit behavior | Quarantine/compensation/fallback/rollback |
|---|---|---|
| Contract/graph invalid | No execution; no retry. | No state mutation; user repairs exact diagnostic. |
| Container start unavailable | Two retries only before child exists; run-level breaker opens after 3 consecutive infrastructure failures. | All remaining execution=`error`; no host fallback. |
| Obligation timeout/OOM/process limit | Kill process tree after 2-second grace; no retry. | Partial work volume destroyed; raw bounded diagnostics retained. |
| Output/disk limit | Stop capture/process; no retry. | Atomic store prevents commit; state=`error`; last-good intact. |
| SIGINT/SIGTERM | Stop scheduling, terminate children, journal within 5 seconds when filesystem available. | Only committed nodes can resume; ambiguous nodes rerun/fail. |
| Corrupt blob/store | Fail before use. | Move only explicit corrupt item to quarantine; never synthesize; restore/rerun. |
| Import/adapter failure | No retry/version guessing. | Original bounded bytes may be retained as invalid diagnostic; cannot satisfy obligation. |
| Artifact mismatch | Immediate fail; no retry. | Rebuild/rerun package stage. Source evidence cannot compensate. |
| Recovery postcondition fails | No automatic repetition. | Run declared compensation once in isolated fixture; preserve both outcomes; release fails. |
| Report render error | JSON canonical result remains source of truth, but required report failure blocks release. | Fix and rerender; never substitute partial report. |

## Diagnostics and observability

There is no telemetry. Local structured events contain stage, obligation ID, monotonic duration, resource outcome, evidence state, safe diagnostic code, and digests; default level omits command output. Human progress goes to stderr; machine final JSON to stdout; optional NDJSON file records lifecycle. Logs pass redaction before persistence and again before packaging. Metrics are computed from the manifest, not separately mutable counters.

## Deployment topology and rationale

1. **Primary:** unpack static binary, run in authorized repository, use local Docker-compatible engine. No port/listener.
2. **Containerized CLI:** run supplied OCI image with repository/state mounts and Docker socket only if the owner accepts that trust; documentation prefers host CLI controlling rootless engine.
3. **CI:** optional invocation of the same binary in an existing CI job. CI vendor adapter is not core; the offline capsule is the portable boundary.

Go was selected because the core compiles to a static binary, its standard library supplies every central mechanism, it has native fuzz/race/test/benchmark support [S-069, S-070], and avoiding runtime modules materially reduces supply-chain and licensing surface. A web app was rejected because it adds server/browser/auth/accessibility scope without improving the central compiler. SQLite was rejected because content-addressed files plus an append journal meet bounded state needs. A policy language/plugin system was rejected because it expands execution and semantic ambiguity; closed oracle types are sufficient.

## Architecture falsifiers

- Canonical/capsule bytes differ across three controlled clean runs.
- A malicious fixture changes host source or reaches the network under the declared runner.
- Any eight-state non-pass is coerced into satisfaction.
- A package substitution passes check.
- Graph totality or evidence type checking requires free-form human/model interpretation.
- Performance limits fail on the fixed hardware envelope with no simpler representation.
- Evidence Pack or another project already provides the exact semantics more simply.

Any of these blocks the architecture; it cannot be downgraded into a warning for release.
