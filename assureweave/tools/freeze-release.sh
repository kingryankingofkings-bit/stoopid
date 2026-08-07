#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Freeze the candidate into a read-only directory named by its inventory
# digest. The frozen directory is never modified afterwards.
set -euo pipefail
VERSION="${1:-1.0.0}"
[ -d dist ] || { echo "no dist/ to freeze; run make release first"; exit 1; }

# Only regular files at the top level participate in the inventory digest.
# Previously frozen candidates are directories under dist/ and must not be
# hashed as if they were release artifacts (G-16 DEFECT-5 follow-up).
INV=$(cd dist && find . -maxdepth 1 -type f -printf '%P\n' | LC_ALL=C sort \
        | xargs -r sha256sum | sha256sum | cut -d' ' -f1)
DEST="dist/frozen-${INV:0:16}"
if [ -e "$DEST" ]; then
  chmod -R u+w "$DEST"
  rm -rf "$DEST"
fi
mkdir -p "$DEST"
(cd dist && find . -maxdepth 1 -type f -printf '%P\n' | while read -r f; do
   cp "$f" "frozen-${INV:0:16}/$f"
 done)
cp -r validation "$DEST/validation" 2>/dev/null || true
# The inventory cannot contain its own digest (the value would have to
# exist before the file does). Exclude it and publish its digest separately
# so `sha256sum -c` verifies cleanly (G-16 DEFECT-5).
(cd "$DEST" && find . -type f ! -name INVENTORY.sha256 -exec sha256sum {} \; | LC_ALL=C sort -k2 > INVENTORY.sha256)
INV_DIGEST=$(sha256sum "$DEST/INVENTORY.sha256" | cut -d' ' -f1)
printf '%s  INVENTORY.sha256\n' "$INV_DIGEST" > "$DEST/INVENTORY.sha256.digest"
chmod -R a-w "$DEST"
echo "frozen candidate: $DEST"
echo "version: $VERSION"
echo "inventory digest: $INV"
echo "INVENTORY.sha256 digest: $INV_DIGEST (published separately; verify with"
echo "  sha256sum -c $DEST/INVENTORY.sha256.digest)"
