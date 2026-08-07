# Claude Code closure proof

## Verdict

**Pass at design-contract level.** Claude Code can create every required repository/release artifact and execute every load-bearing verification step using documented file editing, command execution, local Docker, test tooling, and a pinned test-only browser container. No core requirement requires a human adjudicator, proprietary/private data, live account, secret, OAuth/webhook, paid API/cloud, special hardware, GPU, production system, external approval, or probabilistic model.

This is not a build result. If the environment inventory or any command below fails without an in-scope deterministic substitute, the status is **Blocked** and selection must reopen.

## Phase-0 capability contract

### Inspected official Claude Code facts

| Capability | Inspected evidence | Contract consequence |
|---|---|---|
| Read/edit files and codebases | Claude Code overview and tools reference describe reading, editing, searching and file operations [S-001,S-006]. | Claude Code owns all repository source, schema, fixture, documentation, script, lock and release-file creation. |
| Execute commands/tests | Overview, CLI and tools references document shell command execution [S-001,S-002,S-006]. | Builds, tests, scanners, benchmarks, archive inspection, servers and containers may be run and exit/output inspected. |
| Permissions | Permission rules can allow/deny tool and command classes [S-004]. | Required commands must be within configured authority; an approval can authorize a command but can never decide a product pass/fail result. |
| Sandboxing/security | Official docs describe filesystem/network isolation and security boundaries [S-003,S-005]. | Acquisition and verification phases can be separated; product additionally enforces its own OCI boundary. |
| Cloud environment | Official docs identify fresh Ubuntu 24.04, Docker/common development tools and approximate 4 vCPU/16 GB/30 GB [S-007]. | Target Linux x86-64; remeasure every value; product budgets use only 2 CPU/2 GiB/<8 GB. Approximate capacity is not guaranteed. |
| Web/browser surface | Claude Code web/browser features have account/surface/preview conditions [S-008]. | They are not load-bearing. Static-report tests run through a pinned local Playwright OCI image [S-074–S-076]. |
| Checkpointing | File edits can be checkpointed, but arbitrary shell effects are not automatically undone [S-009]. | Product recovery tests use disposable fixtures, journals and explicit rollback; no checkpointing claim. |

### Exact assumed environment

| Item | Assumption and hard bound | Build-start verification | Failure response |
|---|---|---|---|
| OS/architecture | Ubuntu 24.04 LTS, Linux x86-64. | `uname -a`; `/etc/os-release`; `uname -m`; record JSON. | Different Linux may proceed only after all clean/package tests; non-Linux blocks declared channel. |
| CPU | Approx. 4 available; product gates run with 2 CPU. | `nproc`; OCI `--cpus=2`; benchmark calibration. | <2 CPU blocks; no threshold inflation. |
| RAM | Approx. 16 GiB; product compile 512 MiB and execution 2 GiB. | `/proc/meminfo`; cgroup limit probe. | <2 GiB usable blocks full verification. |
| Disk | Approx. 30 GB; package workspace <8 GB, 512 MiB reserve. | `df -Pk` on exact workspace/temp roots. | Insufficient disk blocks before write. |
| GPU | None. | Verify no test selects GPU/model. | Any requirement for GPU rejects architecture. |
| Time | ≤45 minutes full G-01–G-15; independent pass repeats separately. | Monotonic timer and per-step raw durations. | Breach blocks or causes representation simplification; threshold stays. |
| Network | Allowed during `make bootstrap` only; all product and release gates rerun with egress disabled. | Network-namespace/packet canary and bootstrap log. | Core outbound attempt fails privacy/security gate. |
| Package ecosystems | Go 1.26.5; test-only npm lock for Playwright 1.62.0/axe-core 4.13.0; OCI images by digest. | Version/checksum/license inventory against official records [S-069,S-071,S-072,S-074–S-076]. | Unknown/unpinned/prohibited item blocks. |
| Container | Docker-compatible engine that enforces no-network, nonroot, caps, no-new-privileges, read-only mounts and resource limits. | `doctor` plus adversarial mount/network/process fixture. | No host fallback; missing enforcement blocks. |
| Browser engines | Chromium, Firefox and WebKit in official Playwright v1.62.0-noble test image; image is pinned by resolved digest. | Run trusted static-report smoke in all three; package version must match image [S-074,S-075]. | Browser report gate blocks; core does not switch to Claude browser preview. |
| External services | None. Local loopback server only for trusted generated report tests if file URL is insufficient. | Network audit enumerates listeners/connections. | Any live external dependency rejects core. |
| Credentials/permissions | No credentials. Repository/temp/state read/write, process execution and local Docker access only. | Scrub environment; synthetic user/state root; inspect Docker permission. | No production/admin escalation. Missing Docker authority blocks. |
| Artifact formats | ELF linux/amd64, tar/gzip source and `.awc`, OCI image-layout tar, JSON/NDJSON/text/static HTML, SPDX 3.0.1, SHA-256 manifest. | Create, parse with independent tools, install/smoke each. | Uninspectable/unreproducible artifact blocks. |

### Owner approval and hard exclusions

An owner may need to approve ordinary package/tool acquisition or Docker execution under their Claude Code permission policy. Approval grants execution authority only; expected outputs and tests remain objective. No external publication, registry login, code signing, domain, payment, legal decision, or production access occurs.

Hard exclusions are: model training/inference as oracle; GPU; private/proprietary training/test data; paid/proprietary API; live account/credential/OAuth/webhook; public network dependency after bootstrap; production repository without authorization; human participant/expert/certifier; legal/regulatory conclusion; specialized hardware; app-store/registry review; institution/network effect; and any critical “manual validation later.”

## Closure profiles

Each profile supplies the Gate-D fields. The exhaustive index after the table assigns **every** requirement in `11-product-requirements.md` to one profile; several requirements also have secondary module/test traces there.

| Profile | Implementation owner | Exact code/artifact | Dependency/data | Permission | Objective oracle | Executable command family | Environment/evidence artifact | Human/external party |
|---|---|---|---|---|---|---|---|---|
| CP-A CEIR/graph/oracle | Claude Code | `internal/ceir`, `canon`, `graph`, `oracle`; schemas; unit/property/fuzz/mutation tests; A-01,A-09,A-10 | Go 1.26.5 stdlib; generated JSON/graph corpus | Repository/temp read-write; local process | exact parse/error, canonical byte/digest, graph/path/state decision table, coverage/mutation/fuzz | `make typecheck test-unit test-property fuzz mutation` | Linux; JSON test reports, coverage, branch/mutation/fuzz records | None |
| CP-B isolated execution/recovery | Claude Code | `internal/runner`, `oci`; recovery fixtures; A-01,A-03,A-08,A-10 | Go stdlib; Docker engine; digest-pinned generated runner image/data | Local Docker, repository read, bounded temp write/process/signal | exit/signal/process/network/mount/state-tree/duration/resource observations | `make test-integration test-adversarial test-interrupt test-degraded test-lifecycle race` | Linux/Docker; container inspect, process census, Merkle/duration JSON | None; owner supplies project contract only in later use, not validation |
| CP-C store/capsule/lifecycle | Claude Code | `internal/store`, `capsule`, `check`; migration/backup scripts; A-04,A-10,A-11 | Go stdlib; generated files/archives; previous-schema fixtures | Workspace/state/temp read-write; no outside root | SHA-256, byte equality, atomic fault-point state, archive manifest/path/size, last-good Merkle root | `make test-integration test-corruption test-lifecycle reproducible` | Linux filesystem; fault matrices, manifests, digests, backups | None |
| CP-D standards adapters/SBOM | Claude Code | `internal/adapter/*`, versioned schemas/goldens, SPDX generator/validator; A-04,A-06,A-08,A-09 | Public final specs and legally redistributable/generated minimal fixtures [S-023,S-027,S-034,S-043] | File read/write only | schema/type/subject/version/loss-map/reconciliation | `make test-contract sbom-check` | Offline; adapter results, original digests, SPDX validation | None |
| CP-E CLI/report/diagnostics/ablation | Claude Code | `cmd/assureweave`, `internal/cli/report/diff/ablate`; A-01,A-05,A-10 | Go stdlib/templates; frozen corpus | Local process/files; no service | exit/error schema, cross-format equality, confusion matrices, promotion rejection | `make test-e2e test-metamorphic test-adversarial` | Linux; golden outputs, report/ablation JSON | None |
| CP-F performance/resource | Claude Code | benchmarks, limit fixtures, `tools/bench`; A-10 | Generated 1k/10k graphs, 256-MiB capsule, OCI cgroups | Docker/process/time/resource observation | p95/RSS/elapsed/max thresholds with all samples | `make benchmark-gate` | 2-CPU/512-MiB compile and 2-GiB execution; raw JSON | None |
| CP-G security/supply chain | Claude Code | path/secret/network/adversarial harness; tool lock; scanner configs; SBOM/notices; A-06,A-10,A-12 | Pinned govulncheck 1.1.4, golangci-lint 2.12.2, Go tools; generated attack/secret fixtures; image inventory | Docker, local scans; network only bootstrap | zero network/outside write/secret; zero unresolved critical/high; complete known licenses/components | `make sast test-adversarial audit-no-listener vuln secrets licenses sbom-check` | Clean Linux/Docker; scan SARIF/JSON, inventories, license report | None; qualified legal review not needed for code/license-policy test |
| CP-H privacy/local data | Claude Code | env/path/retention/redaction/data-classification tests/docs; A-01,A-04,A-07,A-10 | Generated synthetic tokens/data; no personal data | Local private state root; network namespace | zero connection/leak/outside write; exact retention set; schema-field audit | `make test-privacy secrets test-lifecycle` | Synthetic user/root; packet/file/secret results | None |
| CP-I accessibility/browser | Claude Code | static HTML/CSS template; Playwright/axe test-only project; snapshots; A-05,A-10 | Playwright 1.62.0 image/package, axe-core 4.13.0, trusted generated reports [S-074–S-076] | Docker; local file/loopback only; no external sites | three-browser DOM/keyboard/viewport; axe serious/critical=0; pixel baseline; limitation text | `make test-browser test-a11y test-visual` | Pinned image digest; browser JSON/screenshots/diffs | None; complete WCAG judgment expressly excluded |
| CP-J build/package/release | Claude Code | Makefile, build images, lockfiles, source/static/OCI packages, checksums, provenance, validation scripts; A-01–A-12 | Pinned Go/tools/npm/images; repository/generated fixtures | Docker, files, bootstrap network only | clean exit, three-run byte/content identity, checksum, package install/smoke, artifact inventory | `make bootstrap release verify-release freeze-release independent-validate` | Clean Ubuntu 24.04; raw build/test logs, checksums, SBOM, trace | None; external publish not required |
| CP-K documentation/policy audit | Claude Code | README, user/admin/architecture/threat/runbook/limitations/changelog/release/support docs; A-07,A-12 | Dossier, schemas, generated CLI reference; no external content decision | Files/local command execution | nonempty/topic/link/surface parity; tutorial command exit/output; no forbidden claim | `make docs-check docs-test package-audit` | Clean local example; link/content/audit JSON | None; owner later supplies real public contact/name/license choice before external publication |

## Exhaustive requirement-to-closure index

Every listed ID inherits all fields of its profile. No range notation is used to conceal an unmapped item.

| Profile | Requirement IDs |
|---|---|
| CP-A | FR-001, FR-002, FR-003, FR-004, FR-005, FR-006, FR-007, FR-008, FR-009, FR-010, RL-003, DR-001, DR-002, DR-004 |
| CP-B | FR-011, FR-012, FR-013, FR-014, FR-017, FR-023, FR-024, FR-030, FR-031, RL-004, RL-005, RL-007, SR-001, SR-002, SR-003, SR-004 |
| CP-C | FR-015, FR-016, FR-018, FR-019, FR-022, FR-029, FR-032, RL-001, RL-002, RL-006, RL-008, DR-003, DR-005, DR-006, LC-005, LC-006, LC-007, LC-008, LC-009 |
| CP-D | FR-020, FR-021, IN-001, IN-003, IN-004, IN-005, IN-006 |
| CP-E | FR-025, FR-026, FR-027, FR-028, FR-033, OB-001, OB-002, OB-003, OB-004, OB-005 |
| CP-F | PR-001, PR-002, PR-003, PR-004, PR-005 |
| CP-G | SR-005, SR-006, SR-007, SR-008, SR-009, SR-010, SR-011, SR-012 |
| CP-H | PV-001, PV-002, PV-003, PV-004, PV-005 |
| CP-I | AX-001, AX-002, AX-003, AX-004, AX-005, AX-006 |
| CP-J | IN-002, LC-001, LC-002, LC-003, LC-004, LC-010, REL-001, REL-002, REL-004, REL-005, REL-006 |
| CP-K | DOC-001, DOC-002, DOC-003, DOC-004, DOC-005, DOC-006, REL-003, REL-007 |

Count audit: 33 FR + 5 PR + 8 RL + 12 SR + 5 PV + 6 AX + 6 IN + 6 DR + 5 OB + 10 LC + 6 DOC + 7 REL = **109 requirements**. The index lists all 109 exactly once. A machine audit must parse both files and fail on missing, duplicate, or unknown IDs.

## Capability-to-test proof

| Load-bearing result | Why Claude Code can implement it | Why pass/fail is objective |
|---|---|---|
| CEIR syntax/canonical graph | File creation plus Go parser/serializer/graph algorithms. | Known-answer bytes, invalid corpus and deterministic digests. |
| Command evidence | Shell/container execution is documented; product invokes local Docker. | Exit/signal/stdout/file/JSON/resource observations and closed comparators. |
| Isolation | Docker is present in official cloud baseline and flags are machine-inspectable [S-007]. | Canary writes/network/processes either occur or do not; source/last-good digests compare. |
| Artifact binding | Go SHA-256/archive support and local packaged bytes. | One-byte mutation must change digest and fail exact subject. |
| Recovery | Local disposable filesystem/state fixtures and process interruption. | Pre/post/last-good Merkle roots, logical JSON equality, exit and duration. |
| Standards imports/SBOM | Public specs, generated/golden JSON, deterministic validators. | Exact schema/version/type/subject/loss and file reconciliation. |
| Security/privacy | Local static/adversarial tools, scrubbed environment and network-disabled containers. | Zero findings/connections/secrets/outside changes with raw scanner/fixture outputs. |
| Accessibility/browser subset | Pinned official Playwright browsers and axe package, test-only [S-074–S-076]. | DOM/focus/overflow/axe/pixel tests; no human conformance oracle. |
| Reproducibility | Separate clean workspaces, fixed inputs/epoch and checksums. | Byte/digest equality, not tool reputation. |
| Multi-problem leverage | Same corpus under full and ablated implementation. | Per-family confusion matrices and predeclared percentage-point deltas. |
| Market technical readiness | Complete package/lifecycle/docs checks on release artifacts. | G-01–G-16; market adoption itself remains outside claim. |

## Deterministic substitutes for optional boundaries

| Optional integration | Versioned adapter | Local substitute/contract test | Failure behavior | Excluded claim until real test |
|---|---|---|---|---|
| GitHub checks/attestations | File importer/exporter only in first release. | Generated GitHub-like status fixture plus standard in-toto/SLSA file. | Unsupported payload invalid; core native evidence continues. | No claim that a live GitHub status was posted/verified. |
| Evidence Pack | Experimental file mapping to inspected v1.0 base. | Generated pack/map/loss fixtures; native `.awc` remains canonical. | Mapping failure explicit; core unaffected. | No semantic-profile conformance claim. |
| Sigstore/public signing/transparency | Future signer/verifier adapter. | Local deterministic test key only, labeled test; SHA-256 offline integrity remains core. | No signature means no identity assertion; behavioral verdict unchanged. | No public identity/transparency claim. |
| CI vendors | Invoke static CLI and consume exit/JSON. | Local shell harness simulates job workspace/status. | CI integration fails job; binary remains usable locally. | No vendor-specific compatibility before real contract tests. |

No optional integration can satisfy a core requirement or improve `release_pass` merely by being signed/present.

## Build artifact closure

Claude Code must create and verify:

- all Go source/tests/tools, schemas, generated fixtures and lockfiles;
- static linux/amd64 binary and its internal version/build record;
- source tar and reproducible build instructions;
- OCI image-layout tar and digest-pinned runner/build/test image records;
- `.awc` capsule containing exact example artifact/evidence/reports/limitations/SBOM;
- JSON/text/static HTML reports;
- SPDX 3.0.1 SBOM, third-party/license notices, provenance, SHA-256 checksums;
- installation, update/migration, backup/restore, rollback, uninstall, security, incident, architecture and user docs;
- raw/machine-readable G-01–G-16 evidence and traceability matrix.

Every format can be created and inspected locally. Public signature, registry publication and external hosting are not part of completeness.

## Closure failure conditions

Return to candidate selection or report **Blocked** if:

- actual environment cannot run the pinned Go or Docker/browser containers within permission/resource budget;
- a required acquisition cannot be checksum/identity/license pinned or included in the reproducible offline bundle;
- a core test needs a credential, live service, production data, person or model judge;
- container constraints cannot be enforced or adversarial fixtures escape;
- standards fixture terms prevent legal redistribution and generated substitutes are insufficient;
- branch/mutation/corpus/ablation or packaged-artifact oracle cannot be implemented objectively;
- a critical gate is unavailable and proposed as manual follow-up; or
- any owner-only action is discovered to change whether the product core works.

The design currently contains no such item. That verdict remains falsifiable at environment inventory and every phase change.
