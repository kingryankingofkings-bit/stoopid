# Contributing

## Development loop

```
make dev          # build the binary and load the runner image
make test-unit    # fast feedback
make test-e2e     # the proof-of-principle slice against real containers
```

## What a change must pass

Every change runs the full program before it can be part of a release:

```
make verify-release
```

This executes the gates below and writes raw evidence per gate under
`validation/raw/`. A gate that did not run is reported as not run — absence
is never a pass, and the summary generator may read raw results but never
invents or overwrites them.

| Group | Gates |
|---|---|
| Build quality | `format-check` `lint` `typecheck` `sast` |
| Functional | `test-unit` `test-contract` `test-property` `test-metamorphic` `test-e2e` |
| Central mechanism | `corpus-gate` (EP-01…EP-05) |
| Robustness | `fuzz` `mutation` `race` `test-adversarial` |
| Forgery regression | `test-forgery` (every attack from the G-16 independent pass) |
| Isolation and privacy | `test-os-authorization` `audit-no-listener` `test-privacy` |
| Supply chain | `vuln` `secrets` `licenses` `sbom-check` |
| Reliability | `test-lifecycle` `test-degraded` `test-interrupt` `test-corruption` |
| Performance | `benchmark-gate` |
| Reproducibility | `reproducible` |
| Lifecycle and packaging | `test-install` `test-release-artifacts` `package-audit` |
| Documentation | `docs-check` `docs-test` |

## Rules that are not negotiable

1. **No third-party runtime dependency.** The product is standard-library
   only. Development tools are never linked into or distributed with it.
2. **No test may be skipped, quarantined, retried to green, or marked
   expected-failure.** A genuine non-applicability is a named architecture
   audit that proves the surface cannot arise — see `audit-no-listener.sh`
   for the pattern.
3. **Every source file carries the Apache-2.0 SPDX header.** The license gate
   enforces this.
4. **New behavior needs a test at the level where its absence would be a
   defect**, plus a corpus case when it changes detection.
5. **Never weaken a threshold to make a gate pass.** If a measurement fails,
   either the product or the measurement is wrong; find out which and fix
   that. Record the reasoning in `docs/decision-log.md`.
6. **Comments explain constraints, not narration.** Say why a bound exists,
   not what the next line does.

## Adding an oracle type

Oracle types are a closed set on purpose — that is what makes verdicts
objective. Adding one is an architecture change: update `internal/ceir`
(model and parse), `internal/oracle` (evaluation), the contract schema, the
reference documentation, and add both positive and negative corpus cases.

## Adding an adapter

Adapters accept exact versions only, never guess, and can never coerce one
evidence type into another. A new adapter needs golden fixtures, negative
fixtures for the wrong version and wrong subject, a loss map, and a
cross-type confusion test.

## Corpus changes

The validation corpus is frozen by digest. Regenerating it
(`make corpus`) changes `corpus-manifest.json`, which is a reviewed change:
explain in the pull request what cases moved and why detection changed.
