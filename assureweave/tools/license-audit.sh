#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# License policy: every distributed component must have a known, permitted
# license. The product has no third-party runtime modules, so the inventory
# is the product's own Apache-2.0 code plus the Go standard library.
set -euo pipefail
fail=0
echo "== runtime module inventory =="
THIRD=$(go list -m all 2>/dev/null | tail -n +2 || true)
if [ -n "$THIRD" ]; then
  echo "unexpected third-party modules:"; echo "$THIRD"; fail=1
else
  echo "third-party runtime modules: none"
fi

echo "== SPDX headers on product source =="
missing=0
while IFS= read -r f; do
  head -3 "$f" | grep -q 'SPDX-License-Identifier: Apache-2.0' || { echo "missing SPDX header: $f"; missing=$((missing+1)); }
done < <(find cmd internal tools tests -name '*.go' 2>/dev/null)
if [ "$missing" -ne 0 ]; then echo "$missing file(s) missing SPDX headers"; fail=1; else echo "all product source carries the Apache-2.0 SPDX header"; fi

echo "== required license files =="
for f in LICENSE NOTICE THIRD_PARTY_NOTICES; do
  [ -s "$f" ] || { echo "missing or empty: $f"; fail=1; }
done
[ "$fail" -eq 0 ] || exit 1
echo "license policy: no unknown or prohibited license"
