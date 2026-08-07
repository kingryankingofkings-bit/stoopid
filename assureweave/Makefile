# SPDX-License-Identifier: Apache-2.0
# AssureWeave build and release verification.
#
# One-command flow:
#   make bootstrap        # network allowed; verify toolchain and build the runner image
#   make verify-release   # network denied for product gates; runs G-01..G-16
#   make freeze-release   # copy the candidate to a read-only digest-named directory
#
# Every gate writes a structured result under validation/raw/ with the exact
# command, exit status, duration, and artifact digests. A summary generator
# may read those results but never invents or overwrites them.

SHELL := /bin/bash
.SHELLFLAGS := -eu -o pipefail -c

VERSION      ?= 1.0.0
GO           ?= go
GOFLAGS      ?=
SOURCE_DATE_EPOCH ?= 0
export SOURCE_DATE_EPOCH
export GOTOOLCHAIN := local
export CGO_ENABLED := 0

DIST      := dist
VAL       := validation/raw
AW        := $(DIST)/assureweave
AWTOOL    := $(DIST)/awtool
IMAGE_TAR := $(DIST)/runner-image.oci.tar
IMAGE_REF := assureweave-runner:$(VERSION)
LDFLAGS   := -s -w -buildid= -X github.com/kingryankingofkings-bit/stoopid/assureweave/internal/cli.Version=$(VERSION)
# -buildvcs=false: without it the toolchain stamps the git revision, time, and
# dirty flag into the binary, so the shipped bytes depend on repository state
# and cannot be reproduced from a source archive. Found by the G-12 gate once
# it started comparing the distribution against the clean-room build.
BUILDFLAGS := -trimpath -buildvcs=false -ldflags="$(LDFLAGS)"

# gate runs a command, capturing raw stdout/stderr and a structured result.
# usage: $(call gate,G-03-lint,make lint)
define gate
	@mkdir -p $(VAL)/logs
	@tools/run-gate.sh "$(1)" $(2)
endef

.PHONY: help
help:
	@echo "targets: bootstrap dev release verify-release freeze-release clean"
	@echo "gates:   environment-gate format-check lint typecheck sast test-unit"
	@echo "         test-integration"
	@echo "         test-contract test-e2e test-property test-metamorphic fuzz"
	@echo "         race test-adversarial test-os-authorization audit-no-listener"
	@echo "         vuln secrets licenses sbom-check reproducible test-install"
	@echo "         test-lifecycle test-interrupt test-degraded test-corruption"
	@echo "         test-forgery (G-16 regression suite)"
	@echo "         benchmark-gate corpus-gate docs-check test-release-artifacts"

# ---------------------------------------------------------------- bootstrap

.PHONY: bootstrap
bootstrap: $(VAL)/environment.json runner-image
	@echo "bootstrap complete: toolchain verified, runner image built and loaded"

# G-01 asserts the capability floor and compares every declared pin against
# what this environment actually supplies. Deviations attributed to an ADR are
# recorded, not waived; drift with no ADR fails the gate.
.PHONY: environment-gate
environment-gate: $(VAL)/environment.json
	$(call gate,G-01-environment,tools/environment-gate.sh)

$(VAL)/environment.json:
	@mkdir -p $(VAL)
	tools/capture-environment.sh $@

.PHONY: runner-image
runner-image: $(AWTOOL)
	@mkdir -p $(DIST)
	$(GO) run ./tools/buildimg $(AWTOOL) $(IMAGE_TAR) $(IMAGE_REF) --load > $(VAL)/runner-image.json
	@echo "runner image: $$(python3 -c "import json;print(json.load(open('$(VAL)/runner-image.json'))['engine_image_id'])")"

RUNNER_IMAGE_ID = $(shell python3 -c "import json;print(json.load(open('$(VAL)/runner-image.json'))['engine_image_id'])" 2>/dev/null)

# ------------------------------------------------------------------- build

$(AWTOOL): $(shell find tools/awtool internal -name '*.go' 2>/dev/null)
	@mkdir -p $(DIST)
	$(GO) build $(BUILDFLAGS) -o $@ ./tools/awtool

$(AW): $(shell find cmd internal -name '*.go' 2>/dev/null)
	@mkdir -p $(DIST)
	$(GO) build $(BUILDFLAGS) -o $@ ./cmd/assureweave

.PHONY: build
build: $(AW) $(AWTOOL)

.PHONY: dev
dev: build runner-image
	@echo "development ready: $(AW) built, runner image loaded"
	@$(AW) version

# The shipped example capsule is a release artifact: it is what a recipient
# verifies offline without building anything.
.PHONY: example-capsule
example-capsule: build runner-image
	@tools/build-example-capsule.sh $(RUNNER_IMAGE_ID) $(DIST)/example.awc

.PHONY: release
release: build runner-image example-capsule sbom checksums
	@echo "release artifacts in $(DIST)"

# ------------------------------------------------------------------- gates

.PHONY: format-check
format-check:
	$(call gate,G-03-format,tools/check-format.sh)

.PHONY: lint
lint:
	$(call gate,G-03-lint,tools/lint.sh)

.PHONY: typecheck
typecheck:
	$(call gate,G-03-typecheck,$(GO) build ./...)

.PHONY: sast
sast:
	$(call gate,G-03-sast,tools/sast.sh)

.PHONY: test-unit
test-unit:
	$(call gate,G-04-unit,$(GO) test -count=1 ./internal/...)

.PHONY: test-integration
test-integration: build runner-image
	$(call gate,G-04-integration,tools/run-e2e.sh ./tests/integration/...)

.PHONY: test-contract
test-contract:
	$(call gate,G-04-contract,$(GO) test -count=1 -run 'Schema|Adapter|Import|Contract' ./internal/...)

.PHONY: test-e2e
test-e2e: build runner-image
	$(call gate,G-04-e2e,tools/run-e2e.sh ./tests/pop/...)

.PHONY: test-property
test-property:
	$(call gate,G-04-property,$(GO) test -count=1 -run 'Property|Invariant|Permutation' ./internal/...)

.PHONY: test-metamorphic
test-metamorphic:
	$(call gate,G-04-metamorphic,$(GO) test -count=1 -run 'Metamorphic|Determinis|Canonical|Locale' ./internal/... ./tests/...)

.PHONY: fuzz
fuzz:
	$(call gate,G-06-fuzz,tools/fuzz.sh)

# The race detector requires cgo, which the static release build disables.
# It is a test-time analysis only and never affects the distributed binary.
.PHONY: race
race:
	$(call gate,G-06-race,env CGO_ENABLED=1 $(GO) test -count=1 -race ./internal/store/... ./internal/runner/... ./internal/canon/...)

.PHONY: mutation
mutation: build
	$(call gate,G-06-mutation,$(GO) run ./tools/mutate --packages internal/canon,internal/ceir,internal/graph,internal/policy,internal/capsule --out $(VAL)/mutation-detail.json)

.PHONY: test-adversarial
test-adversarial: build runner-image
	$(call gate,G-06-adversarial,tools/run-e2e.sh ./tests/adversarial/...)

.PHONY: test-forgery
test-forgery: build runner-image
	$(call gate,G-16-forgery-regression,tools/run-e2e.sh ./tests/forgery/...)

.PHONY: test-os-authorization
test-os-authorization:
	$(call gate,G-07-os-authorization,$(GO) test -count=1 -run 'Permission|Private|Lock|Outside' ./internal/store/...)

.PHONY: audit-no-listener
audit-no-listener: build
	$(call gate,G-07-no-listener,tools/audit-no-listener.sh $(AW))

.PHONY: test-privacy
test-privacy: build runner-image
	$(call gate,G-07-privacy,tools/run-e2e.sh ./tests/privacy/...)

.PHONY: vuln
vuln:
	$(call gate,G-08-vuln,tools/vuln.sh)

.PHONY: secrets
secrets: build
	$(call gate,G-08-secrets,tools/secret-scan.sh)

.PHONY: licenses
licenses:
	$(call gate,G-08-licenses,tools/license-audit.sh)

.PHONY: sbom
sbom: build
	@mkdir -p $(DIST)
	$(GO) run ./tools/gensbom --dist $(DIST) --version $(VERSION) --out $(DIST)/sbom.spdx.json

.PHONY: sbom-check
sbom-check: sbom
	$(call gate,G-08-sbom,$(GO) run ./tools/gensbom --dist $(DIST) --version $(VERSION) --verify $(DIST)/sbom.spdx.json)

# Depends on release: the gate compares the clean-room builds against the
# distributed binary, which must be the one this source actually produced.
.PHONY: reproducible
reproducible: release
	$(call gate,G-12-reproducible,tools/reproducible.sh $(VERSION))

.PHONY: test-install
test-install: release
	$(call gate,G-13-install,tools/test-install.sh $(VERSION))

.PHONY: test-lifecycle
test-lifecycle: build runner-image
	$(call gate,G-09-lifecycle,tools/run-e2e.sh ./tests/lifecycle/...)

.PHONY: test-interrupt
test-interrupt: build runner-image
	$(call gate,G-09-interrupt,tools/run-e2e.sh -run 'Interrupt|Resume' ./tests/pop/...)

.PHONY: test-degraded
test-degraded: build runner-image
	$(call gate,G-09-degraded,tools/run-e2e.sh ./tests/degraded/...)

.PHONY: test-corruption
test-corruption:
	$(call gate,G-09-corruption,$(GO) test -count=1 -run 'Corrupt|Tamper|Quarantine|Bomb|Traversal' ./internal/...)

.PHONY: benchmark-gate
benchmark-gate: build runner-image
	$(call gate,G-10-benchmark,$(GO) run ./tools/bench --aw $(AW) --image $(RUNNER_IMAGE_ID) --out $(VAL)/benchmark-samples.json)

.PHONY: corpus
corpus: build runner-image
	$(GO) run ./tools/gencorpus --out testdata/corpus --aw $(AW) --image $(RUNNER_IMAGE_ID)

.PHONY: corpus-gate
corpus-gate:
	$(call gate,G-05-corpus,$(GO) run ./tools/corpusgate --corpus testdata/corpus --out $(VAL)/corpus-endpoints.json)

.PHONY: docs-check
docs-check:
	$(call gate,G-14-docs,tools/docs-check.sh)

.PHONY: docs-test
docs-test: build runner-image
	$(call gate,G-14-docs-test,tools/docs-test.sh)

.PHONY: test-browser
test-browser: build runner-image
	$(call gate,G-11-browser,tools/browser-test.sh browser)

.PHONY: test-a11y
test-a11y: build runner-image
	$(call gate,G-11-a11y,tools/browser-test.sh a11y)

.PHONY: test-visual
test-visual: build runner-image
	$(call gate,G-11-visual,tools/browser-test.sh visual)

.PHONY: package-audit
package-audit: release
	$(call gate,G-15-package-audit,tools/package-audit.sh)

.PHONY: trace
trace:
	$(call gate,G-02-trace,$(GO) run ./tools/traceaudit --manifest dossier/acceptance-manifest.yaml --out traceability.json)

.PHONY: test-release-artifacts
test-release-artifacts: release
	$(call gate,G-15-packaged-smoke,tools/test-release-artifacts.sh $(VERSION))

.PHONY: checksums
checksums:
	@cd $(DIST) && find . -maxdepth 1 -type f ! -name SHA256SUMS -printf '%P\n' \
		| LC_ALL=C sort | xargs -r sha256sum > SHA256SUMS
	@echo "checksums written to $(DIST)/SHA256SUMS"

# ------------------------------------------------------- release verification

.PHONY: verify-release
verify-release:
	@rm -rf $(VAL)/logs
	@mkdir -p $(VAL)/logs
	@$(MAKE) --no-print-directory bootstrap
	@$(MAKE) --no-print-directory environment-gate
	@$(MAKE) --no-print-directory trace format-check lint typecheck sast
	@$(MAKE) --no-print-directory test-unit test-contract test-property test-metamorphic
	@$(MAKE) --no-print-directory test-e2e test-adversarial test-lifecycle test-degraded
	@$(MAKE) --no-print-directory test-interrupt test-corruption test-privacy test-forgery
	@$(MAKE) --no-print-directory race fuzz mutation
	@$(MAKE) --no-print-directory test-os-authorization audit-no-listener
	@$(MAKE) --no-print-directory vuln secrets licenses sbom-check
	@$(MAKE) --no-print-directory corpus-gate benchmark-gate
	@$(MAKE) --no-print-directory release test-install test-release-artifacts
	# reproducible runs after release: it compares three clean-room builds
	# against the binary that was actually just packaged, so it must not run
	# against a distribution left over from a previous invocation (G-16
	# DEFECT-4; the comparison is worthless if the target is stale).
	@$(MAKE) --no-print-directory reproducible
	@$(MAKE) --no-print-directory package-audit docs-check docs-test
	@$(MAKE) --no-print-directory test-browser test-a11y test-visual
	@$(GO) run ./tools/gatesummary --raw $(VAL) --out $(VAL)/gate-summary.json
	@python3 tools/genreport/main.py

.PHONY: freeze-release
freeze-release:
	@tools/freeze-release.sh $(VERSION)

.PHONY: clean
clean:
	rm -rf $(DIST) $(VAL)/logs
