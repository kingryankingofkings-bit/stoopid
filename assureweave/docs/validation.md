# Validation program

Every claim in this repository about the product's behavior is backed by a
gate that ran, with its exact command, exit status, duration, and bounded raw
output preserved under `validation/raw/`.

## Reproducing it

```
make bootstrap        # network allowed: verify the toolchain, build the runner image
make verify-release   # run the gates and write raw evidence
make freeze-release   # freeze a candidate by inventory digest
```

## Primary endpoints

The central mechanism is measured against a digest-frozen corpus of 160
invalid and 81 valid cases across four problem families. Thresholds were
fixed before measurement and are not adjusted retrospectively.

| Endpoint | Threshold | Meaning |
|---|---|---|
| EP-01 | 64/64 critical invalid cases detected | Every highest-impact seeded fault, with the expected non-pass class |
| EP-02 | ≥95% overall, ≥90% per family | Broad detection, reported per family so an average cannot hide a gap |
| EP-03 | ≤1 false rejection of 80+ valid cases | The product does not cry wolf inside its own grammar |
| EP-04 | ≥25-point ablation loss in ≥3 families | Removing the shared primitive measurably destroys detection |
| EP-05 | ≥20-point lift over the strongest applicable baseline in ≥2 families, no critical regression | The mechanism beats the obvious simpler alternatives |
| EP-06 | Byte-identical across three clean roots | Determinism is observed, not inferred from tooling |
| EP-07 | PR-001…PR-005 | Performance within declared budgets, all samples published |
| EP-08 | Zero unresolved critical or high findings, secrets, or unknown licenses | Supply-chain closure |

## How baselines work

Every mode reads the *same* recorded pipeline outcome for each case, so
baselines and ablations see identical inputs and identical execution
evidence. Only the decision procedure differs:

| Mode | What it decides on | What it deliberately cannot see |
|---|---|---|
| `full` | The complete CEIR procedure | — |
| `ci_only` | Aggregate execution status | Non-positive states, trace totality, artifact binding |
| `link_only` | Referential and graph integrity | Execution, freshness, evidence state, package subject |
| `provenance_only` | Subject and digest structure | Behavioral and recovery oracles, claim completeness |
| `unbound_evidence` | Source-state execution | The package-stage rerun and the final-artifact edge |

This is what makes EP-04 and EP-05 causal claims rather than assertions: if
the primitive did not carry the detection, the weakened modes would score the
same.

## Reading the results

```
validation/raw/environment.json        # the machine the gates ran on
validation/raw/G-<id>-<gate>.json      # one record per gate: argv, exit, seconds
validation/raw/corpus-endpoints.json   # EP-01..EP-05 with per-family matrices
validation/raw/mutation-detail.json    # every mutant, killed or surviving
validation/raw/benchmark-samples.json  # every performance sample
validation/raw/gate-summary.json       # which gates ran, which passed
validation/raw/logs/<gate>.stdout      # raw output, per gate
validation/g16/                        # the independent pass and its disposition
```

A gate with no result file is reported as **not run**. Absence is never
treated as a pass, and the summary generator cannot invent or overwrite a raw
result.

## G-16, the independent pass

G-16 is not a self-check. An independent validator works from the
requirements and the product's public behavior, attacks the frozen candidate,
and may reject it. It did: the first candidate,
`dist/rejected-599e802cfcf6904c`, was **falsified** and is retained unmodified
as evidence. The finding, every defect, and its disposition are in
[../validation/g16/G-16-independent-pass.md](../validation/g16/G-16-independent-pass.md).

The core result is worth stating plainly, because it changed what this
product claims: a capsule is an unsigned, self-describing document, so `check`
establishes internal consistency and binding to the bytes the capsule
carries — **not authenticity**. Every attack the validator ran is now a
regression test under `tests/forgery/`, executed by the
`G-16-forgery-regression` gate on every verification run.

## Honest gaps in the reference environment

See [limitations.md](limitations.md#gates-that-are-incomplete-in-this-build-environment)
and [decision-log.md](decision-log.md). Two gates are incomplete here:
three-engine browser coverage (registry egress blocked, ADR-004) and the
pinned lint and vulnerability tooling (ADR-003). Both are recorded as what
they actually ran, never as what they were supposed to run.
