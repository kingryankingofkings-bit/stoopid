# Privacy and data classification

AssureWeave collects no telemetry, requires no account, opens no listening
port, and initiates no network connection in any command. Everything it
writes stays on local, user-controlled storage.

## What is stored, where, and for how long

| Class | Examples | Storage and packaging rule | Default retention |
|---|---|---|---|
| Public product metadata | Version, schema versions, error codes, tool licenses | May appear in reports and capsules | Release lifetime |
| Project-sensitive | Source path aliases, command names, test names, command output, artifact bytes | Local only; authorized content may be exported in a capsule; host-absolute paths stripped | 20 runs or 30 days; exported capsules are owner-controlled and never auto-deleted |
| Security-sensitive | Vulnerability findings, attack fixture results, environment names | Local private modes; redacted in reports; included only when the contract permits | Same, with explicit pin or export |
| Secrets and prohibited | API keys, passwords, private keys, tokens | Not required by core. Detected values are redacted; a classified file blocks packaging | Must not be retained; the runner environment excludes them |
| Personal data | None required by the product | If a user places it in project output it is treated as project-sensitive; no external transfer | Same local default |

## Filesystem layout

```
project/
  assureweave.json
  assureweave.lock.json
  .assureweave/                 mode 0700
    runs/<run-id>/journal.ndjson
    runs/<run-id>/result.json
    runs/<run-id>/evidence/<obligation>.json   mode 0600
    blobs/sha256/<two>/<digest>                mode 0600
    quarantine/<timestamp>-<digest>/
    locks/run.lock
dist/
  <artifact>
  <change-id>.awc
```

Directories that a container must write into (`work/`, package extraction)
are deliberately opened to the sandbox user. They sit inside the `0700` state
root, so they remain private to the invoking user.

## Redaction

Redaction runs twice: before anything is persisted, and again before capsule
or report creation. Sources are exact operator-supplied values held only in
memory, well-formed private key blocks, documented high-confidence token
formats, and contract-supplied RE2 patterns.

A redaction marker carries a stable rule identifier and a count — never a
hash of the secret, which could enable guessing short values. If output was
truncated or a redaction rule fails to compile, the evidence becomes
`invalid` or `error`; bytes are never silently dropped and then reported as a
full-output pass.

## Deletion is not erasure

`clean`, retention, and uninstall remove data from AssureWeave's managed
roots. Filesystem copies, snapshots, and backups elsewhere may persist. The
product promises bounded selection and removal within its own roots, not
physical-media sanitization.

## Sharing a capsule

A capsule contains the exact artifact bytes, evidence records, raw command
output (redacted), and reports. Review its contents before sharing it
outside your organization: `tar -tzf example.awc` lists every entry, and
`assureweave check --explain` summarizes what it asserts.
