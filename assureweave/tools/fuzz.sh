#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Five parser/input fuzz targets, time-bounded for the 45-minute gate, plus
# the permanent regression corpus checked into testdata/fuzz.
set -euo pipefail
DUR="${FUZZ_TIME:-30s}"
run_target() { # run_target <package> <target>
  echo "== fuzz $2 ($DUR) =="
  go test -run '^$' -fuzz "^$2$" -fuzztime "$DUR" "$1"
}
run_target ./internal/canon    FuzzDecodeStrict
run_target ./internal/ceir     FuzzParseContract
run_target ./internal/capsule  FuzzCapsuleRead
run_target ./internal/adapter  FuzzImportAdapters
run_target ./internal/ceir     FuzzRelPath
echo "all fuzz targets completed with no crash, hang, or unexpected acceptance"
