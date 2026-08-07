#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# gofmt plus generated-file stability: zero diff required.
set -euo pipefail
UNFORMATTED=$(gofmt -l cmd internal tools tests 2>/dev/null || true)
if [ -n "$UNFORMATTED" ]; then
  echo "gofmt reports unformatted files:"
  echo "$UNFORMATTED"
  exit 1
fi
echo "gofmt: clean"
# Published schemas must match the embedded copies byte for byte.
for f in internal/schemas/*.json; do
  base=$(basename "$f")
  if ! cmp -s "$f" "schemas/$base"; then
    echo "generated schema drift: schemas/$base != $f"
    exit 1
  fi
done
echo "schemas: embedded and published copies identical"
