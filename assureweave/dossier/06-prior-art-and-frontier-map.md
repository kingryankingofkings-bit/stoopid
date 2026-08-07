# Prior art and frontier map

## Search boundary

**Executed:** 2026-08-07. **Language/publication boundary:** publicly reachable English-language standards, official product/project documentation, public repositories, papers, and patent records surfaced by web search and Google Patents. **Jurisdiction boundary for patent inspection:** United States publication/grant records and displayed family data. **No legal-opinion boundary:** claims were read for functional comparison only; claim construction, validity, enforceability, patentability, and freedom to operate are **not established**.

Query families included combinations of: `software evidence pack`, `executable assurance evidence`, `claim evidence compiler`, `proof carrying code`, `requirements traceability test artifact`, `release evidence graph`, `negative evidence skipped tests`, `artifact attestation test result`, `recovery evidence release`, `SDLC traceability patent`, `software provenance policy attestation patent`, assignee/forward/backward citation terms shown by relevant records, and terminology transfers from assurance cases, scientific preregistration, compilers/IRs, event sourcing, and proof-carrying code. Search results were challenged with `limitation`, `failure`, `negative result`, `incident`, `exploit`, `discontinued`, `benchmark`, `workaround`, `migration`, and `correction` variants.

The search is bounded and non-exhaustive: private products, unpublished applications, non-English material, undocumented features, and records not indexed by the searched services may exist.

## Close functional matches

| Match | Exact outcome/mechanism found | Environment/authority/dependency | Material overlap | Missing relative to selected five-part mechanism | Evidence maturity |
|---|---|---|---|---|---|
| Evidence Pack v1.0 | Portable ZIP-based evidence pack with manifest, integrity and attestation; profiles are reserved for semantic extensions. | Draft public specification; verifier ecosystem not assumed. | Portable/offline evidence container and signatures. | Inspected base text did not define executable commands, negative evidence, recovery transitions, or a claim-to-obligation compiler; profile fields are non-semantic at base conformance [S-028]. | Draft specification; strongest novelty constraint. |
| SLSA v1.2 | Provenance describing where, when and how an artifact was produced; build levels and threat model. | Final approved spec; build platform/attestation producer. | Artifact subject, provenance, build integrity. | Does not itself compile change claims or prove behavior/recovery [S-023–S-025]. | Mature standard. |
| in-toto attestations/TestResult | Common attestation framework and structured test-result predicate. | Attestation producers/verifiers and predicate types. | Structured test result can be carried with a subject [S-026, S-027]. | Predicate carriage does not establish completeness, oracle validity, non-positive-state lattice, recovery model, or cross-problem ablation. | Mature project/spec family. |
| GitHub artifact attestations | Signed provenance and offline verification procedure. | GitHub Actions/CLI for production; an account is ordinarily needed to produce platform attestations. | Provenance, subject, offline verification [S-029, S-030]. | Optional platform boundary; no total typed obligation graph. |
| Witness | Policy-driven software supply-chain attestation collection using in-toto. | Open-source CLI; policy/attestors configured by user. | Local evidence collection, attestation, policy. | Public documentation inspected did not establish CEIR's total claim path, recovery transition, and ablation combination [S-031]. |
| GUAC | Graph of software supply-chain metadata for querying and policy. | Services/database/deployment depending on configuration. | Provenance graph and relationship queries. | Metadata aggregation rather than a change-scoped executable obligation compiler; more infrastructure [S-032]. |
| OPA | Declarative policy engine over structured data. | Open-source engine/policies. | Could implement pass/fail policy on results. | Policy evaluation does not create evidence, bind every claim edge, or define recovery semantics [S-033]. |
| SPDX 3.0.1 | SBOM and supply-chain data model. | Standard/tooling. | Dependency provenance and licensing evidence. | Not behavioral/recovery assurance and not an execution compiler [S-034]. |
| OSCAL assessment results | Machine-readable assessment findings/results and observations. | NIST models/tooling. | Control/evidence representation. | Assessment representation, not deterministic command execution and artifact-bound completeness [S-042]. |
| SARIF 2.1.0 | Standard static-analysis result exchange. | Analyzer/report consumers. | Findings, locations, tool metadata. | One evidence input type; no claim totality or final release decision [S-043]. |
| SACM 2.3 | Structured claims, argumentation, evidence and terminology for assurance cases. | Modeling tools and authored cases. | Claim/evidence graph. | Public specification does not itself execute project commands or bind all evidence to packaged bytes [S-044]. |
| IBM DOORS family | Requirements lifecycle management and traceability. | Commercial account/product deployment. | Requirement link management and change impact. | Account/proprietary dependency; no inspected claim of local executable evidence capsule and fail-closed state semantics [S-045]. |
| Cucumber | Executable examples connecting plain-language scenarios to code. | Language runtime/test framework. | Executable specification and observable behavior. | Scenario execution does not provide full security/provenance/recovery trace or artifact binding [S-046]. |
| Protected branches/status checks | Merge gate on named status checks. | GitHub repository/account. | Current release gate integration. | Successful, skipped, or neutral can satisfy required status, so aggregate status can lose execution meaning [S-063]. |
| Reproducible Builds/Nix diff hook | Defines/verifies byte-identical builds; diagnoses nondeterminism. | Controlled build inputs and tooling. | Exact bytes and repeat builds. | Reproducibility does not prove declared behavior and must be demonstrated, not inferred [S-040, S-041]. |
| Proof-carrying/safe code | Code format carries proof/certification checked before execution. | Proof system/compiler/safety policy. | Transferable “artifact plus machine-checkable evidence” mechanism. | Typically safety-policy proof, not change-scoped multi-evidence execution/trace/recovery capsule [S-068]. |

## Patent comparison—not a legal opinion

| Record | Status shown when inspected | Material claimed/abstracted mechanism | Overlap risk | Surviving functional difference; uncertainty |
|---|---|---|---|---|
| US12143498B2 | Active grant shown by Google Patents. | Blockchain-based end-to-end trust/traceability across SDLC artifacts and roles. | Broad SDLC traceability and integrity vocabulary. | AssureWeave avoids blockchain, distributed authority, and organizational role trust; it compiles local typed obligations and preserves executable result states. Claim scope/FTO **not established** [S-065]. |
| US20240241960A1 | Application record shown. | Evidence plus provenance recipe and policy evaluated to produce an attestation token in cloud-native workflows. | Evidence/policy/provenance/attestation combination is close. | AssureWeave's proposed difference is total claim compilation, recovery transitions, exact package execution/binding, and ablation; legal materiality **not established** [S-066]. |
| US11860995B2 | Active grant shown. | Blockchain/VM/toolchain actions recorded for traceability and provability. | Recorded tool actions and proof vocabulary. | No blockchain/VM control plane; deterministic local obligation DAG and portable evidence-state semantics. Claim scope/FTO **not established** [S-067]. |
| US8392897B2 | Grant record shown. | Safe code formats and verification/proof before execution. | Artifact-carried verification evidence. | CEIR is test/evidence compilation rather than proof-carrying executable-code safety. Claim scope/FTO **not established** [S-068]. |

The patent records are a reason to avoid “proof-carrying code,” “trusted provenance authority,” and universal SDLC-traceability claims in marketing. A qualified patent search and claim analysis is owner-only before asserting patentability or FTO; it does not form a product pass/fail oracle.

## Failed, limited, or disconfirming approaches

| Approach | Negative finding preserved | Design consequence |
|---|---|---|
| Green-CI-as-proof | Required GitHub status may be successful, skipped, or neutral [S-063]. | Store obligation-level execution state; skipped is non-passing. |
| Signature/provenance-as-correctness | SLSA and GitHub define origin/build integrity, not complete behavior [S-024, S-029]. | Imported provenance satisfies only typed provenance obligations. |
| Portable pack as invention | Evidence Pack already defines it [S-028]. | Reuse/interoperate; exclude packaging from novelty basis. |
| Scanner coverage as full security | Secure/correct gap exists, but a large study also found no identified CWE in most files [S-015, S-016]. | Use deterministic declared controls and seeds; never claim universal insecurity or scanner completeness. |
| Model judge/self-review | Current agent-security evidence and prompt-injection risk make model confidence an unsuitable independent oracle [S-060–S-062]. | No model in core or validation adjudication. |
| Automated WCAG claim | W3C says tools cannot do all evaluation [S-038]. | CLI primary; static report gets automated checks only, with no complete conformance claim. |
| Reproducible-toolchain assumption | Reproducibility is an outcome; Nix provides diagnostics but not blanket proof [S-040, S-041]. | Repeat clean builds and byte-compare actual release artifacts. |
| Generic documentation truth checker | CASCADE uses generated tests and confirmation; free-form document truth lacks a general oracle [S-057]. | Admit only explicit executable propositions; reject natural-language semantic claims from core. |
| Blockchain assurance | Adds distributed state/authority and patent adjacency without making behavioral predicates true. | Local content-addressed evidence; no ledger/network. |
| Central SaaS portal | Requires accounts, credentials, uptime, privacy transfer, and recurring infrastructure before first value. | Local CLI and offline capsule; integrations optional adapters only. |

## Semantic/functional equivalence challenge

For each near match, the comparison asked whether the following behaviors could be produced without adopting CEIR or an equivalent representation:

1. enumerate every critical change claim and reject a claim lacking a typed provider;
2. distinguish `pass`, `fail`, `missing`, `skipped`, `stale`, `invalid`, `contradictory`, and `error` without collapsing them;
3. require a typed total path from problem through requirement/control/module/obligation/evidence to exact packaged bytes;
4. execute deterministic behavioral, security, provenance, and recovery oracles locally under constrained conditions;
5. retain raw positive and negative results in a portable offline-verifiable object; and
6. run a forbidden-for-release ablation that measures the primitive's causal contribution.

The components could be assembled from current tools, which supports feasibility. No public source inspected established the complete combination as one material mechanism. That is the surviving bounded difference; it may be falsified by uninspected or future prior art.

## Frontier map

```mermaid
flowchart TD
    K["Known achievable"] --> T["Transferable"]
    T --> C["Contested AssureWeave boundary"]
    C --> U["Unknown"]
    U --> F["Forbidden claims"]
```

| Region | Boundary |
|---|---|
| Known-achievable | Parse/canonicalize JSON; compile DAGs; run commands in Docker; hash artifacts; create deterministic archives; emit SPDX; import SARIF/in-toto; fuzz Go parsers; run packaged smoke/recovery tests [S-027, S-034, S-043, S-069, S-070, S-073]. |
| Transferable | Compiler IR totality, assurance-case claim/evidence links, scientific preregistration of endpoints, event-state lattices, reproducible-build subject comparison, and offline attestation verification can be combined without a scientific breakthrough [S-030, S-040, S-044]. |
| Contested | One compact CEIR remaining expressive enough for behavior/security/provenance/recovery while simple enough to author; exact interoperability with Evidence Pack semantic profiles; measurable detection lift over ordinary CI. These require implementation experiments. |
| Unknown | Willingness to pay, sustainable adoption, maintenance burden across ecosystems, undisclosed prior art, patent/FTO, and real-customer outcome improvement. |
| Proven bounds | The selected release validates only declared deterministic local obligations and included fixtures on Linux x86-64. It does not infer undeclared requirements or production safety. |
| Forbidden/unauthorized | Universal correctness/security; legal/compliance certification; human-subject conclusions; production credentials; scanning private repositories without authorization; executing untrusted code outside declared isolation; patentability/FTO; guaranteed market outcomes. |

## Bounded novelty conclusion

**No matching prior art found within the stated search scope as of 2026-08-07** for the exact five-part combination of change-scoped typed claim-to-obligation IR; compiler-enforced total paths across behavior, security, provenance, and recovery; fail-closed preservation of missing/stale/skipped/negative/contradictory evidence; exact packaged-artifact binding; and cross-problem executable ablation.

This is the strongest supported statement. It is not a world-first claim. Evidence Pack, in-toto, SLSA, SACM, Witness, DOORS, Cucumber, and the cited patents occupy much of the surrounding space. Patentability, non-infringement, and freedom to operate are **not established**.

## Update and falsification triggers

- Re-run the product/repository/paper/patent search before implementation freeze and each major release.
- Reject novelty if a public implementation demonstrates all five behaviors, even under different terminology.
- Narrow the claim if Evidence Pack adds normative execution, evidence-state, recovery, or artifact-subject profiles.
- Revisit architecture if an existing project can provide the complete core with less complexity and compatible licensing.
- Preserve any new negative result in the evidence ledger rather than deleting the current decision rationale.
