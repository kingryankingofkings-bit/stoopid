# G-16 independent validation pass 3 — result: NO NEW WRONG PASS

## Why a third pass

Pass 2 attacked the pin gate and predates six defects that a fresh checkout on
another machine then found: an undeclared OCI-layout capability, a traceability
mapping that only resolved because of build leftovers, a Docker-version-
dependent relative bind path, sandbox state no ordinary user could delete, a
`doctor` engine check that read the exit status instead of the answer, and a
WebKit render path that intercepted its own navigation.

Two of those changes were made to *security-relevant* code by the same author
who then declared them safe. That is the thing a pass exists to check.

## The claim that most needed checking

The sandbox permissions fix widened everything `awtool` creates to 0777/0666.
Its safety argument was that the run workspace is 0700 on the host, so nothing
is exposed to other host users. **That was an assertion, not a measurement.**
If it were wrong, the fix would have traded a cleanup nuisance for a real
vulnerability: world-writable run state that any local user could tamper with
between the run and the verdict.

Measured on a real run instead:

```
drwx------  .assureweave
drwx------  .assureweave/runs
drwx------  .assureweave/runs/<run-id>
drwx------  .assureweave/runs/<run-id>/outputs
```

0700 the whole way down. Another host user cannot traverse into the tree, so
the permissive modes inside are unreachable. The argument holds — now on
evidence.

## Attack on the doctor engine check

The fix made `Info` reject an empty version. The obvious next attack is a CLI
that *reports* a version while no daemon is running:

| | Result |
|---|---|
| `DOC-ENGINE` | **pass**, detail `28.0.4` — fooled |
| `DOC-IMAGE` | fail, `image assureweave-runner:1.0.0 not loaded` |
| `all_pass` | **false** |

So the engine row alone can be lied to, and recording that plainly matters: a
version string is a claim by the CLI, not proof of a daemon. But the doctor's
verdict is not fooled, because the image check actually exercises the daemon.
No wrong pass, and the containment is structural rather than accidental —
the checks that follow do real work rather than trusting the first one.

## Disposition

**No new wrong pass.** Pass 2's findings remain fixed, and the six CI-found
defects are each covered by the change that fixed them, with
`internal/oci/engine_info_test.go` added where there was no coverage at all.

Residual, unchanged and still carried: pass 1's capsule attacks have never been
re-derived by hand, and DEFECT-1 stands — a capsule is an unsigned document, so
a bearer who rewrites it consistently is not detectable. That is disclosed as a
trust boundary, not solved. Detached signing remains the real fix and remains
unbuilt.

New residual: the Playwright engine path cannot execute in this environment at
all, so nothing in this pass attacked it. Its only exercise is CI.
