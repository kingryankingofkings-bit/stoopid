// SPDX-License-Identifier: Apache-2.0
package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/canon"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/fixture"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/oci"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/store"
)

// cmdInit creates the deterministic four-obligation example (WF-01,
// FR-029): real generated software and data, never a mock, and it refuses
// to overwrite a non-identical existing file.
func (g *Global) cmdInit(ctx context.Context, args []string) error {
	example := false
	dir := "."
	imageOverride := ""
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--example":
			example = true
		case args[i] == "--dir" && i+1 < len(args):
			i++
			dir = args[i]
		case args[i] == "--runner-image" && i+1 < len(args):
			i++
			imageOverride = args[i]
		default:
			return errUsage("init: unknown argument %q", args[i])
		}
	}
	if !example {
		return errUsage("init currently supports only --example")
	}

	image := imageOverride
	if image == "" {
		eng := oci.NewDockerEngine()
		id, err := eng.ResolveImage(ctx, "assureweave-runner:"+Version)
		if err != nil {
			id, err = eng.ResolveImage(ctx, "assureweave-runner:dev")
		}
		if err != nil {
			return &CmdError{Code: ExitInfra, Stage: "init", Message: "runner image not found in engine", Recovery: "load the runner image (docker load -i runner-image.oci.tar) or pass --runner-image sha256:<digest>"}
		}
		image = id
	}

	files, err := fixture.ExampleProject(image)
	if err != nil {
		return &CmdError{Code: ExitInternal, Stage: "init", Message: err.Error()}
	}
	for _, path := range sortedFileKeys(files) {
		data := files[path]
		full := filepath.Join(dir, filepath.FromSlash(path))
		if existing, rerr := os.ReadFile(full); rerr == nil {
			if canon.SHA256Hex(existing) == canon.SHA256Hex(data) {
				continue // identical: idempotent init
			}
			return &CmdError{Code: ExitSecurity, Stage: "init", EntityID: path, Message: fmt.Sprintf("refusing to overwrite non-identical existing file %s", full), Recovery: "move the file away or init into an empty directory"}
		}
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return &CmdError{Code: ExitInfra, Stage: "init", Message: err.Error()}
		}
		if err := store.WriteFileAtomic(full, data, 0o644); err != nil {
			return &CmdError{Code: ExitInfra, Stage: "init", Message: err.Error()}
		}
	}
	if g.JSON {
		return g.emitJSON(map[string]any{"schema_version": "1.0", "ok": true, "dir": dir, "files": int64(len(files)), "next": "assureweave lint --contract " + filepath.Join(dir, "assureweave.json")})
	}
	_, _ = fmt.Fprintf(g.Stdout, "example created in %s (%d files)\nnext: assureweave lint --contract %s\n", dir, len(files), filepath.Join(dir, "assureweave.json"))
	return nil
}

func sortedFileKeys(m map[string][]byte) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}
