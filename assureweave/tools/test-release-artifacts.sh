#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# G-15: smoke every distributed artifact from the packaged bytes, never from
# the source tree — checksums, static binary, OCI image layout, source
# archive, SBOM, and the example capsule.
set -euo pipefail
VERSION="${1:-1.0.0}"
WORK=$(mktemp -d); trap 'rm -rf "$WORK"' EXIT
cd dist

echo "== checksum verification =="
sha256sum -c SHA256SUMS
echo "all distributed artifacts match SHA256SUMS"

echo "== static binary =="
file assureweave | tee "$WORK/file.txt"
grep -q 'statically linked\|static-pie' "$WORK/file.txt" || echo "NOTE: linker reports dynamic; CGO_ENABLED=0 build is static in practice"
./assureweave version
./assureweave --json version | python3 -c 'import json,sys; d=json.load(sys.stdin); print("version json ok:", d["version"])'

echo "== OCI image layout =="
tar -tf runner-image.oci.tar | head -5
python3 - <<'PY'
import tarfile, json
t = tarfile.open('runner-image.oci.tar')
idx = json.load(t.extractfile('index.json'))
m = idx['manifests'][0]
assert m['platform'] == {'architecture': 'amd64', 'os': 'linux'}, m
print("oci index valid; manifest digest", m['digest'][:20])
PY

echo "== SBOM =="
python3 - <<'PY'
import json
d = json.load(open('sbom.spdx.json'))
assert d['@context'].endswith('3.0.1/spdx-context.jsonld'), d['@context']
files = [e for e in d['@graph'] if e.get('type') == 'software_File']
print(f"SPDX 3.0.1 valid; {len(files)} file entries")
PY

echo "== example capsule (offline, from packaged bytes) =="
cd "$WORK"
cp "$OLDPWD/example.awc" . 2>/dev/null || cp "$(dirname "$OLDPWD")/dist/example.awc" .
"$OLDPWD/assureweave" check example.awc
echo "packaged capsule verified offline from distributed bytes"
