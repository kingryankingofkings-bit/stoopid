#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Produces the shipped example capsule from the real pipeline, so a
# recipient can verify a genuine passing capsule offline with no build.
set -euo pipefail
IMG="$1"
OUT="$(cd "$(dirname "$2")" && pwd)/$(basename "$2")"
AW="$PWD/dist/assureweave"
WORK=$(mktemp -d); trap 'rm -rf "$WORK"' EXIT
cd "$WORK"
export SOURCE_DATE_EPOCH=0
"$AW" init --example --dir . --runner-image "$IMG" >/dev/null
"$AW" compile --contract assureweave.json --out assureweave.lock.json >/dev/null
"$AW" verify --lock assureweave.lock.json >/dev/null
"$AW" pack --lock assureweave.lock.json --out "$OUT" >/dev/null
"$AW" check "$OUT" >/dev/null
echo "example capsule: $OUT ($(stat -c%s "$OUT") bytes, verified)"
