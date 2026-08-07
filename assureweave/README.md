# AssureWeave

**Status: Release candidate for the declared technical channel** — see
[Accurate status](#accurate-status) for exactly what that does and does not mean.

AssureWeave is a local-first command-line compiler for change evidence. You
give it a machine-readable contract describing what a change claims, and it
refuses to issue a passing capsule unless every required behavior, security
control, provenance binding, trace link, and recovery obligation has current
executable evidence tied to *the exact packaged artifact*.

It runs on one machine. No account, credential, network connection,
telemetry, listening port, database, or model is involved at any point.

```
assureweave init --example          # a real, generated example project
assureweave lint    --contract assureweave.json
assureweave compile --contract assureweave.json --out assureweave.lock.json
assureweave verify  --lock assureweave.lock.json
assureweave pack    --lock assureweave.lock.json --out example.awc
assureweave check   example.awc     # offline verdict; see "What check establishes"
```

## Why this exists

A green CI check tells you that some commands exited zero. It does not tell
you *what was checked*, whether the checks were skipped, whether their inputs
are still current, or whether any of it describes the bytes you are about to
ship. Provenance attestations tell you where an artifact was built, not what
it does. Requirements-tracing tools record links that drift from the code.
Recovery procedures are documented separately from release evidence, and are
often untested.

AssureWeave addresses those four gaps with one mechanism, the **Change
Evidence Intermediate Representation (CEIR)**: a typed, change-scoped graph
from problems and claims through requirements, modules, and obligations to
evidence and the final artifact. The compiler refuses any contract whose
critical claims lack a total path to exact final-artifact evidence, and the
evaluator refuses any evidence state other than a fresh, valid, correctly
typed, non-contradicted pass bound to the artifact you actually packaged.

## What `check` establishes, and what it does not

`check` re-derives the verdict from the capsule: it recompiles the packaged
contract, recomputes every digest, re-evaluates every evidence record, and
cross-checks the packaged report. It establishes that **the capsule is
internally consistent and its evidence binds to the artifact bytes the
capsule carries**.

It does **not** establish authenticity. A capsule is an unsigned,
self-describing document. A bearer who controls the file can replace the
artifact, edit the evidence, and reseal the manifest — every internal digest
is unkeyed, so it recomputes. The cross-checks catch incomplete forgeries
(this is how an independent validator's minimal attack is defeated), but no
unsigned document can resist a bearer who rewrites all of it consistently.

**For a capsule obtained from a source you do not trust, compare against
independently obtained artifact bytes:**

```
assureweave check example.awc --artifact ./artifact-from-your-own-build.tar.gz
```

That comparison is out-of-band and defeats substitution outright. This
boundary was found by the independent validation pass and is recorded in
[validation/g16/G-16-independent-pass.md](validation/g16/G-16-independent-pass.md).

## The eight evidence states

Evidence is never a boolean. Every obligation resolves to exactly one of:

| State | Meaning | Satisfies a critical obligation? |
|---|---|---|
| `pass` | The declared oracle ran and met its threshold. | Only if fresh, valid, correctly typed, non-contradicted, and correctly bound. |
| `fail` | The oracle ran and the threshold was not met. | No |
| `missing` | No evidence record exists. | No |
| `skipped` | Declared execution did not run (for example, a dependency failed). | No |
| `stale` | Inputs, source, graph, image, or artifact no longer match. | No |
| `invalid` | Malformed, ambiguous, wrong-typed, or impermissibly truncated. | No |
| `contradictory` | Current suitable results conflict and policy cannot resolve them. | No |
| `error` | The runner, engine, or infrastructure failed or timed out. | No |

Absence is never success. A score never overrides a critical non-pass.

## How obligations run

Every project command runs as **direct argv in a constrained local OCI
container** — never through a shell:

```
--network=none  --user=65532:65532  --cap-drop=ALL
--security-opt=no-new-privileges  --read-only
--pids-limit --memory --cpus
--mount type=bind,src=<source>,dst=/src,readonly
--mount type=tmpfs,dst=/work,tmpfs-size=<bounded>
```

There is no host execution fallback. If the engine cannot enforce these,
`assureweave doctor` fails and nothing runs.

## Documentation

| Document | Contents |
|---|---|
| [docs/tutorial.md](docs/tutorial.md) | First run, copy-paste, including the seeded-failure flow |
| [docs/reference.md](docs/reference.md) | Every command, flag, exit code, config field, limit, and state |
| [docs/architecture.md](docs/architecture.md) | Modules, data flow, trust boundaries, algorithms |
| [docs/threat-model.md](docs/threat-model.md) | Assets, threats, controls, residual risk |
| [docs/limitations.md](docs/limitations.md) | **What AssureWeave does not establish** |
| [docs/privacy.md](docs/privacy.md) | Data classification, retention, what is stored where |
| [docs/troubleshooting.md](docs/troubleshooting.md) | Diagnosing each error class |
| [docs/incident-response.md](docs/incident-response.md) | Detect, contain, verify, roll back, repair, release |
| [docs/backup-restore.md](docs/backup-restore.md) | Local state backup and verified restore |
| [docs/migration.md](docs/migration.md) | Schema versions, upgrade, downgrade, rollback |
| [docs/uninstall.md](docs/uninstall.md) | Exactly what is removed and what is kept |
| [docs/support-policy.md](docs/support-policy.md) | Support window, deprecation, security response targets |
| [docs/decision-log.md](docs/decision-log.md) | Architecture decisions and environment deviations |
| [docs/validation.md](docs/validation.md) | The verification program and how to reproduce it |
| [docs/contributing.md](docs/contributing.md) | Development workflow and the gates a change must pass |
| [SECURITY.md](SECURITY.md) | Vulnerability reporting process |
| [SUPPORT.md](SUPPORT.md) | Getting help |
| [CHANGELOG.md](CHANGELOG.md) | Release history |

## Building and verifying

```
make bootstrap        # verify the toolchain, build and load the runner image
make dev              # build and check the binary
make verify-release   # run the full gate program, writing raw evidence
make freeze-release   # freeze a candidate by inventory digest
```

Every gate writes its exact command, exit status, duration, and bounded raw
output under `validation/raw/`. A gate that did not run is reported as not
run; absence is never treated as a pass.

## Accurate status

**Release candidate for the declared technical channel.** That means: the
product is complete as a local Linux x86-64 CLI, source archive, OCI image
layout, and portable capsule; its verification program has been executed and
its raw evidence is in `validation/raw/`.

An independent validation pass (G-16) attacked this candidate and falsified
an overclaim: `check` was described as establishing more than it does. The
detectable contradictions it exploited are now fixed and covered by
regression tests, and the underlying trust boundary is documented above and
in [docs/limitations.md](docs/limitations.md). Its full report, including the
attacks that were defeated, is in
[validation/g16/G-16-independent-pass.md](validation/g16/G-16-independent-pass.md).

It does **not** mean published, certified, adopted, revenue-generating, or
guaranteed safe. It does not claim universal correctness or security,
regulatory compliance, WCAG conformance, patentability, or freedom to
operate. Two release gates are recorded as incomplete in this environment
(three-engine browser coverage and the pinned lint/vulnerability tooling);
see [docs/limitations.md](docs/limitations.md) and
[docs/decision-log.md](docs/decision-log.md) for exactly which and why.

The working name "AssureWeave" is not trademark-cleared.

## License

Apache-2.0. See [LICENSE](LICENSE), [NOTICE](NOTICE), and
[THIRD_PARTY_NOTICES](THIRD_PARTY_NOTICES). The distributed binary contains
no third-party runtime code.
