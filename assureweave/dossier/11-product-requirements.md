# Product requirements

## Conventions

Every row is atomic, mandatory for the declared release, and prospective. Priority **P0** is release-blocking; **P1** is also required but does not define the central promise. There are no P2/future requirements in the declared product.

**Module IDs:** M-01 CLI; M-02 parser/canonicalizer; M-03 graph compiler; M-04 oracle/policy engine; M-05 constrained runner; M-06 evidence store; M-07 packer/offline verifier; M-08 reports/diff/ablation; M-09 standards adapters; M-10 fixture/benchmark generator; M-11 build/release tooling.

**Artifact IDs:** A-01 static CLI; A-02 source archive; A-03 OCI image-layout archive; A-04 `.awc` capsule; A-05 JSON/text/static-HTML reports; A-06 SPDX SBOM; A-07 documentation set; A-08 deterministic fixtures/examples; A-09 schemas/lock/example config; A-10 machine-readable validation results; A-11 checksums; A-12 license/notices.

## Functional requirements

| ID | Pri | Atomic requirement | Trace | Verification / test ID | Pass threshold | Artifact |
|---|---|---|---|---|---|---|
| FR-001 | P0 | Parse only declared CEIR schema versions and reject unsupported versions. | P-02; M-02 | schema unit/contract; T-PARSE-001 | 100% supported accepted; 100% unsupported rejected | A-01,A-09 |
| FR-002 | P0 | Reject unknown fields in critical CEIR objects. | P-01,P-02; M-02 | mutation/property; T-PARSE-002 | all seeded unknown critical fields rejected | A-01,A-10 |
| FR-003 | P0 | Emit byte-identical canonical JSON for semantically identical accepted input. | P-02,P-03; M-02 | metamorphic/repeat; T-CANON-001 | identical across 1,000 permutations and 3 clean runs | A-01,A-09 |
| FR-004 | P0 | Enforce printable-ASCII grammar, uniqueness, and length for identity/path fields. | P-02,P-03; M-02 | property/fuzz; T-ID-001 | all invalid/boundary seeds adjudicated; no crash | A-01,A-09 |
| FR-005 | P0 | Compile typed entities and dependencies into a deterministic DAG. | P-01–P-04; M-03 | unit/property; T-GRAPH-001 | stable graph digest/order across permutations | A-01,A-09 |
| FR-006 | P0 | Reject cycles, dangling references, illegal edge types, duplicate providers, and orphan critical nodes. | P-02; M-03 | seeded integration; T-GRAPH-002 | 100% critical and ≥95% all graph seeds rejected | A-01,A-10 |
| FR-007 | P0 | Require every critical claim to have a total typed path to exact final-artifact evidence. | P-01–P-04; M-03,M-07 | trace audit; T-TRACE-001 | 100% critical claims have a valid path | A-04,A-05,A-10 |
| FR-008 | P0 | Represent exactly `pass/fail/missing/skipped/stale/invalid/contradictory/error` evidence states. | P-01,P-02; M-04,M-06 | enum/transition; T-EVID-001 | exhaustive states round-trip without coercion | A-01,A-04 |
| FR-009 | P0 | Permit only fresh, valid, non-contradicted `pass` evidence of the declared type to satisfy a critical obligation. | P-01–P-04; M-04 | decision table/mutation; T-EVID-002 | every other state/type is non-passing | A-01,A-10 |
| FR-010 | P0 | Detect current suitable results with conflicting verdicts as `contradictory`. | P-01,P-02; M-04 | integration/property; T-EVID-003 | all seeded contradiction pairs fail closed | A-04,A-05 |
| FR-011 | P0 | Execute obligation commands as direct argv without an implicit shell. | P-01,P-03; M-05 | adversarial integration; T-RUN-001 | shell metacharacters remain literal; no injected side effect | A-01,A-03 |
| FR-012 | P0 | Execute obligations only after all dependencies pass and record non-executed dependents as non-passing. | P-01,P-02; M-03,M-05 | DAG integration; T-RUN-002 | exact expected execution/state set | A-01,A-10 |
| FR-013 | P1 | Run independent ready obligations in deterministic bounded parallelism. | P-01; M-05 | concurrency/race; T-RUN-003 | ≤configured workers; stable verdict; race detector clean | A-01 |
| FR-014 | P0 | Capture bounded stdout, stderr, exit, signal, timing, environment digest, and input/output digests for each execution. | P-01,P-03; M-05,M-06 | integration/schema; T-EVID-004 | every field present or explicit reason; caps enforced | A-04,A-05 |
| FR-015 | P0 | Store immutable raw evidence blobs by SHA-256 and verify on every read. | P-02,P-03; M-06 | corruption/property; T-STORE-001 | any changed byte detected; no silent repair | A-04 |
| FR-016 | P0 | Compute SHA-256 over the exact final packaged artifact bytes. | P-03; M-07 | known-answer/tamper; T-BIND-001 | correct digest; every one-byte mutation fails | A-04,A-11 |
| FR-017 | P0 | Require package-stage smoke obligations to run against unpacked/reconstituted release artifacts, not the source tree. | P-01,P-03; M-05,M-07 | E2E differential; T-BIND-002 | source-only and substituted-package seeds fail | A-03,A-04,A-10 |
| FR-018 | P0 | Create a deterministic `.awc` archive with canonical ordering, modes, timestamps, manifest, raw evidence, reports, limitations, and artifact references. | P-02,P-03; M-07 | reproducible archive; T-PACK-001 | byte-identical across 3 clean packs | A-04 |
| FR-019 | P0 | Verify capsule paths, sizes, digests, graph, evidence states, subjects, and release gates entirely offline. | P-01–P-04; M-07 | clean/offline E2E; T-CHECK-001 | network-disabled check yields exact expected verdict | A-01,A-04 |
| FR-020 | P0 | Validate supported SARIF 2.1.0, in-toto TestResult, SLSA v1.2 provenance, and SPDX 3.0.1 imports by exact version. | P-02,P-03; M-09 | official/golden contract; T-ADAPT-001 | valid goldens normalize; invalid/other versions reject | A-01,A-08,A-09 |
| FR-021 | P0 | Prevent imported evidence from satisfying a different obligation type. | P-01,P-03; M-04,M-09 | type-confusion adversarial; T-ADAPT-002 | 100% seeded cross-type attempts fail | A-01,A-10 |
| FR-022 | P1 | Retain original imported bytes and an explicit field-loss map beside normalized evidence. | P-02,P-03; M-06,M-09 | round-trip audit; T-ADAPT-003 | byte digest preserved; every dropped field listed | A-04,A-05 |
| FR-023 | P0 | Execute recovery transitions with declared precondition, action, fault points, postcondition, compensation, and budgets. | P-04; M-04,M-05 | fault-injection E2E; T-REC-001 | all required transition fields executed/recorded | A-04,A-10 |
| FR-024 | P0 | Quarantine corrupt recovery output without overwriting last-good fixture state. | P-04; M-05,M-06 | corruption/interruption; T-REC-002 | last-good digest unchanged in all fault points | A-04,A-10 |
| FR-025 | P1 | Generate stable JSON, plain-text, and static-HTML reports from the same normalized result. | P-01,P-02; M-08 | differential/golden; T-REPORT-001 | verdict/count/IDs identical across formats | A-05 |
| FR-026 | P1 | Diff two capsules by typed entity/evidence/artifact identity without reducing the result to one score. | P-02,P-03; M-08 | golden/property; T-DIFF-001 | all seeded additions/removals/changes classified | A-01,A-05 |
| FR-027 | P0 | Run four explicit weakened ablation modes only against the embedded validation-corpus digest. | P-01–P-04; M-08,M-10 | security/E2E; T-ABL-001 | other inputs rejected; four modes reproducible | A-01,A-10 |
| FR-028 | P0 | Prevent ablation output from satisfying, importing into, or issuing any release-pass capsule. | P-01–P-04; M-04,M-07,M-08 | privilege/type test; T-ABL-002 | all promotion attempts fail | A-01,A-10 |
| FR-029 | P1 | Initialize a non-destructive included example without overwriting a non-identical existing file. | P-01,P-02; M-01,M-10 | install/E2E; T-INIT-001 | first write succeeds; collision exits nonzero/no byte change | A-01,A-08 |
| FR-030 | P1 | Diagnose required OS, architecture, writable paths, disk, and container-engine capabilities with actionable stable codes. | P-01; M-01,M-05 | environment matrix; T-DOCTOR-001 | all simulated missing capabilities correctly classified | A-01,A-07 |
| FR-031 | P1 | Resume only digest-verified completed nodes from an interrupted run and rerun ambiguous nodes. | P-01,P-04; M-05,M-06 | process-interruption; T-RESUME-001 | no partial result accepted; correct node set rerun | A-01,A-10 |
| FR-032 | P1 | Provide `clean --dry-run` and require explicit bounded target for deletion. | P-04; M-01,M-06 | destructive-safety; T-CLEAN-001 | dry run changes nothing; outside-root target rejected | A-01,A-07 |
| FR-033 | P0 | Return stable documented exit codes distinguishing pass, contract invalid, evidence fail, infrastructure error, corrupt capsule, and unsupported version. | P-01,P-02; M-01 | contract/E2E; T-CLI-001 | exact exit code for every fixture class | A-01,A-07 |

## Performance requirements

| ID | Pri | Atomic requirement | Trace | Verification / test ID | Pass threshold | Artifact |
|---|---|---|---|---|---|---|
| PR-001 | P0 | Parse and compile a valid 1,000-obligation contract within budget. | P-02; M-02,M-03 | benchmark; T-PERF-001 | p95 <500 ms on 2 CPU/512 MiB container, 20 runs | A-10 |
| PR-002 | P0 | Keep core parse/compile peak RSS within budget. | P-02; M-02,M-03 | benchmark; T-PERF-002 | <256 MiB at 10,000 nodes | A-10 |
| PR-003 | P0 | Complete the included four-obligation example within budget. | P-01–P-04; M-01–M-10 | packaged E2E; T-PERF-003 | <30 s p95 on declared environment, 10 runs | A-08,A-10 |
| PR-004 | P1 | Verify a maximum-size permitted 256 MiB capsule within budget. | P-03; M-07 | load benchmark; T-PERF-004 | <10 s p95; <512 MiB RSS | A-10 |
| PR-005 | P0 | Complete the full release-verification program within the declared time budget. | P-01–P-04; M-11 | clean CI timer; T-PERF-005 | ≤45 minutes | A-10 |

## Reliability requirements

| ID | Pri | Atomic requirement | Trace | Verification / test ID | Pass threshold | Artifact |
|---|---|---|---|---|---|---|
| RL-001 | P0 | Write manifests/results atomically using same-filesystem temp, fsync, and rename. | P-03,P-04; M-06,M-07 | fault-point test; T-REL-001 | no valid partial file at any enumerated interruption | A-01 |
| RL-002 | P0 | Enforce an exclusive run lock with owner metadata and safe stale-lock diagnosis. | P-02,P-04; M-06 | concurrency/process test; T-REL-002 | one writer; no automatic ambiguous lock deletion | A-01 |
| RL-003 | P0 | Produce the same verdict and canonical digests for repeated identical inputs. | P-01–P-03; M-02–M-07 | repeat/metamorphic; T-REL-003 | 100/100 identical runs | A-10 |
| RL-004 | P0 | Terminate and record timed-out child processes including descendants. | P-01,P-04; M-05 | process-tree test; T-REL-004 | no descendant alive after grace; state=`error` | A-01,A-10 |
| RL-005 | P0 | Fail closed when container engine, disk, or required tool becomes unavailable. | P-01,P-04; M-05,M-06 | outage/degraded; T-REL-005 | nonzero, no host fallback, last-good intact | A-10 |
| RL-006 | P0 | Detect evidence-store and capsule corruption before use. | P-03,P-04; M-06,M-07 | corruption matrix; T-REL-006 | every seeded byte/path/manifest corruption detected | A-10 |
| RL-007 | P1 | Bound retries to explicitly retryable engine-start failures with deterministic backoff and maximum 2 retries. | P-04; M-05 | virtual-clock test; T-REL-007 | exact 0–2 attempts; obligation commands never auto-retried | A-01 |
| RL-008 | P1 | Preserve backward read support for the immediately previous capsule schema or emit an offline migration command. | P-02,P-03; M-02,M-07 | version migration; T-MIG-001 | previous fixture reads/migrates losslessly | A-01,A-07 |

## Security requirements

| ID | Pri | Atomic requirement | Trace | Verification / test ID | Pass threshold | Artifact |
|---|---|---|---|---|---|---|
| SR-001 | P0 | Run obligation containers with network disabled by default. | P-01,P-03; M-05 | network adversarial; T-SEC-001 | TCP/UDP/DNS exfiltration fixtures all fail | A-03,A-10 |
| SR-002 | P0 | Run as nonroot with all Linux capabilities dropped and no-new-privileges. | P-01,P-03; M-05 | container inspect/escape; T-SEC-002 | configuration present and privilege fixtures denied | A-03,A-10 |
| SR-003 | P0 | Mount project source read-only and create only bounded tmpfs/output mounts. | P-01,P-04; M-05 | filesystem adversarial; T-SEC-003 | source mutation and outside writes denied | A-03,A-10 |
| SR-004 | P0 | Enforce CPU, memory, process-count, wall-time, output, file-count, and archive-size limits. | P-01,P-03; M-05,M-07 | oversized/DoS; T-SEC-004 | each limit terminates/fails closed within 10% tolerance | A-01,A-10 |
| SR-005 | P0 | Reject absolute paths, traversal, NUL, device paths, escaping symlinks, duplicate archive paths, and unsupported file types. | P-03; M-02,M-07 | fuzz/adversarial; T-SEC-005 | 100% malicious corpus rejected before extraction | A-01,A-10 |
| SR-006 | P0 | Validate all imported structured content before normalization and preserve untrusted originals as non-executable bytes. | P-01,P-03; M-09 | parser fuzz/type test; T-SEC-006 | no import triggers execution; malformed corpus rejects | A-01,A-04 |
| SR-007 | P0 | Redact configured exact secret values and high-confidence token patterns from logs/reports while recording redaction count. | P-01,P-03; M-06,M-08 | seeded secret test; T-SEC-007 | 0 seeded secrets emitted; no raw value in capsule | A-04,A-05,A-10 |
| SR-008 | P0 | Refuse to package files classified as secret/private input by contract policy. | P-03; M-04,M-07 | policy adversarial; T-SEC-008 | all classified inputs excluded and gate fails | A-04,A-10 |
| SR-009 | P0 | Build with pinned tool versions and verify downloaded tool/module checksums through lockfiles or official mechanisms. | P-03; M-11 | clean supply-chain audit; T-SUP-001 | no unpinned build dependency | A-02,A-09 |
| SR-010 | P0 | Run SAST, dependency-vulnerability, secret, and license-policy scans against source and packaged materials. | P-01,P-03; M-11 | release audit; T-SUP-002 | 0 unresolved high/critical, 0 secrets, 0 unknown/prohibited licenses | A-10,A-12 |
| SR-011 | P0 | Generate and validate an SPDX 3.0.1 SBOM covering release contents and build tools with scope labels. | P-03; M-09,M-11 | SBOM schema/completeness; T-SUP-003 | 100% packaged files/components represented or justified | A-06,A-10 |
| SR-012 | P0 | Prohibit capsule check from loading plugins, executing evidence, or contacting a network. | P-03; M-07 | syscall/network/fixture test; T-SEC-009 | no process spawn/plugin/network during offline check | A-01,A-10 |

## Privacy requirements

| ID | Pri | Atomic requirement | Trace | Verification / test ID | Pass threshold | Artifact |
|---|---|---|---|---|---|---|
| PV-001 | P0 | Collect no telemetry and initiate no network connection in core commands. | P-01–P-04; M-01–M-09 | network namespace test; T-PRIV-001 | 0 attempted connections | A-01,A-03,A-07 |
| PV-002 | P0 | Require no account, user identity, or personal data for installation or operation. | P-01–P-04; M-01 | clean-install audit; T-PRIV-002 | example completes with empty credentials/account set | A-01,A-07 |
| PV-003 | P0 | Keep repository content, evidence, and reports on local user-controlled storage. | P-01–P-04; M-06 | file/network audit; T-PRIV-003 | all writes within declared root; no outbound transfer | A-01,A-07 |
| PV-004 | P1 | Provide configurable retention by run count/age with dry-run and preserve pinned release capsules. | P-02,P-04; M-06 | retention property; T-PRIV-004 | correct eligible set; pinned/last-good untouched | A-01,A-07 |
| PV-005 | P1 | Document data classification and every field stored in native evidence and capsule. | P-03; M-06,M-08 | documentation/schema audit; T-DOC-PRIV-001 | 100% schema fields classified | A-07 |

## Accessibility requirements

| ID | Pri | Atomic requirement | Trace | Verification / test ID | Pass threshold | Artifact |
|---|---|---|---|---|---|---|
| AX-001 | P0 | Expose every core function through keyboard-operable CLI commands with noninteractive CI mode. | P-01,P-02; M-01 | scripted keyboard/CLI E2E; T-AX-001 | complete example without pointer/prompt | A-01,A-07 |
| AX-002 | P0 | Support `NO_COLOR` and never encode verdict solely by color. | P-01,P-02; M-01,M-08 | golden output; T-AX-002 | every state has text/symbol label; no ANSI with NO_COLOR | A-01,A-05 |
| AX-003 | P1 | Generate static HTML with semantic headings, landmarks, table captions/headers, skip link, labels, language, and visible focus. | P-01,P-02; M-08 | HTML validator/axe; T-AX-003 | 0 automated serious/critical violations in fixtures | A-05,A-10 |
| AX-004 | P1 | Keep static report usable at 320 CSS pixels without two-dimensional page scrolling except bounded data-table regions. | P-02; M-08 | Playwright viewport; T-AX-004 | no body horizontal overflow; table container only | A-05,A-10 |
| AX-005 | P1 | Make report reading and filtering work with JavaScript disabled. | P-01,P-02; M-08 | browser E2E; T-AX-005 | all content/links accessible with JS disabled | A-05 |
| AX-006 | P0 | State that automated checks do not establish complete WCAG conformance. | P-01; M-08 | content audit; T-AX-006 | limitation appears in report/docs/release notes | A-05,A-07 |

## Interoperability requirements

| ID | Pri | Atomic requirement | Trace | Verification / test ID | Pass threshold | Artifact |
|---|---|---|---|---|---|---|
| IN-001 | P0 | Publish versioned JSON Schemas for contract, lock, result, manifest, and validation report. | P-02,P-03; M-02,M-07 | schema self-validation; T-INT-001 | all emitted documents validate | A-09,A-10 |
| IN-002 | P0 | Emit stable UTF-8 JSON and NDJSON without host-specific paths or locale-dependent values. | P-02,P-03; M-01,M-08 | cross-locale metamorphic; T-INT-002 | identical canonical fields in 5 locales/path roots | A-05 |
| IN-003 | P1 | Import SARIF 2.1.0 findings while retaining rule, level, location, tool and original bytes. | P-01,P-02; M-09 | OASIS golden fixtures; T-INT-003 | supported fields preserved; losses explicit | A-04,A-08 |
| IN-004 | P1 | Import in-toto TestResult and SLSA v1.2 provenance with exact subject and predicate-type checks. | P-03; M-09 | golden/type tests; T-INT-004 | valid accepted; wrong subject/type rejected | A-04,A-08 |
| IN-005 | P1 | Emit SPDX 3.0.1 JSON and retain validation evidence. | P-03; M-09,M-11 | spec validator; T-INT-005 | schema/profile validation passes | A-06,A-10 |
| IN-006 | P1 | Document an experimental, non-core mapping into Evidence Pack v1.0 without claiming semantic conformance beyond the draft base. | P-03; M-09 | mapping audit; T-INT-006 | every field mapped/loss-labeled; core tests run without it | A-07,A-09 |

## Data and retention requirements

| ID | Pri | Atomic requirement | Trace | Verification / test ID | Pass threshold | Artifact |
|---|---|---|---|---|---|---|
| DR-001 | P0 | Validate UTF-8, numeric bounds, collection counts, nesting depth, and total document size before allocation-intensive processing. | P-02,P-03; M-02,M-07,M-09 | fuzz/oversize; T-DATA-001 | bounded rejection; no panic/OOM/hang | A-01,A-10 |
| DR-002 | P0 | Exclude wall-clock, host path, user, locale, and random ordering from reproducible identity. | P-02,P-03; M-02,M-06,M-07 | metamorphic; T-DATA-002 | identity unchanged under all seeded environment changes | A-04 |
| DR-003 | P0 | Record immutable raw result, normalized result, normalization version, and both digests for each evidence import. | P-02,P-03; M-06,M-09 | round-trip audit; T-DATA-003 | all four values present and verified | A-04 |
| DR-004 | P0 | Reject evidence whose declared source, environment, input, or artifact digest violates its freshness rule. | P-01–P-04; M-04,M-06 | stale matrix; T-DATA-004 | 100% seeded stale evidence non-passing | A-04,A-10 |
| DR-005 | P1 | Default mutable run retention to 20 runs or 30 days while never auto-deleting exported capsules. | P-02,P-04; M-06 | virtual-time retention; T-DATA-005 | exact default behavior and override | A-01,A-07 |
| DR-006 | P0 | Make logical backup/restore of local state verifiable by manifest and content digests. | P-04; M-06 | backup/restore E2E; T-BACKUP-001 | restored logical state/digests equal source | A-01,A-07,A-10 |

## Observability requirements

| ID | Pri | Atomic requirement | Trace | Verification / test ID | Pass threshold | Artifact |
|---|---|---|---|---|---|---|
| OB-001 | P0 | Emit stable machine error codes with entity ID, stage, cause class, and safe recovery action. | P-01,P-02; M-01,M-08 | golden/error matrix; T-OBS-001 | every failure fixture has all fields | A-05,A-07 |
| OB-002 | P1 | Emit obligation start/end/duration/resource and evidence-state events to an optional local NDJSON file. | P-01,P-04; M-05,M-08 | schema/integration; T-OBS-002 | one well-formed lifecycle per started node | A-05 |
| OB-003 | P0 | Separate human progress on stderr from final machine JSON on stdout. | P-01; M-01 | CLI contract; T-OBS-003 | stdout parses as one JSON value in JSON mode | A-01,A-07 |
| OB-004 | P1 | Provide `doctor --json` and capsule `check --explain` without exposing redacted values. | P-01,P-03; M-01,M-07,M-08 | secret/error E2E; T-OBS-004 | actionable paths; 0 seeded secret leakage | A-01,A-05 |
| OB-005 | P1 | Report counts for all eight evidence states and list every critical non-pass individually. | P-01–P-04; M-08 | report invariant; T-OBS-005 | counts equal manifest; no hidden critical failure | A-05,A-10 |

## Installation, update, migration, backup, restore, rollback, and uninstall

| ID | Pri | Atomic requirement | Trace | Verification / test ID | Pass threshold | Artifact |
|---|---|---|---|---|---|---|
| LC-001 | P0 | Install the static binary from archive without root privileges. | P-01; M-11 | clean-install E2E; T-LIFE-001 | example runs as unprivileged user | A-01,A-02,A-07 |
| LC-002 | P0 | Start development with one documented command. | P-01; M-11 | clean source E2E; T-LIFE-002 | `make dev` succeeds from clean source | A-02,A-07 |
| LC-003 | P0 | Build production artifacts with one documented command. | P-03; M-11 | clean build; T-LIFE-003 | `make release` exits 0 and emits complete set | A-01–A-12 |
| LC-004 | P0 | Verify the complete release with one documented command. | P-01–P-04; M-11 | clean verification; T-LIFE-004 | `make verify-release` passes every gate | A-10 |
| LC-005 | P0 | Upgrade from the immediately previous supported state/capsule schema without data loss. | P-02,P-04; M-02,M-06,M-07 | migration E2E; T-LIFE-005 | logical equality and manifest validation | A-01,A-07,A-10 |
| LC-006 | P0 | Roll back a failed state-schema upgrade to last-good state. | P-04; M-06 | fault/migration E2E; T-LIFE-006 | old binary reads last-good; no partial new state | A-01,A-10 |
| LC-007 | P0 | Back up and restore mutable local metadata while verifying every content digest. | P-04; M-06 | backup E2E; T-LIFE-007 | complete logical equality; corruption rejects | A-01,A-07 |
| LC-008 | P0 | Uninstall by deleting only documented binary/config/cache roots and leave user-exported capsules untouched. | P-04; M-01,M-11 | uninstall E2E; T-LIFE-008 | no outside byte changed; capsules retained | A-07,A-10 |
| LC-009 | P1 | Provide a documented rollback from current binary to prior release with schema compatibility check. | P-04; M-07,M-11 | package rollback; T-LIFE-009 | prior binary checks supported capsule or explicit migration | A-01,A-07 |
| LC-010 | P0 | Verify release artifacts after installation/unpacking rather than using source-tree binaries. | P-03; M-11 | artifact smoke; T-LIFE-010 | binary/OCI/source installs each pass smoke | A-01,A-02,A-03,A-10 |

## Documentation and onboarding requirements

| ID | Pri | Atomic requirement | Trace | Verification / test ID | Pass threshold | Artifact |
|---|---|---|---|---|---|---|
| DOC-001 | P0 | Document the promise, scope, eight evidence states, forbidden interpretations, and accurate completion label. | P-01–P-04; M-08 | content audit; T-DOC-001 | every named topic present and link-valid | A-07 |
| DOC-002 | P0 | Provide a copy-paste first-run tutorial completing pass and seeded-fail flows. | P-01,P-02; M-01,M-10 | doc test; T-DOC-002 | commands execute verbatim in clean environment | A-07,A-08 |
| DOC-003 | P0 | Document every config field, environment variable, exit code, command, schema, and resource limit. | P-01–P-04; M-01,M-02,M-05 | generated reference diff; T-DOC-003 | public surfaces have exactly one reference entry | A-07,A-09 |
| DOC-004 | P0 | Publish architecture, trust boundaries, threat model, incident/rollback, backup/restore, troubleshooting, and vulnerability-response guides. | P-01–P-04; M-11 | release content audit; T-DOC-004 | all documents present and cross-linked | A-07 |
| DOC-005 | P0 | Publish dependency/license provenance, SBOM instructions, third-party notices, and source offer obligations. | P-03; M-11 | license audit; T-DOC-005 | 100% dependency/tool entries covered | A-06,A-07,A-12 |
| DOC-006 | P1 | State optional integrations and owner-only commercialization actions separately from core setup. | P-03; M-09,M-11 | no-hidden-work audit; T-DOC-006 | exact agreement with `17-no-hidden-work-audit.md` | A-07 |

## Release and support requirements

| ID | Pri | Atomic requirement | Trace | Verification / test ID | Pass threshold | Artifact |
|---|---|---|---|---|---|---|
| REL-001 | P0 | Produce static Linux x86-64 binary, source tar, and OCI image-layout tar from a pinned clean environment. | P-03; M-11 | clean/reproducible build; T-RELEASE-001 | complete artifacts; 3-run byte identity where declared | A-01,A-02,A-03 |
| REL-002 | P0 | Generate SHA-256 checksums for every distributed artifact and verify them in smoke tests. | P-03; M-11 | checksum test; T-RELEASE-002 | 100% artifacts covered and verified | A-11 |
| REL-003 | P0 | Include LICENSE, third-party notices, changelog, release notes, limitations, support policy, and vulnerability disclosure instructions. | P-03; M-11 | package audit; T-RELEASE-003 | all present, nonempty, accurate | A-07,A-12 |
| REL-004 | P0 | Emit machine-readable traceability and validation results mapping every P0 requirement to passing evidence. | P-01–P-04; M-08,M-11 | trace audit; T-RELEASE-004 | 100% P0 and P1 rows mapped; all core pass | A-10 |
| REL-005 | P0 | Freeze and validate the release from public behavior in a fresh pass after implementer completion. | P-01–P-04; M-10,M-11 | independent validation; T-RELEASE-005 | all gates rerun; no skipped tests/findings | A-10 |
| REL-006 | P0 | Label the product Market-release-ready only after packaged-artifact gates pass; otherwise use the most accurate allowed label. | P-01; M-11 | release audit; T-RELEASE-006 | label equals gate state | A-07,A-10 |
| REL-007 | P1 | Define support window, schema deprecation process, security response targets, and deterministic end-of-life export path without requiring a service. | P-02–P-04; M-11 | policy audit; T-RELEASE-007 | all policies present with bounded dates/versions | A-07 |

## Requirement completeness and conflict rules

- Every requirement is core to the declared release; P1 does not mean optional.
- A critical failing requirement cannot be waived by coverage, score, warning, or an owner action.
- If implementation simplification preserves the observable threshold, the trace matrix records the changed module; if it weakens a threshold or product promise, selection must be reopened.
- If a requirement is genuinely non-applicable in the final architecture, Claude Code must show why the underlying threat/behavior cannot arise and update the dossier before code freeze; it may not mark a test skipped.
