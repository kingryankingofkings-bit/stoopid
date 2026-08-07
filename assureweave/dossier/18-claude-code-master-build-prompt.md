# Claude Code master build prompt

Copy everything between **BEGIN PROMPT** and **END PROMPT** into Claude Code with this complete dossier directory available read-only beside the new repository.

---

## BEGIN PROMPT

You are the implementation and validation agent for **AssureWeave**, currently a **Concept**. Build the entire declared product as real repository files, execute the complete verification program, repair failures, package the release, perform a fresh independent validation pass, and stop only at a fully passed gate or an honest blocker.

Do not brainstorm, substitute another product, weaken the promise, build a scaffold/demo-only MVP, or claim a result that did not run. Do not ask the owner to choose architecture, stack, industry, feature priority, or test threshold. Ask only if proceeding would require unsafe action, unauthorized access, irreversible external commitment, or a material objective change. Never access production systems or credentials.

### 1. Authoritative inputs and precedence

Before coding, read every supplied dossier file in full, especially:

- `00-executive-decision.md`
- `03-evidence-ledger.json`
- `05-shared-root-cause-map.md`
- `06-prior-art-and-frontier-map.md`
- `10-invention-dossier.md`
- `11-product-requirements.md`
- `12-technical-architecture.md`
- `13-security-privacy-and-supply-chain.md`
- `14-validation-and-release-plan.md`
- `16-claude-code-closure-proof.md`
- `17-no-hidden-work-audit.md`
- `acceptance-manifest.yaml`
- `sources.json`

Treat the acceptance manifest and atomic requirement thresholds as mandatory. The architecture is the baseline, but you may simplify internal implementation only when public behavior, safety, traceability, tests, resource budgets, artifact set, and product promise remain identical. If documents appear inconsistent, preserve the stricter safety/release threshold, record the exact conflict in `docs/decision-log.md`, and repair the dossier/manifest in the repository before coding. Do not silently choose.

The intended status labels are only: Concept, Proof of principle, Prototype, Validated prototype, Release candidate, Market-release-ready for the declared technical channel, or Blocked.

### 2. Non-negotiable product contract

Implement a local-first static Linux x86-64 Go CLI named `assureweave`. Given an explicit versioned `assureweave.json` change contract, it must:

1. strictly parse and byte-canonicalize the Change Evidence Intermediate Representation (CEIR);
2. compile problems, claims, requirements, controls, modules, obligations, evidence and artifacts into a deterministic typed DAG;
3. reject cycles, dangling or illegal edges, duplicate providers, orphan critical nodes, stale identities, unsupported versions, and any critical claim without a total path to exact final-artifact evidence;
4. execute only explicit direct argv project commands in a constrained local OCI container with no network, nonroot user, all capabilities dropped, no-new-privileges, read-only source, bounded writable mounts, CPU/RAM/PID/time/output/file limits, and no host fallback;
5. evaluate only closed deterministic oracle types: exit code, file/tree digest, bounded JSON Pointer comparison, Go RE2 text rule, integer/scaled-integer numeric comparison, exact typed import, and recovery transition;
6. preserve exactly `pass`, `fail`, `missing`, `skipped`, `stale`, `invalid`, `contradictory`, and `error`; only a fresh, valid, right-type, non-contradicted `pass` can satisfy a critical obligation;
7. store raw and normalized evidence immutably by SHA-256 with atomic journal/write/resume/corruption behavior;
8. run package-stage smoke and recovery obligations against the actual packaged bytes, compute the final SHA-256 subject, and prevent source-only evidence or provenance alone from satisfying behavior/recovery;
9. create a deterministic `.awc` tar+gzip capsule containing the exact bounded artifact, canonical contract/lock, schemas, evidence, reports, limitations, SPDX SBOM and checksums, then verify it fully offline without execution/plugins/network;
10. import only exact supported SARIF 2.1.0, in-toto TestResult, SLSA v1.2 provenance and SPDX 3.0.1 versions, retaining original bytes and a complete loss map; imported types cannot coerce;
11. emit consistent stable JSON, text and escaped static HTML, typed capsule diff, complete all-state counts, and individual critical failures;
12. exercise recovery precondition/action/fault/postcondition/compensation on disposable state and never overwrite last-good state;
13. provide a validation-only four-mode ablation (`CI-only`, `link-only`, `provenance-only`, `unbound-evidence`) restricted to the frozen corpus digest and cryptographically/domain-separated so it can never issue/import/satisfy release evidence; and
14. work without an account, credential, model, proprietary API/data, paid cloud, listening service, telemetry, personal data, special hardware, GPU, external approval, or human pass/fail judgment.

The release is a static linux/amd64 ELF binary, source archive, OCI image-layout archive, deterministic example, `.awc`, JSON/text/static HTML reports, SPDX 3.0.1 SBOM, checksums, license/notices, documentation, and machine-readable validation evidence. The working name is not trademark-cleared. Do not claim universal correctness/security, certification, WCAG conformance, patentability, freedom to operate, adoption, ROI or revenue.

### 3. Fixed stack and acquisition

- Product runtime: Go **1.26.5 standard library only**. No third-party Go runtime module.
- Development tools: `govulncheck` **v1.1.4** and `golangci-lint` **v2.12.2**, tool-only and not linked/distributed unless the license audit explicitly permits.
- Browser tests only: `@playwright/test` **1.62.0**, `axe-core` **4.13.0**, and official `mcr.microsoft.com/playwright:v1.62.0-noble`; resolve and lock the image digest. Package/image versions must match.
- OCI build/runner/browser images: pin by resolved SHA-256 digest in a committed lock; no floating tag during build or validation.
- New AssureWeave code, original fixtures and documentation: Apache-2.0 with accurate SPDX headers/NOTICE unless the owner explicitly supplies a different compatible license before code freeze. Never incorporate standards examples or other content unless redistribution terms are verified.

Create `tools.lock.json`, `package-lock.json`, Go toolchain/checksum record and acquisition manifest before implementation. `make bootstrap` is the only network-enabled acquisition phase; it must fetch exact locked bytes, verify integrity/license, and create an offline cache/bundle. All verification after bootstrap runs with egress disabled. Do not use `latest`, unpinned Git branches, mutable CI actions, `npx -y`, or dynamically downloaded tools.

If a required exact version is unavailable, compromised, license-incompatible, or cannot be verified, stop as Blocked or select an equivalent only after updating architecture, manifest, notices, tests and decision log. Do not improvise an unpinned substitute.

### 4. Environment verification before coding

Create `validation/raw/environment.json` with actual command, exit status and output for:

- OS, kernel and architecture;
- logical CPU, RAM, disk on repository/temp roots;
- Go and all locked tool versions/checksums;
- Docker-compatible engine/client/server, rootless/rootful state and supported isolation/resource flags;
- ability to run a nonroot, cap-dropped, no-network, read-only-source, resource-limited container;
- ability to run the pinned Playwright image/package across Chromium, Firefox and WebKit on a trusted generated file;
- network policy for bootstrap and network-denied validation;
- filesystem ownership/modes, atomic rename/fsync and process-signal behavior; and
- absence of credentials/secrets after environment scrubbing.

Assume Ubuntu 24.04 x86-64, approximately 4 CPUs/16 GiB/30 GB only as planning context. Hard product gates use 2 CPUs, compile memory 512 MiB, execution 2 GiB, workspace <8 GB, no GPU and complete G-01–G-15 ≤45 minutes. Record deviations. If fewer than 2 CPUs/2 GiB, Docker isolation cannot be enforced, browser test image cannot run, or required commands need unauthorized privilege, stop with an exact blocker. Do not move execution to host or defer validation.

### 5. Repository and traceability before implementation

Initialize a clean repository and create at least:

```text
cmd/assureweave/
internal/cli/ internal/ceir/ internal/canon/ internal/graph/
internal/oracle/ internal/policy/ internal/runner/ internal/oci/
internal/store/ internal/capsule/ internal/check/ internal/report/
internal/diff/ internal/ablate/ internal/adapter/{sarif,intoto,slsa,spdx}/
internal/fixture/
schemas/ testdata/ tests/ tools/ build/ docs/ examples/ validation/raw/
Makefile go.mod go.sum package.json package-lock.json tools.lock.json
LICENSE NOTICE THIRD_PARTY_NOTICES SECURITY.md SUPPORT.md CHANGELOG.md
```

Derive a machine-readable `traceability.json` from `acceptance-manifest.yaml`. It must map every one of the **109** requirement IDs to problem(s), claim(s), module(s), exact code files/symbols, test IDs, security controls, pass threshold, command, evidence file and release artifact. Add a failing audit for a missing, duplicate, unknown or dangling ID. Do this before central implementation and update it atomically with every change.

Convert every criterion into an executable test or named architecture/content audit before implementing the feature. A named N/A is allowed only when the architecture proves the surface cannot arise; never use a test framework skip. Application authentication/session and endpoint DAST are N/A only because there is no listener/auth code; OS authorization and CLI/archive adversarial tests remain mandatory.

### 6. Build sequence

#### Phase A — smallest complete critical slice

Implement M-02/M-03/M-04/M-05/M-06/M-07 sufficiently to run a 16-fixture proof of principle containing at least:

- valid canonical contract and byte-identical permutation;
- missing/skipped/stale/contradictory evidence;
- dangling/cyclic/illegal graph;
- direct-argv injection attempt;
- one-byte final artifact substitution/source-only test;
- wrong imported evidence type/subject;
- interrupted atomic write/resume;
- recovery postcondition/compensation failure; and
- full versus applicable ablation.

Run it three times in clean roots. The slice must show deterministic canonical/evidence/capsule bytes, package substitution failure and predicted mechanism degradation. Preserve raw evidence. Keep EffectFence only as the dossier runner-up; do not implement it. If this integration fails after two repairs with the same causal signature, change the implementation representation/architecture—do not repeat superficial edits. If the hard causal/artifact/isolation gate remains impossible, stop Blocked and do not build around it.

#### Phase B — complete product

Implement every FR, PR, RL, SR, PV, AX, IN, DR, OB, LC, DOC and REL row. Do not leave TODO/FIXME/placeholder prose, empty handlers, panics as normal behavior, fake data paths, disabled critical features, commented failures, stub adapters, or demo-only core logic. The included example is real generated software/state, not a UI mock.

Mocks are permitted only at declared optional live integration boundaries. The central compiler, runner, evidence store, artifact binding, recovery, capsule checker and ablation must never be mocked. Core must pass with optional integrations absent.

Use the exact bounds, identity/path grammar, canonical JSON rules, capsule layout, algorithms, exit/error schema, concurrency/atomic journal, cache key, migration, timeout/retry, quarantine and rollback behavior in the architecture. Obligation commands are never auto-retried; only a container-start failure before a child exists may retry twice at the fixed delays. No host execution fallback.

#### Phase C — hardening and release implementation

Implement:

- strict duplicate-key/bounded JSON and archive parsing;
- path/symlink/hardlink/device/duplicate/archive-bomb controls;
- output/resource/process/network/environment limits;
- exact/pattern secret redaction before storage and before packaging;
- static no-script escaped HTML, no remote resources, text-authoritative status;
- private local permissions, destructive-operation dry-run/confirmation digest;
- current/previous schema migration and rollback;
- backup/restore and corruption quarantine;
- stable stdout/stderr/JSON/NDJSON/exit contracts;
- SBOM, tool/runtime scope, notices, provenance/checksums and deterministic package scripts;
- installation/uninstall and package-only smoke; and
- accurate limitations, incident, security, support and lifecycle documentation.

### 7. Required repository artifacts

The frozen release must include, nonempty and accurate:

- complete source and all automated test/tool source;
- `go.mod`, `go.sum`, npm/package and tool/image lockfiles;
- Apache-2.0 LICENSE, NOTICE, third-party notices and file/component provenance;
- CEIR/result/capsule/validation JSON Schemas and safe fully commented example configuration/guide;
- deterministic generated fixtures, 160-invalid/80-valid corpus, manifest, seeds, expected results and licenses;
- current/previous state/capsule migrations and fixtures;
- Make targets: one-command development start (`make dev`), production build (`make release`), complete release verification (`make verify-release`), freeze and independent validation;
- static binary, source tar, OCI image-layout tar, `.awc`, reports, SBOM, checksums and machine-readable provenance/validation;
- unit/integration/contract/E2E/property/metamorphic/fuzz/mutation/race/adversarial/recovery/performance/browser/a11y/visual/lifecycle tests;
- benchmark and custom validated branch-coverage/AST-mutation harness;
- user tutorial/reference, administrator/deployment guide, architecture, threat model, privacy/data classification, troubleshooting, incident/recovery/rollback, backup/restore, migration, uninstall, support/deprecation/EOL, vulnerability-response and contribution docs;
- README, CHANGELOG, release notes, limitations, architecture decision log, traceability report and exact environment deviations; and
- raw command/output/exit artifacts for every gate, not only a prose summary.

The product must be usable and demonstrable from these artifacts without a domain, registry, seller account, certificate, public signature or owner action.

### 8. Mandatory verification—run, inspect, repair, repeat

Run every applicable class and preserve actual exit/output:

1. formatting and generated-file diff;
2. linting;
3. type/build checks;
4. static analysis/SAST;
5. unit tests;
6. integration tests;
7. contract/schema/adapter tests;
8. end-to-end tests;
9. property/invariant tests;
10. metamorphic/differential tests;
11. five parser/input fuzz targets for 2 minutes each plus permanent regression corpus;
12. mutation testing of M-02/M-03/M-04/M-07;
13. concurrency/race/lock/interruption tests;
14. malformed, adversarial and oversized input/archive/command tests;
15. OS authorization/permission tests and the explicit no-auth architecture audit;
16. no-listener audit and CLI/archive adversarial substitute for non-applicable endpoint DAST;
17. dependency/tool/image vulnerability scans;
18. source/artifact/image/capsule secret scans;
19. license-policy and third-party notice audit;
20. SPDX 3.0.1 schema and file/component reconciliation;
21. three-root reproducible build/pack comparison;
22. install/uninstall tests;
23. update, schema migration, backup, restore and rollback tests;
24. process interruption/restart at every journal/atomic-write fault point;
25. engine/disk/output/time/resource outage and degraded-mode tests;
26. evidence/store/capsule/data corruption containment;
27. performance, memory, latency, throughput and load budgets with all samples;
28. pinned Chromium/Firefox/WebKit tests at 320/768/1440 widths, JS on/off and network blocked;
29. axe-core, semantic, keyboard/focus/skip-link/non-color tests;
30. deterministic material-state visual regression, which cannot override semantic failures;
31. clean environment build/test; and
32. final release-artifact smoke on installed binary, source archive, imported OCI image, `.awc`, SBOM and checksums—not source tree.

Explain a genuine non-applicability in an architecture audit and ensure zero skipped/ignored/quarantined/expected-failure tests. Do not retry flaky tests to green; diagnose and make them deterministic.

### 9. Hard thresholds fixed before code

- 64/64 critical invalid cases detected with expected class and implicated ID.
- At least 152/160 total invalid cases detected, with no family below 36/40.
- At most 1/80 valid cases falsely rejected; all four canonical release examples pass.
- Relevant primitive ablation loses at least 25 percentage points in at least three problem families.
- Full CEIR gains at least 20 points over the strongest applicable baseline in at least two families and misses no critical case the baseline catches.
- Go statement coverage ≥90% non-generated repository and ≥95% M-02/M-03/M-04/M-07.
- Branch coverage ≥85% central modules and 100% enumerated release decision branches, measured by the in-repo validated Go-AST instrumenter; statement coverage is not a substitute.
- Mutation score ≥80% all non-equivalent central mutants and 100% critical state/type/subject/path/security mutants. Equivalent exclusions require stored AST diff and proof.
- Fuzz: five targets × 2 minutes plus corpus; zero crash, hang, OOM or unexpected acceptance.
- Race: zero race, deadlock, duplicate commit or survivor in repeated concurrency/interruption runs.
- Parse/compile 1,000 obligations p95 <500 ms on 2 CPU/512 MiB; 10,000-node core RSS <256 MiB; example p95 <30 seconds; 256-MiB capsule verification p95 <10 seconds/<512 MiB; full G-01–G-15 ≤45 minutes.
- Three controlled clean build/pack runs produce byte-identical binary, lock, source tar, capsule and checksum manifest; OCI content/index digests identical under normalized contract.
- Zero unresolved critical/high security finding, committed/packaged secret, prohibited/unknown license, unresolved core dependency vulnerability, outside-root change, product network connection, or artifact without checksum/SBOM trace.
- 100% of critical acceptance criteria and all 109 core requirements mapped and passing.
- Successful normal, edge, invalid, adversarial, degraded, recovery, corruption, migration, rollback and package-only paths.
- Complete docs/examples/limitations/trace/SBOM/checksums/raw validation.

Coverage averages or total scores never override a requirement, critical mutant, critical seed, security finding or release gate.

### 10. Release gates and evidence preservation

Execute G-01 through G-15 exactly as `14-validation-and-release-plan.md` defines. Each Make target must write a structured result containing start/end/duration, exact command/working directory, environment/tool digest, exit status, bounded raw stdout/stderr paths, tests/findings/counts/threshold and artifact digests. Never claim a command ran unless you invoked it and inspected the actual exit status/output.

`make verify-release` must start from a clean documented entry point, use network-denied validation, and fail on any missing evidence file. A summary generator may read raw results but cannot invent/overwrite them. Failed runs remain preserved under a non-release directory.

After G-01–G-15 pass, create a read-only frozen candidate directory named by inventory digest. Do not modify it. Label it **Release candidate**, not market-release-ready.

### 11. Independent validation pass

Start a fresh Claude Code session/context and clean workspace. Give it the frozen source/release artifacts plus requirements, public behavior/schema, threat model and acceptance manifest, but not the implementer's explanatory narrative as an oracle. It must:

1. rebuild traceability independently and compare it;
2. generate 32 new invalid and 16 valid cases from fresh fixed seeds, including cross-threat compositions;
3. implement an independent canonical/archive decoder in validation-only code for differential comparison;
4. build from the source archive in the pinned clean environment;
5. rerun all verification classes and package-only smoke with network denied;
6. inspect every frozen package, image layer, SBOM, notice and checksum;
7. perform second SAST, vulnerability, dependency, license and secret audits;
8. rerun benchmarks three times and retain all samples;
9. attempt to promote every non-pass state, wrong type/subject, ablation output and substituted artifact;
10. corrupt/interupt/migrate/restore/rollback at new compositions;
11. run full/baseline/ablation corpus and verify causal degradation; and
12. emit G-16 machine-readable result against exact frozen digests.

This is independent Claude Code validation, not external certification. Any finding unfreezes/rejects the candidate; repair in a new version, rerun G-01–G-16 from the beginning, and retain the failed candidate evidence.

### 12. Accurate stop conditions and handoff

Use **Market-release-ready for the declared technical channel** only when frozen packaged artifacts pass G-01–G-16, every hard threshold, every requirement, and every security/license/recovery/lifecycle gate. It means technically ready as a local Linux CLI/source/OCI/capsule distribution, not published, certified, adopted, revenue-generating, or guaranteed safe.

If incomplete but no blocker, use the most accurate lower label and continue working; do not stop at a prototype while a safe in-scope next action remains. If a critical gate cannot execute, an external/human dependency appears, the central ablation fails, isolation fails, or equivalent prior art invalidates selection, stop as **Blocked** with:

- exact failed requirement/gate/test;
- actual command, exit status and evidence path;
- environment and artifact digests;
- root cause and repairs attempted;
- why an in-scope deterministic alternative is unavailable;
- which decision must reopen; and
- no claim of market readiness.

Owner-only post-build actions—name/trademark clearance, patent/FTO counsel, final public branding, download/registry account, upload/publish click, domain/DNS/TLS, public signing, payment/tax setup, support contact and customer discovery—must be listed in the final handoff but are not permitted to block or satisfy technical completeness.

Your final handoff must lead with the exact label, release inventory/digests, one-command verification result, corpus/baseline/ablation outcomes, security/license/SBOM result, performance/reproducibility result, independent-pass result, limitations and owner-only actions. Include links/paths to raw evidence. Do not hide negative results, contradictions or repaired failed candidates.

## END PROMPT

---

## Prompt integrity note

This prompt is a build contract, not evidence that Claude Code has executed it. Its only current accurate status is part of the AssureWeave **Concept** dossier.
