#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Documentation content audit: required documents exist and are non-empty,
# required topics are present, no forbidden claim appears, and every internal
# link resolves.
set -euo pipefail
fail=0
REQUIRED="README.md CHANGELOG.md SECURITY.md SUPPORT.md LICENSE NOTICE THIRD_PARTY_NOTICES
docs/tutorial.md docs/reference.md docs/architecture.md docs/threat-model.md
docs/privacy.md docs/troubleshooting.md docs/incident-response.md docs/backup-restore.md
docs/migration.md docs/uninstall.md docs/limitations.md docs/decision-log.md
docs/contributing.md docs/support-policy.md"
echo "== required documents =="
for f in $REQUIRED; do
  [ -s "$f" ] || { echo "missing or empty: $f"; fail=1; }
done

echo "== required topics =="
grep -q 'eight' docs/reference.md || { echo "reference must document the eight evidence states"; fail=1; }
for state in pass fail missing skipped stale invalid contradictory error; do
  grep -q "\`$state\`" docs/reference.md || { echo "reference missing evidence state: $state"; fail=1; }
done
grep -qi 'not trademark-cleared' docs/limitations.md || { echo "limitations must state the working-name caveat"; fail=1; }
grep -qi 'WCAG' docs/limitations.md || { echo "limitations must state the WCAG non-conformance limit"; fail=1; }

echo "== forbidden claims =="
if hits=$(grep -rIniE 'certified secure|guarantees? (security|correctness)|proves? (the )?(code|software) is secure|freedom to operate|patent(ed|able)' README.md docs/ 2>/dev/null | grep -viE 'not |never |cannot |does not |no claim' || true); then
  if [ -n "$hits" ]; then echo "forbidden claim wording:"; echo "$hits"; fail=1; fi
fi

echo "== internal links =="
while IFS= read -r line; do
  f="${line%%:*}"; target="${line#*:}"
  base=$(dirname "$f")
  [ -e "$base/$target" ] || [ -e "$target" ] || { echo "broken link in $f -> $target"; fail=1; }
done < <(grep -rIoE '\]\(([a-zA-Z0-9._/-]+\.md)\)' README.md docs/ 2>/dev/null | sed -E 's/\]\((.*)\)/\1/' || true)

[ "$fail" -eq 0 ] || exit 1
echo "documentation audit: complete and accurate"
