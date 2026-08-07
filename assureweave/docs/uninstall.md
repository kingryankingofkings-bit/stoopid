# Uninstall

AssureWeave installs no service, scheduler, daemon, or system-wide
configuration. Uninstalling is deleting files you chose the location of.

## What to remove

| Path | What it is |
|---|---|
| `<prefix>/bin/assureweave` | The binary you installed |
| `<project>/.assureweave/` | Per-project mutable state: journal, evidence, blobs, quarantine |
| `$ASSUREWEAVE_STATE_DIR` | An explicit state root, if you set one |
| `$ASSUREWEAVE_CACHE_DIR` | An explicit cache root, if you set one |

```
rm -f  /path/to/bin/assureweave
rm -rf /path/to/project/.assureweave
```

## What is deliberately kept

- **Exported capsules** (`*.awc`) anywhere you wrote them. They are your
  evidence records and are independently verifiable by any compatible binary.
- **Your contract** (`assureweave.json`) and lock file — they are source.
- **Your project and its artifacts.** AssureWeave never writes outside the
  declared project and state roots.

The install/uninstall gate verifies this: a sentinel file outside the
documented roots must be byte-identical after uninstall, and an exported
capsule must still verify.

## Removing the runner image

The runner image is held by your container engine, not by AssureWeave:

```
docker image rm assureweave-runner:<version>
```

## Verifying a clean removal

```
command -v assureweave                       # should print nothing
ls -la <project>/.assureweave 2>&1           # should not exist
assureweave check <exported>.awc             # with a reinstalled binary, still verifies
```

## Deletion is not erasure

See [privacy.md](privacy.md#deletion-is-not-erasure). Removing these paths
does not sanitize the underlying media, and copies in snapshots or backups
elsewhere are outside the product's control.
