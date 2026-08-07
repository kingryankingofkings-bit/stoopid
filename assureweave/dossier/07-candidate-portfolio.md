# Candidate portfolio

Candidates were generated only after the problem and prior-art gates. All value statements are hypotheses; all thresholds are predeclared experiments. “Closed” means implementable and objectively testable inside the capability contract, not already implemented.

## Divergence record

### Problem frames

1. **Evidence compilation:** the defect is not lack of another test, but lack of a typed representation connecting intent, execution state, and shipped subject.
2. **Reversible authority:** the defect is not only unsafe generated code, but irreversible, over-authorized tool effects without a replayable state transition.
3. **Semantic migration:** the defect is not only schema syntax, but inability to prove round trips, invariants, and recovery across versions.

### Mechanism families

| Family | Candidates | Causal structure |
|---|---|---|
| Compiler/intermediate representation | C-01, C-04 | Compile declarative claims/interactions into complete executable obligations. |
| Event sourcing/capability control | C-02 | Represent every effect before execution, constrain authority, and provide compensation/replay. |
| Bidirectional transformations | C-03, C-07 | Generate forward/backward transformations with round-trip laws. |
| State-machine/recovery compiler | C-05 | Turn lifecycle transitions and fault points into executable recovery tests. |
| Contradiction store | C-06 | Preserve explicit executable propositions and contradictory evidence rather than overwriting truth. |
| Protocol/adaptor generation | C-08 | Generate adapters together with conformance and metamorphic tests. |
| Differential/metamorphic oracle | C-09, C-16 | Derive verdicts from relations among executions or artifacts rather than one fragile expected value. |
| Taint/capability IR | C-10 | Propagate untrusted-origin labels to effect authorization. |
| Simulation/emulation | C-11 | Replace live dependency failure with deterministic protocol twins. |
| Constraint solving | C-12 | Compile environment configuration into satisfiable, explainable constraints. |
| Semantic browser trace | C-13 | Record/replay accessibility-tree states and intent rather than coordinates. |
| Provenance/reachability graph | C-14 | Bound vulnerability relevance to artifact/module/execution reachability. |
| Reproducible execution capsule | C-15 | Capture patch inputs/toolchain/commands and verify byte/output equivalence. |

Cross-domain transfers include assurance cases + compiler totality (C-01), scientific preregistration + release gates (C-01/C-09), database event sourcing + agent effects (C-02), and bidirectional lenses + schema migration (C-03). C-11 removes the assumed need for live service failure; C-01 removes the assumed need for a central evidence portal. C-01 and C-02 explicitly invent missing IR primitives. C-05 is the conservative minimum-complexity candidate; C-02 is the high-upside still-closed candidate.

## Complete candidate records

### C-01 — AssureWeave: change-evidence IR compiler

| Field | Record |
|---|---|
| Problems/frame | P-01 secure-and-valid checks; P-02 trace drift; P-03 provenance/behavior gap; P-04 detached recovery. Evidence-compilation frame. |
| Central causal bet/shared primitive | A change-scoped typed claim-to-obligation IR with exhaustive evidence states and exact final-artifact subjects can make four currently separate gaps fail closed. |
| Causal chain | Contract → canonical CEIR → typed DAG → constrained commands/oracles → content-addressed raw results → final artifact digest → portable offline-verifiable capsule. |
| Changed assumptions | Evidence is compiled, not merely uploaded; missing/skipped/stale/contradictory are first-class; provenance is one obligation type; recovery is release evidence; no server is required. |
| Modules/interfaces | Parser/canonicalizer; graph compiler; oracle/policy engine; OCI runner; evidence store; packer/verifier; diff/ablation; SARIF/in-toto/SPDX adapters; CLI/JSON/static HTML. |
| Nearest alternative/material difference | Evidence Pack + in-toto/Witness + OPA. Difference: total change claim compilation, typed non-positive states, recovery transitions, packaged-subject binding, and ablation in one IR. Packaging itself is not new [S-027, S-028, S-031, S-033]. |
| Claude Code build path/oracle | Standard-library Go 1.26.5 CLI; Docker-based fixtures; canonical JSON/hash/archive tests. Frozen 160-invalid/80-valid corpus, package tamper tests, graph invariants, and ablation have objective verdicts. |
| Data/license/compute | Generated fixtures and redistributable example code; no private data. ≤2 CPU, 2 GiB verifier, <8 GB disk, no GPU/network after setup. Apache-2.0 code hypothesis; final license owner decision. |
| Release/value | Static Linux CLI, source tar, OCI image-layout tar, examples, reports, SBOM/checksums. Hypothesis: reduces evidence reconstruction and catches omissions current gates hide. |
| Largest unknown/decisive experiment/falsifier | Unknown: authoring burden/IR sufficiency. Build 16-fixture slice. Falsify if no incremental critical detection, nondeterministic evidence, >15-minute first example, or <25-point ablation loss in three families. |
| Risks/friction/kill criteria/evidence state | Risks: untrusted command execution, false assurance, archive bombs, schema complexity; mitigated by constrained runner and strict limitations. Friction: contract authoring and CI change. Kill on any external oracle/credential, critical isolation failure, or matching prior art. Evidence state: feasibility derivation; need supported; value/novelty bounded inference. |

### C-02 — EffectFence: reversible effect IR and capability membrane

| Field | Record |
|---|---|
| Problems/frame | PC-06 overbroad agent authority; irreproducible tool effects; non-atomic/unsafe undo. Reversible-authority frame. |
| Central causal bet/shared primitive | Every agent-requested filesystem/process/network effect is first compiled to a typed capability-checked event with precondition, expected postcondition, compensation, and replay record. |
| Causal chain | Proposed effect → parse/normalize → capability decision → sandbox execution → append-only event/result → verify postcondition → compensate/replay on failure. |
| Changed assumptions | “Ask before dangerous command” becomes “represent before effect”; undo is semantic compensation, not chat checkpoint; network is denied unless endpoint/method capability is explicit. |
| Modules/interfaces | Local proxy CLI, event schema, capability evaluator, overlay workspace, process runner, optional local HTTP proxy, journal, compensation engine, replay verifier. |
| Nearest alternative/material difference | Claude sandbox/permissions/containment and checkpointing [S-003–S-005, S-009, S-061]. Difference: tool-agnostic typed reversible effect journal with objective postconditions and compensation. |
| Claude Code build path/oracle | Go local wrapper with Linux namespaces/OCI fallback; generated filesystem/process fixtures; property tests for replay, idempotency and compensation; denied capability tests. |
| Data/license/compute | Synthetic workspaces; no model/API needed. Linux/Docker; no GPU. Standard-library core. |
| Release/value | Linux CLI/local service. Hypothesis: safer autonomous coding and auditable rollback without vendor integration. |
| Largest unknown/decisive experiment/falsifier | Unknown: syscall/process coverage without privileged interposition. Test 60 categorized effects and crash points. Falsify if child processes escape mediation or compensations cannot restore declared fixtures deterministically. |
| Risks/friction/kill criteria/evidence state | High isolation risk; “rollback” cannot undo external effects; wrapper adoption friction. Kill if core needs privileged kernel hooks or claims arbitrary rollback. Evidence state: need high, mechanism inference, value hypothesis. |

### C-03 — SchemaSuture: bidirectional migration-lens compiler

| Field | Record |
|---|---|
| Problems/frame | PC-07 structural compatibility without semantic preservation; lossy migrations; unsafe rollback. Semantic-migration frame. |
| Central causal bet/shared primitive | A typed migration lens with forward/backward functions, invariants, loss declarations, and generated round-trip/metamorphic tests makes compatibility and recovery jointly testable. |
| Causal chain | Old/new schemas + invariants → lens IR → transformations → generated boundary values → round-trip/differential checks → compatibility certificate. |
| Changed assumptions | Compatibility is not only schema-registry mode; intentional loss must be declared and quarantined; rollback is generated from the same lens. |
| Modules/interfaces | JSON-schema subset parser, lens compiler, value generator, migration runtime, invariant evaluator, report/capsule, CLI. |
| Nearest alternative/material difference | Confluent compatibility, Protobuf/Avro evolution [S-047–S-049]. Difference: explicit semantic invariants and bidirectional recovery laws on generated data. |
| Claude Code build path/oracle | Go CLI, finite schema subset, seeded generators; objective round-trip/equality/invariant tests, mutation corpus. |
| Data/license/compute | Generated values only; ordinary CPU; no service. Release as static CLI/source/container. |
| Release/value | Hypothesis: prevents migration data loss and rollback failure for teams evolving event/config schemas. |
| Largest unknown/decisive experiment/falsifier | Unknown: sufficiently useful schema subset and authoring effort. Test real open schema histories plus synthetic corruptions. Falsify if domain invariants cannot be expressed or incumbent tools already provide identical laws. |
| Risks/friction/kill criteria/evidence state | False confidence outside supported types; combinatorial generation. Kill on implicit lossy conversion or unbounded generation. Evidence state: standards facts; mechanism/value inference. |

### C-04 — A11yAction: semantic interaction-contract compiler

| Field | Record |
|---|---|
| Problems/frame | Keyboard-flow regression; accessibility-tree drift; coordinate-fragile browser tests. Accessibility/interaction frame. |
| Central causal bet/shared primitive | Compile role/name/state/focus intent into browser-independent semantic state transitions and negative forbidden transitions. |
| Causal chain | Interaction contract → semantic locator graph → generated keyboard/pointer sequences → accessibility-tree assertions → differential report. |
| Changed assumptions | Test intent targets semantic roles/states, not CSS coordinates; complete WCAG conformance is explicitly out of scope. |
| Modules/interfaces | Contract parser, Playwright adapter, accessibility-tree normalizer, focus-state engine, report. |
| Nearest alternative/material difference | Browser E2E/accessibility tools; W3C says automation is incomplete [S-037, S-038]. Difference is compiler totality over declared task states, not a WCAG claim. |
| Claude Code build path/oracle | Local static fixtures, Chromium/Firefox/WebKit if available; keyboard/focus/tree assertions. |
| Data/license/compute | Generated pages; browser downloads may need initial network. Release Node/CLI or container. |
| Release/value | Hypothesis: detects semantic interaction regressions earlier. |
| Largest unknown/decisive experiment/falsifier | Browser tree normalization stability. Falsify on irreducible cross-engine nondeterminism or if manual judgment is needed for the promise. |
| Risks/friction/kill criteria/evidence state | Risk of implying conformance; explicit limitation. Kill if browsers unavailable or primary criteria need humans. Evidence: need fact, scope limited, value hypothesis. |

### C-05 — RecoverySpec: lifecycle recovery-invariant compiler

| Field | Record |
|---|---|
| Problems/frame | Untested upgrade/rollback; interrupted writes; backup without verified restore. Conservative recovery frame. |
| Central causal bet/shared primitive | A finite state-transition contract with enumerated fault points can generate recovery, idempotency, and last-good-state tests. |
| Causal chain | Lifecycle spec → state machine → fault schedule → isolated execution → invariant/postcondition verdict → recovery report. |
| Changed assumptions | Recovery becomes build input; backup is incomplete until restore equivalence passes. |
| Modules/interfaces | State-machine parser, fixture driver, fault injector, filesystem snapshotter, invariant engine, CLI. |
| Nearest alternative/material difference | Unit/chaos/migration testing and rollback guidance [S-054–S-056]. Difference: declarative exhaustive local fault schedule and release report. |
| Claude Code build path/oracle | Go CLI; deterministic example databases/files; crash-point hooks; equality/checksum assertions. |
| Data/license/compute | Synthetic fixtures, no services; static CLI/container. |
| Release/value | Hypothesis: cheaper evidence that local upgrade/recovery paths work. |
| Largest unknown/decisive experiment/falsifier | Instrumentation burden. Falsify if project cannot expose deterministic crash points or external infrastructure is load-bearing. |
| Risks/friction/kill criteria/evidence state | Local result may not transfer to production; must be bounded. Kill on production-safety claims. Evidence need high; mechanism plausible; narrower value. |

### C-06 — ContradictionStore: executable proposition ledger

| Field | Record |
|---|---|
| Problems/frame | Code/docs/config claims drift; updates overwrite conflicting evidence; reviewers lose temporal context. Knowledge-integrity frame. |
| Central causal bet/shared primitive | Store explicit executable propositions with temporal scope and preserve support/refutation events without forcing one “truth” value. |
| Causal chain | Proposition + oracle + scope → run/import evidence → append support/refute/unknown → contradiction query → bounded report. |
| Changed assumptions | Contradictions are retained; free-form natural-language truth is excluded. |
| Modules/interfaces | Proposition schema, local event store, executor, temporal query engine, static report. |
| Nearest alternative/material difference | Documentation tests/CASCADE [S-057, S-058]. Difference: deterministic propositions and contradiction preservation; no LLM judge. |
| Claude Code build path/oracle | SQLite-free append log or Go embedded files; generated doc/config fixtures; time/version tests. |
| Data/license/compute | Local generated fixtures; CLI/PWA optional. |
| Release/value | Hypothesis: makes explicit contradictions actionable. |
| Largest unknown/decisive experiment/falsifier | Too few useful claims are machine-executable. Test 30 real open-source doc examples; falsify if coverage is trivial. |
| Risks/friction/kill criteria/evidence state | Authoring burden; misuse as truth system. Kill if promise requires semantic NLP. Evidence medium; value uncertain. |

### C-07 — LocalSyncProof: proof-carrying CRDT migration

| Field | Record |
|---|---|
| Problems/frame | Offline divergence; schema upgrades across replicas; conflict recovery. Local-first migration frame. |
| Central causal bet/shared primitive | Versioned operation schema plus generated commutativity/idempotency/migration laws lets replicas carry verifiable upgrade evidence. |
| Causal chain | Operation/schema versions → law compiler → schedule generator → multi-replica simulation → convergence proof-by-test capsule. |
| Changed assumptions | Migration is tested across reordered/offline operations, not only a single database. |
| Modules/interfaces | Operation IR, schedule generator, simulator, migration adapters, invariant evaluator. |
| Nearest alternative/material difference | Local-first/CRDT designs [S-051]; difference is generated migration-law evidence shipped with schema version. |
| Claude Code build path/oracle | Go deterministic simulator/property tests; no network. |
| Data/license/compute | Synthetic replicas; local CLI/library. |
| Release/value | Hypothesis: safer upgrades for local-first app developers. |
| Largest unknown/decisive experiment/falsifier | Generality beyond supported CRDTs. Falsify on state explosion or no adopter need signal. |
| Risks/friction/kill criteria/evidence state | False proof outside bounded schedule/type set. Kill if “all interleavings” cannot be honestly bounded. Evidence low-medium. |

### C-08 — AdapterForge: conformance-carrying adapter generator

| Field | Record |
|---|---|
| Problems/frame | Structured assurance formats drift; hand-written adapters silently drop fields; version upgrades break interoperability. Protocol-conformance frame. |
| Central causal bet/shared primitive | Generate adapter code and a mandatory conformance/metamorphic suite from a mapping specification, with explicit loss declarations. |
| Causal chain | Source/target schemas + mapping → adapter IR → code + inverse/round-trip tests → loss report → versioned package. |
| Changed assumptions | An adapter is inseparable from executable evidence of preserved and intentionally lost semantics. |
| Modules/interfaces | Schema importers, mapping DSL, code generator, fixture generator, conformance runner. |
| Nearest alternative/material difference | Ordinary codegen/schema registries [S-047–S-049]. Difference: loss-aware cross-standard evidence, but adjacent codegen may exist. |
| Claude Code build path/oracle | Start with SARIF↔CEIR/in-toto↔CEIR; golden, round-trip, differential tests. |
| Data/license/compute | Public standard schemas/examples under recorded terms; no service. |
| Release/value | Hypothesis: reduces adapter maintenance. |
| Largest unknown/decisive experiment/falsifier | Semantic mismatch cannot be represented compactly. Kill if hand code is simpler for all target mappings. |
| Risks/friction/kill criteria/evidence state | Incorrect generated mapping; license compatibility. Evidence medium; novelty weak. |

### C-09 — OracleMesh: metamorphic verification-plan compiler

| Field | Record |
|---|---|
| Problems/frame | Weak tests without expected outputs; model-generated solutions; single-oracle blind spots. Verification-oracle frame. |
| Central causal bet/shared primitive | Compile declared metamorphic and differential relations into a graph of executions whose inconsistencies expose faults without a single gold output. |
| Causal chain | Relations + generators → execution graph → transformations → cross-run predicates → minimal counterexample. |
| Changed assumptions | Correctness evidence can be relational, but only for explicitly declared invariants. |
| Modules/interfaces | Relation DSL, generator, runner, shrinker, differential adapter, report. |
| Nearest alternative/material difference | Property/metamorphic testing frameworks and benchmarks [S-059, S-070]. Difference would be release-oriented multi-oracle graph; novelty crowded. |
| Claude Code build path/oracle | Go library/CLI; deterministic reference implementations and mutants. |
| Data/license/compute | Generated values; CPU-bounded. |
| Release/value | Hypothesis: improves tests for programs with expensive expected outputs. |
| Largest unknown/decisive experiment/falsifier | Equivalent libraries/prior art likely. Patent/repository search and mutant study. |
| Risks/friction/kill criteria/evidence state | Invalid relations create false confidence. Kill if novelty collapses to ordinary property testing. Evidence medium; likely rejection. |

### C-10 — PromptBoundary: taint-and-capability compiler for agent tools

| Field | Record |
|---|---|
| Problems/frame | Prompt injection, confused deputy, untrusted web/repository content causing privileged tool actions. Agent-security frame. |
| Central causal bet/shared primitive | Propagate origin/sensitivity taint through tool inputs and require explicit declassification/capability before an effect. |
| Causal chain | Content origin → taint labels → tool-call dataflow → policy compile → allow/deny/quarantine → audit record. |
| Changed assumptions | Text is data with provenance, not authority; model intent cannot erase taint. |
| Modules/interfaces | Label schema, tool gateway, policy engine, sanitizer contracts, test harness. |
| Nearest alternative/material difference | Anthropic containment/prompt-injection defenses and sandbox permissions [S-060, S-061]. Difference: portable typed dataflow policy, but production model integration is optional. |
| Claude Code build path/oracle | Local fake agent/tool protocol; generated attack fixtures; deterministic allow/deny tests. |
| Data/license/compute | Synthetic prompts; no model; local service/CLI. |
| Release/value | Hypothesis: vendor-neutral guardrail for agent frameworks. |
| Largest unknown/decisive experiment/falsifier | Semantic taint propagation through generated strings may require model interpretation. Falsify if policies are trivially bypassed. |
| Risks/friction/kill criteria/evidence state | High-impact false negatives; integration friction. Kill if claimed general prompt-injection prevention. Evidence need high, closure bounded only. |

### C-11 — DependencyTwin: deterministic outage-contract emulator

| Field | Record |
|---|---|
| Problems/frame | External-service outage tests need credentials/live faults; degraded/retry behavior is under-tested; mocks are behaviorally weak. Emulation frame. |
| Central causal bet/shared primitive | A versioned protocol trace/state machine can emulate failures, timing, rate limits, corruption, and recovery deterministically. |
| Causal chain | Open protocol/recorded redacted contract → state machine → local endpoint → scripted faults → client invariant verdict. |
| Changed assumptions | Core degraded-mode validation needs no live vendor or failure injection authority. |
| Modules/interfaces | HTTP/gRPC subset compiler, state machine, virtual clock, fault scheduler, contract tests. |
| Nearest alternative/material difference | Service virtualization/toxiproxy-style tools. Difference: contract-compiled semantic outage schedules; crowded space. |
| Claude Code build path/oracle | Local loopback server/container, generated clients, deterministic virtual time. |
| Data/license/compute | Public schemas/synthetic traces; local service. |
| Release/value | Hypothesis: cheaper repeatable resilience tests. |
| Largest unknown/decisive experiment/falsifier | Prior art saturation and fidelity. Kill if useful APIs require proprietary undistributable behavior. |
| Risks/friction/kill criteria/evidence state | Emulator mismatch; never claim vendor equivalence until live contract test. Evidence medium. |

### C-12 — ConfigProof: cross-environment configuration constraint compiler

| Field | Record |
|---|---|
| Problems/frame | Invalid cross-field configuration; undocumented environment differences; secret leakage; upgrade drift. Constraint frame. |
| Central causal bet/shared primitive | Compile config schemas, relational constraints, environment overlays, and redaction rules into validators and minimal unsat explanations. |
| Causal chain | Schema + constraints + overlays → solver/finite evaluator → valid config/redacted diagnostic → migration tests. |
| Changed assumptions | Configuration validity is relational and lifecycle-aware, not only per-field types. |
| Modules/interfaces | JSON schema subset, constraint evaluator, overlay engine, secret taint, migration/report CLI. |
| Nearest alternative/material difference | JSON Schema/CUE/Dhall/config validators; likely strong incumbents. Difference would be lifecycle evidence capsule. |
| Claude Code build path/oracle | Bounded custom evaluator or pinned solver; generated config space. |
| Data/license/compute | Synthetic configs; local CLI. |
| Release/value | Hypothesis: prevents configuration incidents. |
| Largest unknown/decisive experiment/falsifier | Existing CUE-like tools may dominate. Kill if material difference is only reporting. |
| Risks/friction/kill criteria/evidence state | Secret exposure in diagnostics; solver complexity. Evidence medium, novelty weak. |

### C-13 — BrowserStateCapsule: semantic workflow replay

| Field | Record |
|---|---|
| Problems/frame | Coordinate-selectors break; offline/browser states are hard to reproduce; accessibility regressions lack portable traces. Semantic-trace frame. |
| Central causal bet/shared primitive | Capture intent, accessibility-tree state, network fixtures, and local storage deltas as a replayable semantic capsule. |
| Causal chain | Intent/action → semantic locator → state snapshot/delta → deterministic offline replay → invariant diff. |
| Changed assumptions | A browser test is a portable state transition rather than a script tied to DOM coordinates. |
| Modules/interfaces | Browser extension/Playwright, semantic trace format, storage/network recorder, replayer. |
| Nearest alternative/material difference | Playwright traces and browser recording; likely close. |
| Claude Code build path/oracle | Static PWA fixtures; local browsers; replay equality. |
| Data/license/compute | Generated pages; browser binaries; no live service. |
| Release/value | Hypothesis: portable bug reproduction and regression tests. |
| Largest unknown/decisive experiment/falsifier | Browser nondeterminism and prior art. Kill if visual/human interpretation becomes core. |
| Risks/friction/kill criteria/evidence state | Trace may capture secrets; mandatory redaction. Evidence medium-low. |

### C-14 — SBOMImpact: artifact-bound vulnerability reachability graph

| Field | Record |
|---|---|
| Problems/frame | Long vulnerability lists lack code/artifact reachability; false positives consume effort; package subject may differ from scan subject. Reachability frame. |
| Central causal bet/shared primitive | Join SBOM components, build subjects, static call/import graph, package contents, and executed tests into bounded evidence of relevance/non-relevance. |
| Causal chain | Artifact + SBOM + advisory snapshot → reachability graph → conservative query → affected/unknown/not-observed report. |
| Changed assumptions | “Not observed reachable” is not “not vulnerable”; unknown is preserved. |
| Modules/interfaces | SPDX importer, package extractor, language-specific analyzer, advisory fixture, graph query/report. |
| Nearest alternative/material difference | Dependency review/GUAC/reachability scanners [S-032, S-064]. Crowded commercial/open-source field. |
| Claude Code build path/oracle | One language only; seeded vulnerable dependency fixtures. |
| Data/license/compute | Frozen public advisory fixtures; no live registry. |
| Release/value | Hypothesis: prioritizes remediation. |
| Largest unknown/decisive experiment/falsifier | Sound reachability across reflection/dynamic loading. Kill if “not affected” cannot be safely bounded. |
| Risks/friction/kill criteria/evidence state | Dangerous false negatives; report unknown conservatively. Evidence need high, closure limited. |

### C-15 — ReproPatch: deterministic patch execution capsule

| Field | Record |
|---|---|
| Problems/frame | AI patch cannot be reproduced; environment assumptions hidden; source and result provenance drift. Reproducibility frame. |
| Central causal bet/shared primitive | Normalize patch, base digest, toolchain, command graph, fixtures, and expected output digests into a replay capsule. |
| Causal chain | Base + patch + environment lock → isolated replay → output comparison → deterministic capsule. |
| Changed assumptions | A patch handoff includes executable reconstruction, not prose commands. |
| Modules/interfaces | Git-free patch format, environment lock, OCI runner, digest comparator, packer. |
| Nearest alternative/material difference | Reproducible builds/Nix and dev containers [S-040, S-041]. Difference is patch-scoped, but likely incremental. |
| Claude Code build path/oracle | Go CLI, OCI fixtures, repeat clean runs. |
| Data/license/compute | Generated repos; local Docker. |
| Release/value | Hypothesis: auditable agent handoffs. |
| Largest unknown/decisive experiment/falsifier | Existing tools cover enough. Kill if novelty is packaging metadata. |
| Risks/friction/kill criteria/evidence state | Executes untrusted build; isolation essential. Evidence medium, novelty low-medium. |

### C-16 — ReleaseDiff: source-to-package behavior delta verifier

| Field | Record |
|---|---|
| Problems/frame | Tests run on source but packaging changes imports/assets/config; release smoke differs; artifact substitution. Differential-artifact frame. |
| Central causal bet/shared primitive | Run the same semantic probes against source mode and unpacked packaged artifact, then require declared equivalence relations. |
| Causal chain | Probe contract → source execution + package execution → normalized observations → differential verdict → bound report. |
| Changed assumptions | Source-tree tests cannot stand in for package behavior without an explicit relation. |
| Modules/interfaces | Probe DSL, two runners, observation normalizer, diff engine, package adapters. |
| Nearest alternative/material difference | Package smoke/E2E and reproducible-build checks. Difference is systematic semantic differential, but narrow. |
| Claude Code build path/oracle | Go CLI; seeded Python/Go/static-site packages; exact/relational comparisons. |
| Data/license/compute | Generated fixtures; Docker. |
| Release/value | Hypothesis: catches packaging-only regressions. |
| Largest unknown/decisive experiment/falsifier | Limited problem breadth. Kill if ordinary packaged tests catch same corpus with less setup. |
| Risks/friction/kill criteria/evidence state | Environment normalization can hide real differences. Evidence medium, value bounded. |

## Portfolio anti-fixation audit

| Rule | Result |
|---|---|
| At least 16 materially distinct candidates | Pass: C-01 through C-16. |
| Three problem frames | Pass: evidence compilation, reversible authority, semantic migration. |
| Eight causal mechanism families | Pass: thirteen families recorded above. |
| Two candidates per promising family | Compiler (C-01/C-04), bidirectional transformation (C-03/C-07), differential/metamorphic (C-09/C-16); remaining families were kept only where causally distinct. |
| Two cross-domain transfers | Pass; four documented. |
| Two candidates remove an assumed step | C-01 removes central portal; C-11 removes live dependency. |
| Two missing software primitives | C-01 CEIR; C-02 reversible effect IR. |
| Conservative and high-upside | C-05 and C-02, respectively. |
| No dashboard/chatbot/generic agent-wrapper fixation | Pass. No candidate depends on a chatbot; no dashboard is a central mechanism. |
| Mechanism diversity among finalists | Pass: compiler/evidence IR, event-sourced capability membrane, bidirectional lens. |
| Cheap falsifier | Pass for every record. |

## Portfolio elimination summary

| Disposition | Candidates | Reason |
|---|---|---|
| Finalists | C-01, C-02, C-03 | Passed all design-level vetoes; distinct mechanisms; deterministic core. |
| Strong but narrower | C-05, C-16 | Closed and testable, but less three-problem leverage or readily subsumed by C-01 obligations. |
| Prior-art/commodity pressure | C-08, C-09, C-11, C-12, C-13, C-14, C-15 | Material incumbent overlap or difference collapses toward codegen, reporting, testing, or packaging. |
| Closure/claim risk | C-04, C-06, C-07, C-10 | Full promise risks human accessibility judgment, semantic NLP, schedule explosion, or general prompt-injection claims. |

C-02 is preserved until C-01 passes its artifact-binding integration and ablation gates.
