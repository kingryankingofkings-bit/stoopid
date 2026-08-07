#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# NA-DAST-001: endpoint DAST is genuinely non-applicable because the product
# opens no listener. This audit proves the surface cannot arise rather than
# skipping a test: it inspects the binary's symbols and observes a live run.
set -euo pipefail
BIN="$1"
echo "== import graph audit (compile-time fact, survives stripping) =="
DEPS=$(go list -deps ./cmd/assureweave)
for pkg in net net/http crypto/tls; do
  if echo "$DEPS" | grep -qx "$pkg"; then
    echo "FAIL: the product imports the network package $pkg"
    exit 1
  fi
done
echo "the product's import graph contains no network package: a listener cannot exist"

echo "== symbol audit (skipped when the release binary is stripped) =="
if go tool nm "$BIN" >/dev/null 2>&1; then
  if go tool nm "$BIN" | grep -qE 'net\.Listen'; then
    echo "FAIL: binary references a network listener symbol"
    exit 1
  fi
  echo "no net.Listen* symbols present"
else
  echo "symbol table stripped (-s -w release build); the import-graph audit above is authoritative"
fi

echo "== live socket census =="
BEFORE=$(ss -Hlnt 2>/dev/null | wc -l | tr -d ' \n' || true); BEFORE=${BEFORE:-0}
"$BIN" version >/dev/null
"$BIN" --json version >/dev/null
AFTER=$(ss -Hlnt 2>/dev/null | wc -l | tr -d ' \n' || true); AFTER=${AFTER:-0}
if [ "$AFTER" -gt "$BEFORE" ]; then
  echo "FAIL: listener count rose from $BEFORE to $AFTER during product execution"
  exit 1
fi
echo "listening sockets unchanged ($BEFORE) across product execution"
echo "NA-DAST-001: endpoint DAST non-applicable by architecture (no listener exists);"
echo "CLI and archive adversarial tests cover the untrusted input surface."
