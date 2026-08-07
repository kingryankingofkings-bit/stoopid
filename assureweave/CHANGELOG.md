# Changelog

All notable changes to this project are documented here. This project uses
semantic versioning for the product; the CEIR contract and capsule schemas
version independently.

## [1.0.0] — unreleased

First complete implementation of the AssureWeave design.

### Added

- **CEIR compiler** — strict bounded JSON decoding with duplicate-key
  rejection, a typed change-scoped model, deterministic canonical form, and
  a typed DAG compiler enforcing referential integrity, acyclicity, unique
  providers, and a total path from every critical claim to exact
  final-artifact evidence.
- **Eight-state evidence lattice** — `pass`, `fail`, `missing`, `skipped`,
  `stale`, `invalid`, `contradictory`, `error`, with pass-only satisfaction,
  type-coercion refusal, digest and age staleness, and contradiction
  detection.
- **Constrained runner** — direct argv execution in a local OCI container
  with the network denied, nonroot user, all capabilities dropped,
  no-new-privileges, read-only source, bounded tmpfs, and CPU, memory,
  process, time, and output limits. No host execution fallback.
- **Recovery transitions** — precondition, action, declared fault points,
  postcondition, last-good invariant, compensation, and time budget, executed
  on disposable fixture copies.
- **Content-addressed evidence store** — append-only journal, atomic
  temp+fsync+rename writes, digest verification on read, committed-only
  resume, quarantine, verified backup and restore, and bounded retention.
- **Deterministic capsule** — sorted paths, fixed metadata, `SOURCE_DATE_EPOCH`
  timestamps, two-phase self-digested manifest, and fully offline
  verification that never executes, loads a plugin, or connects.
- **Standards adapters** — SARIF 2.1.0, in-toto Statement v1 test-result,
  SLSA provenance v1, and SPDX 3.0.1, at exact versions only, with original
  bytes retained and explicit field-loss maps.
- **Reports** — stable JSON, plain text, and static no-script escaped HTML
  from one normalized result, with all-state counts and every critical
  non-pass listed individually.
- **Validation-only ablation** — four weakened modes gated on a digest-frozen
  corpus, domain-separated so their output can never satisfy an obligation or
  issue a passing capsule.
- **Validation corpus** — 160 invalid (64 critical) and 81 valid cases across
  four problem families, generated deterministically, each carrying a
  recorded real-pipeline outcome.
- **Release program** — Makefile gates with raw per-gate evidence, SPDX 3.0.1
  SBOM generation and reconciliation, three-root reproducible build
  comparison, install/uninstall and packaged-artifact smoke, traceability
  audit over all 109 requirements, benchmark gate, and an in-repo AST
  mutation tester.

### Changed after independent validation (G-16)

An independent pass attacked the first frozen candidate and falsified an
overclaim. The candidate was rejected and retained; the following changes
were made before re-freezing. See
[validation/g16/G-16-independent-pass.md](validation/g16/G-16-independent-pass.md).

- **`check` cross-checks the packaged report.** The re-derived verdict is
  compared against `reports/result.json` on `release_pass`, `artifact_subject`,
  `graph_digest`, `source_digest`, and every per-state count. Any disagreement
  is `CAPSULE_CORRUPT`. This defeats a forgery that replaces the artifact and
  edits only the package-stage evidence subject.
- **`check` states what it establishes.** The verdict now distinguishes what
  is established (internal consistency and binding to the carried bytes) from
  what is not (authenticity), and reports whether the artifact was compared
  out of band.
- **Reproducibility gate compares against the distributed binary**, not only
  the three fresh builds against each other.
- **Freeze inventory authenticates itself.** `INVENTORY.sha256` excludes its
  own entry and its digest is published separately, so `sha256sum -c` passes.
- **The mutation tester operates on an isolated tree copy** and never
  modifies the working tree.
- **Documentation corrected.** The README, tutorial, threat model TH-05, and
  `docs/limitations.md` no longer imply that verification establishes
  authenticity. Capsules are unsigned; this is now stated first.

### Known limitations

See [docs/limitations.md](docs/limitations.md). In particular: capsules are
unsigned, so verification is unkeyed and a capsule from an untrusted source
must be compared against independently obtained artifact bytes; browser
coverage is Chromium-only in the reference build environment; and the pinned
lint and vulnerability tools may be unavailable there. All are recorded per
gate rather than waived.
