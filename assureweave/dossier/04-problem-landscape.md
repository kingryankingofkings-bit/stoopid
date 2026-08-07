# Problem landscape

**Execution date:** 2026-08-07  
**Status vocabulary:** inspected fact, derivation, inference, hypothesis, simulation target, and not established have the meanings in `03-evidence-ledger.json`. A numeric target below is prospective unless an inspected source is cited for an observed value.

## Breadth scan

The scan preceded product ideation. It retained fourteen bounded clusters from twelve materially different domains; none is called universally unsolved.

| Cluster | Domain | Bounded technology problem and observable harm | Existing alternative and remaining condition-specific gap | Evidence | Retention |
|---|---|---|---|---|---|
| PC-01 | Software development | AI-assisted repository changes may pass a functional check while introducing a security defect or invalid test oracle. | Review, unit tests, scanners, and agent benchmarks address pieces; a green aggregate is not a typed proof that all intended obligations ran. | SecureAgentBench reports a 15.2% best correct-and-secure score in its 105-task setting; Google says tests themselves require review [S-015, S-018]. A larger study found no identified CWE in 87.9% of inspected files, a material negative result against universal-harm claims [S-016]. | **Selected as P-01.** |
| PC-02 | Requirements/maintenance | Requirement, control, code, test, and documentation links can drift across separate systems, adding review and audit work. | DOORS traces artifacts, SACM represents assurance cases, and Cucumber executes scenarios; the inspected materials do not establish a total, artifact-bound, fail-closed executable path [S-044–S-046]. | Documentation/code inconsistencies and documentation debt are documented [S-057, S-058]. | **Selected as P-02.** |
| PC-03 | Supply-chain security | Build provenance can be authentic while the artifact's claimed behavior remains unproved. | SLSA/in-toto/GitHub attestations establish origin/process/integrity; in-toto can carry TestResult, but carriage/signing does not establish the oracle or total change claim [S-023–S-030]. | Canonical standards and product documentation; current compromise signal CVE-2025-30066 [S-019]. | **Selected as P-03.** |
| PC-04 | Reliability/recovery | Upgrade, interruption, backup/restore, and rollback behavior is often detached from the evidence used to release a change. | Runbooks, deployment systems, and resilience tests exist; a release gate need not bind their result to the shipped bytes. | DORA recovery metrics, Google SRE rollback lesson, AWS rollback-safety guidance [S-054–S-056]. | **Selected as P-04.** |
| PC-05 | Application security | Security verification controls are numerous and context-sensitive; evidence can be incomplete or inconsistently recorded. | ASVS and SSDF give control baselines; scanners cover detectable classes but do not compile product claims into complete evidence obligations [S-021, S-022, S-035]. | Strong need, but overlaps PC-01/03 and is treated as an obligation family rather than a fifth product promise. | Retained supporting cluster. |
| PC-06 | AI/agent security | Coding/browser agents face prompt injection and excessive authority; actions can escape intended trust boundaries. | Sandboxes, permission prompts, and containment reduce exposure; checkpointing does not undo arbitrary shell side effects [S-003–S-005, S-009, S-060–S-062]. | Strong current security signal and official RFI, but OS-level interception increases implementation risk. | Finalist basis C-02. |
| PC-07 | Data interoperability | Schema compatibility modes can accept wire-compatible changes that violate an application invariant or migration round trip. | Confluent, Protobuf, and Avro specify structural rules; application semantics remain separately asserted [S-047–S-049]. | Strong machine-testable boundary, narrower beneficiary set than selected cluster. | Finalist basis C-03. |
| PC-08 | Accessibility | Automated web checks detect only a subset of barriers, while keyboard and semantic regressions can evade ordinary visual testing. | WCAG 2.2 is normative and tools help, but W3C explicitly requires manual evaluation for some checks [S-037, S-038]; WebAIM measures detectable errors only [S-039]. | A full conformance claim is not Claude-Code-closed. A bounded semantic-interaction compiler remains possible. | Candidate C-04 only. |
| PC-09 | Knowledge integrity | Code, docs, generated examples, and configuration can contradict one another without a deterministic natural-language truth oracle. | Link checkers and LLM-generated tests find subsets; CASCADE requires probabilistic generation and confirmation [S-057]. | Full semantic consistency not machine-closed. | Candidate C-06 limited to explicit executable propositions. |
| PC-10 | Local-first/privacy | Cloud dependence and third-party content transfer can create privacy, availability, and ownership risks. | Local-first and offline designs remove some dependencies but introduce synchronization/migration complexity [S-051–S-053]. | Important design constraint; insufficient evidence here for a standalone buyer thesis. | Architecture default and C-07 basis. |
| PC-11 | Observability | Telemetry schemas and instrumentation can drift across code and collectors, impairing diagnosis. | OpenTelemetry Weaver generates/checks schema-bound telemetry [S-050], which substantially serves this gap. | Strong incumbent reduces novelty. | Rejected as primary frame. |
| PC-12 | Standards conformance/migration | Machine-readable results (SARIF, OSCAL, SPDX, attestations) remain semantically heterogeneous and versioned. | Each standard has conformance rules, but universal semantic normalization is not established [S-027, S-034, S-042, S-043]. | Relevant adapter problem; too integration-like alone. | Supporting input/output family. |
| PC-13 | Reproducibility | Deterministic build claims can fail due to uncontrolled timestamps, paths, ordering, and toolchains. | Reproducible Builds defines the outcome; Nix offers determinism diagnostics, not a guarantee for arbitrary projects [S-040, S-041]. | Machine-testable but mature tooling exists. | Supporting release obligation and C-15. |
| PC-14 | Browser/edge/offline | Offline application state and background operations can diverge from server or UI assumptions. | PWA APIs and local-first patterns help, but conflict/recovery semantics are application-specific [S-051, S-053]. | Requires a browser/UI scope and potentially human accessibility validation. | Not selected. |

## Detailed selected problem records

### P-01 — Correct-looking change without complete secure-and-valid evidence

| Field | Record |
|---|---|
| Precise statement | In repository changes reviewed with AI assistance, a passing functional result or aggregate CI status can coexist with a security defect, an invalid test, or an intended check that did not execute. This is bounded to changes whose claims can be expressed with deterministic local oracles. |
| Affected parties | User: maintainer/reviewer. Buyer: engineering or application-security leader. Operator: CI/platform engineer. Maintainer: internal tools team or vendor. Affected non-user: downstream operator receiving a defective artifact. |
| Measurable burden | Units are incorrect-and-insecure benchmark tasks; intended checks with missing/skipped/neutral outcomes; reviewer minutes spent reconstructing what ran; and escaped seeded defects. SecureAgentBench's best reported correct-and-secure result is 15.2% in its stated 105-task environment [S-015]. GitHub permits required checks with successful, skipped, or neutral status [S-063]. Population-wide cost is **not established**. |
| Workflow boundary | Begins at a declared change claim and ends at release decision for a locally buildable artifact. It excludes whether the requirement itself is commercially or socially correct. |
| Symptoms | Plausible patch; green aggregate; missing negative tests; scanner output detached from claim; test that passes without exercising the changed behavior. |
| Evidenced root causes | Evidence systems encode tool outcomes, not the complete intended claim; tests have their own validity problem [S-018]; secure and functionally correct performance diverges in the benchmark [S-015]; merge status collapses important execution states [S-063]. |
| Current alternatives | Human review, ordinary CI, branch protection, coverage, SAST, dependency scanning, agent benchmarks, and code-review checklists. |
| Why inadequate under boundary | Each is useful, but no inspected source establishes that the aggregate compiles every declared claim into an explicit oracle, preserves missing/skipped/negative evidence, and binds the result to the exact package. This is a bounded functional comparison, not a claim that every deployment is inadequate. |
| Constraints/failed approaches | Scanner-only designs miss semantic behavior; coverage is not oracle validity; model self-critique is not independent validation; a generic policy dashboard is a feature bundle. |
| Security/privacy/accessibility/interoperability | Untrusted repositories and logs must be isolated/redacted. Local execution protects source privacy. Machine-readable and plain-text output must work without a pointer or browser. Imported SARIF/in-toto results need versioned adapters. |
| Baseline | CI-only runner: accept when selected commands return success, including an aggregate fixture with a deliberately skipped subcheck. |
| Target outcome | A typed claim compiles into a total set of obligations; anything missing, stale, skipped, contradictory, or unbound is non-passing. |
| Success/failure criteria | Prospective corpus: detect 100% of critical and at least 95% of all 40 P-01 seeds; false-reject no more than 2% of valid corpus. One missed critical seed fails release. |
| Evidence strength | High for existence of the secure/correct and status-semantics gaps; medium for prevalence in the chosen buyer segment. |
| Largest uncertainty | Whether maintainers will author explicit obligations at acceptable effort. |
| Fastest decisive test | Sixteen-fixture vertical slice: compare authoring time and seeded-fault detection against CI-only status; falsify if the compiler adds no detection or takes more than 15 minutes on the included example. |

### P-02 — Traceability drift between declared intent and executable evidence

| Field | Record |
|---|---|
| Precise statement | For bounded software changes, requirement, security-control, module, test, evidence, documentation, and release-artifact references can be missing, dangling, cyclic, stale, or differently versioned, preventing a reviewer from deterministically establishing a complete path. |
| Affected parties | User: maintainer/auditor. Buyer: engineering, quality, or security leader. Operator: release engineer. Maintainer: developer-tools team. Affected non-user: customer relying on inaccurate release documentation. |
| Measurable burden | Broken-path count, stale-edge count, manual cross-system lookups, and seeded trace defects. Public sources establish tooling and inconsistency categories, but an industry-wide dollar burden is **not established** [S-044–S-046, S-057, S-058]. |
| Workflow boundary | Explicit, versioned propositions and artifacts inside one repository/release capsule; excludes free-form truth not encoded as an oracle. |
| Symptoms | Requirement with no test; test with no claim; control mapped only in a spreadsheet; changed module with old evidence; documentation example contradicting executable behavior. |
| Evidenced root causes | Separate representations use different identifiers and life cycles; assurance cases may be descriptive, executable scenarios do not necessarily bind release bytes, and document statements can drift [S-044–S-046, S-057]. |
| Current alternatives | DOORS/requirements suites, SACM/assurance cases, Cucumber specifications, spreadsheets, coverage maps, issue links, OSCAL results. |
| Why inadequate under boundary | The inspected alternatives cover substantial subsets. No matching implementation was found for compiler-enforced total paths with fail-closed evidence-state semantics and exact artifact binding. Undocumented capabilities may exist. |
| Constraints/failed approaches | Natural-language equivalence is not deterministic; auto-generated links can be confidently wrong; centralized portals increase setup and account dependence. |
| Security/privacy/accessibility/interoperability | Paths and logs may disclose secrets; IDs and schemas must be bounded; adapters must retain originals; CLI reports require stable text order and non-color mode. |
| Baseline | Link-only graph that confirms referenced IDs exist but does not execute or bind evidence. |
| Target outcome | Every critical claim has at least one complete, acyclic, version-valid path: problem → claim → requirement/control → module → obligation → evidence → exact artifact. |
| Success/failure criteria | Reject 100% of critical and at least 95% of all 40 P-02 seeded broken/stale/mis-bound paths; accept all valid canonical paths subject to the overall 2% false-rejection ceiling. |
| Evidence strength | Medium-high for fragmented representations and real inconsistencies; medium for purchasing urgency. |
| Largest uncertainty | Whether one compact IR remains usable across heterogeneous repositories without becoming a universal schema. |
| Fastest decisive test | Compile fixtures containing dangling IDs, cycles, duplicate providers, stale digests, and semantically wrong edge types; inspect deterministic diagnostics. |

### P-03 — Authentic provenance without behavior assurance

| Field | Record |
|---|---|
| Precise statement | An authentic provenance or signed evidence archive can establish artifact origin, process, and integrity without proving the change-specific functional, security, or recovery claims made about the exact artifact. |
| Affected parties | User: release/security engineer. Buyer: platform or security leader. Operator: build maintainer. Maintainer: supply-chain tools team. Affected non-user: consumer verifying an artifact offline. |
| Measurable burden | Artifact substitutions accepted; provenance predicates present without required behavioral evidence; source-tested but package-untested releases; seeded tamper cases. Incident frequency attributable solely to this gap is **not established**. |
| Workflow boundary | Build inputs, attestations, structured test results, final artifact digest, and offline verification. It does not replace identity governance or public transparency services. |
| Symptoms | Valid signature over the wrong claim; tests run on source then packaging changes bytes; SBOM exists but required behavior was never tested; verification requires a live service. |
| Evidenced root causes | SLSA provenance answers where/when/how [S-024]; GitHub attestation describes build provenance [S-029]; in-toto carries results [S-027], but the claim semantics and oracle remain outside signature validation. |
| Current alternatives | SLSA, in-toto, Evidence Pack, Witness, GitHub attestations, GUAC, SPDX SBOM, reproducible builds. |
| Why inadequate under boundary | These are essential inputs. Evidence Pack already establishes portable archive prior art [S-028]. The remaining gap is executable typed claim semantics, preservation of non-positive evidence, and a mandatory digest edge to the packaged artifact. |
| Constraints/failed approaches | Blockchain adds authority/operations without establishing behavior; signatures do not make claims true; online transparency is optional rather than core; provenance-only scoring is rejected. |
| Security/privacy/accessibility/interoperability | Offline verification avoids account/network dependence; original attestations are retained; parser limits prevent archive bombs; no secret material is packaged. |
| Baseline | Provenance-only verifier checks format, signature/digest, and subject but has no behavioral obligation graph. |
| Target outcome | Imported provenance can satisfy only provenance obligations; behavior/recovery requires corresponding executed evidence, and all evidence subjects resolve to the final artifact digest. |
| Success/failure criteria | Reject every critical seeded source-only test, artifact substitution, digest mismatch, missing subject, path traversal, duplicate manifest, and unbound-provenance case. |
| Evidence strength | High for standards' defined scope and current existence; medium for exact operational frequency. |
| Largest uncertainty | Compatibility with rapidly evolving evidence-pack/profile standards. |
| Fastest decisive test | Create one valid package, mutate package bytes after source tests, and verify deterministic failure offline while provenance-only baseline still accepts origin. |

### P-04 — Recovery claims omitted or detached from release proof

| Field | Record |
|---|---|
| Precise statement | Locally testable upgrade, interruption, backup/restore, corruption-containment, and rollback transitions may be documented but absent from or detached from the gate for the released artifact. |
| Affected parties | User/operator: release or reliability engineer. Buyer: engineering/platform leader. Maintainer: product or tools team. Affected non-user: customer exposed to longer failed-deployment recovery. |
| Measurable burden | Recovery-test coverage, failed state transitions, recovery duration within fixture, lost/corrupt records, and release decisions lacking recovery evidence. DORA defines recovery metrics but product-specific burden is **not established** [S-054]. |
| Workflow boundary | Deterministic local state machines and fixtures for installation, upgrade, interruption, backup, restore, rollback, and restart; excludes emergent production-only behavior. |
| Symptoms | Migration cannot roll back; interrupted write leaves partial state; backup passes creation but restore fails; runbook is not exercised against package. |
| Evidenced root causes | Recovery is treated as a separate operational exercise; Google documents an outage worsened by untested rollback procedures [S-055], and AWS treats rollback safety as an explicit design property [S-056]. |
| Current alternatives | Unit/integration tests, chaos testing, migration frameworks, backup tools, runbooks, deployment controllers. |
| Why inadequate under boundary | These can test recovery but do not necessarily make a fresh, typed recovery result a mandatory edge in the release's portable evidence object. |
| Constraints/failed approaches | Production chaos is not required or always safe; a local fixture cannot validate every real infrastructure interaction; manual runbook sign-off is not machine-closed. |
| Security/privacy/accessibility/interoperability | Fixtures use generated data; restoration must preserve permissions; diagnostics redact content; recovery result schema remains exportable. |
| Baseline | Documentation-only recovery checklist or test command not linked to release subject. |
| Target outcome | Recovery is an obligation type with precondition, action, expected postcondition, compensating action, time/resource bounds, and exact artifact subject. |
| Success/failure criteria | Detect all critical and at least 95% of 40 recovery seeds; normal restore produces byte-equivalent logical state; interrupted/corrupt input is quarantined without overwriting last-good state. |
| Evidence strength | High for importance and incident mechanism; medium for how often target teams omit it. |
| Largest uncertainty | Whether target projects can supply small deterministic state fixtures without excessive customization. |
| Fastest decisive test | Package a stateful example, interrupt atomic writes at enumerated fault points, inject checksum corruption, and exercise upgrade/rollback/restore obligations. |

## Three independent need-signal classes

| Signal class | Evidence | Interpretation and limit |
|---|---|---|
| Behavioral/operational | Organizations in GitHub's surveyed population experiment with AI test generation, developers report material distrust, and GitHub required-status semantics can collapse skipped/neutral with success [S-010, S-017, S-063]. | Establishes active workflow exposure; does not establish willingness to pay. |
| Incident/security-resource | CVE-2025-30066 records compromise of a widely used action; OpenSSF reports time/training barriers and prioritization of supply-chain/AI security [S-019, S-020]. | Establishes an active risk and resource signal; one incident is not a frequency estimate. |
| Standards/roadmap/compliance | SSDF 1.1, SLSA 1.2, SPDX 3.0.1, ASVS 5.0.0, and AISVS 1.0 provide current machine-relevant baselines [S-022, S-023, S-034–S-036]. | Establishes organizational attention and interoperability targets; standards do not prove product demand. |

## Disconfirmation and stopping rules

- Need is falsified for the target segment if representative repositories already maintain fresh, exact-artifact-bound, executable total traces and AssureWeave detects no additional seeded faults.
- Value is falsified if trained maintainers cannot complete the included example within 15 minutes or author a small real contract with less than 30 minutes incremental setup; these are experiment thresholds, not observed usability facts.
- Technical scope is falsified if any critical claim requires probabilistic interpretation, a live service, production access, or a human judgment oracle.
- Market evidence remains **insufficient** for TAM, SAM, SOM, ROI, price, conversion, or adoption-rate claims.
