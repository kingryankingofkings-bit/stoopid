# AssureWeave invention dossier

## Executive product definition

| Field | Definition |
|---|---|
| Working name | **AssureWeave**. This is a research working name, not trademark-cleared and not a non-infringement conclusion. |
| One-sentence promise | Given a software change and an explicit machine-readable contract, AssureWeave refuses to issue a passing capsule unless every required behavior, security control, provenance binding, trace link, and recovery obligation has current executable evidence tied to the exact packaged artifact. |
| Accurate current status | **Concept.** Research, requirements, architecture, tests, and handoff are specified; no implementation or test result exists. |
| Target user | Maintainer, senior developer, release engineer, or application-security engineer reviewing AI-assisted or high-risk changes in small-to-mid-sized professional software teams. |
| Economic buyer | Head of engineering, platform-engineering manager, quality leader, or application-security leader accountable for change risk and review capacity. |
| Operator | Repository maintainer or CI/platform engineer who runs local/CI verification. |
| Product maintainer | Vendor or internal developer-tools team. |
| Problems solved | P-01 incomplete secure-and-valid change evidence; P-02 traceability drift; P-03 authentic provenance without behavior assurance; P-04 detached recovery evidence. |
| Invented primitive | **Change Evidence Intermediate Representation (CEIR):** a versioned, change-scoped, typed claim/edge/obligation/evidence representation compiled into an executable DAG, with an exhaustive non-positive evidence-state lattice and mandatory exact-package subject binding. |
| Why alternatives fail under the boundary | CI status collapses execution states [S-063]; requirements/assurance/executable-specification tools cover separate layers [S-044–S-046]; provenance describes origin/process rather than all behavior [S-024, S-029]; recovery guidance does not itself bind results to a release [S-054–S-056]. Evidence Pack already solves portable evidence packaging, so AssureWeave must add semantics, not another ZIP [S-028]. |
| Bounded novelty | **No matching prior art found within the stated 2026-08-07 search scope** for the exact five-part mechanism in `06-prior-art-and-frontier-map.md`. This is not universal originality, patentability, non-infringement, or FTO. |
| Release format | Reproducible Linux x86-64 static CLI; source archive; OCI image-layout archive; deterministic example; native JSON/text/static-HTML reports; `.awc` portable capsule; SPDX 3.0.1 JSON SBOM; checksums. |
| First-value target | Under 15 minutes on the included example: initialize, compile four obligations, run, pack, verify, inject one seeded omission, and see a fail-closed diagnostic. This is a target, not observed usability. |
| Value hypothesis | Compared with CI-only, link-only, and provenance-only baselines, AssureWeave will reduce evidence reconstruction and detect omissions/substitutions those baselines accept. Commercial value, price, ROI, market size, and willingness to pay are not established. |

## Product boundary

### In scope

- one repository/change contract at a time;
- deterministic, explicitly declared local commands and oracles;
- Linux x86-64 build/release validation;
- Go, Node, Python, shell, or arbitrary project checks only insofar as the project supplies an OCI runner image and direct argv command;
- native evidence plus versioned imports for SARIF 2.1.0, in-toto TestResult, SLSA provenance, and SPDX 3.0.1;
- generated/openly redistributable example fixtures;
- offline verification of capsule integrity, graph completeness, evidence state, recency inputs, and artifact subject; and
- static reports and machine-readable results.

### Explicitly out of scope

- inferring missing requirements from natural language;
- deciding legal, regulatory, medical, financial, safety-critical, ethical, or business correctness;
- proving absence of all vulnerabilities or production failures;
- evaluating free-form content with an LLM or human panel;
- executing untrusted commands directly on the host;
- public identity/transparency infrastructure, registry publication, SaaS accounts, or organizational approval;
- complete WCAG conformance certification;
- Windows/macOS release support in the declared first channel;
- arbitrary distributed-system or production-environment recovery; and
- patentability, non-infringement, FTO, guaranteed adoption, or revenue.

## Problem-to-mechanism trace

| Problem | Root condition | CEIR representation | Compiled behavior | Objective outcome |
|---|---|---|---|---|
| P-01 | Intended check and aggregate status are not equivalent. | `claim`, `obligation`, `oracle`, eight-state evidence result. | Totality check, direct-argv execution, `pass`-only satisfaction, contradiction scan. | Seeded omitted/skipped/invalid checks fail. |
| P-02 | Links live in differently versioned systems. | Globally unique scoped IDs, typed edges, schema versions, content digests. | Referential integrity, edge-type rules, acyclicity, freshness and coverage queries. | Broken/stale/misbound paths fail. |
| P-03 | Provenance subject/process does not prove behavior. | `provenance` evidence subtype plus mandatory `artifact_subject`. | Type-restricted evidence satisfaction, final-byte hashing, offline re-verification. | Source-only tests, substitution, and unbound attestations fail. |
| P-04 | Recovery is outside release proof. | `recovery_transition` with pre/action/post/compensation/budgets. | Isolated normal and fault schedule, state comparison, raw evidence preservation. | Corrupt/interrupted/failed restore and rollback fail. |

```mermaid
flowchart TD
    I["Explicit change contract"] --> C["CEIR compiler"]
    C --> G["Typed obligation DAG"]
    G --> R["Constrained runner"]
    R --> E["Evidence-state store"]
    E --> B["Final-artifact binding"]
    B --> V["Offline capsule verifier"]
    V --> O["Pass or fail-closed report"]
```

## Function–behavior–structure mapping

| Function | Required behavior | Structure |
|---|---|---|
| Declare intent | Accept only versioned, bounded, explicit claims and typed links; reject unknown fields in critical objects. | M-02 parser/canonicalizer and JSON schema. |
| Establish completeness | Produce deterministic topological graph; reject missing provider, invalid edge, cycle, duplicate ID, orphan critical node, and stale subject. | M-03 obligation graph compiler. |
| Execute evidence | Invoke direct argv in isolated, resource-bounded containers with network denied; no implicit shell. | M-04 oracle engine + M-05 constrained runner. |
| Preserve truth state | Record raw stdout/stderr/status/duration/digests; retain positive, negative, missing and contradictory results. | M-06 content-addressed evidence store. |
| Bind release | Build/import final package, compute digest, run package-level obligations, require every critical path to that subject. | M-07 packer/offline verifier. |
| Explain change | Stable diagnostics, trace table, diff and supporting static report; no score that hides a critical failure. | M-08 report/diff/ablation. |
| Interoperate | Import exact supported versions without letting an imported type satisfy a different obligation type; retain original bytes. | M-09 adapters. |
| Falsify mechanism | Compare full compiler with CI-only/link-only/provenance-only/unbound modes; forbidden to issue release. | M-08 ablation + M-10 benchmark fixtures. |
| Release reproducibly | Pin build tools, normalize metadata, generate SBOM/checksums, verify package in clean container. | M-11 build/release tooling. |

## Core data model

All IDs and relative paths are printable ASCII with length limits; Unicode free text is allowed only in explicitly non-identity display fields after UTF-8 validation. This avoids an undeclared Unicode-normalization dependency in the standard-library-only core.

| Entity | Required fields and key invariants |
|---|---|
| `contract` | `schema_version`, `contract_id`, `change_id`, `created_at`, `source_digest`, `artifact_plan`, arrays of typed entities; unknown critical fields rejected. Timestamp is recorded but excluded from reproducible identity. |
| `problem` | `id`, bounded statement, affected role, baseline ID, metric IDs; at least one claim. |
| `claim` | `id`, `problem_ids`, exact statement, criticality, expiry/freshness rule; at least one requirement and satisfying obligation. |
| `requirement` | `id`, category, priority, problem/claim/module/test references, pass threshold. |
| `control` | `id`, source/version/citation, applicability, requirement refs; normative source must be final or explicitly marked draft. |
| `module` | `id`, responsibility, trust boundary, owned artifact paths. |
| `obligation` | `id`, type, dependencies, runner image digest, direct `argv`, timeout/output/resource caps, oracle, expected evidence type, artifact stage. |
| `recovery_transition` | `precondition`, `action`, enumerated `fault_points`, `expected_postcondition`, `compensation`, `state_oracle`, time/resource budget. |
| `evidence` | `id`, obligation ID, exhaustive state, start/end/duration, environment digest, input/output/raw-log digests, subject digest, contradiction refs, adapter type/version. |
| `artifact` | name, media type, size, SHA-256 digest, build obligation, package-smoke obligation. |
| `capsule_manifest` | canonical graph digest, evidence root, exact artifacts, tool version, schema versions, limitations digest, deterministic entry ordering. |

Evidence states form a fail-closed lattice for release purposes:

| State | Meaning | Satisfies a critical obligation? |
|---|---|---|
| `pass` | Declared oracle executed and met threshold against current inputs/subject. | Yes, only if fresh, valid, non-contradicted, and correctly bound. |
| `fail` | Oracle executed and threshold failed. | No. |
| `missing` | No evidence exists. | No. |
| `skipped` | Declared execution intentionally did not run. | No. |
| `stale` | Input/environment/subject no longer matches contract. | No. |
| `invalid` | Malformed, unsupported, ambiguous, or wrong-type result. | No. |
| `contradictory` | Current suitable results conflict and policy cannot resolve them. | No. |
| `error` | Runner/tool/infrastructure failed or timed out. | No. |

## Primary workflows

### WF-01 — First run

1. User unpacks the release and runs `assureweave doctor`; product checks OS, architecture, disk, Docker API/engine, rootless/nonroot support, clock-independent build settings, and writable working directory.
2. `assureweave init --example` copies a deterministic four-obligation fixture and a fully commented safe contract. It never infers that a generated claim is true.
3. `assureweave lint` validates syntax, versions, IDs, paths, limits, and direct argv.
4. `assureweave compile` emits canonical CEIR, graph digest, coverage table, and deterministic diagnostics.
5. `assureweave verify` runs obligations in dependency order, retaining every result including failure.
6. `assureweave pack` runs package-stage obligations, binds exact bytes, and writes `.awc` only; its manifest has `release_pass=false` until `check` succeeds.
7. `assureweave check example.awc` validates offline and exits 0 only when every critical gate passes.
8. The tutorial mutates a trace edge; the next run must exit nonzero and explain the exact broken path.

### WF-02 — Normal repository change

`lint → compile → verify → project package command → package smoke/recovery obligations → pack → check → report`. A failure stops downstream dependent obligations but still records them as `missing` or `skipped_due_to_dependency`; the latter normalizes to non-passing `skipped`. Independent obligations may continue to maximize evidence, subject to fail-fast configuration; final verdict never averages failures away.

### WF-03 — Import structured evidence

The user names an adapter, exact supported schema version, file and expected subject/type. The adapter validates bounds/schema, retains original bytes, emits normalized evidence, and records every field loss. Unsupported versions or evidence-type mismatch are `invalid`, not guessed. Native evidence remains sufficient for the example and core release.

### WF-04 — Recovery obligation

The runner copies a generated last-good fixture to an isolated volume, verifies precondition, executes the package under each declared fault point, observes state, runs compensation when applicable, checks logical equivalence/checksums, quarantines corrupt output, and preserves logs. Host project state is never the test subject.

### WF-05 — Offline verification and diff

`check` reads only the capsule and explicit artifact file, applies archive/size/path limits, recomputes every digest/graph edge, checks evidence state and subject, and emits stable JSON/text. `diff` compares two capsules by claim/obligation/evidence/artifact IDs, never by a single score.

### WF-06 — Independent ablation

Only under `--validation-mode` and an embedded test-corpus digest, `ablate` evaluates weakened modes. Output is labeled experimental and cannot satisfy any release gate or be imported as passing evidence.

## State and recovery model

```mermaid
stateDiagram-v2
    [*] --> Uninitialized
    Uninitialized --> Validated: init and lint
    Validated --> Compiled: compile
    Compiled --> Executing: verify
    Executing --> EvidenceComplete: all obligations recorded
    Executing --> FailedClosed: fail error interrupt
    EvidenceComplete --> Packaged: package and bind
    Packaged --> ReleasePass: offline check passes
    Packaged --> FailedClosed: check fails
    FailedClosed --> Validated: repair contract or inputs
    Executing --> Recovering: safe restart
    Recovering --> EvidenceComplete: resume completed nodes
    Recovering --> FailedClosed: corrupt or ambiguous state
```

| State | User-visible behavior | Recovery rule |
|---|---|---|
| Empty/uninitialized | Explain expected files and offer `init --example`; no implicit write without command. | Initialization writes atomically and refuses overwrite unless exact generated digest matches. |
| Validating/compiling | Stable progress to stderr; JSON result only on stdout in JSON mode. | Syntax/graph failure changes no evidence store. |
| Executing | Per-obligation start/end with IDs; bounded output; no secrets echoed. | SIGINT/SIGTERM requests child termination, records `error`, fsyncs journal, and exits nonzero. |
| Degraded | Independent nodes may continue after one failure; Docker outage results in `error`. | No automatic host fallback. `doctor` explains repair. |
| Corrupt store/capsule | Quarantine path and machine code; never overwrite last-good data. | Rebuild from immutable raw results only if digests verify; otherwise rerun. |
| Packaged/non-passing | Capsule can exist for diagnosis but manifest and filename do not imply pass. | Repair/rerun; a non-passing capsule cannot be promoted by flag. |
| Release-pass | Exact artifact and capsule verified. | Any byte change, contract change, expiry, or environment mismatch invalidates relevant evidence. |

## Inputs, outputs, invariants, and forbidden behavior

### Inputs

- `assureweave.json`, project files mounted read-only, exact runner image digest, structured imported results, generated fixtures, and explicit final artifact paths;
- environment variables limited to documented product paths/color/reproducibility settings; and
- no stdin prompts in CI mode.

### Outputs

- canonical `assureweave.lock.json`; native result JSON; immutable raw log blobs; trace/diagnostic JSON and text; optional static HTML; `.awc` deterministic archive; SPDX SBOM; checksums; validation summary.

### Invariants

1. A critical claim is passing iff all required typed paths end in current `pass` evidence bound to the exact final subject and no unresolved contradiction exists.
2. No imported evidence type satisfies another type by coercion.
3. No obligation executes through an implicit shell; `argv[0]` and all arguments are explicit.
4. Source is read-only in the runner; writable locations are newly created bounded volumes/tmpfs.
5. Every stored blob is content-addressed and verified on read.
6. Canonical graph and archive identity excludes wall-clock, host path, random map order, locale, and user identity.
7. A process interruption cannot turn a partial write into a valid result.
8. A score, warning suppression, or noncritical pass cannot override one critical non-pass.
9. `ablate` cannot generate release-pass evidence.

### Forbidden behavior

- network-enabled obligation by default or silent host execution fallback;
- evaluation of a contract-supplied shell string;
- following symlinks outside declared roots;
- storing secrets or unrestricted output in reports/capsules;
- accepting unknown critical schema fields or unsupported adapter versions;
- treating absence as success, contradiction as majority vote, or stale evidence as current;
- rewriting raw evidence after creation;
- claiming WCAG, legal, security, or market certification;
- phoning home, collecting telemetry, creating an account, or sending repository content externally; and
- calling any result market-release-ready before packaged-artifact validation passes.

## User experience specification

| Situation | Required experience |
|---|---|
| First run | `doctor` produces actionable pass/fail rows; example works offline after installation and displays exact next command. |
| Novice path | `init --example`, commented native JSON companion guide, four obligations, one deliberate defect; no policy language required. |
| Expert path | Stable JSON output, composable exit codes, selective `--only`, parallelism cap, adapter flags, trace/diff queries, `NO_COLOR`. |
| Loading/progress | Human mode uses stderr lines with IDs and elapsed duration; JSON mode emits NDJSON events to selected file, leaving stdout final JSON clean. |
| Success | States exact artifact SHA-256, capsule path, counts by evidence state, and limitations; no celebratory “secure/correct” wording. |
| Warning | Noncritical unbound or expiring evidence is explicit and cannot mask critical state. |
| Error | Stable code, entity ID, cause, recovery action, and retained-evidence location; debug details only with flag and still redacted. |
| Degraded | Docker/unavailable adapter/resource exhaustion yields nonzero `error`; no host fallback. |
| Recovery | `check`, `doctor`, and `clean --dry-run` are safe; corrupt data moves to explicit quarantine only via command. |
| Keyboard/non-pointer | Entire core works by keyboard in terminal. Static HTML uses semantic headings/tables/links, visible focus, skip link, no script-required operation, no color-only status. |
| Responsive/static report | CSS supports 320 CSS-pixel viewport without forced two-dimensional page scrolling except data tables; tables have captions and horizontal containers. |
| Accessibility limit | Automated HTML checks and keyboard flow are release tests, but complete WCAG 2.2 conformance is not claimed because automation cannot decide every criterion [S-037, S-038]. |

## Manual and owner steps

Core execution has no manual judgment step. A user must write or approve the explicit contract and supply project commands/fixtures; this is configuration input, not a pass/fail oracle. The included example and product validation are wholly generated and objective. Optional owner actions—naming, legal/license review, publication, domains, signing, payment, sales, and customer discovery—do not affect technical completeness.

## Acceptance criteria summary

- 100% of critical acceptance criteria and all core requirements mapped and passing;
- 100% of critical and ≥95% of all seeded invalid cases detected; ≤2% false rejection across valid capsules;
- ≥25-percentage-point detection loss after relevant primitive ablation in at least three problem families;
- byte-identical deterministic products across three clean builds/runs where defined;
- zero skipped/ignored/quarantined/expected-failure release tests; zero high/critical security findings, secrets, unknown/prohibited licenses, or unresolved core dependency vulnerabilities;
- parse/compile 1,000 obligations under 500 ms p95 and <256 MiB RSS on declared 2-CPU/512-MiB benchmark container; complete release verification under 45 minutes in the declared envelope;
- successful package-level normal, edge, invalid, adversarial, degraded, interrupt/restart, corruption, migration, backup/restore, rollback, install/uninstall, and smoke tests; and
- traceability, SBOM, checksums, limitations, raw results, and release report complete.

All are prospective thresholds. Exact tests and commands are in `14-validation-and-release-plan.md` and `acceptance-manifest.yaml`.

## Falsification criteria

The invention thesis fails if the central primitive adds less than the preregistered detection lift, if equivalent current prior art is found, or if the IR cannot express the included four families without unrelated modules. The product selection fails if any critical oracle needs a person, probabilistic judge, credential, live service, privileged host execution, private data, or special hardware. The market thesis fails if timed trials show unacceptable authoring friction or target buyers report no material evidence/release pain. No failing criterion may be relabeled as a future phase.
