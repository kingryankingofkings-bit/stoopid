# Tutorial: first run

Every command below is copy-paste and runs offline. The documentation gate
executes this file's commands verbatim in a clean environment.

## Before you start

```
assureweave doctor
```

Every P0 row must pass. If the engine row fails, start a Docker-compatible
engine — there is no host execution fallback by design. If the image row
fails, load the runner image:

```
docker load -i runner-image.oci.tar
```

## 1. Create the example

```
mkdir demo && cd demo
assureweave init --example --dir .
```

You now have a real, generated project — not a mock:

- `src/data/input.json` — the application's source document.
- `assureweave.json` — the change contract.
- `EXAMPLE-GUIDE.md` — what each obligation proves.

The contract declares four obligations:

| Obligation | Stage | Proves |
|---|---|---|
| `OB-TRANSFORM` | source | The transform emits exactly the expected canonical bytes. |
| `OB-NETDENY` | source | The sandbox denies network egress. |
| `OB-PACKAGE` | source | The release artifact is built from the transform output. |
| `OB-SMOKE` | package | The *packaged bytes* behave correctly after extraction. |

## 2. Validate the contract

```
assureweave lint --contract assureweave.json
```

This checks syntax, schema version, identity grammar, paths, and limits. It
executes nothing.

## 3. Compile the graph

```
assureweave compile --contract assureweave.json --out assureweave.lock.json
```

The compiler builds the typed DAG and refuses cycles, dangling references,
illegal edge types, duplicate providers, orphaned critical claims, and any
critical claim without a total path to exact final-artifact evidence. It
writes a canonical lock whose bytes depend only on meaning, not formatting.

## 4. Run the obligations

```
assureweave verify --lock assureweave.lock.json
```

Each obligation runs as direct argv in a container with the network denied,
as a nonroot user, with all capabilities dropped, the source mounted
read-only, and CPU, memory, process, time, and output limits enforced.

## 5. Package and bind

```
assureweave pack --lock assureweave.lock.json --out example.awc
```

This computes the artifact's SHA-256, extracts it into a fresh directory,
runs the package-stage obligations against *those* bytes, and writes the
capsule.

## 6. Verify offline

```
assureweave check example.awc
```

`check` reads only the capsule. It executes nothing, loads no plugin, and
opens no connection. Exit 0 means a genuine release pass.

## 7. Break it on purpose

The point of the product is what happens when something is wrong.

**Change one byte of the source:**

```
python3 - <<'PY'
import json
d = json.load(open('src/data/input.json'))
d['title'] = 'tampered'
json.dump(d, open('src/data/input.json','w'), indent=2)
PY

assureweave verify --lock assureweave.lock.json; echo "exit=$?"
```

Exit 2: the source tree digest no longer matches the locked identity. The
evidence you already have describes different bytes, so it is stale rather
than silently reused.

**Substitute the artifact:**

```
cp example.awc saved.awc
printf 'x' >> some-other-file.tar.gz 2>/dev/null || true
assureweave check saved.awc --artifact some-other-file.tar.gz; echo "exit=$?"
```

Exit 3: the external artifact does not match the packaged subject.

**Break a trace edge** — edit `assureweave.json` so a claim references a
problem that does not exist, then recompile. Exit 2 with the exact broken
path named.

## What to read next

- [reference.md](reference.md) — every command, flag, exit code, and limit.
- [limitations.md](limitations.md) — what a passing capsule does not mean.
- [architecture.md](architecture.md) — how the pieces fit together.
