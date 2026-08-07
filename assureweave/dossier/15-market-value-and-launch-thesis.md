# Market value and launch thesis

## Claim status

The market case is an evidence-supported **value hypothesis**, not product-market fit. Problem exposure and operational signals are supported; buyer conversion, price, willingness to pay, switching rate, ROI, TAM/SAM/SOM, revenue, retention, and growth are **not established**. No forecast is silently converted into a fact.

## Narrow initial market

| Role | Initial profile |
|---|---|
| Ideal customer organization | US-based or globally operating software organization with roughly 10–200 developers, local/containerized builds, source repositories it controls, multiple high-risk or AI-assisted changes per week, and no requirement to upload source/evidence to a vendor. Employee-count and change-frequency bounds define an experiment segment, not a measured market. |
| Primary user | Senior maintainer, release engineer, or AppSec engineer who reconstructs what changed, what ran, and whether the package—not only source—was tested. |
| Economic buyer | Head of engineering, platform engineering manager, or AppSec leader responsible for review capacity and release risk. Budget authority for this exact product is **not established**. |
| Champion | Staff engineer or security/release lead already maintaining CI, attestations, checklists, or release runbooks. |
| Blocker | Developer who sees the contract as duplicate YAML; security team concerned about executing untrusted code; procurement/legal reviewer; CI owner unwilling to add a gate. |
| Operator | Repository/CI maintainer who pins the binary/runner image and retains capsules. |
| Maintainer | Vendor or internal developer-tools team maintaining schemas, adapters, security updates and examples. |

The initial wedge intentionally excludes high-regulation certification, production control planes, organizations that cannot run local containers, and teams whose release truth cannot be expressed with deterministic local tests.

## Evidence-backed need signals

| Signal | Evidence | Relevance | Limitation |
|---|---|---|---|
| Behavioral/workflow | Stack Overflow's 2025 AI survey reports material use plus distrust; GitHub's 2024 surveyed organizations widely experimented with AI-generated test cases [S-010, S-017]. | Target teams are already changing code/test workflows, creating an immediate review surface. | Self-selected/vendor-sponsored samples do not provide a universal adoption rate. |
| Operational quality | SecureAgentBench's best reported correct-and-secure score was 15.2% in 105 tasks; Google says tests themselves need validity review [S-015, S-018]. | A plausible patch/green test is not enough evidence under the bounded benchmark/workflow. | Transfer to every team/model is not established; another study found no identified CWE in 87.9% of inspected generated files [S-016]. |
| Incident/resource | NVD records the 2025 `tj-actions/changed-files` compromise; OpenSSF reports secure-development time/training constraints and supply-chain/AI priorities [S-019, S-020]. | Establishes current supply-chain exposure and constrained security resources. | One incident is not a frequency or avoided-cost estimate. |
| Standards/roadmap | NIST SSDF 1.1, SLSA 1.2, SPDX 3.0.1, ASVS 5.0.0 and AISVS 1.0 are current reference points [S-022, S-023, S-034–S-036]. | Teams have an interoperability/governance reason to retain structured evidence. | A standard does not prove product demand or mandate AssureWeave. |
| Reliability | DORA measures failed-deployment recovery; Google and AWS document rollback testing/safety [S-054–S-056]. | Recovery evidence has an operational route to value beyond compliance paperwork. | Local fixtures do not establish production resilience. |

These are at least three independent signal classes, including behavior, incident/resource, and standards/roadmap. Independence is imperfect where vendors publish surveys, so critical empirical claims are not based on one vendor alone.

## Jobs to be done

1. **When I review an AI-assisted or high-risk change,** show exactly which declared claims have current, valid evidence and which do not, so I do not infer completeness from a green aggregate.
2. **When I ship an artifact,** let another person verify offline that the tests/controls/recovery evidence refer to those exact bytes, so provenance is not mistaken for behavior.
3. **When requirements, controls or release steps change,** fail on broken/stale paths and show the smallest repair, so I do not reconstruct links manually.
4. **When an upgrade or interrupted run fails,** preserve last-good state and show exercised recovery evidence, so a paper runbook is not the only release proof.

## Value model

### Observable technical units

| Symbol | Measurement | Evidence state |
|---|---|---|
| `N` | Eligible changes per period. | Customer-measured; no population value asserted. |
| `T_base` | Median maintainer minutes to reconstruct/check evidence with current process. | To be measured in a timed baseline. |
| `T_aw` | Median minutes after initial contract setup using AssureWeave. | To be measured; target must include authoring/repair, not only command runtime. |
| `D_base,f` | Seeded/known fault detection in baseline for family `f`. | Measured by B-01–B-04 corpus. |
| `D_aw,f` | AssureWeave detection for family `f`. | EP-01/EP-02 target; not observed. |
| `F_aw` | False rejection rate on valid corpus. | EP-03 target. |
| `C_setup` | Initial and recurring contract-maintenance minutes. | Timed study; unknown. |

Technical time difference is `N × (T_base − T_aw) − C_setup`. Detection lift is reported as `D_aw,f − max(D_baseline,f)` per family, never converted to dollars without customer-supplied defect/reviewer cost. If time difference is negative, the product may still have security value, but no productivity claim is allowed.

### Quantified targets versus unquantified value

- Quantified prospective: <15 minutes first example; 100% critical/≥95% total seeded detection; ≤1/80 valid false rejection; ≥20-point lift over strongest baseline in two families; ≥25-point causal ablation in three families.
- Unquantified: avoided incident cost, audit time, reviewer fatigue, trust, organizational risk, switching cost, revenue, and price elasticity. These remain explicitly unquantified until suitable direct data exists.
- No-action case: zero new setup, current CI/manual reconstruction, and baseline-detected faults only. It may be rational for low-risk/simple repositories.

## Alternatives and switching friction

| Alternative | Strength | Gap under selected boundary | Switching/adoption friction relative to it |
|---|---|---|---|
| Ordinary CI + branch protection | Already installed, familiar, cheap. | Aggregate semantics can accept skipped/neutral and need not establish total typed claims or package binding [S-063]. | Highest friction is writing CEIR and changing merge/release gate. AssureWeave starts read-only/advisory but release promise requires eventual fail gate. |
| Human review/checklist | Context-rich and flexible. | Time-consuming, variable, non-portable, and not wholly executable. | AssureWeave does not replace review; it must save reconstruction time to avoid duplicate work. |
| SLSA/in-toto/GitHub attestations/Witness | Mature provenance/integrity and structured predicates [S-023–S-031]. | Provenance/result carriage does not establish CEIR totality and recovery. | Low if imported through adapters; no replacement required. |
| Evidence Pack | Portable assurance archive already exists [S-028]. | Base v1.0 does not define selected execution/non-positive/recovery semantics. | AssureWeave should map/interop; competing archive format would increase friction and is rejected. |
| DOORS/SACM/OSCAL | Deep requirement/assurance/control representation [S-042,S-044,S-045]. | Heavier systems/accounts or descriptive models; exact local execution/package binding not established in inspected sources. | Enterprise switching high; use exported IDs/evidence instead of rip-and-replace. |
| Cucumber/test frameworks | Excellent executable examples [S-046]. | Do not alone unite security/provenance/recovery/subject totality. | Low: existing commands remain obligations. |
| Custom scripts/spreadsheets | Flexible and already understood. | Semantics, negative evidence, versioning, archive integrity and maintenance are ad hoc. | AssureWeave must demonstrate less maintenance than bespoke glue. |
| No action | No direct cost or migration. | Gaps remain; severity varies by team. | AssureWeave loses if seeded/repository comparison shows no incremental detection or time value. |

## Differentiation and defensibility hypothesis

Differentiation is the five-part CEIR mechanism, not a UI, agent, evidence archive, or “single pane.” Defensibility, if any, would come from a stable open schema, high-quality adversarial conformance corpus, cross-standard adapters, deterministic reproducibility, and trusted release discipline. Those are reproducible advantages, not guaranteed moats; incumbents could implement equivalent semantics. Patent protection and FTO are not established and are not part of the adoption thesis.

## Adoption wedge and route to first value

1. Download/unpack or build source; no account, key, server, source upload, or network after setup.
2. Run the included four-obligation example in <15 minutes and see one pass and one seeded fail.
3. Apply `init` to one existing package/release workflow in **advisory mode**: one behavioral check, one SARIF/security result, one artifact binding, one recovery transition. Advisory mode reports but is not represented as a passing release gate.
4. Compare with current CI on a frozen seeded change set; measure authoring/review time and incremental detection.
5. Only if thresholds pass, make `assureweave check` required for one high-risk repository. No organization-wide rollout or network effect is needed.

The first demo includes no fake service: it builds an actual small local stateful CLI package, exercises a security result, introduces a trace omission, mutates packaged bytes, interrupts an upgrade, restores state, creates `.awc`, and verifies offline.

## Distribution channel

- Primary: checksumed static Linux x86-64 archive and source archive on an owner-chosen download/repository page.
- Secondary: OCI image-layout tar that can be imported locally; registry publishing is optional.
- Evaluation: repository-contained example and one-command offline verification.
- Optional future adapters: CI status publisher, Evidence Pack mapping, Sigstore/public attestation. They are versioned boundaries and excluded from core validation until tested against real services.

No package registry, app store, cloud account, domain, DNS, TLS, payment provider, or seller account is required for a technically complete release.

## Pricing and business-model hypotheses

| Hypothesis | Evidence state | Test without contaminating technical claims |
|---|---|---|
| Open local core under a permissive license can lower trial friction; paid support, policy packs, and maintenance may fund development. | Hypothesis. License/business compatibility and buyer demand are not established. | Owner chooses final license after review; offer identical complete core in technical trial and ask qualified buyers which support outcome they value. |
| A small team may compare a free self-support tier with **experimental** annual support price points of USD 1,500 and USD 5,000. | Pure price experiment, not a valuation or forecast. No source supports these exact amounts. | Present randomized or sequential price interviews/proposals only after working artifact; record acceptance/rejection and support scope. Do not report hypothetical answers as purchases. |
| Enterprise custom integration could be services revenue. | Hypothesis; risks turning product into consulting. | Reject if core value requires custom human integration; measure only optional integration demand. |

There is no TAM/SAM/SOM or revenue forecast. A price point is removed if direct experiments show no qualified buyer will pay or the support cost exceeds it.

## Support and maintenance model

- Release artifacts, schema compatibility window, vulnerability disclosure/response, migration and export paths are documented in-repository.
- Current and immediately previous minor schema support is the technical default. A twelve-month support window is a policy hypothesis instantiated only after an actual release date.
- Core is self-hosted and continues operating if the vendor disappears; source, schemas, capsules and offline verifier remain available under the chosen license.
- No 24/7 monitoring, managed service, SLA, legal certification, or production incident operation is included.
- Optional paid support can cover installation, schema authoring guidance, prioritized fixes and adapter maintenance; it cannot certify customer contracts or replace their release authority.

## Honest launch dependencies

### Technical release blockers

Only the build/validation gates: actual code, pinned acquisition cache, Docker-compatible engine, test-only browser image, complete package, passing corpus/ablation/security/lifecycle/reproducibility/independent checks, accurate license/notices and documentation.

### Owner-only post-build actions

- choose/clear final name and trademarks;
- select final code/business license and obtain legal review if desired;
- obtain patent/FTO advice before any IP claim;
- create repository/download/registry accounts and click publish;
- buy domain/configure DNS/TLS;
- create signing identity/certificate/transparency account;
- create payment products/prices/tax/support contacts/policies;
- conduct customer discovery, price tests, sales, and support operations.

None changes whether the local artifacts are complete, usable, demonstrable, or technically validated. They affect public launch/commercialization only.

## Market-thesis falsifiers

- In at least five target-like timed trials, median first example exceeds 15 minutes or small-repository setup exceeds 30 minutes after documentation repair.
- Strongest current baseline matches AssureWeave on critical/overall corpus detection with materially less setup.
- Maintainers say evidence reconstruction is rare/low-cost and behavior/provenance/recovery are already bound in their workflow, confirmed by artifact inspection.
- Contract maintenance time exceeds measured review/recovery savings and no security/control buyer values the detection lift.
- Qualified buyers require hosted collaboration, regulatory certification, or production integrations before any value, breaking the local-first wedge.
- A close alternative implements the same mechanism and has lower switching friction.
- Support/security maintenance cost cannot be sustained by tested price/demand.
- External marketing requires overclaiming security, conformance, patentability, or ROI; that invalidates the honest thesis.

## Launch conclusion

The product has a plausible, narrow route to operational value and a buyer who can plausibly own developer/security tooling decisions. Evidence supports the problem and timing, not purchase. The technically validated local release can be complete before commercialization. Only direct post-build trials can move adoption, price, ROI, or market demand from hypothesis toward established evidence.
