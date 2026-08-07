// SPDX-License-Identifier: Apache-2.0
package fixture

import (
	"fmt"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/canon"
)

// TransformDigest computes the exact expected output digest of the example
// transform: the canonical form of the input document.
func TransformDigest(input []byte) (string, error) {
	val, err := canon.DecodeStrict(input, canon.ImportLimits())
	if err != nil {
		return "", fmt.Errorf("example input: %w", err)
	}
	canonical, err := canon.Canonicalize(val)
	if err != nil {
		return "", err
	}
	return canon.SHA256Hex(canonical), nil
}

// ExampleProject generates the complete deterministic example: the data
// application source, the contract with exact computed oracle expectations,
// and a commented companion guide. The "software" is real: a canonical-JSON
// transformation of a source document, packaged deterministically and
// smoke-tested from the exact packaged bytes.
func ExampleProject(imageDigest string) (map[string][]byte, error) {
	input := []byte(ExampleInputJSON)
	transformDigest, err := TransformDigest(input)
	if err != nil {
		return nil, err
	}

	doc := BaseContract(imageDigest)
	// Pin the exact expected transform output digest.
	Obligation(doc, "OB-TRANSFORM")["oracle"] = Doc{
		"type": "file_digest", "path": "app.json",
		"sha256_any_of": []any{transformDigest},
	}

	files := map[string][]byte{
		"assureweave.json":    Marshal(doc),
		"src/data/input.json": input,
		"EXAMPLE-GUIDE.md":    []byte(exampleGuide),
	}
	return files, nil
}

const exampleGuide = `# AssureWeave example project

This directory is a complete, real, generated software change with an
explicit CEIR contract (assureweave.json). Nothing here is a mock:

- ` + "`src/data/input.json`" + ` is the application source document.
- OB-TRANSFORM runs ` + "`awtool jsoncanon`" + ` in the constrained runner and must
  produce the exact canonical bytes pinned by digest in its oracle.
- OB-NETDENY proves the sandbox denies network egress (awtool netprobe must
  exit 12).
- OB-PACKAGE packs the transform output into dist-able ` + "`app.tar.gz`" + ` —
  the release artifact.
- OB-SMOKE runs against the *extracted packaged bytes* (/pkg), not the
  source tree, and its evidence binds to the artifact's SHA-256.

Walkthrough (from this directory):

    assureweave lint    --contract assureweave.json
    assureweave compile --contract assureweave.json --out assureweave.lock.json
    assureweave verify  --lock assureweave.lock.json
    assureweave pack    --lock assureweave.lock.json --out example.awc
    assureweave check   example.awc

Then falsify it — change one byte of src/data/input.json (or edit a trace
edge in the contract) and repeat: compile refuses a stale identity, verify
fails the transform oracle, and check exits nonzero with the exact broken
path. Fail-closed behavior is the product.

Every command accepts --json for machine output. No network, account, or
credential is used at any point.
`
