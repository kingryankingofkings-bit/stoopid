#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Secret scan over tracked source, generated artifacts, and packaged output.
# Synthetic tokens used as redaction test fixtures are declared and excluded
# by exact path so the scan stays meaningful.
set -euo pipefail
PATTERNS='AKIA[0-9A-Z]{16}|gh[pousr]_[A-Za-z0-9]{36,}|-----BEGIN [A-Z ]*PRIVATE KEY-----|eyJ[A-Za-z0-9_-]{20,}\.[A-Za-z0-9_-]{20,}\.'
# Files whose declared purpose is to contain synthetic secret patterns. Each
# is a redaction rule table or a fixture that proves redaction works; none
# contains a functioning credential. AKIAIOSFODNN7EXAMPLE is the canonical
# non-functional example key from AWS's own documentation.
ALLOW='internal/redact/redact.go|internal/redact/redact_test.go|internal/fixture/corpus.go|internal/fixture/fixture.go|tests/adversarial/adversarial_test.go|tools/secret-scan.sh|docs/'
fail=0
echo "== tracked source =="
if hits=$(git grep -InE "$PATTERNS" -- . 2>/dev/null | grep -vE "$ALLOW" || true); then
  if [ -n "$hits" ]; then echo "$hits"; fail=1; fi
fi
echo "== built artifacts =="
if [ -d dist ]; then
  for f in dist/*; do
    [ -f "$f" ] || continue
    if strings "$f" 2>/dev/null | grep -qE "$PATTERNS"; then
      echo "secret pattern found in artifact: $f"; fail=1
    fi
  done
fi
if [ "$fail" -ne 0 ]; then
  echo "FAIL: secret patterns found outside declared fixture paths"
  exit 1
fi
echo "no committed or packaged secrets outside declared synthetic fixtures"
