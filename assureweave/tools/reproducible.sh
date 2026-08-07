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

# Which source do the clean roots build from? The distribution in dist/ is
# built from the working tree, so comparing it against a build of HEAD is
# only meaningful when the two are the same thing. Decide explicitly and say
# so, rather than reporting "unexplained byte difference" for a tree that
# simply has uncommitted edits.
#
# The check is scoped to source that affects the build: the verification
# program writes its own raw evidence under validation/ while it runs, so an
# unscoped check would call every candidate dirty, including one whose
# source is fully committed.
# traceability.json is excluded for the same reason as validation/: it is
# generated evidence, not build source. G-02 rewrites it during the very run
# that G-12 then judges, so any change to the traceability mapping made the
# gate report "built from an uncommitted working tree" about a file that has
# no effect on the built bytes at all. It stays tracked -- it is evidence a
# reader may want -- but it cannot make a candidate look unreproducible.
DIRTY_FILES=$(git -C "$SRC" status --porcelain -- . 2>/dev/null \
  | cut -c4- \
  | grep -vE '(^|/)(dist|validation|\.assureweave)/' \
  | grep -vE '(^|/)traceability\.json$' || true)
DIRTY=0
[ -n "$DIRTY_FILES" ] && DIRTY=1

for i in 1 2 3; do
  ROOT="$WORK/root$i"
  mkdir -p "$ROOT"
  # A clean root: only sources, no build cache, no local run state.
  if [ "$DIRTY" -eq 0 ]; then
    git -C "$SRC" archive --format=tar HEAD | tar -x -C "$ROOT"
  else
    # tar, not rsync: rsync is not a declared build input and is absent from
    # the verified environment, so this branch failed with exit 127 the first
    # time a dirty tree actually selected it. tar is already required by the
    # clean path below and by the source-archive step, so using it here adds
    # no dependency the gate did not already have.
    ( cd "$SRC" && tar -c \
        --exclude=./dist --exclude=./.assureweave \
        --exclude=./validation/raw/logs --exclude=./.git . ) | tar -x -C "$ROOT"
  fi
  cd "$ROOT"
  mkdir -p out
  go build -trimpath -buildvcs=false -ldflags="$LDFLAGS" -o out/assureweave ./cmd/assureweave
  go build -trimpath -buildvcs=false -ldflags="$LDFLAGS" -o out/awtool ./tools/awtool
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
if [ "$DIRTY" -eq 0 ]; then
  echo "  source under test: committed HEAD ($(git -C "$SRC" rev-parse --short HEAD))"
else
  echo "  source under test: WORKING TREE (uncommitted changes present)"
fi
compare "binary      " "${BIN_DIGESTS[0]}" "${BIN_DIGESTS[1]}" "${BIN_DIGESTS[2]}"
compare "awtool      " "${TOOL_DIGESTS[0]}" "${TOOL_DIGESTS[1]}" "${TOOL_DIGESTS[2]}"
compare "oci layout  " "${IMG_DIGESTS[0]}" "${IMG_DIGESTS[1]}" "${IMG_DIGESTS[2]}"
compare "source tar  " "${SRC_DIGESTS[0]}" "${SRC_DIGESTS[1]}" "${SRC_DIGESTS[2]}"
# A gate that compares three fresh builds only to each other proves they
# agree with themselves, not that the shipped artifact is what the source
# produces. Compare against the distributed binary (G-16 DEFECT-4).
echo "== distributed artifact comparison =="
if [ -f "$SRC/dist/assureweave" ]; then
  DIST_BIN=$(sha256sum "$SRC/dist/assureweave" | cut -d' ' -f1)
  if [ "$DIST_BIN" = "${BIN_DIGESTS[0]}" ]; then
    echo "  distributed binary matches the clean-room build ($DIST_BIN)"
  else
    echo "  distributed binary: $DIST_BIN"
    echo "  clean-room build:   ${BIN_DIGESTS[0]}"
    echo "FAIL: the distributed binary is not what this source produces"
    fail=1
  fi
else
  echo "FAIL: no distributed binary to compare against; run 'make release' first"
  fail=1
fi

# Determinism can hold perfectly while the candidate is still unreleasable.
# A release candidate must be built from committed source, or nobody can
# obtain the source that produced it. Reported separately so the two
# failures are never confused (they were, once, and cost a full run).
echo "== provenance of the candidate =="
if [ "$DIRTY" -eq 0 ]; then
  echo "  candidate is built from committed source"
else
  echo "  candidate is built from an uncommitted working tree"
  echo "FAIL: a release candidate must be built from committed source;"
  echo "      commit the working tree and re-run this gate"
  fail=1
fi

[ "$fail" -eq 0 ] || { echo "EP-06 FAILED: see the failing section above"; exit 1; }
echo "EP-06: byte-identical across three clean roots, equal to the distributed"
echo "binary, and built from committed source"
