# Incident response and rollback

## 1. Detect and classify

Preserve, before changing anything: the report or capsule, its checksum, the
product version (`assureweave version --json`), the exact command, and the
safe diagnostics. Do not re-run destructively — a rerun that overwrites
evidence destroys the thing you are investigating.

Classify:

- **Wrong verdict** — a capsule passed that should not have, or failed that
  should not have.
- **Isolation failure** — a project command affected the host, reached the
  network, or wrote outside its declared volumes.
- **Data integrity** — evidence, blobs, or a capsule are corrupt.
- **Supply chain** — the binary, runner image, or a build input is suspect.

## 2. Contain

Stop using the affected binary and capsule. No credentials need revoking —
the product has none. If container escape is suspected, isolate the host and
follow your organization's incident policy; the container engine and kernel
are trusted computing base components that AssureWeave cannot verify.

## 3. Verify

Reproduce in a disposable clean environment against a frozen fixture:

```
sha256sum -c SHA256SUMS            # confirm the artifacts are what you think
assureweave check <capsule>        # offline, no execution
assureweave diff <old> <new>       # typed comparison of two capsules
```

Compare the artifact checksum and SBOM against the release record. Run the
targeted adversarial and fuzz suites for the affected surface.

## 4. Roll back

1. Install the last known-good checksummed binary.
2. Run `assureweave doctor`.
3. Confirm state schema compatibility; migrate or restore as needed.
4. Restore a digest-verified backup if local state is implicated:
   `assureweave restore --from <backup> --to <state>`. A corrupt backup is
   refused and the target is left untouched.

Exported capsules are immutable. Rolling back the binary never modifies them.

## 5. Repair

Add a failing regression test or fuzz seed **before** changing code, so the
defect cannot recur silently. After two failed repairs with the same causal
signature, change the representation or architecture rather than patching
again. Then run the full validation program.

## 6. Release

Build three times and compare bytes, rescan, package, smoke the packaged
artifacts, document impact and limitations, and generate new checksums and
SBOM. Never overwrite a previous release.

## 7. Learn

Update the threat model, requirement and test trace, and residual-risk
record. External notification and publication are owner decisions outside the
product.
