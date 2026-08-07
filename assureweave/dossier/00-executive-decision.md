# Executive decision

## Decision

**Selected invention:** AssureWeave, a local-first executable change-evidence compiler.  
**Accurate status:** **Concept**. The architecture, requirements, falsifiers, and Claude Code closure path are specified; the product has not been built or technically validated.  
**Claude-Code closure verdict:** **Pass at design-contract level**, conditional only on executing the already specified build and validation commands. No core requirement calls for a proprietary API, account, credential, paid cloud, special hardware, private data, human participant, or outside approval. A failure of any critical build gate changes the status to **Blocked**, not to a weaker release claim.

## Product promise

Given a software change and an explicit machine-readable contract, AssureWeave will refuse to issue a passing capsule unless every required behavior, security control, provenance binding, trace link, and recovery obligation has current executable evidence tied to the exact packaged artifact.

## User, buyer, and first value

- **Primary user:** maintainer, senior developer, or release engineer reviewing AI-assisted or high-risk pull requests in a small-to-mid-sized software team.
- **Economic buyer:** head of engineering, platform engineering manager, or application-security leader accountable for change risk and review capacity.
- **Operator:** repository maintainer or CI/platform engineer.
- **Maintainer:** the product owner or an internal developer-tools team.
- **First-value target:** under 15 minutes for the included example repository: initialize a CEIR contract, run four obligations, produce a capsule, inject a seeded defect, and observe a fail-closed result.

The value thesis is strong but not market-proven. Current behavioral and operational signals include widespread organizational experimentation with AI-generated tests, developer distrust of AI accuracy, mixed delivery outcomes from AI adoption, and low secure-and-correct performance in a repository-level coding-agent benchmark ([GitHub survey](https://github.blog/news-insights/research/survey-ai-wave-grows/), [Stack Overflow 2025 survey](https://survey.stackoverflow.co/2025/ai), [DORA 2024](https://dora.dev/research/2024/dora-report/), [SecureAgentBench](https://arxiv.org/abs/2509.22097)). Supply-chain incidents and current standards create an additional operational and governance signal ([NVD CVE-2025-30066](https://nvd.nist.gov/vuln/detail/cve-2025-30066), [SLSA v1.2](https://slsa.dev/spec/v1.2/), [NIST SSDF 1.1](https://csrc.nist.gov/pubs/sp/800/218/final)). Pricing, willingness to pay, adoption rate, ROI, and market size are **not established**.

## Problems solved through one mechanism

| ID | Separately evidenced problem | Baseline inadequacy | CEIR causal contribution | Predeclared endpoint |
|---|---|---|---|---|
| P-01 | AI-assisted changes can be functionally plausible while insecure or insufficiently tested. | A green test or review status is not a typed statement of what was checked; Google notes tests themselves require validity review, and SecureAgentBench found a large correct-and-secure gap ([Google review guidance](https://google.github.io/eng-practices/review/reviewer/looking-for.html), [SecureAgentBench](https://arxiv.org/abs/2509.22097)). | A claim must compile to explicit obligations and deterministic oracles; skipped, missing, stale, or contradictory evidence is non-passing. | Detect 100% of critical and at least 95% of all seeded change faults in the fixed corpus, with at most 2% false rejection on valid fixtures. |
| P-02 | Requirement, control, test, code, and documentation trace links drift or remain separately managed. | DOORS and SACM represent links and assurance arguments; Cucumber executes examples, but none of the inspected sources establishes the selected end-to-end artifact-bound obligation semantics ([IBM DOORS](https://www.ibm.com/products/requirements-management), [OMG SACM 2.3](https://www.omg.org/spec/SACM/2.3/About-SACM), [Cucumber](https://cucumber.io/docs/)). | CEIR requires a total typed path from problem and claim through requirement, module, obligation, evidence, and release artifact; the compiler rejects broken paths. | Reject every seeded missing, dangling, cyclic, stale, or mis-bound trace in deterministic fixtures. |
| P-03 | Provenance can show where and how an artifact was built without establishing its claimed behavior. | SLSA provenance is expressly about where, when, and how an artifact was produced; GitHub artifact attestations similarly establish build provenance ([SLSA provenance](https://slsa.dev/spec/v1.2/build-provenance), [GitHub attestations](https://docs.github.com/en/actions/concepts/security/artifact-attestations)). | CEIR joins imported provenance to executable behavioral obligations and the final artifact digest; neither provenance nor a signature alone satisfies a behavioral claim. | Tampering, source-only testing, artifact substitution, and unbound provenance fail in all critical fixtures. |
| P-04 | Rollback and recovery behavior is operationally important but can remain detached from release proof. | DORA treats failed-deployment recovery as a delivery metric, and Google reports an outage worsened by untested rollback procedures ([DORA metrics](https://dora.dev/guides/dora-metrics/), [Google SRE emergency response](https://sre.google/sre-book/emergency-response/)). | Recovery transitions are first-class CEIR obligations with pre-state, action, expected post-state, compensating action, and evidence. | All seeded interrupted, corrupt-state, upgrade, backup/restore, and rollback failures are contained and reported non-passing. |

The product is not a feature bundle: all four outcomes disappear or weaken when the CEIR obligation edges and artifact binding are ablated. The independent validation pass must demonstrate at least a 25-percentage-point detection loss in at least three problem families when that primitive is removed.

## Why this candidate won

AssureWeave passed all nine veto gates on paper, offers the strongest cross-problem causal leverage, has a deterministic core, fits a zero-runtime-dependency Go implementation, and can be validated with legally redistributable fixtures on ordinary development hardware. Its critical slice is smaller than the runner-up’s operating-system interposition layer and more general than the schema-migration finalist. It also has an unusually cheap falsifier: a small compiler/runner can prove or disprove the artifact-binding and fail-closed semantics before the full product is built.

The closest newly found prior art—Evidence Pack v1.0—is preserved as a serious constraint. Its current specification defines portable assurance archives and reserves semantic profiles, but the inspected v1.0 text does not define command execution, negative evidence, or recovery semantics; semantic profile fields are non-semantic in the base conformance level ([Evidence Pack specification](https://evidencepack.org/spec)). AssureWeave should interoperate with, not re-invent, that container if implementation proves compatible.

## Bounded novelty conclusion

Searches covered current standards and official documentation; research papers; public repositories and issues; commercial alternatives; keyword, semantic, classification-adjacent, assignee, and citation-oriented patent searches; and failed or limited approaches. Close matches include in-toto/SLSA, Evidence Pack, Witness, GUAC, OSCAL, SARIF, SACM, DOORS, Cucumber, GitHub attestations and status checks, reproducible-build tooling, and three active US patent families.

**No matching prior art found within the stated search scope as of 2026-08-07** for the exact combination of:

1. a change-scoped typed claim-to-obligation IR;
2. compiler-enforced total trace paths across behavior, security, provenance, and recovery;
3. fail-closed preservation of missing, stale, skipped, negative, and contradictory evidence;
4. binding to the exact packaged release artifact; and
5. an executable ablation mode that tests whether the shared primitive contributes across problem families.

This is a bounded search result, not universal originality, patentability, non-infringement, or freedom to operate. Active patents on blockchain-backed SDLC traceability and provenance-policy attestation are close enough that a qualified patent review is an owner-only step before making patent or FTO claims ([US12143498B2](https://patents.google.com/patent/US12143498B2/en), [US20240241960A1](https://patents.google.com/patent/US20240241960A1/en), [US11860995B2](https://patents.google.com/patent/US11860995B2/en)). That review does not block a technically complete local release, but it may affect branding, commercialization, or claim language.

## Release form and closure

The declared technical channel is a static Linux x86-64 CLI, a source archive, an OCI image-layout archive, deterministic examples, and generated text/JSON/static-HTML reports. The implementation baseline is Go 1.26.5, the current inspected stable patch on the execution date ([Go release history](https://go.dev/doc/devel/release)). The runtime is standard-library-only; development tools are pinned separately and are not linked into the product.

The core needs no network after dependency/tool acquisition, no server, no listening port, no database, no account, no telemetry, and no personal data. Verification commands run in a local constrained container by default. The target build envelope—Ubuntu 24.04, Docker, shell commands, local servers, tests, and approximately 4 vCPU/16 GB RAM/30 GB disk—is documented by Claude Code’s official cloud-environment guidance ([Claude Code cloud environments](https://code.claude.com/docs/en/cloud-environments)). Exact capacity is an assumption to re-check at build start, not a contractual Anthropic guarantee.

## Owner-only post-build actions

None affects technical completeness. The owner may later:

- clear and choose the final product name and trademark posture;
- choose the final project/commercial license after counsel or policy review;
- commission patent/FTO analysis before making IP claims;
- create a package-registry or container-registry account and publish artifacts;
- buy a domain, obtain public TLS, sign binaries with an organizational certificate, establish support terms, and configure payment; and
- run customer discovery and pricing experiments.

All are optional external commercialization actions. The product’s local core, examples, documentation, checksums, SBOM, and release validation must be complete before any of them.

## Decision reversal conditions

Reopen selection if any of the following occurs before the critical integration gate passes:

- prior art is found that implements the same five-part mechanism, not merely an evidence archive or CI policy gate;
- the 16-fixture proof of principle cannot produce byte-identical canonical CEIR and evidence manifests across three clean runs;
- source-only or artifact-substitution defects cannot be detected deterministically;
- the central primitive’s ablation causes less than a 25-point detection loss in three problem families;
- containerized execution cannot be kept inside the declared resource/permission envelope; or
- a critical license, security, or patent constraint blocks the release architecture.

The preserved runner-up is **EffectFence**, a typed reversible effect-log and capability membrane for coding agents. It reopens if AssureWeave fails artifact binding or if current evidence-pack standards absorb CEIR’s executable semantics before implementation.
