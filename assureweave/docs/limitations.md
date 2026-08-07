# Limitations

This document states plainly what AssureWeave does **not** establish. It is
embedded in every capsule (`meta/limitations.md`) and every report, and it is
release-blocking content: the documentation gate fails if it is absent or
contradicted elsewhere.

## What a passing capsule means

A passing capsule means exactly this: **every obligation declared in this
contract ran under the declared constraints, its declared oracle met its
declared threshold, and the evidence is bound by digest to the exact artifact
bytes in the capsule.**

## What a passing capsule does not mean

- **Not authenticated.** This is the first thing to know. A capsule is an
  unsigned, self-describing document. Every digest inside it — manifest
  entries, the two-phase self-digest, the checksums file — is unkeyed, so a
  bearer who controls the file can replace the artifact, edit the evidence,
  and recompute all of them. `check` cross-checks the packaged report against
  its re-derived verdict, which catches incomplete forgeries, but no unsigned
  document can resist a bearer who rewrites all of it consistently. **For a
  capsule from a source you do not trust, verify with `check CAPSULE
  --artifact <bytes you obtained independently>`**, which is out-of-band and
  defeats substitution. Detached signing is future work and is deliberately
  not claimed here. This limitation was found by the independent validation
  pass; see `validation/g16/G-16-independent-pass.md`.
- **`check` trusts each evidence record's declared state.** It re-derives the
  *verdict* — recompiling the graph, recomputing every digest, re-applying
  freshness, typing, contradiction, and binding rules — but it does not
  re-run each obligation's oracle against the raw output the capsule
  retains. Re-running the retained-input oracles is identified hardening that
  is **not implemented**; it is described, with the reason, in the
  independent-pass record. It would not change the point above: a bearer who
  rewrites a capsule consistently can rewrite the raw blobs too.
- **Not proof of correctness.** AssureWeave checks the claims you declared.
  A claim you did not write is not checked. A vacuous oracle — one that
  passes without testing anything real — passes as declared. Contract review
  remains a human responsibility, and no automated test-quality oracle is
  claimed.
- **Not proof of security.** No absence of vulnerabilities is established.
  The container engine and host kernel are trusted computing base components,
  not things AssureWeave verifies. For genuinely hostile third-party code,
  use a disposable virtual machine as defense in depth.
- **Not regulatory or legal compliance.** No certification, audit standard,
  or regulatory conclusion is asserted or implied.
- **Not complete WCAG conformance.** The static HTML report receives
  automated semantic, keyboard, and viewport checks, and a JavaScript-enabled
  render under Chromium. **No axe-core scan runs** in the verified build
  environment: the pinned `axe-core` and `@playwright/test` packages are not
  installed and no machine-detectable accessibility scanner executes at all
  (ADR-004). Firefox and WebKit are likewise not exercised. W3C states that
  tools cannot evaluate every success criterion, and here even the tool-checkable
  subset is only partly covered, so no conformance claim is made. The
  command-line interface is the complete primary interface and is fully
  keyboard-operable.
- **Not a patent, freedom-to-operate, or non-infringement position.** None is
  asserted. The bounded novelty statement in the research dossier is a search
  result within a stated scope, not a legal conclusion.
- **Not a market claim.** Adoption, return on investment, pricing, and
  willingness to pay are not established.

## Naming

"AssureWeave" is a research working name. It is not trademark-cleared, and
no trademark rights are asserted.

## Gates that are incomplete in this build environment

These are recorded honestly rather than waived. Both are described in full in
[decision-log.md](decision-log.md).

1. **Browser coverage is partial (ADR-004).** The static HTML report is
   tested on the Chromium build available in this environment. The pinned
   Playwright container image providing Firefox and WebKit cannot be pulled
   because registry egress is blocked here. Three-engine coverage is
   therefore *not* established.
2. **Pinned lint and vulnerability tooling did not fully resolve (ADR-003).**
   The two tools resolved differently, and each gate records exactly what it
   ran:
   - `golangci-lint` **ran**, at version 2.5.0 rather than the pinned v2.12.2.
     G-03-lint is a genuine aggregate lint run reporting `0 issues`.
   - `govulncheck` **did not run at all**, and nothing substitutes for it.
     G-08-vuln verifies the dependency inventory it can observe — standard
     library only, zero third-party runtime modules — which bounds the
     exposure but is **not** a vulnerability scan. "No vulnerabilities found"
     is never inferred from a scan that did not execute.

Every declared pin is machine-checked by the G-01 gate against what this
environment actually supplies; see `docs/declared-pins.json` and the
`G-01-environment` gate result for the full enumeration. Seven of seven
declared pins deviate here, each attributed to a decision-log entry.

## Scope boundaries by design

- One repository and one change contract at a time.
- Deterministic, explicitly declared commands and closed oracle types only.
  There is no policy language, plugin system, or expression evaluator.
- Linux x86-64 is the declared release channel. No Windows or macOS support
  is claimed.
- Recovery testing operates on disposable local fixtures. Distributed-system
  or production-environment recovery is out of scope.
- Imported evidence is accepted only at exact supported versions
  (SARIF 2.1.0, in-toto Statement v1 test-result, SLSA provenance v1,
  SPDX 3.0.1). No version is guessed, and an imported type can never satisfy
  a different obligation type.

## Deletion is not erasure

`clean`, retention, and uninstall remove data from AssureWeave's managed
roots. They are not secure erasure: filesystem copies, snapshots, and backups
elsewhere may persist. The product promises bounded selection and removal
within its own roots, not physical-media sanitization.

## Ablation results are not evidence

The `ablate` command runs deliberately weakened evaluation modes for
validation research. Its output is domain-separated (`ablation_result`) and
can never satisfy an obligation, be imported as evidence, or produce a
passing capsule. Any screenshot or prose that presents an ablation result as
a product verdict is a misrepresentation.
