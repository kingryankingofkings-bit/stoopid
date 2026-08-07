# G-16 independent validation pass 2 — result: FALSIFIED

## Why a second pass was required

The recorded pass attacked `frozen-599e802cfcf6904c`. That candidate no longer
exists: it was rejected, and the current candidate is `frozen-3666a5aa8cf686bb`,
built from commit `2bf6eb3`. The release plan grants the market-release-ready
label only to *frozen artifacts* that pass G-01–G-16, so an independent pass
against a superseded candidate does not discharge G-16 for the current one.

The first pass also predates the G-01 gate entirely. G-01 was added after it
ran, so the entire pin-conformance surface had never been independently
attacked. That is where this pass concentrated.

## Scope, and what this pass did not do

**Attacked directly:** the G-01 environment and pin-conformance gate, and the
release report's conformance claim derived from it.

**Relied on regression evidence:** the capsule-level findings of pass 1
(DEFECT-1 through DEFECT-3) are guarded by `tests/forgery`, which runs as
`G-16-forgery-regression` and passes against the current candidate. This pass
did **not** hand-re-derive the capsule forgery attacks. A future pass should,
because a regression suite proves the old attack still fails, not that no new
capsule attack succeeds.

**Retention.** Pass 1's rejected candidate was retained as a directory. That
directory is gone, and `dist/` is gitignored, so it was never distributable
anyway. The candidate attacked here is instead retained **by reference**: G-12
proves the freeze is byte-reproducible, and rebuilding commit `2bf6eb3`
reproduces inventory digest `3666a5aa8cf686bb` exactly. That is a stronger
retention guarantee than a copy, but it is a deviation from the plan's wording
and is recorded as one.

## What was falsified

**G-01 re-derived its verdict entirely from a file it did not authenticate.**
`docs/declared-pins.json` restated the dossier's pinned baseline with no link
back to it, so the declaration could be edited to describe the environment
rather than the requirement — and the gate would confirm it.

Two wrong passes were obtained against the candidate as frozen:

| | Attack | Result |
|---|---|---|
| **W-1** | Edit `declared` for `go` from `1.26.5` to `1.24.7`, the version this environment happens to ship | G-01 reports `MATCH`, exit 0. The release report's standfirst changed from "7 of 7" deviations to "5 of 7" — a materially false conformance claim, obtained with one text edit and no gate objecting. |
| **W-2** | Delete the `govulncheck` entry outright | G-01 reports `pins declared 6 … deviation 6`, exit 0. The absent vulnerability scanner — the most material gap in the whole release — vanishes from the tally, and the report claims conformance over a silently smaller universe without naming what was removed. |

W-2 is the more dangerous of the two: W-1 leaves a visibly wrong number, while
W-2 leaves nothing to notice.

## Remediation, and what it cost

The fix anchors every declaration to the dossier before anything is compared
against it. It took **three iterations**, and each intermediate version was
itself falsified before the next attack battery passed. Recorded because the
failure mode is instructive: every intermediate fix was defeated by the same
mistake in a new place — trusting attacker-controlled shape rather than
checking the authoritative value.

| | Intermediate defect | Why it failed |
|---|---|---|
| **R-1** | Provenance validated a parallel `dossier_expect` field | The comparison still used `declared`. Editing `declared` alone and leaving the hint untouched sailed through. The indirection *was* the bypass. Field removed; `declared` itself is now checked. |
| **R-2** | List equality triggered on a comma in `declared` | Weakening `chromium,firefox,webkit` to `chromium` removed the comma, so the list rule never ran and plain containment passed a subset. Listness is now decided by the dossier, never by the input. |
| **R-3** | Completeness checked at dossier-row level | One row carries three distinct pins (package version, image digest, engine set), so deleting one still left the row "covered". The dossier now states the required id set outright. |

## Current state

The declaration is checked three ways before any probe runs: each `declared`
value must be pinned by its dossier row; the declared id set must equal the set
the dossier requires; and every deviation must cite an ADR that exists.

Attack battery against the remediated gate — 6 of 6 defeated, honest
declaration still passes with all 7 pins anchored:

```
weaken go=1.24.7                  DEFEATED
weaken browser-engines=chromium   DEFEATED
weaken axe-core=0.0.1             DEFEATED
delete govulncheck                DEFEATED
add bogus pin                     DEFEATED
dangling ADR-999                  DEFEATED
```

## Disposition

The candidate is **rejected** and the findings remediated. The label is
unchanged at *release candidate for the declared technical channel*: G-01 still
records 7 of 7 pins deviating, so the exact-pin criterion remains unmet, and
this pass did not change that — it only made the number impossible to fake.

Residual, carried forward: the capsule attacks of pass 1 were not
re-derived by hand, and no attack was attempted against the newly added
Playwright multi-engine path, which cannot execute in this environment.
