# Security, privacy, and supply-chain specification

## Security objective and non-claim

AssureWeave must fail closed when untrusted contracts, repositories, imported evidence, archives, or project commands attempt to escape their declared authority or corrupt the evidence decision. It does **not** claim perfect isolation, absence of vulnerabilities, universal software correctness, compliance certification, or safety of arbitrary hostile code. The local container engine, kernel, Go toolchain, and distributed AssureWeave binary are trusted computing base components.

## Standards applicability baseline

| Baseline | Current inspected status | Applicability and implementation decision |
|---|---|---|
| NIST SSDF 1.1, SP 800-218 | Final; NIST's publications page distinguishes a newer 1.2 draft [S-021, S-022]. | Normative process baseline for source protection, provenance, dependency review, verification, vulnerability response, and release integrity. Draft 1.2 is informative only. |
| OWASP ASVS 5.0.0 | Current project release shown by official project [S-035]. | No web service/auth/session/API exists. Applicable input validation, file handling, logging, dependency, and configuration principles are mapped; web-only controls are N/A by architecture, not skipped tests. |
| OWASP AISVS 1.0 | Final 2026-06-24 in official project materials [S-036]. | **Not applicable to core:** no AI/ML model, prompt, embedding, training data, inference endpoint, or probabilistic decision. If an AI feature is later added, architecture and gates must reopen. |
| WCAG 2.2 | W3C Recommendation [S-037]. | Static HTML report gets automated semantic/keyboard/viewport checks. Complete conformance is not claimed because W3C says tools cannot evaluate all criteria [S-038]. CLI remains the complete primary interface. |
| SLSA 1.2 | Approved specification [S-023]. | Use its provenance model/threat vocabulary and emit/import provenance. No SLSA level is claimed until an eligible build platform and all level requirements are verified. |
| SPDX 3.0.1 | Inspected final specification [S-034]. | Required machine-readable SBOM release artifact and license/component inventory. |
| SARIF 2.1.0 | OASIS final standard [S-043]. | Strict optional evidence import; not an execution oracle by itself. |
| OCI | Open container standards and image/distribution/runtime projects [S-073]. | Local isolated runner/release image format; exact runtime capability tested, not assumed. |

## Assets, actors, and trust assumptions

| Asset | Desired property | Principal threats |
|---|---|---|
| Host repository and user files | No unauthorized modification/read outside declared source; source mounted read-only. | Malicious command, symlink/path escape, container breakout, deletion bug. |
| Evidence and graph | Integrity, complete non-positive states, correct type/subject, availability for audit. | Fabrication, overwrite, truncation, stale replay, contradiction suppression, cache poisoning. |
| Final artifact/capsule | Exact subject binding, deterministic bytes, offline verifiability. | Substitution, ambiguous archive path, digest confusion, signature/provenance laundering. |
| Secrets | Never required for core; no output/package disclosure. | Environment inheritance, logs, imported files, report injection, committed token. |
| Local resources | Bounded CPU, RAM, process, disk, output, archive expansion, time. | Fork bomb, decompression bomb, infinite output, huge graph, regex/input DoS. |
| User decision | Accurate pass/non-pass with limitations. | False assurance, averaged critical failure, misleading name/report, ablation promotion. |
| Build/release chain | Pinned/reproducible inputs, known licenses/vulnerabilities, checksums/SBOM. | Dependency compromise, tool drift, malicious action, unpinned image, build/source mismatch. |

Actors are: authorized local maintainer; untrusted repository contributor; malicious contract/evidence/capsule author; compromised project dependency/runner image; other local OS user; and fallible product maintainer. No anonymous remote actor exists because there is no listener, but an attacker can deliver a malicious repository or capsule to an authorized user.

## Threat model and control trace

| Threat ID | Threat/abuse path | Impact | Prevention/detection | Control and test | Residual risk |
|---|---|---|---|---|---|
| TH-01 | Contract embeds `;`, substitution, newline, or shell syntax to execute an extra command. | Host/container unauthorized effect. | Direct argv only; no shell; display escaping. | SC-01; FR-011; T-RUN-001 | Invoked program may itself parse dangerous arguments; isolated container remains required. |
| TH-02 | Relative path, symlink, hard link, duplicate archive entry, device node, or absolute path escapes root. | Read/write arbitrary host file. | Resolve beneath validated root; no symlink/device extraction; duplicate reject; read-only source. | SC-02; SR-003,SR-005; T-SEC-003,T-SEC-005 | Kernel/runtime defect could bypass container. |
| TH-03 | Project process reaches network or inherits credential. | Exfiltration/remote effect/nonreproducibility. | `--network=none`; minimal explicit environment; no socket mounts; test DNS/TCP/UDP. | SC-03; SR-001,PV-001; T-SEC-001,T-PRIV-001 | Container engine/kernel or owner-added mount can defeat boundary; `doctor` cannot guarantee hostile-kernel safety. |
| TH-04 | Fork bomb, memory bomb, infinite output, sleep, archive bomb, deeply nested JSON/regex. | Denial of service/disk exhaustion. | CPU/memory/pids/time/output/file/size/depth/ratio limits; Go RE2; streaming reads. | SC-04; SR-004,DR-001; T-SEC-004,T-DATA-001 | Host may experience transient load within caps. |
| TH-05 | Test passes on source; packaged bytes are changed/substituted. | False release pass. | Hash exact included artifact; fresh package smoke; manifest entry digest; offline recomputation. | SC-05; FR-016–FR-019; T-BIND-001,T-BIND-002,T-CHECK-001 | A test may still be semantically weak; product guarantees binding, not exhaustive behavior. |
| TH-06 | Attacker supplies valid provenance or signed pack for wrong/incomplete claim. | Provenance laundering/false assurance. | Evidence types cannot coerce; total claim path; provenance satisfies only provenance obligation; signatures optional. | SC-06; FR-007,FR-009,FR-021; T-TRACE-001,T-ADAPT-002 | Contract author may omit a necessary claim; declared completeness only. |
| TH-07 | Missing/skipped/stale/failing evidence is omitted or treated as neutral. | False pass. | Exhaustive eight states; total provider set; non-pass-only semantics; state counts. | SC-07; FR-008–FR-010,OB-005; T-EVID-001..003,T-OBS-005 | Malicious oracle can return exit 0; closed oracle validates outcome only as declared. |
| TH-08 | Content-addressed cache result replayed for different input/environment/subject. | Stale false pass. | Cache key covers contract, input/source/image/argv/env/oracle/tool/subject; freshness checked. | SC-08; DR-004,RL-003; T-DATA-004,T-REL-003 | Undeclared environmental input cannot be keyed; secure docs require explicit declarations. |
| TH-09 | Process interruption leaves a partial result that appears committed. | Corrupt/false evidence. | Journal states, temp+fsync+rename, digest-on-read, committed-only resume. | SC-09; RL-001,FR-031; T-REL-001,T-RESUME-001 | Sudden hardware/filesystem failure can lose writes; detection/restore, not durability guarantee. |
| TH-10 | Imported JSON exploits parser/type confusion or triggers execution. | Code execution, false evidence, DoS. | Strict versions/schema/limits; originals are data; offline check never executes/plugins. | SC-10; FR-020–FR-022,SR-006,SR-012; T-ADAPT-001..003,T-SEC-006,T-SEC-009 | Parser implementation bug remains; fuzz/mutation required. |
| TH-11 | Logs/imports contain API keys or private content. | Secret/privacy disclosure in capsule/report. | No secrets in core; allowlist env; exact/pattern redaction; classified file exclusion; second package scan. | SC-11; SR-007,SR-008,PV-003; T-SEC-007,T-SEC-008,T-PRIV-003 | Pattern redaction is incomplete for arbitrary secrets; owner must not supply them. |
| TH-12 | HTML report injects script/markup or deceptive links. | Local content execution/phishing. | Static no-script template, contextual escaping, CSP meta where applicable, no `javascript:`/remote resource, JS-disabled test. | SC-12; FR-025,AX-003–AX-005; T-REPORT-001,T-AX-003..005 | Browser handling of local files differs; plain JSON/text are authoritative. |
| TH-13 | Attacker promotes validation ablation result as release evidence. | Deliberately weakened assurance passes. | Disjoint evidence type, embedded corpus digest, CLI guard, import rejection, release manifest prohibition. | SC-13; FR-027,FR-028; T-ABL-001,T-ABL-002 | Screenshots/prose could misrepresent result outside software; reports watermark it. |
| TH-14 | Build dependency/action is compromised or version drifts. | Malicious release. | Standard-library runtime, pinned tool lock/image digest, clean build, SBOM, vulnerability/license/secret scans, reproducible comparison. | SC-14; SR-009–SR-011,REL-001–REL-005; T-SUP-001..003,T-RELEASE-001..005 | Compiler/toolchain compromise is in TCB; diverse toolchain verification is not claimed. |
| TH-15 | Other local user reads/modifies mutable evidence. | Privacy/integrity loss. | `0700/0600`, owner checks, digest validation, no shared daemon. | SC-15; PV-003,RL-006; T-PRIV-003,T-REL-006 | Root/compromised user account can bypass. |
| TH-16 | Cleanup/uninstall follows broad/ambiguous target. | Irrecoverable deletion. | Explicit normalized bounded target, dry-run, confirmation digest, no glob/environment expansion, exported capsule exclusion. | SC-16; FR-032,LC-008; T-CLEAN-001,T-LIFE-008 | Authorized user can manually delete data; outside product boundary. |
| TH-17 | Recovery compensation overwrites last-good state. | Data loss/longer outage. | Test copy only, declared post/compensation, atomic pointer, quarantine, one compensation attempt. | SC-17; FR-023,FR-024,LC-006,LC-007; T-REC-001,T-REC-002,T-LIFE-006,T-LIFE-007 | Production systems may behave differently; local claim only. |
| TH-18 | User interprets “pass” as complete security/compliance. | Unsafe release decision/external harm. | Bounded wording, limitations digest, exact claim list, all-state report, no conformance claim, docs tests. | SC-18; DOC-001,AX-006,REL-006; T-DOC-001,T-AX-006,T-RELEASE-006 | Users can ignore limitations; UI minimizes ambiguity but cannot control marketing outside artifact. |

## Security controls

| ID | Control | Default | Verification artifact |
|---|---|---|---|
| SC-01 | Shell-free direct argv and closed oracle language. | Mandatory/no override. | `security/command-injection.json`, T-RUN-001. |
| SC-02 | Root-bounded paths, no unsafe archive types, read-only source. | Mandatory/no override. | path/fuzz corpus and container mount inspection. |
| SC-03 | No network/socket/credential inheritance. | Mandatory for core; no network enable flag in first release. | packet/DNS fixtures and environment dump diff. |
| SC-04 | Compile-time hard resource maxima plus lower per-contract caps. | Mandatory. | limit-matrix JSON. |
| SC-05 | Final artifact bytes embedded and hashed; package-stage execution. | Mandatory. | package substitution matrix. |
| SC-06 | Typed evidence/subject separation and total claim paths. | Mandatory. | trace/type-confusion matrix. |
| SC-07 | Eight-state fail-closed lattice and explicit contradiction. | Mandatory. | decision-table mutation results. |
| SC-08 | Complete deterministic cache/freshness key. | Cache off for recovery/security by default. | cache metamorphic report. |
| SC-09 | Atomic journal/store, committed-only resume, digest on read. | Mandatory. | enumerated fault-point report. |
| SC-10 | Strict bounded adapters; no plugin/exec/network in check. | Mandatory. | fuzz/strace-or-equivalent audit. |
| SC-11 | No-secret core, allowlisted environment, double redaction/package scan. | Mandatory. | seeded-secret matrix and final scan. |
| SC-12 | Escaped static no-script report and plain-text authority. | Mandatory. | browser/security headers/URI audit. |
| SC-13 | Cryptographically/domain-separated ablation result type. | Mandatory. | attempted-promotion tests. |
| SC-14 | Pinned clean build, minimal dependencies, SBOM/scans/checksums/reproducibility. | Mandatory. | supply-chain audit JSON. |
| SC-15 | Private local modes and ownership validation. | Mandatory. | permission matrix. |
| SC-16 | Destructive-action target proof/dry-run. | Mandatory. | cleanup/uninstall matrix. |
| SC-17 | Copy-on-test recovery, atomic last-good pointer, quarantine. | Mandatory. | recovery fault report. |
| SC-18 | Claim-bound reporting and limitation integrity. | Mandatory. | documentation/report content audit. |

## Abuse cases

- **Fabricate trust:** a contributor writes an obligation that echoes “pass.” AssureWeave can prove only that the declared oracle passed; author/reviewer must reject a vacuous contract. The included validation detects known vacuous examples but no universal test-quality oracle is claimed.
- **Evidence flooding:** a contract declares thousands of redundant obligations to hide a failure. Counts/limits apply, each critical non-pass is listed first, and no average score controls release.
- **Suppression by scope:** a user marks a real control noncritical. The capsule preserves declared criticality and trace but cannot infer intent. Governance outside the software remains an adoption risk, not hidden automation.
- **Malicious archive delivery:** an attacker sends `.awc` with traversal, duplicate names, bomb ratio, forged manifest, or HTML payload. Offline check streams under limits, never executes archive content, and static reports are re-rendered from normalized data rather than trusted.
- **Hostile repository:** contributor code attempts fork/network/source write/secret enumeration. The runner denies/caps and records error. For genuinely hostile public code, documentation recommends disposable VM defense in depth.
- **Ablation laundering:** a user renames an ablation report as normal evidence. Domain-separated schema/type and release verifier reject it.
- **Marketing misuse:** owner claims “certified secure.” Machine limitations and docs contradict this, but external marketing remains owner responsibility and invalidates the honest market thesis.

## Data classification and retention

| Class | Examples | Storage/package rule | Default retention |
|---|---|---|---|
| Public product metadata | Version, schema, error codes, tool licenses. | May be in reports/capsule. | Release lifetime. |
| Project-sensitive | Source path aliases, command names, test names, output, artifact bytes. | Local only; exact authorized content may be in exported capsule; absolute host paths stripped. | 20 mutable runs/30 days; exported capsule owner-controlled. |
| Security-sensitive | Vulnerability findings, attack fixture results, environment names. | Local private modes; redacted report; included only when contract permits. | Same, with explicit pin/export. |
| Secrets/prohibited | API keys, passwords, private keys, tokens, credentials. | Not required; detected values redacted; classified file blocks packaging and release. | Must not be retained; raw runner environment excludes them. |
| Personal data | None required by product. User could put it in project output. | Treated as project-sensitive; no external transfer; docs prohibit inclusion in shared capsule without owner review. | Same local default. |

Deletion is not secure erasure: filesystem copies/backups may persist. The product promises bounded selection and removal from its managed root, not physical-media sanitization.

## Input validation and output encoding

- Decode bounded bytes with duplicate-key detection before typed unmarshal.
- Reject unknown critical fields, invalid UTF-8, non-ASCII identity/path, overflow, fractional identity numeric values, excessive nesting/count/string/size, unsupported versions, and wrong media types.
- Normalize/resolve paths without trusting archive order; never write a symlink/hard link/device/FIFO/socket.
- Treat imported filenames, tool names, messages, stdout and stderr as data. JSON encoder handles JSON; text escapes controls and uses visible delimiters; HTML template contextual escaping plus an allowed `https`-only link scheme and no remote assets.
- Regex uses Go RE2 and bounded inputs, preventing backtracking complexity. No general expression evaluator exists.
- Redaction happens before disk persistence and again before capsule/report creation; raw secret-bearing output cannot be claimed safe merely because the report is clean.

## Supply-chain and build provenance

1. Fetch exact Go 1.26.5/tool releases through documented official mechanisms and record artifact digests; run in a clean network-enabled acquisition stage only.
2. Vendor no third-party runtime code. Keep a machine-readable `tools.lock.json` for `govulncheck v1.1.4` and `golangci-lint v2.12.2`, with source URL, checksum, license and use scope.
3. Run formatting, vet, lint, tests, fuzz, race, mutation, secret/license/vulnerability scans before packaging. CVE-2025-30066 demonstrates that build actions themselves can be compromised; no mutable third-party CI action is required for local verification [S-019].
4. Build in a pinned OCI image by digest, with network disabled after acquisition and a fixed `SOURCE_DATE_EPOCH`.
5. Generate SPDX 3.0.1 JSON for runtime contents and separate build-tool entries [S-034]. Validate schema and reconcile every archive path/component.
6. Repeat clean build three times from separate directories; compare binary/source/OCI metadata and bytes according to the reproducibility contract [S-040]. A mismatch fails.
7. Generate checksums, then install/smoke the checksummed packaged artifacts. Never substitute source-tree results.
8. Freeze candidate artifacts read-only and perform a fresh requirements-driven validation, second scan, benchmark and ablation.

The first release may generate local SLSA-compatible provenance but makes no SLSA level claim. Signing and transparency logs are optional; they cannot establish behavior by themselves [S-024, S-029].

## Logging and redaction

- Default logs: stage, stable ID, monotonic duration, outcome class, byte counts, digests, safe error code. Command arguments and output are excluded unless `--diagnostic-output` is explicit.
- Redaction sources: exact operator-supplied secret values held only in memory; well-formed private key blocks; documented high-confidence token formats; environment keys matching secret-name policy. Tests contain synthetic tokens for every rule.
- Redaction marker includes stable rule ID and count, not a hash of short secrets that might enable guessing.
- If output was truncated or redaction parser fails, evidence state becomes `invalid/error` according to stage; never silently drops bytes then passes a full-output oracle.
- No remote monitoring/alerts exist. Local NDJSON may be consumed by owner tooling through an optional adapter outside core.

## Denial-of-service limits

Hard compile-time maxima are documented in architecture. Per-contract limits may only reduce them. The runner kills process descendants and removes tmpfs; archive checking streams and accounts both compressed/expanded bytes; JSON nesting/counts are tracked before allocation; output uses bounded ring/buffer with a non-pass truncation flag; graph algorithms remain linear/log-linear; parallel workers cap at eight; disk free space is checked before writes and reserved margin is 512 MiB. A limit breach is a stable `SECURITY_POLICY` or `INFRASTRUCTURE_ERROR`, never partial success.

## Vulnerability response and update policy

| Severity | Maintainer action target after confirmed in-scope report | Release rule |
|---|---|---|
| Critical | Acknowledge within 2 business days; containment/advisory target 3 calendar days; fixed release target 7 days where technically feasible. | Withdraw affected artifacts/checksums and mark releases blocked; no guarantee if facts are incomplete. |
| High | Acknowledge 3 business days; remediation target 14 calendar days. | No new release with unresolved finding. |
| Medium/low | Triage within 10 business days; batch into next supported release with rationale. | Track in machine-readable risk register. |

These are support-policy targets, not promises of exploit-free delivery. Reports use a published `SECURITY.md` process; public email/account setup is an owner-only publication action, so pre-publication documentation provides local issue-report instructions without naming an email address. Release documentation must not invent an address.

Support window hypothesis: current and immediately previous minor release for twelve months after a real release date; security fixes may require upgrade. Because no actual release date exists, this is a policy to instantiate, not a current calendar promise.

## Incident and rollback runbook

1. **Detect/classify:** preserve report/capsule/checksum, product version, exact command, and safe diagnostics; do not rerun destructively.
2. **Contain:** stop using affected binary/capsule; revoke no credentials because none are core; if container escape suspected, isolate the host and follow owner incident policy.
3. **Verify:** reproduce in disposable clean environment against frozen fixture; compare artifact checksum and SBOM; run targeted fuzz/adversarial test.
4. **Rollback:** install last known-good checksummed binary; run `doctor`; validate state-schema compatibility; restore digest-verified backup if needed; exported capsules remain immutable.
5. **Repair:** add a failing regression/fuzz seed before code change; after two same-signature failures, change representation/architecture; run full validation.
6. **Release:** build three times, rescan, package, smoke, document impact/limitations, generate new checksums/SBOM; never overwrite the old version.
7. **Learn:** update threat model, evidence ledger, requirement/test trace and residual-risk record. External notification/publication is owner-only.

## Residual risks

| Risk | Likelihood/impact evidence state | Why it remains | Release treatment |
|---|---|---|---|
| Container/kernel escape | Likelihood not established; impact high. | Containers share a kernel and are TCB. | Adversarial tests, rootless preference, hostile-code VM recommendation; zero known high/critical findings required. |
| Vacuous or omitted human-authored claim | Likelihood not established; impact potentially high. | Software cannot infer every intended requirement. | Totality only over declared scope; example/review guide; no universal assurance wording. |
| Weak project-provided test oracle | Current tests require review [S-018]; exact frequency unknown. | Closed oracle can still wrap a poorly designed command. | Explicit oracle metadata, mutation/ablation examples; no claim that test validity is automatic. |
| Local fixture differs from production | Certain possibility; magnitude case-specific. | No production access and closure forbids field validation. | Release claim bounded to included/local environment. |
| New prior art/patent scope | Unknown. | Search is bounded and not legal analysis. | Repeat search; owner counsel before IP claims. |
| Accessibility barriers not machine-detectable | Established by W3C [S-038]. | Static HTML is supporting interface. | CLI completeness, automated subset, limitation; no WCAG conformance claim. |
| Toolchain compromise | Likelihood not established; impact high. | Compiler/build image are trusted. | Official acquisition, checksums, minimal deps, reproducible builds; diverse compiler verification out of scope. |
| Commercial misuse/overclaim | Likelihood not established. | Owner controls external marketing. | Accurate embedded limitations; market thesis invalidated by overclaim, but code cannot police external speech. |

No residual risk is hidden by an average. If a known critical/high security finding remains in core or release artifacts, market-release-ready is forbidden.
