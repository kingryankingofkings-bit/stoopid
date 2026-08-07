#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Reports which browser engines this environment can actually drive, as a
# comma-separated list. Used by the G-01 pin-conformance gate. Reports only
# what is present; it never infers an engine from a package manifest.
set -euo pipefail

PW_ROOT="${PLAYWRIGHT_BROWSERS_PATH:-/opt/pw-browsers}"
found=()

# Chromium: the full browser build, not the headless shell, which cannot run
# the JS-enabled render the G-11 gates perform.
if compgen -G "$PW_ROOT/chromium-*/chrome-linux/chrome" >/dev/null 2>&1; then
  found+=(chromium)
fi
if compgen -G "$PW_ROOT/firefox-*/firefox/firefox" >/dev/null 2>&1; then
  found+=(firefox)
fi
if compgen -G "$PW_ROOT/webkit-*/pw_run.sh" >/dev/null 2>&1; then
  found+=(webkit)
fi

if [ ${#found[@]} -eq 0 ]; then
  echo "engines=none"
else
  printf 'engines=%s\n' "$(IFS=,; echo "${found[*]}")"
fi
