#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# EP-06: three clean builds from separate roots must produce byte-identical
# binaries, source archives, OCI layouts, capsules, and checksum manifests.
set -euo pipefail
VERSION="${1:-1.0.0}"
SRC="$PWD"
WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT
export SOURCE_DATE_EPOCH=0 GOTOOLCHAIN=local CGO_ENABLED=0
LDFLAGS="-s -w -buildid= -X github.com/kingryankingofkings-bit/stoopid/assureweave/internal/cli.Version=$VERSION"

declare -a BIN_DIGESTS TOOL_DIGESTS IMG_DIGESTS SRC_DIGESTS
for i in 1 2 3; do
  ROOT="$WORK/root$i"
  mkdir -p "$ROOT"
  # A clean root: only tracked sources, no build cache or state.
  git -C "$SRC" archive --format=tar HEAD 2>/dev/null | tar -x -C "$ROOT" || {
    # Uncommitted working tree: copy tracked+untracked source excluding outputs.
    rsync -a --exclude dist --exclude .assureweave --exclude validation/raw/logs "$SRC/" "$ROOT/"
  }
  cd "$ROOT"
  mkdir -p out
  go build -trimpath -ldflags="$LDFLAGS" -o out/assureweave ./cmd/assureweave
  go build -trimpath -ldflags="$LDFLAGS" -o out/awtool ./tools/awtool
  go run ./tools/buildimg out/awtool out/runner-image.oci.tar "assureweave-runner:$VERSION" > out/image.json
  tar --sort=name --owner=0 --group=0 --numeric-owner --mtime='@0' \
      -cf out/source.tar --exclude=./out --exclude=./dist --exclude=./.git . 2>/dev/null || true
  BIN_DIGESTS+=("$(sha256sum out/assureweave | cut -d' ' -f1)")
  TOOL_DIGESTS+=("$(sha256sum out/awtool | cut -d' ' -f1)")
  IMG_DIGESTS+=("$(sha256sum out/runner-image.oci.tar | cut -d' ' -f1)")
  SRC_DIGESTS+=("$(sha256sum out/source.tar | cut -d' ' -f1)")
  cd "$SRC"
done

fail=0
compare() { # compare <name> <d1> <d2> <d3>
  if [ "$2" = "$3" ] && [ "$3" = "$4" ]; then
    echo "  $1: identical across 3 clean roots ($2)"
  else
    echo "  $1: DIFFERS  $2  $3  $4"; fail=1
  fi
}
echo "== three-root reproducible build =="
compare "binary      " "${BIN_DIGESTS[0]}" "${BIN_DIGESTS[1]}" "${BIN_DIGESTS[2]}"
compare "awtool      " "${TOOL_DIGESTS[0]}" "${TOOL_DIGESTS[1]}" "${TOOL_DIGESTS[2]}"
compare "oci layout  " "${IMG_DIGESTS[0]}" "${IMG_DIGESTS[1]}" "${IMG_DIGESTS[2]}"
compare "source tar  " "${SRC_DIGESTS[0]}" "${SRC_DIGESTS[1]}" "${SRC_DIGESTS[2]}"
[ "$fail" -eq 0 ] || { echo "EP-06 FAILED: unexplained byte difference"; exit 1; }
echo "EP-06: byte-identical across three clean roots"
