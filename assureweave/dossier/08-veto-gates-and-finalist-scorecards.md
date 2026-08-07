# Veto gates and finalist scorecards

## Veto order

Scientific validity, safety/authority, decisive testability, and core-resource feasibility were evaluated before scoring. “Pass” here is a design-contract result: implementation can still falsify it. A conditional item would count as failure; no unresolved condition is used to make a finalist pass.

### Gate results

| Gate | C-01 AssureWeave | C-02 EffectFence | C-03 SchemaSuture |
|---|---|---|---|
| **A — Need** | **Pass.** P-01–P-04 are separate, bounded, current, and supported by benchmark/status, trace/inconsistency, provenance-scope, and recovery sources [S-015, S-018, S-024, S-044–S-046, S-054–S-056, S-063]. Alternatives/no-action are explicit. | **Pass.** Agent prompt injection, containment, permission, and non-undoable shell-effect boundaries are current and documented [S-003–S-005, S-009, S-060–S-062]. | **Pass.** Structural compatibility, semantic preservation, and rollback are distinct bounded problems in schema evolution [S-047–S-049, S-056]. No universal incidence claim is used. |
| **B — Multi-problem leverage** | **Pass.** One CEIR compile/evidence/bind primitive serves all four; preregistered ablation must lose ≥25 points in three families. | **Pass.** One typed effect event provides authority check, reproducibility, and compensation; removing the event layer breaks all three. | **Pass.** One bidirectional lens supplies compatibility, semantic invariant, and rollback laws; removing inverse/laws breaks all three. |
| **C — Bounded novelty** | **Pass.** Full prior-art map includes standards, products, repositories, papers, and patents. Five-part difference survived; claim is explicitly bounded and uncertain. | **Pass.** Current Claude containment/permissions/checkpointing were challenged; tool-agnostic pre-effect typed compensation journal remains a bounded difference. Patent search is less deep than C-01, lowering score but not creating a known match. | **Pass.** Registry structural modes were challenged; explicit bidirectional semantic/loss laws plus generated rollback evidence survive within the selected schema subset. Lens literature likely narrows novelty, disclosed as uncertainty. |
| **D — Claude-Code closure** | **Pass.** Standard-library Go, generated fixtures, local Docker, no model/account/key/network after setup, deterministic oracles, static artifacts. Full ownership matrix in `16-claude-code-closure-proof.md`. | **Pass.** Bounded to filesystem/process effects inside an OCI runner; arbitrary host/kernel or external-service rollback is excluded. Synthetic effects have objective oracles. | **Pass.** Finite JSON-like schema subset, generated values, deterministic round-trip/invariant oracles; no live registry. |
| **E — Decisive testability** | **Pass.** Frozen invalid/valid corpus, three baselines, exact thresholds, normal/edge/adversarial/degraded/recovery/package cases, and ablation. | **Pass.** Capability deny/allow matrix, crash-point replay, idempotency, escape attempts, and state equality provide hard endpoints. | **Pass.** Forward/backward laws, declared loss, boundary generation, mutation seeds, and state equivalence are objectively adjudicable. |
| **F — Security/safety/privacy/legality/misuse** | **Pass.** Local/no telemetry, strict parsers, constrained OCI runner, redaction, archive limits, provenance/license scans; no regulated judgment. Residual untrusted-code risk is explicit. | **Pass.** Core is intentionally restricted to isolated local fixtures, not arbitrary host/network effects; least privilege and compensation limits are explicit. | **Pass.** Data is generated/local, conversions fail on undeclared loss, resource bounds and schema validation apply; no regulated domain assertion. |
| **G — Value/adoption** | **Pass.** Named engineering/security buyer, three need-signal classes, <15-minute example, local trial, no coordination/network effect. Price/WTP remain hypotheses. | **Pass.** Developer-platform/security buyer has a plausible reason to constrain autonomous tools; local wrapper demonstrates value without vendor adoption. | **Pass.** Platform/data team can test an existing migration locally; no network effect and quick included example. |
| **H — Release immediacy** | **Pass.** Static CLI/source/OCI-layout, docs, examples, install/update/backup/restore/rollback/uninstall, SBOM/checksums all inside repository/build. | **Pass.** Linux local wrapper/container package is complete within its bounded effect types; no model integration is needed for core demo. | **Pass.** Static CLI/library/container with generated fixtures and no registry account. |
| **I — Minimum sufficient complexity** | **Pass.** Simpler CI-only, link-only, provenance-only, and recovery-only forms are explicit ablations and miss multiple critical seeds; no server/database/UI/model. | **Pass.** A prompt/permission rule alone cannot give postconditions, replay, or compensation; network interposition is optional and excluded from initial promise. | **Pass.** Forward-only migration cannot prove round-trip/rollback; bounded lens compiler is the smallest shared mechanism. |

### Gate-specific exclusions that make the passes honest

- C-01 does not prove undeclared correctness, accessibility conformance, legal compliance, production resilience, or signature truthfulness.
- C-02 does not intercept arbitrary host syscalls, reverse remote effects, or claim perfect prompt-injection prevention.
- C-03 does not infer business semantics, support every schema language, or prove every value outside its bounded generator/invariant set.
- All three must be labeled **Blocked** if implementation reveals a critical human oracle, proprietary service, unavailable permission, or resource need.

## Scoring method

Scores are ordinal from 0 (fatal/unsupported) to 5 (strong within scope). The total is secondary and cannot override a gate. Every row records evidence state (F=fact/derivation from inspected sources, I=inference, H=hypothesis), confidence, largest uncertainty, strongest alternative, and next validating action.

### C-01 AssureWeave — 52/60

| # | Dimension | Score | Evidence and state | Confidence | Largest uncertainty | Best-alternative comparison | Next validating action |
|---|---|---:|---|---|---|---|---|
| 1 | Severity/unmet need | 5 | Secure/correct benchmark gap, skipped-status semantics, provenance scope, recovery evidence [S-015, S-024, S-054–S-056, S-063] (F). | High for existence; medium for prevalence | Target-team frequency. | CI + SLSA + manual review covers pieces. | Measure seeded and real change omissions in 10 public repos. |
| 2 | Beneficiary breadth | 4 | Maintainer, release, platform, AppSec, downstream verifier share the outcome (I). | Medium | Whether one IR fits all. | Evidence portals serve larger enterprises but need services. | Test contract portability across Go, Node, Python fixtures. |
| 3 | Measurable value | 4 | Detection/time-to-evidence endpoints are objective; commercial ROI not established (I/H). | Medium | Authoring cost. | No-action has zero setup but hidden omissions. | Timed comparison against CI-only and link-only baselines. |
| 4 | Plausibility/causal completeness | 5 | All edges use ordinary compiler, DAG, process, hash, and archive mechanisms (derivation). | High | Integration semantics. | Assembling tools manually is possible but lacks totality. | Implement 16-fixture vertical slice. |
| 5 | Evidence maturity/testability | 5 | Standards and benchmark sources plus 240-fixture preregistration (F + simulation target). | High | External validity. | Provenance tools mature; combined endpoint new. | Freeze corpus and mutation operators before code. |
| 6 | Bounded novelty | 4 | No match found for five-part mechanism; Evidence Pack and patents constrain claim (I). | Medium | Unindexed/private/later art. | Evidence Pack is closest container. | Repeat semantic/patent/repository search at freeze. |
| 7 | Cost/resource attainability | 5 | Standard-library Go, generated data, local Docker, no GPU/account (derivation from S-007, S-069, S-073). | High | OCI differences. | SaaS portal has higher operational burden. | Build in clean declared environment. |
| 8 | Deployability/reliability/maintenance | 5 | Static CLI, atomic local store, deterministic archive, no daemon/database (design derivation). | Medium-high | Cross-engine container behavior. | Existing CI plugins integrate more easily. | Docker version matrix and interruption tests. |
| 9 | Scale/performance | 4 | DAG/hash/process workload is bounded; budgets preregistered (simulation target). | Medium | Large monorepo graph size. | Central platforms scale horizontally. | Benchmark 10,000-node compile and 1,000 obligations. |
| 10 | Security/privacy/legality/externalities | 4 | Local/no telemetry, least privilege, strict import, standards scans; untrusted execution remains (derivation). | Medium-high | Container escape/dependency CVEs. | Hosted sandbox may have stronger isolation but transfers source. | Threat tests, rootless engine matrix, second audit. |
| 11 | Adoption/accessibility/interoperability | 4 | Local example, JSON/CLI, SARIF/in-toto/SPDX, text/static HTML (I). | Medium | Contract authoring and Evidence Pack evolution. | CI-native tools have lower switching friction. | User-independent timed script and adapter conformance. |
| 12 | Sustainability/timing/advantage | 3 | Standards/AI-assurance timing is current; pricing/WTP/durability not established (H). | Low-medium | Incumbents can add semantics. | Existing vendors have channels. | Owner-run discovery/pricing study after technical gate. |

### C-02 EffectFence — 49/60

| # | Dimension | Score | Evidence and state | Confidence | Largest uncertainty | Best-alternative comparison | Next validating action |
|---|---|---:|---|---|---|---|---|
| 1 | Severity/unmet need | 5 | Prompt injection, containment, permissions, agent-security RFI are current [S-003–S-005, S-060–S-062] (F). | High | Incident frequency in coding agents. | Vendor sandboxes are strong but surface-specific. | Construct authority/escape corpus. |
| 2 | Beneficiary breadth | 4 | Agent developers, platform/security teams, local-tool users (I). | Medium | Vendor-specific architectures. | Built-in vendor controls have installed base. | Map three open tool protocols. |
| 3 | Measurable value | 4 | Denied unsafe effects/restored state are objective; economic value not established (I/H). | Medium | Compensation coverage. | Permission prompts prevent some effects with less machinery. | Compare denied/contained/recovered seeds. |
| 4 | Plausibility/causal completeness | 4 | Event sourcing/capabilities are mature transfers; subprocess mediation is difficult (derivation). | Medium | Escape-free coverage. | Container-only isolation is simpler. | Fault/escape vertical slice. |
| 5 | Evidence maturity/testability | 5 | Deterministic state/effect corpus and model-free harness (simulation target). | High | Real integration transfer. | Vendor red teams may be richer but private. | Freeze 60-effect test matrix. |
| 6 | Bounded novelty | 4 | Typed reversible pre-effect IR not found in inspected vendor controls (I). | Low-medium | OS/security prior art breadth. | Sandboxes/checkpointing are close functional substitutes. | Dedicated patent/kernel/tool-wrapper search. |
| 7 | Cost/resource attainability | 4 | Go/Linux/container implementation, no GPU/service (derivation). | Medium | Namespace privileges. | Simple wrapper cheaper; weaker guarantees. | Run rootless Docker/Podman capability probe. |
| 8 | Deployability/reliability/maintenance | 3 | Linux wrapper is packageable; OS/process surface expands maintenance (I). | Medium | Portability/version drift. | Vendor-native containment maintains its own stack. | Support one explicit runtime only. |
| 9 | Scale/performance | 4 | Append log/policy checks should be small; interposition overhead unknown (H). | Low-medium | High process volume. | Native sandbox likely faster. | 10,000-effect benchmark. |
| 10 | Security/privacy/legality/externalities | 4 | Local and least-privilege, but a bypass is high-impact (I). | Medium | Sandbox escape and misleading rollback. | Mature vendor sandbox has security team. | Independent escape/fuzz/security pass. |
| 11 | Adoption/accessibility/interoperability | 4 | Tool-agnostic JSON protocol/local wrapper; process integration friction (I). | Medium | Agent protocol fragmentation. | Built-in controls require no wrapper. | Adapter prototypes for two local agents. |
| 12 | Sustainability/timing/advantage | 4 | Agent-security attention is current [S-062]; WTP and durable differentiation unestablished (F/H). | Medium-low | Platform vendors absorb feature. | Vendor controls have channel advantage. | Reassess after capability prototype. |

### C-03 SchemaSuture — 50/60

| # | Dimension | Score | Evidence and state | Confidence | Largest uncertainty | Best-alternative comparison | Next validating action |
|---|---|---:|---|---|---|---|---|
| 1 | Severity/unmet need | 4 | Standards define compatibility/evolution limits and rollback matters [S-047–S-049, S-056] (F/derivation). | Medium | Frequency of semantic loss. | Schema registries solve much structural risk. | Mine open schema migrations for invariant failures. |
| 2 | Beneficiary breadth | 3 | Event/API/config schema teams; narrower than general releases (I). | High | Applicability by schema style. | General migration tools serve same users. | Validate two formats only. |
| 3 | Measurable value | 4 | Round-trip loss/invariant failures objective; economic value unestablished (I/H). | High for endpoint | Authoring cost. | Registry compatibility is near-zero extra work. | Timed lens vs manual migration comparison. |
| 4 | Plausibility/causal completeness | 5 | Lenses, generators, finite schemas and equality oracles form complete bounded chain (derivation). | High | Domain invariants. | Hand-written dual migrations can be equivalent. | Implement subset compiler and mutant corpus. |
| 5 | Evidence maturity/testability | 5 | Mature schema specs and property laws; deterministic generated corpus (F/simulation target). | High | External validity of generated values. | Existing property-test libraries mature. | Add real open-schema histories. |
| 6 | Bounded novelty | 3 | Exact packaged certificate may differ, but bidirectional transformations are a crowded conceptual area (I). | Low-medium | Scholarly/patent prior art. | Lens libraries likely close. | Dedicated academic/patent search. |
| 7 | Cost/resource attainability | 5 | Pure local CLI/generated data, no containers necessarily (derivation). | High | Generator completeness. | Registry service adds operations. | Clean Go build and fuzz. |
| 8 | Deployability/reliability/maintenance | 5 | Static CLI/library, finite formats, no service (design). | High | Format evolution. | Existing ecosystem plugins integrate better. | Versioned conformance suite. |
| 9 | Scale/performance | 4 | Finite generation can be bounded; combinatorics unknown (H). | Medium | Nested unions/constraints. | Registry checks are faster/shallow. | Budgeted generator benchmark. |
| 10 | Security/privacy/legality/externalities | 5 | Generated/local data, fail on undeclared loss, small attack surface (design). | High | Resource-exhaustion parsers. | Similar to local schema tools. | Fuzz/oversize tests. |
| 11 | Adoption/accessibility/interoperability | 4 | CLI/library and common schema subsets; DSL friction (I). | Medium | Teams resist authoring invariants. | Registry modes already embedded. | Auto-bootstrap explicit draft invariants. |
| 12 | Sustainability/timing/advantage | 3 | Schema evolution is durable, but timing, willingness to pay, and defensibility are hypotheses (H). | Low-medium | Incumbent absorption. | Registry plus manual migration. | Buyer/maintainer discovery after the technical experiment. |

## Score arithmetic and sensitivity

| Finalist | Dimensions 1–12 | Total | Sensitivity |
|---|---|---:|---|
| C-01 | 5,4,4,5,5,4,5,5,4,4,4,3 | **52** | Falls to 48 if authoring/adoption and novelty each lose two points; still wins on closure and cross-problem leverage unless artifact binding fails. |
| C-02 | 5,4,4,4,5,4,4,3,4,4,4,4 | **49** | Could overtake if a rootless prototype proves mediation/compensation and C-01 authoring fails; a single isolation escape can veto it. |
| C-03 | 4,3,4,5,5,3,5,5,4,5,4,3 | **50** | Its narrower beneficiary set and weaker bounded novelty keep it behind C-01 despite a higher total than C-02. |

No average conceals a veto or a weaker closure path.

## Reassessment trigger

The full specialist/problem registry and all candidates must be reassessed at: prior-art refresh, vertical-slice result, architecture change, threat-model change, release-candidate freeze, or discovery of a new external dependency. The strongest runner-up remains C-02 until C-01 passes package binding, fail-closed evidence, and ablation.
