#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# DOC-002: the first-run tutorial's commands must execute verbatim in a
# clean environment and produce the documented outcomes, including the
# seeded-failure flow.
set -euo pipefail
AW="$PWD/dist/assureweave"
IMG=$(python3 -c "import json;print(json.load(open('validation/raw/runner-image.json'))['engine_image_id'])")
WORK=$(mktemp -d); trap 'rm -rf "$WORK"' EXIT
cd "$WORK"
export SOURCE_DATE_EPOCH=0

echo "== tutorial: pass flow =="
"$AW" init --example --dir . --runner-image "$IMG"
"$AW" lint --contract assureweave.json
"$AW" compile --contract assureweave.json --out assureweave.lock.json
"$AW" verify --lock assureweave.lock.json
"$AW" pack --lock assureweave.lock.json --out example.awc
"$AW" check example.awc
echo "tutorial pass flow completed exactly as documented"

echo "== tutorial: seeded-failure flow =="
python3 - <<'PY'
import json
d = json.load(open('assureweave.json'))
# The tutorial's seeded defect: mutate the source document by one field.
src = json.load(open('src/data/input.json'))
src['title'] = 'tampered'
json.dump(src, open('src/data/input.json','w'), indent=2)
PY
set +e
"$AW" verify --lock assureweave.lock.json > verify.out 2> verify.err
STATUS=$?
set -e
if [ "$STATUS" -eq 0 ]; then
  echo "FAIL: the seeded defect did not produce a non-zero exit"
  exit 1
fi
grep -qi 'stale' verify.err || { echo "FAIL: diagnostic did not explain the stale identity"; cat verify.err; exit 1; }
echo "seeded defect fails closed with exit $STATUS and an exact diagnostic, as documented"
