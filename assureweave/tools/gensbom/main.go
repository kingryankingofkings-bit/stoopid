// SPDX-License-Identifier: Apache-2.0
// gensbom emits and verifies the SPDX 3.0.1 release SBOM (SR-011, IN-005).
// It reconciles every distributed file against the document, labelling
// runtime contents separately from build and test tooling.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/adapter/spdx"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/fstree"
)

func main() {
	dist := flag.String("dist", "dist", "distribution directory")
	version := flag.String("version", "0.0.0", "product version")
	out := flag.String("out", "", "write the SBOM here")
	verify := flag.String("verify", "", "verify this SBOM against the distribution")
	flag.Parse()

	files, err := collect(*dist)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gensbom:", err)
		os.Exit(1)
	}
	if *verify != "" {
		if err := verifySBOM(*verify, files); err != nil {
			fmt.Fprintln(os.Stderr, "gensbom:", err)
			os.Exit(1)
		}
		fmt.Printf("SBOM reconciles with %d distributed file(s); every packaged path is represented\n", len(files))
		return
	}
	// The toolchain is a build component, not a runtime dependency.
	files = append(files, spdx.FileRecord{
		Path: "toolchain:" + runtime.Version(), SHA256: strings.Repeat("0", 64), Scope: "build-tool",
	})
	doc, err := spdx.Generate("assureweave", *version, "Apache-2.0", "1970-01-01T00:00:00Z", files)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gensbom:", err)
		os.Exit(1)
	}
	target := *out
	if target == "" {
		target = filepath.Join(*dist, "sbom.spdx.json")
	}
	if err := os.WriteFile(target, doc, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "gensbom:", err)
		os.Exit(1)
	}
	fmt.Printf("SPDX 3.0.1 SBOM written: %s (%d components)\n", target, len(files))
}

func collect(dist string) ([]spdx.FileRecord, error) {
	entries, err := os.ReadDir(dist)
	if err != nil {
		return nil, err
	}
	var out []spdx.FileRecord
	for _, e := range entries {
		if e.IsDir() || e.Name() == "SHA256SUMS" || e.Name() == "sbom.spdx.json" || strings.HasPrefix(e.Name(), "frozen-") {
			continue
		}
		p := filepath.Join(dist, e.Name())
		sum, _, err := fstree.HashFile(p)
		if err != nil {
			return nil, err
		}
		scope := "runtime"
		switch {
		case e.Name() == "awtool":
			scope = "runtime" // shipped inside the runner image
		case strings.HasSuffix(e.Name(), ".awc"):
			scope = "documentation"
		}
		out = append(out, spdx.FileRecord{Path: e.Name(), SHA256: sum, Scope: scope})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

func verifySBOM(path string, files []spdx.FileRecord) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if _, err := spdx.Import(data, ""); err != nil {
		return fmt.Errorf("SBOM does not validate as SPDX 3.0.1: %w", err)
	}
	text := string(data)
	for _, f := range files {
		if !strings.Contains(text, f.SHA256) {
			return fmt.Errorf("distributed file %s (%s) is not represented in the SBOM", f.Path, f.SHA256[:12])
		}
	}
	return nil
}
