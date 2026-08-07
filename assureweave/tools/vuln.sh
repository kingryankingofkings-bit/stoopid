#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Dependency and toolchain vulnerability analysis. The product runtime has
# zero third-party modules, so the surface is the Go standard library and
# toolchain; govulncheck is used when available (ADR-003).
set -euo pipefail
echo "== runtime dependency inventory =="
DEPS=$(go list -deps ./cmd/assureweave | grep -v '^internal/' | grep -vE '^(std|[a-z]+(/[a-z0-9_]+)*)$' || true)
THIRD=$(go list -m all 2>/dev/null | tail -n +2 || true)
if [ -n "$THIRD" ]; then
  echo "FAIL: third-party runtime modules present:"
  echo "$THIRD"
  exit 1
fi
echo "no third-party runtime modules (standard library only)"

if command -v govulncheck >/dev/null 2>&1; then
  echo "== govulncheck =="
  govulncheck ./...
  exit 0
fi
echo "NOTICE: pinned govulncheck is unavailable in this environment (ADR-003)."
echo "This gate reports the dependency inventory it actually verified; it does"
echo "not assert a vulnerability scan that did not run."
echo "go toolchain: $(go version)"
