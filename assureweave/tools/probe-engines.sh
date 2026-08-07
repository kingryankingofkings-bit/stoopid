#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Reports which browser engines the G-11 gate can actually drive, as a
# comma-separated list, for the G-01 pin-conformance check.
#
# "Can drive" deliberately means driven end to end, not installed. Firefox and
# WebKit have no equivalent of Chromium's --dump-dom, so they are reachable
# only through Playwright; an installed Firefox with no Playwright is a browser
# this gate cannot use. Reporting it as covered would let the browser-engines
# pin match while G-11 still exercised one engine, which is the precise
# overclaim G-01 exists to catch.
set -euo pipefail

PW_ROOT="${PLAYWRIGHT_BROWSERS_PATH:-/opt/pw-browsers}"
found=()

if command -v node >/dev/null 2>&1 && node -e "import('@playwright/test')" >/dev/null 2>&1; then
  # Ground truth: ask Playwright to launch each engine and close it again.
  # A binary that is present but cannot start is not coverage.
  probe=$(node - <<'JS' 2>/dev/null || true
import { chromium, firefox, webkit } from '@playwright/test';
const ok = [];
for (const [name, type] of [['chromium', chromium], ['firefox', firefox], ['webkit', webkit]]) {
  try { const b = await type.launch(); await b.close(); ok.push(name); } catch {}
}
console.log(ok.join(','));
JS
)
  [ -n "$probe" ] && IFS=',' read -r -a found <<< "$probe"
else
  # No Playwright: only the Chromium CLI path in tools/browser-test.sh is
  # available, so Chromium is the only engine this gate can drive.
  for c in "$PW_ROOT"/chromium-*/chrome-linux/chrome \
           "$(command -v chromium 2>/dev/null || true)" \
           "$(command -v chromium-browser 2>/dev/null || true)" \
           "$(command -v google-chrome 2>/dev/null || true)"; do
    if [ -n "$c" ] && [ -x "$c" ]; then
      found+=(chromium)
      break
    fi
  done
fi

if [ ${#found[@]} -eq 0 ]; then
  echo "engines=none"
else
  printf 'engines=%s\n' "$(IFS=,; echo "${found[*]}")"
fi
