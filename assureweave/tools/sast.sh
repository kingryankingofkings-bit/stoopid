#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Static analysis: go vet plus a dangerous-API denylist over product code.
# The product must never shell out from the core, follow symlinks blindly,
# or import a network client.
set -euo pipefail
go vet ./...
echo "go vet: clean"

fail=0
check() { # check <description> <pattern> <paths...>
  desc="$1"; pat="$2"; shift 2
  if hits=$(grep -RnE "$pat" "$@" --include='*.go' 2>/dev/null | grep -v '_test.go' | grep -v '^tools/' ); then
    if [ -n "$hits" ]; then
      echo "DENIED: $desc"
      echo "$hits"
      fail=1
    fi
  fi
}
# The core must not use an implicit shell for obligation commands.
check "shell invocation in core" '\bexec\.Command\("(sh|bash|/bin/sh|/bin/bash)"' internal cmd
# The core must not open network connections (the runner denies network in
# the container; the product itself must not dial out at all).
check "network client in core" '\b(net/http|net\.Dial|net\.Listen)\b' internal/canon internal/ceir internal/graph internal/oracle internal/policy internal/store internal/capsule internal/check internal/report internal/diff internal/ablate internal/adapter
# No plugin loading anywhere.
check "plugin loading" '"plugin"' internal cmd
# No unsafe pointer arithmetic in the decision path.
check "unsafe package" '"unsafe"' internal cmd
if [ "$fail" -ne 0 ]; then
  echo "SAST denylist violations found"
  exit 1
fi
echo "dangerous-API denylist: clean"
