# Threat model

## Objective and non-claim

AssureWeave must fail closed when untrusted contracts, repositories, imported
evidence, archives, or project commands attempt to escape their declared
authority or corrupt the evidence decision.

It does **not** claim perfect isolation, absence of vulnerabilities,
universal correctness, or safety of arbitrary hostile code. The local
container engine, host kernel, Go toolchain, and the distributed AssureWeave
binary are trusted computing base components.

## Actors

Authorized local maintainer; untrusted repository contributor; malicious
contract, evidence, or capsule author; compromised project dependency or
runner image; another local OS user; fallible product maintainer.

There is no anonymous remote actor because there is no listener — but an
attacker can deliver a malicious repository or capsule to an authorized user,
and that is the primary delivery path this model addresses.

## Threats and controls

| ID | Threat | Control | Verified by |
|---|---|---|---|
| TH-01 | Contract embeds shell syntax to execute an extra command | Direct argv only; no implicit shell anywhere in the execution path | `TestNoImplicitShell`; SAST denylist |
| TH-02 | Relative path, symlink, hard link, duplicate entry, device node, or absolute path escapes a root | Paths validated against the ASCII grammar and resolved beneath a validated root; no link or device extraction; duplicates rejected; source read-only | `TestPathTraversalRefused`, `TestReadRejectsEachUnsafeNameForm`, capsule fuzzing |
| TH-03 | Project process reaches the network or inherits a credential | `--network=none`; explicit minimal environment; no socket mounts | `TestNetworkDenied` across TCP and DNS targets |
| TH-04 | Fork bomb, memory bomb, infinite output, archive bomb, deeply nested JSON | CPU, memory, PID, time, output, size, depth, and ratio limits; Go RE2; streaming reads | `TestResourceLimitsFailClosed`, `TestArchiveBombRejected`, decoder limits |
| TH-05 | Tests pass on source while packaged bytes are changed or substituted **by the build**, i.e. an honest issuer with a defective pipeline | Exact artifact hashing; fresh package-stage extraction; manifest entry digests; offline recomputation | `TestF10ArtifactSubstitution`; corpus P-03 family |
| TH-05b | A **bearer** of an issued capsule rewrites the artifact and evidence and reseals every internal digest | Partially controlled: `check` cross-checks the packaged report and fails closed on any disagreement, defeating incomplete forgeries. **Not fully controlled** — see residual risks. Out-of-band comparison (`check --artifact`) defeats it outright. | `tests/forgery/` (reproduces the independent pass's attacks) |
| TH-06 | Valid provenance supplied for the wrong or an incomplete claim | Evidence types cannot coerce; total claim paths; provenance satisfies only provenance obligations | `TestTypeCoercionRefused`, adapter type tests |
| TH-07 | Missing, skipped, stale, or failing evidence treated as neutral | Exhaustive eight states; total provider set; pass-only satisfaction; all-state counts in every report | Policy decision table; corpus P-01 family |
| TH-08 | Cached result replayed for a different input, environment, or subject | Identity covers contract, source, image, argv, environment, oracle, tool, and subject digests; freshness checked within one clock domain | Staleness tests; `TestNormalizedClockNeedsNormalizedInstant` |
| TH-09 | Process interruption leaves a partial result that appears committed | Journal phases, temp+fsync+rename, digest-on-read, committed-only resume | `TestF13InterruptedResume`, `TestTornJournalLineIgnored` |
| TH-10 | Imported JSON exploits parser or type confusion | Strict versions, schemas, and limits; originals retained as inert bytes; offline check never executes | Adapter tests; `FuzzCapsuleRead`; `FuzzParseContract` |
| TH-11 | Logs or imports contain API keys or private content | No secrets in core; environment allowlist; exact and pattern redaction before storage and again before packaging | `TestSecretsRedactedFromEvidenceAndCapsule`; secret-scan gate |
| TH-12 | HTML report injects script or deceptive links | Static no-script template, contextual escaping, no remote resources; plain JSON and text are authoritative | `TestHTMLEscapesAndNoScript` |
| TH-13 | Ablation result promoted as release evidence | Disjoint evidence type, embedded corpus digest, CLI guard, import rejection | `TestAblationCannotBePromoted`, `TestAblationCanNeverSatisfy` |
| TH-14 | Build dependency compromised or version drifts | Standard-library-only runtime; runner image built from in-repo bytes; clean build; SBOM; scans; three-root reproducible comparison | `make reproducible`, `make sbom-check`, `make licenses` |
| TH-15 | Another local user reads or modifies mutable evidence | `0700` roots, `0600` files, digest validation, no shared daemon | `TestStateRootIsUserPrivate` |
| TH-16 | Cleanup or uninstall follows a broad or ambiguous target | Explicit bounded target, dry run, confirmation digest, no glob or environment expansion, exported capsules excluded | `TestDestructiveOperationRequiresConfirmation`, `test-install.sh` |
| TH-17 | Recovery compensation overwrites last-good state | Copy-on-test fixtures, declared postcondition and compensation, quarantine, one compensation attempt | `TestRecoveryTransitionContainsFaults`, recovery oracle tests |
| TH-18 | A user reads "pass" as complete security or compliance | Bounded wording, embedded limitations, exact claim list, all-state reporting, no conformance claim | Documentation gate; `TestLimitationsAlwaysPresent` |

## Residual risks

| Risk | Why it remains | Treatment |
|---|---|---|
| **Capsule forgery by a bearer** | A capsule is unsigned and self-describing; every internal digest is unkeyed, so a bearer who rewrites the whole document consistently can produce a passing capsule for bytes that were never evidenced. This was demonstrated by the independent validation pass. | The report cross-check defeats incomplete forgeries and is regression-tested. Complete forgeries are defeated only by out-of-band comparison (`check --artifact`), which the documentation now requires for untrusted capsules. Detached signing is future work and is not claimed. |
| Container or kernel escape | Containers share a kernel and are trusted computing base | Adversarial tests, nonroot preference, disposable-VM recommendation for hostile code |
| Vacuous or omitted human-authored claim | Software cannot infer every intended requirement | Totality only over declared scope; review guidance; no universal assurance wording |
| Weak project-provided oracle | A closed oracle can still wrap a poorly designed command | Explicit oracle metadata, mutation and ablation examples; no claim that test validity is automatic |
| Local fixture differs from production | No production access by design | Release claim bounded to the included and local environment |
| Toolchain compromise | Compiler and build image are trusted | Official acquisition, checksums, minimal dependencies, reproducible builds; diverse-compiler verification out of scope |
| Pattern redaction is incomplete | Arbitrary secret shapes cannot all be recognized | Exact-value redaction, documented rules, and the standing instruction that core needs no secrets |
