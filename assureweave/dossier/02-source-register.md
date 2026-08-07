# Source register

All sources below were opened and inspected on **2026-08-07**. Publication date and event/version date are separate in `sources.json`; “current” means the maintained page was inspected on the access date, not that every statement on it was newly published. Search-result snippets and third-party summaries were not used as substitutes for the retained full sources.

## Coverage summary

| Stratum | Count | Critical use |
|---|---:|---|
| Official Claude Code documentation | 9 | execution envelope and closure |
| Government/standards/specifications | 20 | normative baselines, vulnerabilities, formats, patent records |
| Original research/primary reports | 13 | need, contradictions, benchmarks, workflow burden |
| Official project/repository/release documentation | 25 | prior art, limitations, versions, implementation feasibility |
| Official commercial product documentation | 6 | current alternatives and constraints |
| Independent evaluations/guidance | 3 | accessibility and reproducibility triangulation |
| **Total unique full sources** | **76** | exceeds the 40-source floor |

## A. Claude Code capability contract

| ID | Source | Published / version event | Material use |
|---|---|---|---|
| S-001 | [Claude Code overview](https://code.claude.com/docs/en/overview) | Publication not stated; current 2026-08-07 | read/edit/run-command capability |
| S-002 | [CLI reference](https://code.claude.com/docs/en/cli-reference) | Publication not stated; current 2026-08-07 | supported CLI surface |
| S-003 | [Sandboxing](https://code.claude.com/docs/en/sandboxing) | Publication not stated; current 2026-08-07 | filesystem/network isolation scope |
| S-004 | [Permissions](https://code.claude.com/docs/en/permissions) | Publication not stated; current 2026-08-07 | Read/Edit/Bash/web/MCP permission model |
| S-005 | [Security](https://code.claude.com/docs/en/security) | Publication not stated; current 2026-08-07 | working-directory and approval boundaries |
| S-006 | [Tools reference](https://code.claude.com/docs/en/tools-reference) | Publication not stated; current 2026-08-07 | Bash/file/search tool mapping |
| S-007 | [Cloud environments](https://code.claude.com/docs/en/cloud-environments) | Publication not stated; current 2026-08-07 | Ubuntu 24.04, Docker, tests/services, approximate resources |
| S-008 | [Claude Code on the web](https://code.claude.com/docs/en/claude-code-on-the-web) | preview/current surface, inspected 2026-08-07 | excluded preview/account-dependent browser surface |
| S-009 | [Checkpointing](https://code.claude.com/docs/en/checkpointing) | Publication not stated; current 2026-08-07 | file rewind and shell-side-effect limit |

## B. Need, behavior, workflow, incidents, and contradictions

| ID | Source | Published / version event | Material use |
|---|---|---|---|
| S-010 | [Stack Overflow 2025 AI survey](https://survey.stackoverflow.co/2025/ai) | 2025 survey | adoption and trust/distrust signal |
| S-011 | [DORA 2024 report](https://dora.dev/research/2024/dora-report/) | 2024; latest corrected report v2024.3 | mixed AI/productivity/stability signal |
| S-012 | [DORA 2024 errata](https://dora.dev/research/2024/errata/) | 2024-10-08; v2024.3 | corrections preserved, not hidden |
| S-013 | [METR early-2025 experienced-developer RCT](https://metr.org/blog/2025-07-10-early-2025-ai-experienced-os-dev-study/) | 2025-07-10 | bounded slowdown result; disconfirms universal productivity claims |
| S-014 | [METR 2026 uplift update](https://metr.org/blog/2026-02-24-uplift-update/) | 2026-02-24 | update and uncertainty; prevents stale generalization |
| S-015 | [SecureAgentBench](https://arxiv.org/abs/2509.22097) | 2025-09-26 | 105-task secure-and-correct benchmark |
| S-016 | [Large-scale AI-generated-code vulnerability study](https://arxiv.org/abs/2510.26103) | 2025 | CWE signal plus negative result that most inspected files lacked an identified CWE |
| S-017 | [GitHub AI survey](https://github.blog/news-insights/research/survey-ai-wave-grows/) | 2024-08-20 | behavioral signal: organizational test-generation experimentation |
| S-018 | [Google code-review test guidance](https://google.github.io/eng-practices/review/reviewer/looking-for.html) | current 2026-08-07 | tests should accompany changes; tests do not validate themselves |
| S-019 | [NVD CVE-2025-30066](https://nvd.nist.gov/vuln/detail/cve-2025-30066) | published 2025-03-15; modified 2026-06-17 | concrete supply-chain compromise |
| S-020 | [OpenSSF secure-development education report announcement](https://openssf.org/press-release/2024/07/17/the-linux-foundation-and-openssf-release-report-on-the-state-of-education-in-secure-software-development/) | 2024-07-17 | time/training resource constraints and priority areas |

## C. Secure development, supply chain, evidence, and provenance

| ID | Source | Published / version event | Material use |
|---|---|---|---|
| S-021 | [NIST SSDF project](https://csrc.nist.gov/projects/ssdf) | page date 2021-02-25; SSDF 1.1 final | secure-development baseline |
| S-022 | [NIST SSDF publications](https://csrc.nist.gov/projects/ssdf/publications) | 1.1 final 2022-02-03; 1.2 draft 2025-12-17 | final/draft distinction |
| S-023 | [SLSA 1.2](https://slsa.dev/spec/v1.2/) | version 1.2 Approved, 2025 | integrity/provenance baseline |
| S-024 | [SLSA Build Provenance](https://slsa.dev/spec/v1.2/build-provenance) | v1.2 Approved | provenance’s where/when/how scope |
| S-025 | [SLSA threats overview](https://slsa.dev/spec/v1.2/threats-overview) | v1.2 | limitations and uncovered threats |
| S-026 | [in-toto specifications](https://in-toto.io/docs/specs/) | current 2026-08-07 | statement/predicate prior art |
| S-027 | [in-toto Test Result Predicate](https://in-toto.io/attestation/test-result/) | current 2026-08-07 | standardized test-evidence alternative/import |
| S-028 | [Evidence Pack v1.0 specification](https://evidencepack.org/spec) | 2026, v1.0 Draft | closest packaging/signing prior art; semantic fields remain non-semantic in Level 1 |
| S-029 | [GitHub artifact attestations](https://docs.github.com/en/actions/concepts/security/artifact-attestations) | current 2026-08-07 | hosted build-provenance alternative |
| S-030 | [GitHub offline attestation verification](https://docs.github.com/actions/security-for-github-actions/using-artifact-attestations/verifying-attestations-offline) | current 2026-08-07 | offline verification prior art |
| S-031 | [Witness repository](https://github.com/in-toto/witness) | repository state 2026-08-07 | policy and attestation pipeline alternative |
| S-032 | [GUAC documentation](https://docs.guac.sh/guac/) | current 2026-08-07 | supply-chain graph/query alternative |
| S-033 | [OPA policy language](https://www.openpolicyagent.org/docs/policy-language) | current 2026-08-07 | policy-as-code alternative |
| S-034 | [SPDX 3.0.1](https://spdx.dev/wp-content/uploads/sites/31/2024/12/SPDX-3.0.1-1.pdf) | 2024-12, v3.0.1 | SBOM/license/build relationship format |

## D. Security, accessibility, interoperability, and assurance standards

| ID | Source | Published / version event | Material use |
|---|---|---|---|
| S-035 | [OWASP ASVS](https://owasp.org/www-project-application-security-verification-standard/) | latest stable 5.0.0, 2025-05 | applicable application-security controls |
| S-036 | [OWASP AISVS](https://owasp.org/www-project-artificial-intelligence-security-verification-standard-aisvs-docs/) | 1.0 final, 2026-06-24 | AI applicability check; optional adapter only |
| S-037 | [WCAG 2.2](https://www.w3.org/TR/WCAG22/) | W3C Recommendation 2024-12-12 | report accessibility baseline |
| S-038 | [W3C tool-selection guidance](https://www.w3.org/WAI/test-evaluate/tools/selecting/) | 2024-05-13 | automation cannot decide every accessibility check |
| S-039 | [WebAIM Million 2026](https://webaim.org/projects/million/) | 2026-03-30 | detectable accessibility burden, not full conformance |
| S-040 | [Reproducible Builds definition](https://reproducible-builds.org/docs/definition/) | current 2026-08-07 | exact reproducibility semantics |
| S-041 | [Nix spot-checking build determinism](https://nix.dev/manual/nix/2.24/advanced-topics/diff-hook) | Nix 2.24 manual path | differential rebuild prior art |
| S-042 | [NIST OSCAL Assessment Results](https://pages.nist.gov/OSCAL/learn/concepts/layer/assessment/assessment-results/) | page date 2025-03-03 | structured assessment evidence prior art |
| S-043 | [SARIF 2.1.0](https://docs.oasis-open.org/sarif/sarif/v2.1.0/sarif-v2.1.0.html) | OASIS Standard approved 2020-03-27 | static-analysis evidence exchange |
| S-044 | [OMG SACM 2.3](https://www.omg.org/spec/SACM/2.3/About-SACM) | formal publication 2022-09 | assurance-case metamodel prior art |
| S-045 | [IBM Engineering Requirements Management](https://www.ibm.com/products/requirements-management) | current 2026-08-07 | commercial requirements traceability |
| S-046 | [Cucumber](https://cucumber.io/docs/) | current 2026-08-07 | executable specification prior art |

## E. Adjacent domains and transferable mechanisms

| ID | Source | Published / version event | Material use |
|---|---|---|---|
| S-047 | [Confluent schema evolution](https://docs.confluent.io/platform/current/schema-registry/fundamentals/schema-evolution.html) | current 2026-08-07 | schema-compatibility finalist baseline |
| S-048 | [Protocol Buffers proto3 guide](https://protobuf.dev/programming-guides/proto3/) | current 2026-08-07 | wire/schema evolution prior art |
| S-049 | [Apache Avro specification](https://avro.apache.org/docs/1.11.1/specification/) | Avro 1.11.1 spec path | reader/writer resolution prior art |
| S-050 | [OpenTelemetry Weaver](https://opentelemetry.io/blog/2025/otel-weaver/) | 2025-07-02 | typed registry/validation/code-generation transfer |
| S-051 | [Local-first software](https://www.inkandswitch.com/essay/local-first/) | 2019-04-01 | offline/user-control design transfer |
| S-052 | [NISTIR 8062 privacy engineering](https://nvlpubs.nist.gov/nistpubs/ir/2017/NIST.IR.8062.pdf) | 2017 final | predictability/manageability/disassociability |
| S-053 | [MDN PWA offline/background operation](https://developer.mozilla.org/en-US/docs/Web/Progressive_web_apps/Guides/Offline_and_background_operation) | current page inspected 2026-08-07 | browser/offline constraints |
| S-054 | [DORA metrics](https://dora.dev/guides/dora-metrics/) | page date 2026-01-05 | change failure/rework/recovery burden |
| S-055 | [Google SRE testing for reliability](https://sre.google/sre-book/testing-reliability/) | 2016 book/current page | tests as uncertainty reduction |
| S-056 | [AWS rollback safety](https://aws.amazon.com/builders-library/ensuring-rollback-safety-during-deployments/) | current article indexed 2026-06-22 | rollback compatibility practice |
| S-057 | [CASCADE](https://arxiv.org/abs/2604.19400) | 2026-04-21 | code/document contradiction candidate and probabilistic dependency limit |
| S-058 | [Documentation debt study](https://arxiv.org/abs/2402.11048) | 2024-02-16 | defect taxonomy and automated documentation testing |
| S-059 | [SWE-bench Verified](https://www.swebench.com/verified.html) | 2024 benchmark subset | evaluation prior art and human-validation dependence |
| S-060 | [Anthropic prompt-injection defenses](https://www.anthropic.com/research/prompt-injection-defenses) | 2025-11-24 | agent untrusted-content boundary |
| S-061 | [Anthropic containment architecture](https://www.anthropic.com/engineering/how-we-contain-claude) | 2026-05-25 | capability membrane transfer for EffectFence |
| S-062 | [NIST agent-security RFI](https://www.federalregister.gov/documents/2026/01/08/2026-00206/request-for-information-regarding-security-considerations-for-artificial-intelligence-agents) | 2026-01-08; RFI, not final guidance | current agent-security scope |
| S-063 | [GitHub protected branches](https://docs.github.com/repositories/configuring-branches-and-merges/in-your-repository/defining-the-mergeability-of-pull-requests/about-protected-branches) | current 2026-08-07 | `success`, `skipped`, or `neutral` baseline behavior |
| S-064 | [GitHub supply-chain security](https://docs.github.com/code-security/supply-chain-security/understanding-your-software-supply-chain/about-supply-chain-security) | current 2026-08-07 | dependency graph/review alternative |

## F. Patent records and proof-carrying-code boundary

| ID | Source | Published / status event | Material use |
|---|---|---|---|
| S-065 | [US12143498B2](https://patents.google.com/patent/US12143498B2/en) | active record inspected 2026-08-07 | blockchain requirement-to-release traceability |
| S-066 | [US20240241960A1](https://patents.google.com/patent/US20240241960A1/en) | 2024 application record | evidence + provenance recipe + policy + attestation token |
| S-067 | [US11860995B2](https://patents.google.com/patent/US11860995B2/en) | grant 2024-01-02; active, priority 2021-08-13 | blockchain/VM/tool-action traceability |
| S-068 | [US8392897B2](https://patents.google.com/patent/US8392897B2/en) | 2013 grant | safe formats and proof-carrying-code citations |

Patent use is technical prior-art mapping only. Claim construction, infringement, validity, patentability, and FTO are **not established**.

## G. Verified build stack and release tooling

| ID | Source | Published / version event | Material use |
|---|---|---|---|
| S-069 | [Go release history](https://go.dev/doc/devel/release) | go1.26.5 released 2026-07-07 | exact compiler/runtime version |
| S-070 | [Go fuzzing](https://go.dev/doc/tutorial/fuzz) | current 2026-08-07 | native fuzz capability |
| S-071 | [govulncheck releases](https://github.com/golang/vuln/releases) | latest inspected v1.1.4, 2025-01-13 | pinned vulnerability tool |
| S-072 | [golangci-lint releases](https://github.com/golangci/golangci-lint/releases) | latest inspected v2.12.2, 2026-05-06 | pinned lint/static tool; tool-only GPL boundary |
| S-073 | [Open Container Initiative](https://opencontainers.org/) | Image 1.1.0; Runtime 1.3.0 current lines noted | OCI release and runner format |
| S-074 | [Playwright Docker](https://playwright.dev/docs/docker) | v1.62.0-noble documented 2026-08-07 | official test-only browser image, version-match and isolation guidance |
| S-075 | [@playwright/test 1.62.0 registry record](https://registry.npmjs.org/%40playwright%2Ftest/1.62.0) | 1.62.0; Apache-2.0 | pinned browser-test package matching image |
| S-076 | [axe-core 4.13.0 registry record](https://registry.npmjs.org/axe-core/4.13.0) | 4.13.0; MPL-2.0 | pinned automated-accessibility test engine |

## Source-quality and independence notes

- Canonical standards and product facts generally use one authoritative source for the exact normative/version statement; critical empirical claims use independent triangulation.
- GitHub, DORA, and Anthropic reports are primary/vendor sources and may carry sponsor incentives. They are paired with independent or government evidence where load-bearing.
- arXiv sources are labeled preprints unless a publisher record was also inspected; their results are not treated as standards.
- WebAIM is an automated sample of web pages and does not measure every accessibility barrier. It supports prevalence of detectable errors only.
- Evidence Pack v1.0 calls itself a draft in the inspected specification even though the homepage uses “Specification v1.0”; it is treated as draft prior art, not a final consensus standard.
- Google Patents mirrors primary patent records and family/status metadata but is not a legal opinion. The uncertainty remains explicit.
