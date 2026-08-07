# AssureWeave invention dossier

Execution date: **2026-08-07**  
Research status: **Concept**  
Selected working name: **AssureWeave** (not trademark-cleared; the name is not part of the novelty claim)

This package is the auditable output of an evidence-gated invention process. It specifies one local-first software product and a complete, copy-ready Claude Code build contract. It does **not** claim that the product has been implemented, that its acceptance tests have run, that it is market-proven, patentable, or free to operate.

## Selected product

AssureWeave is a local CLI compiler that turns a change-scoped, typed claim/evidence contract into an executable obligation graph, runs the obligations in a constrained local environment, binds raw positive and negative evidence to the exact release artifact, and emits a portable capsule that can be checked offline.

The shared primitive is the **Change Evidence Intermediate Representation (CEIR)**. CEIR materially addresses four separately evidenced problems:

1. functional tests and CI status do not by themselves establish that an AI-assisted change is secure or that the tests are valid;
2. requirements, controls, tests, documentation, and implementation links drift or remain manually curated;
3. build provenance establishes where and how an artifact was produced, but does not establish the change-specific behavior claimed for it; and
4. rollback and recovery obligations are often described separately from the release evidence and may remain untested.

The exact bounded novelty conclusion is: **No matching prior art was found within the stated search scope, executed through 2026-08-07, for the exact combination of a change-scoped typed claim-to-obligation IR; compiler-enforced total paths across behavior, security, provenance, and recovery; fail-closed missing, stale, skipped, negative, and contradictory evidence; exact packaged-artifact binding; and cross-problem executable ablation.** Close and overlapping work exists and is documented in `06-prior-art-and-frontier-map.md`. This is not a world-first, patentability, non-infringement, or freedom-to-operate claim.

## Reading order

1. `00-executive-decision.md` — selection and honest status.
2. `01-research-protocol-and-coverage.md` through `09-selection-decision.md` — research, evidence, alternatives, prior art, vetoes, and selection.
3. `10-invention-dossier.md` through `17-no-hidden-work-audit.md` — product, requirements, architecture, validation, market thesis, closure proof, and all setup work.
4. `18-claude-code-master-build-prompt.md` — copy-ready implementation order.
5. `acceptance-manifest.yaml` — YAML-1.2-compatible JSON containing machine-readable traceability and release gates.
6. `03-evidence-ledger.json` and `sources.json` — atomic claims and source metadata.

## Evidence-state vocabulary

- **Inspected fact** — directly supported by an opened primary or authoritative source.
- **Derivation** — follows from stated facts or definitions by an explicit calculation or comparison.
- **Inference** — reasoned conclusion that is not directly asserted by the sources.
- **Hypothesis** — testable proposition not yet established.
- **Forecast** — future expectation, always uncertain.
- **Simulation target** — a predeclared result to test on deterministic fixtures; not an observed result.
- **Not established / insufficient evidence** — stronger language is unsupported.

## Verification scope of this package

Package-level checks may establish that the required files exist, JSON/YAML parse, identifiers resolve, and the ZIP is intact. They cannot establish the product’s performance or release readiness. The product may advance from **Concept** only after the Claude Code build prompt produces real source and release artifacts and the acceptance manifest passes on the packaged artifact.

## License and use

This research package is provided for evaluation and implementation planning. It quotes no source beyond short, attributed excerpts and predominantly paraphrases inspected material. The build contract specifies Apache-2.0 for newly created product code, original fixtures, and documentation, plus complete third-party notices; the owner may substitute another compatible license before code freeze, followed by the same release-time audit.
