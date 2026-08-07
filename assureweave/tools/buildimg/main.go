// SPDX-License-Identifier: Apache-2.0
// buildimg builds the deterministic runner OCI image layout from the static
// awtool binary and (optionally) loads it into the local engine, printing
// the resulting identities as JSON (M-11 build tooling).
//
// usage: buildimg <awtool-binary> <out-layout.tar> <ref-name> [--load]
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/oci"
)

func main() {
	if len(os.Args) < 4 {
		fmt.Fprintln(os.Stderr, "usage: buildimg <awtool-binary> <out-layout.tar> <ref-name> [--load]")
		os.Exit(2)
	}
	res, err := oci.BuildRunnerImageLayout(os.Args[1], os.Args[2], os.Args[3])
	if err != nil {
		fmt.Fprintln(os.Stderr, "build:", err)
		os.Exit(1)
	}
	out := map[string]string{
		"config_digest":   res.ConfigDigest,
		"manifest_digest": res.ManifestDigest,
		"layout_sha256":   res.LayoutSHA256,
		"ref_name":        res.RefName,
	}
	if len(os.Args) > 4 && os.Args[4] == "--load" {
		eng := oci.NewDockerEngine()
		id, err := eng.Load(context.Background(), os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, "load:", err)
			os.Exit(1)
		}
		out["engine_image_id"] = id
	}
	enc, _ := json.MarshalIndent(out, "", "  ")
	fmt.Println(string(enc))
}
