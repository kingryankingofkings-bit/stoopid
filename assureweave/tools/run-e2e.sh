#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Runs an e2e-tagged suite against the built binary and loaded runner image.
set -euo pipefail
AW="${AW:-dist/assureweave}"
IMG=$(python3 -c "import json;print(json.load(open('validation/raw/runner-image.json'))['engine_image_id'])")
export AW_BIN="$PWD/$AW"
export AW_IMAGE="$IMG"
exec go test -tags e2e -count=1 -timeout 900s "$@"
