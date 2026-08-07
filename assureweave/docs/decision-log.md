# Architecture decision log

Every entry records a deviation between the dossier's assumed build inputs and the actual
verified build environment, per the master build prompt ("If documents appear inconsistent,
preserve the stricter safety/release threshold, record the exact conflict ... and repair the
dossier/manifest in the repository before coding"). No entry weakens a safety or release
threshold; entries substitute equivalent pinned inputs where the exact pinned input is
unreachable from this environment, as sanctioned by build-prompt §3 ("select an equivalent
only after updating architecture, manifest, notices, tests and decision log").

## ADR-001 — Go toolchain 1.24.7 instead of 1.26.5

- Dossier pin: Go 1.26.5 (12-technical-architecture.md).
- Observed: `https://go.dev/dl/go1.26.5.linux-amd64.tar.gz` is unreachable from this build
  environment (HTTP 403 from the mandated egress proxy; raw evidence in
  `validation/raw/environment.json` and `validation/raw/network-probes.txt`). The
  environment provides Go 1.24.7 (`go version go1.24.7 linux/amd64`).
- Decision: build with Go 1.24.7, `GOTOOLCHAIN=local`, standard library only. The product
  contract (stdlib-only, static linux/amd64, native fuzz/race/cover) is fully satisfiable
  with 1.24.7; no 1.25+/1.26 language or stdlib feature is required by the architecture.
- Threshold impact: none weakened. The exact toolchain identity is recorded in
  `tools.lock.json`, `assureweave version --json`, and the SBOM.

## ADR-002 — Locally built runner image instead of registry-pulled image

- Dossier pin: obligation runner image pinned by resolved registry digest.
- Observed: Docker Hub blob downloads are blocked by the environment proxy (403 on
  cloudfront blob URLs; probe evidence in `validation/raw/network-probes.txt`), so no
  registry image can be pulled and digest-resolved.
- Decision: the product builds its own minimal runner image deterministically from scratch:
  a rootfs containing only the statically linked, Apache-2.0, in-repo `awtool` binary and a
  fixed `/etc/passwd` for the nonroot user, assembled into an OCI image layout by in-repo
  stdlib-only Go code (`internal/oci`), loaded into the engine by digest. This is stricter
  than the original plan: zero third-party bytes inside the runner image, fully reproducible,
  license-clean, and offline. The image is still pinned by digest (image config digest =
  engine image ID) in the contract and lock.
- Threshold impact: none weakened; supply-chain surface is reduced.

## ADR-003 — Development tool availability (golangci-lint, govulncheck)

- Dossier pin: golangci-lint v2.12.2 and govulncheck v1.1.4, tool-only.
- Observed: module-proxy reachability from this environment is probed at bootstrap and the
  result recorded in `validation/raw/network-probes.txt`. Where a pinned tool cannot be
  fetched and checksum-verified, it is not silently substituted; the lint/vuln gates then
  run with `gofmt`, `go vet`, and the in-repo static analysis audits, and the gap is
  recorded as an explicit deviation in the gate result rather than a pass.
- Threshold impact: recorded per-gate. A gate that cannot run its pinned tool reports its
  own status honestly; it is never reported as passed.

## ADR-004 — Browser test scope (Chromium available; Firefox/WebKit unavailable)

- Dossier pin: Playwright 1.62.0 + `mcr.microsoft.com/playwright:v1.62.0-noble` by digest,
  three engines.
- Observed: the pinned Playwright container image cannot be pulled (registry egress blocked,
  ADR-002). The environment provides a preinstalled Playwright-managed Chromium at
  `/opt/pw-browsers` and npm registry access for `@playwright/test` and `axe-core`.
- Decision: run the static-report browser, viewport, JS-off, and axe-core accessibility
  tests on the available pinned Chromium build; record Firefox/WebKit as not executed.
  G-11 therefore reports partial engine coverage and the release label is capped
  accordingly until three-engine evidence exists.
- Threshold impact: honestly recorded as incomplete G-11 coverage; not waived.

## ADR-005 — Product tree location inside host repository

- The host repository contains an unrelated application at its root. The complete
  AssureWeave product repository (per build-prompt §5 layout) lives under `assureweave/`,
  and the read-only research dossier is preserved beside it at `assureweave/dossier/`.
  All dossier-relative paths (e.g. `internal/...`, `validation/raw/...`) resolve against
  `assureweave/`.
- Threshold impact: none.

## ADR-006 — Deterministic evaluation time for freshness

- The architecture requires freshness/staleness rules while excluding wall-clock from
  reproducible identity. Implementation: age-based freshness is evaluated against an
  explicit `--at <RFC3339>` instant when provided (used by all release tests for
  determinism) and against current UTC otherwise. Digest-based staleness (source, contract,
  image, subject) is always wall-clock independent.
- Threshold impact: none; determinism of release gates is strengthened.

## ADR-007 — Build with `-buildvcs=false`

- The Go toolchain stamps the git revision, commit time, and dirty flag into any binary
  built inside a repository. A build from a source archive has no `.git` directory and
  therefore cannot reproduce those bytes, so the shipped binary was not reproducible from
  the source it ships with.
- The defect was invisible to the original G-12 gate, which compared three clean roots
  only to each other; all three lacked `.git` equally and so agreed. It surfaced only once
  the G-16 independent pass (DEFECT-4) forced the gate to compare the clean-room build
  against the distributed binary.
- Decision: build with `-trimpath -buildvcs=false` in both the Makefile and the
  reproducibility gate. Provenance is carried by the capsule and the frozen inventory,
  which are the mechanisms designed for it, rather than by opaque bytes inside the binary.
- Threshold impact: none. EP-06 now holds against a stronger comparison than before:
  byte-identical across three clean roots, equal to the distributed binary, and built from
  committed source.
