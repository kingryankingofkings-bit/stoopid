# Rejected candidate 599e802cfcf6904c

This candidate was frozen before the G-16 independent validation pass and is
**rejected**. The build contract requires that a finding unfreezes the
candidate, that repair happens in a new version, and that the failed
candidate's evidence is retained.

The frozen bytes themselves live at `dist/rejected-599e802cfcf6904c/` on the
build machine, carrying an identical `REJECTED.md`. They are not committed:
`dist/` is a build output tree and is git-ignored. This file is the retained
record in the repository.

## Identity

| Field | Value |
|---|---|
| Inventory digest | `599e802cfcf6904c…` (16-hex prefix, full value in the frozen `INVENTORY.sha256`) |
| Frozen | before G-16 |
| Disposition | rejected, retained, never distributed |
| Successor | the `frozen-*` directory produced after remediation |

## Why it was rejected

The G-16 independent pass returned **VERDICT: FALSIFIED**. Two forgeries were
accepted by this candidate's `check`:

1. Replacing the packaged artifact and editing the single package-stage
   evidence `artifact_subject`, then resealing the manifest and checksums,
   yielded `exit 0` and `release_pass: true` for bytes no obligation had ever
   executed against.
2. A capsule the product itself refused to issue — a genuine `fail` — was
   edited to `pass` and accepted.

Additional defects found in the same pass: the reproducibility gate compared
the wrong path, the frozen inventory could not verify itself with
`sha256sum -c`, the mutation tester rewrote the live working tree, and the
README, threat model, and `check` verdict text overclaimed what verification
establishes.

Full record and dispositions: [G-16-independent-pass.md](G-16-independent-pass.md)
and [disposition.json](disposition.json).

## Do not distribute

Nothing in the rejected candidate is a release.
