# Release report

Status label: **Release candidate for the declared technical channel**

This label is chosen deliberately over "Market-release-ready", which the
release plan grants only to frozen artifacts that pass G-01-G-16 with
accurate documentation and no blocker. Every gate that could execute in
this environment passed, but G-01 records that this environment supplies
**7 of 7** declared pins at a version or digest other than
the pinned one, so the "exact versions/digests recorded" criterion is not
met. Each deviation is attributed to an entry in `docs/decision-log.md`
and recorded rather than waived, so the build is not blocked; the
stricter label is simply not claimable from here.

Two of those deviations are absences rather than version drift, and
cannot be argued away as equivalent substitutions: **no vulnerability
scanner runs** (`govulncheck` absent, ADR-003) and **no accessibility
scanner runs** (`axe-core` absent, ADR-004). Two of the three declared
browser engines are likewise never exercised. See the G-01-environment
gate result for the full enumeration.

## Gate results

- Gates run **38**, passed **38**, failed **0**
- Total wall time **231 s** against the declared 2,700 s budget

| Gate | Result | Seconds |
|---|---|---:|
| G-01-environment | PASS | 1 |
| G-02-trace | PASS | 0 |
| G-03-format | PASS | 0 |
| G-03-lint | PASS | 1 |
| G-03-sast | PASS | 1 |
| G-03-typecheck | PASS | 0 |
| G-04-contract | PASS | 1 |
| G-04-e2e | PASS | 28 |
| G-04-metamorphic | PASS | 1 |
| G-04-property | PASS | 1 |
| G-04-unit | PASS | 3 |
| G-05-corpus | PASS | 1 |
| G-06-adversarial | PASS | 23 |
| G-06-fuzz | PASS | 95 |
| G-06-mutation | PASS | 13 |
| G-06-race | PASS | 2 |
| G-07-no-listener | PASS | 0 |
| G-07-os-authorization | PASS | 0 |
| G-07-privacy | PASS | 3 |
| G-08-licenses | PASS | 0 |
| G-08-sbom | PASS | 0 |
| G-08-secrets | PASS | 1 |
| G-08-vuln | PASS | 0 |
| G-09-corruption | PASS | 3 |
| G-09-degraded | PASS | 1 |
| G-09-interrupt | PASS | 16 |
| G-09-lifecycle | PASS | 8 |
| G-10-benchmark | PASS | 13 |
| G-11-a11y | PASS | 1 |
| G-11-browser | PASS | 2 |
| G-11-visual | PASS | 2 |
| G-12-reproducible | PASS | 5 |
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
- **EP-05** baseline lift: **2** families gain ≥20 points, 0 regressions — PASS
  - P-01: full 100% vs strongest baseline `unbound_evidence` 83% = +18 points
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
| `unbound_evidence` | 83 | 100 | 38 | 78 |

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
| PR-001 | p50 174 / p95 189 / max 192 ms | p95 < 500 | PASS |
| PR-002 | live heap 38 MiB | < 256 MiB | PASS |
| PR-003 | p50 774 / p95 824 / max 990 ms | p95 < 30000 | PASS |

All samples are published in `validation/raw/benchmark-samples.json`.

## Reproducibility (G-12)

Three clean roots produced byte-identical binary, `awtool`, OCI image
layout, and source archive.

## Independent validation (G-16)

An independent pass attacked candidate `frozen-3666a5aa8cf686bb` and
returned **VERDICT: FALSIFIED** with
**2 wrong passes**. That candidate is
**rejected**.
Retention: by reference: rebuilding commit 2bf6eb3 reproduces inventory digest 3666a5aa8cf686bb byte-for-byte (G-12). No directory copy is retained; dist/ is gitignored and was never distributable.
Full record:
[validation/g16/G-16-independent-pass-2.md](g16/G-16-independent-pass-2.md).

| Defect | Severity | Disposition | Finding |
|---|---|---|---|
| DEFECT-6 | high | Fixed. Every declared value must be pinned by its dossier row; the declared id set must equal the set the dossier requires; every deviation must cite an ADR that exists. | G-01 re-derived its verdict from docs/declared-pins.json without authenticating it against the dossier, so the declaration could be edited to describe the environment rather than the requirement. |
| W-1 | high | Fixed by dossier anchoring of the declared value itself. | Editing a declared pin value to the version this environment ships turned a deviation into a MATCH; the report's standfirst fell from 7 of 7 deviations to 5 of 7. |
| W-2 | high | Fixed by requiring the declared id set to equal the dossier's stated required set. | Deleting the govulncheck entry erased the absent vulnerability scanner from the tally; the report then claimed conformance over a smaller universe without naming what was removed. |
| DEFECT-7 | medium | Fixed. requires oci layout load is now declared in the capability floor and checked by G-01, which names the requirement and the daemon.json setting that satisfies it. The workflow enables the containerd image store before the gates run. | G-01's capability floor did not check that the engine can load an OCI layout. The runner image is built as an OCI layout and loaded with `docker load`, which only accepts one when the engine uses the containerd image store. A runner on the classic store satisfied every declared line of the floor -- docker reachable, isolation controls present -- and still could not build the product, failing deep inside the build with a bare tmp-path error. |
| DEFECT-8 | medium | Fixed. The phantom path is removed from the M-11 mapping and the stray empty directory deleted. A clean checkout now reports 109 requirements mapped, 0 errors. | G-02 mapped module M-11 to a path `build` that nothing in the Makefile or tools/ ever writes or reads. The directory existed only as leftover state in a working tree that had run a build, and git cannot track an empty directory, so it was absent from every clean checkout. G-02 passed locally and failed in any fresh clone -- meaning the traceability gate had never actually passed in a clean checkout. |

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
