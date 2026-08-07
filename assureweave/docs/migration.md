# Versions, migration, and rollback

## Version surfaces

Three version surfaces are independent:

| Surface | Current | Previous supported |
|---|---|---|
| Product (semantic versioning) | see `assureweave version` | — |
| CEIR contract schema | `1.0` | `0.9` |
| Capsule schema | `1.0` | `0.9` |

Adapter versions are exact and independent: SARIF 2.1.0, in-toto Statement
v1 test-result, SLSA provenance v1, SPDX 3.0.1. A new upstream standard
version requires new golden fixtures and cannot reuse the old label.

## Reading older documents

The reader supports the current and immediately previous schema. Anything
else exits 6 (`UNSUPPORTED_VERSION`). Best-effort parsing of an unknown
schema is deliberately not attempted: silently dropping a field you do not
understand is exactly how an evidence system starts lying.

Unknown fields inside critical objects are rejected rather than ignored, for
the same reason.

## Upgrading

1. Install the new binary alongside the old one.
2. Run `assureweave doctor`.
3. Run `assureweave check` on an existing capsule. If it reads, no capsule
   migration is required.
4. Recompile contracts: `assureweave compile ...`. The lock records the
   compiling product version.

Evidence is bound to the graph digest. A contract change necessarily changes
that digest, so old evidence correctly reports as `stale` rather than being
reused across a semantic change.

## Downgrading

Check compatibility before replacing the binary: an older binary reads the
current and its own previous schema only. Exported capsules are immutable and
remain readable by any binary whose supported window includes their schema
version.

## State migration and rollback

State migration writes new state beside the old, validates logical
equivalence and digests, and switches an atomic pointer only after the new
state verifies. The previous state remains until explicit retention removes
it, so a failed upgrade rolls back by pointing at what is still there.

If a migration fails midway, no partial new state is ever promoted: the
atomic swap is the only step that makes new state visible.
