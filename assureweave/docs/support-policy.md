# Support, deprecation, and end of life

These are policies instantiated by this repository. Because no public release
date exists yet, calendar commitments are expressed relative to a real
release date rather than as current promises.

## Support window

The current and immediately previous minor release are supported for twelve
months after a real release date. Security fixes may require upgrading to a
supported release rather than being backported indefinitely.

## Security response targets

| Severity | Acknowledge | Containment or advisory | Fixed release |
|---|---|---|---|
| Critical | 2 business days | 3 calendar days | 7 days where technically feasible |
| High | 3 business days | — | 14 calendar days |
| Medium / low | Triage within 10 business days | — | Batched into the next supported release with rationale |

These are targets, not guarantees of exploit-free delivery. A report with
incomplete facts cannot be held to them. See [SECURITY.md](../SECURITY.md)
for the reporting process.

Withdrawal rule: when a critical finding affects released artifacts, those
artifacts and their checksums are withdrawn and the affected releases are
marked blocked. No new release ships with an unresolved high or critical
finding.

## Schema deprecation

The reader supports the current and immediately previous contract and capsule
schema. When a schema major version is introduced:

1. The new version ships alongside the previous one for at least one minor
   release.
2. Migration is documented in [migration.md](migration.md) and covered by
   lifecycle tests before the old version is dropped.
3. Exported capsules remain readable by any binary whose supported window
   includes their schema version. Capsules are immutable; they are never
   rewritten in place.

## End of life

At end of life for a schema or release:

1. A final release documents the exact affected versions.
2. `assureweave check` continues to work for in-window capsules.
3. The deterministic export path is the capsule itself: it contains the
   contract, lock, evidence, reports, SBOM, and checksums, so evidence
   outlives the tooling that produced it. No service is required to read it.

## What is not promised

No service-level agreement, uptime commitment, managed control plane, or
guaranteed response outside the targets above. There is no hosted component
to have an outage. Support channels are an owner publication decision — see
[SUPPORT.md](../SUPPORT.md).
