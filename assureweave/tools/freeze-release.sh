#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Freeze the candidate into a read-only directory named by its inventory
# digest. The frozen directory is never modified afterwards.
set -euo pipefail
VERSION="${1:-1.0.0}"
[ -d dist ] || { echo "no dist/ to freeze; run make release first"; exit 1; }
INV=$(cd dist && sha256sum $(ls -1 | sort) | sha256sum | cut -d' ' -f1)
DEST="dist/frozen-${INV:0:16}"
rm -rf "$DEST"
mkdir -p "$DEST"
cp -r dist/* "$DEST"/ 2>/dev/null || true
rm -rf "$DEST/frozen-${INV:0:16}"
cp -r validation "$DEST/validation" 2>/dev/null || true
(cd "$DEST" && find . -type f -exec sha256sum {} \; | sort -k2 > INVENTORY.sha256)
chmod -R a-w "$DEST"
echo "frozen candidate: $DEST"
echo "inventory digest: $INV"
echo "label: Release candidate (independent pass G-16 pending)"
