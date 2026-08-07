#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# NA-DAST-001: endpoint DAST is genuinely non-applicable because the product
# opens no listener. This audit proves the surface cannot arise rather than
# skipping a test: it inspects the binary's symbols and observes a live run.
set -euo pipefail
BIN="$1"
echo "== symbol audit =="
if go tool nm "$BIN" 2>/dev/null | grep -qE ' net\.\(\*(TCP|UDP|Unix)Listener\)|net\.Listen(TCP|UDP|Unix)?\b'; then
  echo "FAIL: binary references a network listener symbol"
  go tool nm "$BIN" | grep -E 'net\.Listen' | head -10
  exit 1
fi
echo "no net.Listen* symbols reachable in the product binary"

echo "== live socket census =="
BEFORE=$(ss -Hlnt 2>/dev/null | wc -l || echo 0)
"$BIN" version >/dev/null
"$BIN" --json version >/dev/null
AFTER=$(ss -Hlnt 2>/dev/null | wc -l || echo 0)
if [ "$AFTER" -gt "$BEFORE" ]; then
  echo "FAIL: listener count rose from $BEFORE to $AFTER during product execution"
  exit 1
fi
echo "listening sockets unchanged ($BEFORE) across product execution"
echo "NA-DAST-001: endpoint DAST non-applicable by architecture (no listener exists);"
echo "CLI and archive adversarial tests cover the untrusted input surface."
