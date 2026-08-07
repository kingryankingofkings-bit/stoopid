# Research protocol and coverage

## Execution record

- **Execution date:** 2026-08-07 (ISO 8601)
- **Access date applied to all web sources:** 2026-08-07
- **Geographic default:** United States professional technical users; technical applicability is global.
- **Research boundary:** software-only products that a current Claude Code environment can implement and validate without proprietary services, unavailable data, human research, or special hardware.
- **Truth rule:** material statements are classified as inspected fact, derivation, inference, hypothesis, forecast, simulation target, or not established. Critical empirical claims require two suitable independent sources unless one source is canonical for the exact normative or product fact.
- **Search floor:** at least 40 unique opened full sources, eight domains, twelve problem clusters, sixteen candidates, and three all-gate finalists.
- **Actual register:** 76 unique primary, authoritative, or directly relevant full sources. Search snippets were discovery aids only; retained material claims cite opened pages, specifications, papers, repositories, package-registry records, or patent records.

## Workflow and specialist routing

The Genius Tech Inventor registry was reassessed at every phase change. Physical-law, materials, fabrication, process-scale-up, and manufacturing specialists were kept in the registry but marked non-applicable because the execution contract excluded hardware and physical validation. Reopen those specialists only if the objective changes.

| Phase | Smallest sufficient routed specialist functions | Output and reassessment trigger |
|---|---|---|
| 0 — execution envelope | conduct rigorous live research; map external constraints; analyze computation and resource limits; define requirements/interfaces/budgets | Claude Code Capability Contract. Reassess on any OS, permission, container, browser, or resource deviation. |
| 1 — landscape | map industry need signals; mine workflow friction; discover underserved needs; assess technology convergence | 12-domain/14-cluster matrix. Reassess when a cluster lacks a current burden, user, or addressable root cause. |
| 2 — causal map | reconstruct from first principles; decompose bottlenecks; audit causal mechanism completeness; identify decisive evidence | shared-root-cause graph and ablation predictions. Reassess when problems connect only by audience or label. |
| 3 — prior art | survey invention landscape; challenge novelty and semantic equivalence; spot IP/FTO; distinguish unknown from impossible | standards/product/repository/patent frontier. Reassess on every close functional match; Evidence Pack v1.0 caused a material scope change. |
| 4 — divergence | generate lateral solution families; invert assumptions; transfer distant analogies; search morphological architectures; detect fixation; search minimum-complexity solutions | 16 causally distinct candidates and explicit regeneration checks. Reassess if over one-third of finalists share a mechanism. |
| 5–6 — gates/selection | prioritize portfolios; audit causal completeness; assess safety/misuse/externalities; assess stakeholder value/adoption; model cost/scale; classify evidence/readiness | nine veto gates, three finalists, sensitivity decision. Reassess on any Conditional gate. |
| 7–8 — specification/build contract | define requirements/interfaces/budgets; engineer realization/lifecycle; engineer failure recovery; design measurement/reproducibility; red-team claims; package auditable dossiers | complete dossier, traceability, validation plan, Claude Code prompt. Reassess after two same-signature failures or any hidden external dependency. |

The Savant Invention Engine supplied the forced-diversity, missing-primitive, representation-change, deterministic-shell, and decisive-falsifier rules. Rigorous Live Research supplied the coverage matrix, atomic evidence ledger, contradiction preservation, primary-source preference, and verification protocol.

## Research questions and disposition

| RQ | Required question | How answered | Location |
|---|---|---|---|
| RQ-01 | Which current problems create the largest evidenced burdens that software can address? | Compared direct operational, incident, workflow, standards, and behavioral signals without inventing market size. | `04-problem-landscape.md` |
| RQ-02 | Which remain inadequate end to end, and under what conditions? | Defined bounded workflow and strongest alternative for each retained cluster. | `04-problem-landscape.md` |
| RQ-03 | Which 3+ combinations share a root cause? | Built typed graphs and rejected audience-only combinations. | `05-shared-root-cause-map.md` |
| RQ-04 | What products, repositories, standards, patents, papers, and failed attempts address the space? | Compared 15 close alternatives plus four patent families and negative results. | `06-prior-art-and-frontier-map.md` |
| RQ-05 | What mechanism gaps survive semantic comparison? | Narrowed from “portable evidence” to a claim-to-obligation compiler with negative evidence, artifact binding, recovery, and ablation. | `06-prior-art-and-frontier-map.md` |
| RQ-06 | Which mechanisms fit Claude Code and machine oracles? | Mapped every core requirement to artifact, dependency, command, environment, and evidence. | `16-claude-code-closure-proof.md` |
| RQ-07 | Which candidate reaches complete release fastest without hidden work? | Applied closure and minimum-complexity before scores. | `08-veto-gates-and-finalist-scorecards.md` |
| RQ-08 | Who uses, buys, and blocks it; what value is measurable? | Named user/buyer/operator/maintainer and separated evidence from pricing/adoption hypotheses. | `15-market-value-and-launch-thesis.md` |
| RQ-09 | Which security, privacy, accessibility, licensing, interoperability, and lifecycle duties apply? | Applied current final standards and a threat/supply-chain/lifecycle model. | `13-security-privacy-and-supply-chain.md` |
| RQ-10 | What falsifies need, novelty, feasibility, value, or readiness? | Predeclared falsifiers at claim, candidate, finalist, integration, and release levels. | `03-evidence-ledger.json`, `14-validation-and-release-plan.md` |

## Claude Code Capability Contract

### Inspected capabilities

Official Anthropic documentation states that Claude Code can read a codebase, edit files, and run commands; the tool reference describes built-in file and shell tools ([overview](https://code.claude.com/docs/en/overview), [tools reference](https://code.claude.com/docs/en/tools-reference)). Permission rules can constrain reads, edits, Bash, web fetches, and MCP tools; sandboxing provides OS-level filesystem and network isolation for shell commands and child processes ([permissions](https://code.claude.com/docs/en/permissions), [sandboxing](https://code.claude.com/docs/en/sandboxing), [security](https://code.claude.com/docs/en/security)). Claude Code cloud environments start from Ubuntu 24.04 and document Docker, common language tooling, test execution, and local services; the published typical capacity is approximately 4 vCPU, 16 GB RAM, and 30 GB disk ([cloud environments](https://code.claude.com/docs/en/cloud-environments)). Claude Code on the web and computer-use/browser surfaces have additional account or preview conditions, so neither is load-bearing ([Claude Code on the web](https://code.claude.com/docs/en/claude-code-on-the-web)).

### Contracted build envelope

| Item | Contract | Evidence state / consequence |
|---|---|---|
| OS / architecture | Ubuntu 24.04 LTS, Linux x86-64 | Inspected official cloud baseline. Build must record actual `uname`, `/etc/os-release`, and architecture; deviation invokes compatibility tests. |
| CPU | 4 logical vCPU assumed; tests must also pass with a 2-CPU container limit | The 4-vCPU figure is an approximate documented environment, not a guarantee. Performance budgets use 2 CPUs to preserve margin. |
| RAM | 16 GB available assumed; each product process limited to 512 MiB, verifier containers to 2 GiB | Approximate official environment; hard budgets are testable. |
| Disk | 30 GB available assumed; clean build and all fixtures must use under 8 GB | Approximate official environment; verify with `df` before build. |
| GPU | None required or used | Hard exclusion. |
| Time | Complete clean release verification target ≤45 minutes; individual verifier obligation default ≤120 seconds | Design budget, not observed result. A breach blocks release unless requirements are re-scoped without weakening the promise. |
| Network | Allowed only during pinned tool/base-image acquisition; core examples and release verification rerun with egress disabled | Official permissions/sandbox can govern egress. Any core online dependency is a closure failure. |
| Package ecosystem | Go 1.26.5 standard library for product; pinned tool binaries/OCI images for development | Go 1.26.5 was current on the execution date ([release history](https://go.dev/doc/devel/release)). No product runtime module dependencies. |
| Container | Docker-compatible local engine required for the default constrained runner and clean validation | Official cloud environment documents Docker. Actual version and rootless/rootful mode must be recorded; security tests exercise real containers. |
| Browser | Not a runtime dependency. The supporting static HTML report is tested with the official Playwright 1.62.0 Ubuntu 24.04 image and matching package across Chromium, Firefox and WebKit; axe-core 4.13.0 performs only machine-detectable checks. | The image/package records were inspected and are pinned by resolved integrity/digest [S-074–S-076]. Claude browser-preview features remain non-load-bearing. The product remains fully operable by CLI and JSON/text output. |
| External services | None for core. Local loopback services may be started by deterministic fixtures. | No credentials/accounts. Optional import adapters consume files, never live APIs. |
| Credentials | None. Build must run with a scrubbed environment and a synthetic home directory. | Hard closure constraint. |
| Permission | Read/write repository and temp directories; execute pinned tools and Docker. Package install may require owner-approved command policy. | Ordinary documented permission boundary. No request for production access. |
| Build artifacts | Static ELF binary, source tarball, `.tar.gz` evidence capsule, JSON/text/static HTML reports, SPDX 3.0.1 JSON, OCI image-layout tar, checksums | All are locally constructible and objectively inspectable. |
| Owner approval | Only commands outside configured allowlists; no external publication is part of the build. | Owner approval cannot be a critical validation oracle. |
| Preview/optional | Claude Code web, browser computer-use, GitHub app flows, remote MCP, OAuth, public signing | Excluded from core and release claim. |
| Hard exclusions | model training, proprietary APIs/data, production credentials, app stores, DNS, payments, special hardware, human study, legal/security certification | Any discovered core dependence rejects the architecture. |

### Capability-to-verification map

| Verification class | Local mechanism / command family | Capability basis |
|---|---|---|
| source creation and review | file read/edit/search plus `git diff --check` | official file tools and shell execution |
| compile/type/unit/integration/fuzz/race | `go build`, `go test`, `go test -race`, `go test -fuzz` | shell command execution; Go’s native fuzzing is documented ([Go fuzzing](https://go.dev/doc/tutorial/fuzz)) |
| container isolation/e2e | `docker build`, `docker run --network=none ...` | Docker in documented cloud environment |
| packaged-artifact smoke | extract tarball, run ELF and OCI image, compare checksums | filesystem and shell capabilities |
| vulnerability/static/license/secret scans | pinned local tools plus deterministic allowlists | command execution; network only for initial databases/tools, then cached snapshot recorded |
| reproducibility | two clean builds with fixed `SOURCE_DATE_EPOCH`, binary/capsule digest comparison | filesystem, Docker, commands |
| static report/accessibility | `make test-browser test-a11y test-visual` in pinned Playwright 1.62.0 OCI image with axe-core 4.13.0 | local Docker/command execution and inspected official package/image; never a full WCAG conformance claim |
| recovery/corruption/interruption | signals, truncated files, read-only mounts, forced process termination, restore and rollback commands | local process/filesystem control |

## Coverage matrix created before narrowing

The matrix distinguishes **scanned** clusters from **retained for shared-root-cause analysis**. “Burden” is a bounded signal, not a market-size claim.

| Domain | Cluster | Current primary/authoritative signals inspected | Alternative/gap question | Retained? |
|---|---|---|---|---|
| software development & maintenance | PC-01 AI-assisted change trust | Stack Overflow 2025; DORA 2024 plus errata; METR RCT and later update; GitHub adoption survey | Can ordinary CI/review express exactly which claims were established and what failed? | Yes |
| software testing | PC-02 oracle and test-validity gap | Google review guidance; SecureAgentBench | Does a green test establish secure-and-correct behavior or test validity? | Yes |
| requirements engineering | PC-03 lifecycle trace drift | IBM DOORS; OMG SACM; Cucumber; documentation-debt studies | Can links become executable, artifact-bound obligations rather than inventory? | Yes |
| supply-chain security | PC-04 fragmented release evidence | in-toto, Evidence Pack, OSCAL, SARIF, GitHub attestations | Can heterogeneous evidence be normalized without treating presence/signature as truth? | Yes |
| supply-chain integrity | PC-05 provenance-versus-behavior gap | SLSA v1.2 provenance/threats; GitHub attestations; Witness | Does provenance prove the behavior claimed for the exact release? | Yes |
| application/AI security | PC-06 insecure agent-generated code | SecureAgentBench; NIST/Anthropic agent security material | Can deterministic gates reduce dependence on model self-assessment? | Yes |
| reliability & recovery | PC-07 untested rollback/recovery | DORA metrics; Google SRE; AWS rollback guidance | Can recovery transitions be first-class release obligations? | Yes |
| data interoperability | PC-08 schema evolution and semantic loss | Confluent; Avro; Protobuf | Can compatibility be proved for domain meaning, not only wire/schema rules? | Runner-up candidate |
| configuration/observability | PC-09 config and semantic-convention drift | OpenTelemetry Weaver; IaC drift literature | Can generated constraints and bidirectional migration prevent silent drift? | Candidate only |
| accessibility | PC-10 incomplete automated accessibility assurance | WCAG 2.2; W3C evaluation guidance; WebAIM 2026 | What subset is machine-adjudicable without false conformance claims? | Candidate only; not selected |
| knowledge integrity | PC-11 documentation/code contradiction | CASCADE; documentation-debt study | Can executable contradictions be preserved without an LLM oracle? | Candidate only |
| agent security | PC-12 authority, replay, and rollback | Anthropic containment/sandboxing; NIST agent-security RFI | Can a typed reversible effect log constrain and replay agent actions? | Finalist |
| privacy/local-first | PC-13 account/cloud dependence | local-first paper; NIST privacy engineering; MDN offline limits | Can the core deliver without accounts, telemetry, or third-party content transfer? | Design constraint |
| build reproducibility | PC-14 build equivalence and environment drift | Reproducible Builds definition; Nix checking; SLSA | Can behavior evidence be tied to a reproducibly identified packaged artifact? | Yes |

This exceeds the required breadth: 12 materially different domains and 14 clusters were examined before product ideation. Four clusters became the selected problem set; two became independent finalists; the rest constrained or generated candidates.

## Search strategy

### Source strata

1. final standards, official specifications, government records and vulnerability registries;
2. original research and primary technical reports;
3. official repositories, documentation, issues, releases, and postmortems;
4. primary patent records and family/status data;
5. product documentation and limitations;
6. independent reproducible evaluations; and
7. surveys and secondary sources only for triangulation or discovery.

### Query families

- **Need:** AI coding trust, secure code benchmark, code-review validity, requirements drift, release evidence, rollback testing, schema evolution, accessibility automation, documentation contradiction.
- **Mechanism/prior art:** executable assurance case, evidence as code, evidence capsule, proof-carrying code, in-toto predicate, policy as code, change evidence graph, executable specification, artifact-bound test, recovery contract.
- **Disconfirmation:** limitation, false positive, failed, skipped, neutral, stale, negative result, exploit, incident, correction, errata, discontinued, draft, inaccessible, migration, workaround.
- **Patents:** keyword and semantic searches plus adjacent G06F11/36 (software testing/verification), G06F8/71 (software configuration/change management), and G06F21/57/G06F9/44589 (software integrity/proof-carrying code); assignee/citation inspection of close results.
- **Closure:** official Claude Code environment, permissions, Docker, command/test capability, browser preview status, resource assumptions, Go and tool release records.

### Prior-art search scope

Search surfaces included official standards sites; Google Patents records and families; GitHub repositories/issues/releases; project/product documentation; arXiv and publisher records; government registries; and current surveys. English-language searching dominated. Patent searching was not a professional FTO search, did not cover every jurisdiction or unpublished application, and did not include claim-chart legal interpretation. Those are explicit uncertainty limits.

## Saturation and stopping rule

Research narrowed only after all of these were true:

- every retained problem had a current user, operational boundary, harm signal, strongest alternative, root cause, metric, and falsifier;
- at least two independent mechanisms were found for each shared-root-cause family;
- repeated new searches returned the same close-match classes (provenance/attestation, evidence packaging, assurance cases, traceability, executable specifications, CI policy) rather than a new equivalent central mechanism;
- the Evidence Pack discovery was incorporated and the novelty claim rewritten;
- active patent records were inspected rather than omitted;
- at least one strong disconfirming or limiting source was preserved for AI productivity, accessibility automation, evidence packaging, and reproducibility; and
- three finalists passed the vetoes without assuming an unavailable dependency.

Saturation is local to this search protocol and date. A newly published executable semantic profile for Evidence Pack, an unindexed repository, or an unreviewed patent claim can reopen the result.

## Standards baseline

| Standard | Status on 2026-08-07 | Application |
|---|---|---|
| NIST SP 800-218 SSDF 1.1 | Final; 1.2 is a draft and not used normatively ([NIST publications](https://csrc.nist.gov/projects/ssdf/publications)) | secure development/release process |
| OWASP ASVS 5.0.0 | Latest stable ([OWASP ASVS](https://owasp.org/www-project-application-security-verification-standard/)) | local static report and any loopback HTTP test surface; applicable controls tailored, not blanket certification |
| OWASP AISVS 1.0 | Final, released 2026-06-24 ([OWASP AISVS](https://owasp.org/www-project-artificial-intelligence-security-verification-standard-aisvs-docs/)) | assessed; non-applicable to the deterministic core because it contains no model. Becomes applicable to an optional AI drafting adapter. |
| WCAG 2.2 | W3C Recommendation ([WCAG 2.2](https://www.w3.org/TR/WCAG22/)) | static HTML report subset; no full conformance claim because automation cannot decide all criteria ([W3C tool selection](https://www.w3.org/WAI/test-evaluate/tools/selecting/)) |
| SLSA 1.2 | Approved ([SLSA 1.2](https://slsa.dev/spec/v1.2/)) | import/export provenance and build-process goals; no inflated SLSA level claim without qualifying builder controls |
| SPDX 3.0.1 / SPDX 3.0 current line | Published specification; SPDX site lists 3.0 current ([SPDX 3.0.1](https://spdx.dev/wp-content/uploads/sites/31/2024/12/SPDX-3.0.1-1.pdf), [versions](https://spdx.dev/use/specifications/)) | generated SBOM and license inventory |
| in-toto Statement v1 / TestResult | Current referenced predicate formats ([in-toto specs](https://in-toto.io/docs/specs/), [TestResult](https://in-toto.io/attestation/test-result/)) | interoperable evidence adapters |
| SARIF 2.1.0 | OASIS Standard ([SARIF](https://docs.oasis-open.org/sarif/sarif/v2.1.0/sarif-v2.1.0.html)) | static-analysis evidence import |
| OCI Image 1.1.0 | Released final line ([OCI](https://opencontainers.org/)) | portable release image layout |
| Go 1.26.5 | Current stable patch inspected ([Go releases](https://go.dev/doc/devel/release)) | implementation toolchain |

## Negative findings and contradictions retained

- DORA’s 2024 report associates AI adoption with some individual benefits and worse stability/throughput signals; METR’s early-2025 experienced-developer RCT found slower completion, while METR’s 2026 update reports changing results and uncertainty. Therefore “AI always improves” and “AI always slows” are both rejected ([DORA](https://dora.dev/research/2024/dora-report/), [DORA errata](https://dora.dev/research/2024/errata/), [METR 2025](https://metr.org/blog/2025-07-10-early-2025-ai-experienced-os-dev-study/), [METR 2026 update](https://metr.org/blog/2026-02-24-uplift-update/)).
- Evidence Pack v1.0 is a major near match for portable assurance evidence. Its presence invalidated any novelty claim based on a signed evidence ZIP alone ([specification](https://evidencepack.org/spec)).
- SLSA and attestations improve integrity and provenance but do not guarantee producer intent or behavior; provenance must not be described as product correctness ([SLSA threats](https://slsa.dev/spec/v1.2/threats-overview), [SLSA provenance](https://slsa.dev/spec/v1.2/build-provenance)).
- Automated accessibility tests find important defects but do not establish complete WCAG conformance. The selected product therefore uses a CLI-first promise and makes no full WCAG claim ([W3C](https://www.w3.org/WAI/test-evaluate/tools/selecting/), [WebAIM 2026](https://webaim.org/projects/million/)).
- Nix’s deterministic derivation model is useful but does not make every wrapped build byte-reproducible; the release plan tests rather than assumes reproducibility ([Nix check](https://nix.dev/manual/nix/2.24/advanced-topics/diff-hook), [Reproducible Builds definition](https://reproducible-builds.org/docs/definition/)).
- A passing CI status can be `skipped` or `neutral` in GitHub’s merge semantics. AssureWeave therefore treats skipped evidence as non-passing by definition ([GitHub protected branches](https://docs.github.com/repositories/configuring-branches-and-merges-in-your-repository/defining-the-mergeability-of-pull-requests/about-protected-branches)).

## Research limitations

- No customer interviews, paid market data, private issue trackers, sales data, or willingness-to-pay study were used. Adoption and pricing remain hypotheses.
- Patent coverage is bounded and not legal advice. No FTO opinion was produced.
- Repository and product documentation can omit undocumented features. Novelty is “not found,” not “does not exist.”
- No AssureWeave code or product tests existed during this assignment. Thresholds in the validation plan are prospective gates.
- Cloud-environment resource figures may change. The build prompt re-measures them before coding.
