#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# REL-003: the release must contain every required document and artifact,
# each non-empty, and must not contain development-only material.
set -euo pipefail
fail=0
echo "== required release artifacts =="
for f in dist/assureweave dist/awtool dist/runner-image.oci.tar dist/sbom.spdx.json dist/SHA256SUMS; do
  [ -s "$f" ] || { echo "missing or empty: $f"; fail=1; }
done
echo "== required release documents =="
for f in LICENSE NOTICE THIRD_PARTY_NOTICES CHANGELOG.md SECURITY.md SUPPORT.md docs/limitations.md; do
  [ -s "$f" ] || { echo "missing or empty: $f"; fail=1; }
done
echo "== no development artifacts in the distribution =="
if ls dist/*.test dist/*.prof 2>/dev/null | grep -q .; then
  echo "development artifacts present in dist/"; fail=1
fi
echo "== no fabricated contact details =="
if grep -rIniE '(support|security)@(example|assureweave)\.(com|org|io)' SECURITY.md SUPPORT.md docs/ 2>/dev/null; then
  echo "FAIL: documentation contains an invented contact address"; fail=1
fi
[ "$fail" -eq 0 ] || exit 1
echo "package audit: complete, accurate, no invented contact"
