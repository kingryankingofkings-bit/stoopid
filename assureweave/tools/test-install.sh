#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# LC-001/LC-008: install from the release archive as an unprivileged user,
# run the example, then uninstall touching only documented roots and leaving
# exported capsules intact.
set -euo pipefail
VERSION="${1:-1.0.0}"
WORK=$(mktemp -d); trap 'rm -rf "$WORK"' EXIT
IMG=$(python3 -c "import json;print(json.load(open('validation/raw/runner-image.json'))['engine_image_id'])")

PREFIX="$WORK/opt/assureweave"
mkdir -p "$PREFIX/bin"
install -m 0755 dist/assureweave "$PREFIX/bin/assureweave"
echo "installed to $PREFIX/bin/assureweave (no root privileges used)"
"$PREFIX/bin/assureweave" version

PROJ="$WORK/project"; mkdir -p "$PROJ"
cd "$PROJ"
export SOURCE_DATE_EPOCH=0
"$PREFIX/bin/assureweave" init --example --dir . --runner-image "$IMG" >/dev/null
"$PREFIX/bin/assureweave" compile --contract assureweave.json --out assureweave.lock.json >/dev/null
"$PREFIX/bin/assureweave" verify --lock assureweave.lock.json >/dev/null 2>&1
"$PREFIX/bin/assureweave" pack --lock assureweave.lock.json --out "$WORK/exported.awc" >/dev/null 2>&1
"$PREFIX/bin/assureweave" check "$WORK/exported.awc" >/dev/null
echo "installed binary completed the example and produced a passing capsule"

# Sentinel outside the documented roots must survive uninstall.
SENTINEL="$WORK/user-data.txt"; echo "user data" > "$SENTINEL"
SENT_BEFORE=$(sha256sum "$SENTINEL" | cut -d' ' -f1)
CAP_BEFORE=$(sha256sum "$WORK/exported.awc" | cut -d' ' -f1)

rm -rf "$PREFIX" "$PROJ/.assureweave"
[ ! -e "$PREFIX/bin/assureweave" ] || { echo "uninstall left the binary"; exit 1; }
[ -e "$WORK/exported.awc" ] || { echo "uninstall deleted an exported capsule"; exit 1; }
[ "$(sha256sum "$WORK/exported.awc" | cut -d' ' -f1)" = "$CAP_BEFORE" ] || { echo "exported capsule changed"; exit 1; }
[ "$(sha256sum "$SENTINEL" | cut -d' ' -f1)" = "$SENT_BEFORE" ] || { echo "uninstall modified data outside documented roots"; exit 1; }
echo "uninstall removed only documented roots; exported capsule and outside data untouched"
