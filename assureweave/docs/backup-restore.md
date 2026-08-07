# Backup and restore

AssureWeave's mutable local state is the run journal, evidence records,
content-addressed blobs, and quarantine. Exported capsules live outside that
state and are never touched by these operations.

## Back up

```
assureweave backup --state .assureweave --out ./backup
```

This writes `backup/state/...` plus `backup/backup-manifest.json` containing
every file's SHA-256 and the tree digest. Locks, quarantine, and blob temp
files are excluded — they are transient by definition.

## Restore

```
assureweave restore --from ./backup --to .assureweave
```

Restore is verified and atomic:

1. The backup manifest is parsed and every file digest recomputed.
2. The tree digest must equal the manifest's value, or the restore is
   refused before anything is written.
3. Content is materialized into a staging directory and re-verified there.
4. Only then is the target swapped in. Any previous state is preserved
   alongside as `<state>.pre-restore-<digest12>`.

A corrupt or partial backup is rejected with exit 5 and the target is left
exactly as it was.

## What backup is not

- It is not a substitute for evidence. If evidence is stale relative to your
  current source or artifact, restoring it does not make it current — the
  policy layer will still report `stale`.
- It is not disaster recovery for your repository. It covers AssureWeave's
  own state root only.
- It does not run on a schedule. There is no installed scheduler, cron entry,
  or background agent. Invoke it from your own tooling if you want
  periodicity.

## Verifying a backup without restoring

```
python3 -c "
import json
m = json.load(open('backup/backup-manifest.json'))
print(m['tree_sha256'], len(m['files']), 'files')
"
```

Then compare against a fresh `assureweave backup` of the same state, or
simply attempt a restore into a scratch directory — a failed verification
never touches the real state root.
