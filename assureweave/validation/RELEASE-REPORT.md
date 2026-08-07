# Release report

Status label: **Release candidate for the declared technical channel**

This label is chosen deliberately over "Market-release-ready". Every gate
that could execute in this environment passed, but two specified inputs
were unavailable here (three-engine browser coverage and the exact pinned
tool versions). Those are recorded as deviations in `docs/decision-log.md`,
not waived, so the stricter label is not claimed.

## Gate results

- Gates run **37**, passed **37**, failed **0**
- Total wall time **279 s** against the declared 2,700 s budget

| Gate | Result | Seconds |
|---|---|---:|
| G-02-trace | PASS | 0 |
| G-03-format | PASS | 0 |
| G-03-lint | PASS | 5 |
| G-03-sast | PASS | 0 |
| G-03-typecheck | PASS | 2 |
| G-04-contract | PASS | 1 |
| G-04-e2e | PASS | 37 |
| G-04-metamorphic | PASS | 2 |
| G-04-property | PASS | 1 |
| G-04-unit | PASS | 6 |
| G-05-corpus | PASS | 2 |
| G-06-adversarial | PASS | 27 |
| G-06-fuzz | PASS | 96 |
| G-06-mutation | PASS | 17 |
| G-06-race | PASS | 7 |
| G-07-no-listener | PASS | 0 |
| G-07-os-authorization | PASS | 0 |
| G-07-privacy | PASS | 4 |
| G-08-licenses | PASS | 0 |
| G-08-sbom | PASS | 0 |
| G-08-secrets | PASS | 1 |
| G-08-vuln | PASS | 0 |
| G-09-corruption | PASS | 8 |
| G-09-degraded | PASS | 1 |
| G-09-interrupt | PASS | 16 |
| G-09-lifecycle | PASS | 13 |
| G-10-benchmark | PASS | 15 |
| G-11-a11y | PASS | 1 |
| G-11-browser | PASS | 3 |
| G-11-visual | PASS | 2 |
| G-12-reproducible | PASS | 7 |
| G-13-install | PASS | 1 |
| G-14-docs | PASS | 0 |
| G-14-docs-test | PASS | 1 |
| G-15-package-audit | PASS | 0 |
| G-15-packaged-smoke | PASS | 0 |
| G-16-forgery-regression | PASS | 3 |

## Central mechanism (G-05)

Corpus digest `8d3e9f23f86704e5`, evaluated 2026-08-07T12:00:00Z.

- **EP-01** critical seeded-fault detection **64/64** (threshold 64/64 (100%)) — PASS
- **EP-02** overall detection **160/160** = 100% (threshold >=95% overall, >=90% per family) — PASS
  - P-01: 40/40 (100%)
  - P-02: 40/40 (100%)
  - P-03: 40/40 (100%)
  - P-04: 40/40 (100%)
- **EP-03** false rejection **0/81** (threshold <=1) — PASS
- **EP-04** ablation degradation: **4** families lose ≥25 points — PASS
  - P-01: full 100%, largest drop 100 points under `provenance_only`
  - P-02: full 100%, largest drop 100 points under `provenance_only`
  - P-03: full 100%, largest drop 88 points under `ci_only`
  - P-04: full 100%, largest drop 75 points under `provenance_only`
- **EP-05** baseline lift: **3** families gain ≥20 points, 0 regressions — PASS
  - P-01: full 100% vs strongest baseline `unbound_evidence` 80% = +20 points
  - P-02: full 100% vs strongest baseline `link_only` 100% = +0 points
  - P-03: full 100% vs strongest baseline `provenance_only` 38% = +63 points
  - P-04: full 100% vs strongest baseline `unbound_evidence` 78% = +23 points

Per-mode detection by family (percent of invalid cases detected):

| Mode | P-01 | P-02 | P-03 | P-04 |
|---|---|---|---|---|
| `full` | 100 | 100 | 100 | 100 |
| `ci_only` | 50 | 13 | 13 | 65 |
| `link_only` | 25 | 100 | 25 | 53 |
| `provenance_only` | 0 | 0 | 38 | 25 |
| `unbound_evidence` | 80 | 100 | 38 | 78 |

The gap between the `full` row and every other row is the measured
contribution of the shared primitive. Every mode reads the same recorded
pipeline outcome for each case, so they differ only in decision procedure.
If CEIR totality and exact-artifact binding were not carrying the
detection, those rows would be equal.

## Robustness (G-06)

- Mutation score **0.867** (threshold 0.800): 130/150 killed
- Critical mutants **21/21** (threshold 1.000)
- 20 survivors, each listed individually in `validation/raw/mutation-detail.json`
- Fuzz: five parser targets, zero crash, hang, or unexpected acceptance
- Race detector clean on the scheduler, store, and canonicalizer

## Performance (G-10)

| Requirement | Measurement | Threshold | Result |
|---|---|---|---|
| PR-001 | p50 240 / p95 250 / max 275 ms | p95 < 500 | PASS |
| PR-002 | live heap 50 MiB | < 256 MiB | PASS |
| PR-003 | p50 863 / p95 947 / max 1001 ms | p95 < 30000 | PASS |

All samples are published in `validation/raw/benchmark-samples.json`.

## Reproducibility (G-12)

Three clean roots produced byte-identical binary, `awtool`, OCI image
layout, and source archive.

## Independent validation (G-16)

An independent pass attacked candidate `frozen-599e802cfcf6904c` and
returned **VERDICT: FALSIFIED** with
**8 wrong passes**. That candidate is
**rejected** and retained unmodified at
`dist/rejected-599e802cfcf6904c`. Full record:
[validation/g16/G-16-independent-pass.md](g16/G-16-independent-pass.md).

| Defect | Severity | Disposition | Finding |
|---|---|---|---|
| DEFECT-1 | critical | disclosed | Capsule verification establishes internal consistency, not authenticity; a bearer who rewrites the whole document consistently is not detectable by any unkeyed self-check. |
| DEFECT-2 | high | fixed | check ignored the packaged, digest-protected report and so missed a detectable contradiction. |
| DEFECT-3 | high | partially fixed | A product-issued failing capsule could be promoted to pass by editing one evidence state and resealing. |
| DEFECT-4 | medium | fixed | The reproducibility gate compared three fresh builds only to each other, never to the distributed binary. |
| DEFECT-7 | medium | fixed | The distributed binary embedded git VCS metadata and so was not reproducible from the source archive it ships with. |
| DEFECT-5 | low | fixed | INVENTORY.sha256 recorded itself as the empty-string digest, so the freeze inventory did not authenticate itself. |
| HAZARD-1 | medium | fixed | The in-place mutation tester rewrote working-tree source files while other work ran. |

The critical finding is not a bug that was fixed; it is a boundary that
was being overstated. A capsule is an unsigned self-describing document,
so `check` establishes internal consistency and binding to the bytes the
capsule carries — not authenticity. Every attack the validator ran is
now a regression test in `tests/forgery`. The overclaims it
found were corrected in the README, the tutorial, the threat model,
`docs/limitations.md`, and the `check` verdict text itself.

## Known gaps

1. **Browser coverage is Chromium-only** (ADR-004). The pinned Playwright
   image supplying Firefox and WebKit cannot be pulled in this
   environment, so three-engine coverage is not established. The
   engine-independent static checks and the Chromium render both pass.
2. **Pinned tool versions differ** (ADR-003). `golangci-lint` v2.5.0 was
   available rather than the specified v2.12.2, and `govulncheck` was
   unavailable; the vulnerability gate reports the dependency inventory it
   actually verified rather than asserting a scan that did not run.

3. **Capsules are unsigned** (G-16 DEFECT-1). Verification is unkeyed, so
   a bearer who rewrites an entire capsule consistently cannot be
   detected from inside it. For a capsule from an untrusted source, use
   `check --artifact <independently-obtained-bytes>`. Detached signing is
   future work, not a shipped control.

No gap is waived. All three cap the status at Release candidate.

## Raw evidence

Every gate's exact command, exit status, duration, and bounded output are
in `validation/raw/`. A gate absent from `gate-summary.json` was not run;
absence is never treated as a pass.
