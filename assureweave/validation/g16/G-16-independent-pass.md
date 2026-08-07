# G-16 independent validation pass — result: FALSIFIED

An independent validator, working from the requirements and public behavior
only, attacked the release candidate `frozen-599e802cfcf6904c`. It obtained
**8 wrong passes**. The candidate is therefore **rejected**, per the release
plan's rule that any independent finding unfreezes the candidate.

## What held

- **Issuance.** `pack` refused to issue a passing capsule for every seeded
  failure (exit 3, `release_pass=false`). The promise's issuing half is intact.
- **Contract validation.** 32/32 newly generated invalid cases rejected with
  specific typed codes; 16/16 newly generated valid cases accepted end to end;
  zero false rejections.
- **Isolation.** A shell-injection argv produced exit 127 → `fail`, with no
  side effect on the host.
- **Substitution detection with out-of-band bytes.** `check --artifact
  <independently-obtained-bytes>` defeated every substitution attempt.
- **Archive hardening.** Traversal, absolute paths, duplicates, symlinks,
  schema downgrade, evidence deletion, and stage demotion were all defeated.

## What was falsified

**A capsule is an unsigned, self-describing document, and `check` re-derives
its verdict entirely from fields the bearer controls.** A bearer can replace
the packaged artifact, update the `artifact_subject` in the package-stage
evidence record, recompute the manifest entry digests and two-phase
`self_digest`, rewrite `meta/checksums.sha256`, and obtain exit 0 with
`release_pass=true` and `critical_failures=[]`. Roughly fifty lines of
standard-library Python, four plaintext edits, no key.

The same technique promotes a capsule the product itself issued with a
genuine `fail`.

## Defects and disposition

| ID | Severity | Finding | Disposition |
|---|---|---|---|
| DEFECT-1 | critical | Capsule verification establishes internal consistency, not authenticity. No unsigned self-describing document can resist a bearer who rewrites all of it. | **Not fixable inside `check`.** Reclassified as a disclosed trust boundary: documentation, verdict wording, and threat model corrected; out-of-band comparison (`--artifact`) documented as required for a capsule from an untrusted source. Detached signing remains future work. |
| DEFECT-2 | high | `check` ignored the packaged, digest-protected report, missing a detectable contradiction (report said `release_pass=false` while `check` said pass; report subject disagreed with the manifest). | **Fixed.** `check` now cross-checks the packaged report against its re-derived verdict and fails closed on any disagreement. This defeats the validator's minimal attack, which did not reseal the report. |
| DEFECT-3 | high | A product-issued failing capsule could be promoted by editing one evidence state and resealing. | **Partially fixed** by the DEFECT-2 cross-check; the residual is DEFECT-1 and is now disclosed. |
| DEFECT-4 | medium | `tools/reproducible.sh` compared three fresh builds only to each other, never to the distributed binary — its own recorded digest already differed from the shipped one and the gate still passed. | **Fixed, and it found a second defect.** The gate now compares against `dist/assureweave`, reports which source it built from, and rejects a candidate built from an uncommitted tree. The first comparison failed: the toolchain was stamping VCS metadata into the shipped binary, so the distribution was not reproducible from its own source archive. Fixed with `-buildvcs=false` (ADR-007). All three clean roots and the distribution are now byte-identical. |
| DEFECT-5 | low | `INVENTORY.sha256` recorded itself as the empty-string digest, so the freeze inventory did not authenticate itself. | **Fixed.** The inventory now excludes itself and the freeze records its digest separately. |
| HAZARD | medium | The in-place mutation tester rewrote source files while other work ran; a release build launched concurrently could silently embed a mutant. | **Fixed.** The mutation tester now operates on an isolated copy of the tree and never touches the working tree. |

## Overclaims the validator found, and their correction

1. README and tutorial said `check` "exits 0 only on a genuine release pass."
   Corrected: `check` establishes internal consistency and binding to the
   artifact the capsule carries. Authenticity of a capsule from an untrusted
   source requires out-of-band comparison.
2. The threat model claimed TH-05 was controlled by "manifest entry digests;
   offline recomputation" while naming a malicious capsule author as an
   in-scope actor. Corrected: the control is scoped to the honest-issuer
   case, and the bearer-forgery residual risk is stated explicitly.
3. `limitations.md` did not state that a capsule is unsigned. It now does,
   first in the list.

## Identified hardening that is *not* implemented

Recorded here so it is a named gap rather than a silent one.

`check` re-derives the verdict from each evidence record's declared `state`
field; it does not re-run the declared oracle against the raw output the
capsule retains. The capsule does retain that output — `raw_refs` are
content-addressed blobs under `evidence/<id>/raw/<sha256>` — so for the
oracles whose inputs are retained (`text_re2` over stdout/stderr, and
`json_pointer`/`numeric` when their source is a captured stream), the state
could be recomputed offline instead of trusted. Doing so would raise the
forgery bar from "edit a state string" to "fabricate raw output that
genuinely satisfies the declared oracle."

It is not implemented, for two reasons. First, it is partial by
construction: `file_digest` and `tree_digest` read the obligation's `/out`
tree, which the capsule does not retain, so those oracles would remain
trusted and the control would be uneven. Second, it does not change the
status label — **DEFECT-1 is unaffected**, because a bearer who rewrites the
whole capsule consistently can rewrite the raw blobs too. The control that
actually closes DEFECT-1 is a detached signature over the manifest, and that
is the correct place to spend the effort.

Both remain future work and neither is claimed as shipped.

## Independently confirmed measurements

- Frozen inventory: 118/119 entries matched (the one failure was the
  self-reference, DEFECT-5).
- An independently written Python decoder confirmed manifest entry digests,
  the two-phase self-digest construction, content-addressed raw blobs, the
  checksums cross-check, and the package-stage subject chain.
- New corpus: 32/32 invalid detected, 0/16 valid wrongly rejected.
- No marketing overclaim: certification, guaranteed safety, WCAG conformance,
  patentability, and trademark clearance are all explicitly disclaimed.
