// SPDX-License-Identifier: Apache-2.0
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ablate"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/canon"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/fixture"
)

// runPipeline materializes a contract as a real project and drives the
// actual product through compile → verify → pack, recording every stage
// outcome. This is what makes execution-observable faults (injection,
// timeouts, output limits, engine outage, artifact binding) measurable by
// the corpus gate instead of being invisible to a static check.
func runPipeline(aw, image string, contract []byte, caseID, corpusDir, capsuleRel string) (*ablate.Outcome, error) {
	dir, err := os.MkdirTemp("", "aw-case-*")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(dir) }()

	// Project source: the deterministic example tree plus the recovery
	// fixture, so every declared source path in the corpus resolves.
	base, err := fixture.ExampleProject(image)
	if err != nil {
		return nil, err
	}
	rec, err := fixture.RecoveryProject(image)
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{}
	for p, d := range base {
		files[p] = d
	}
	for p, d := range rec {
		if strings.HasPrefix(p, "src/") {
			files[p] = d
		}
	}
	files["assureweave.json"] = contract
	delete(files, "EXAMPLE-GUIDE.md")
	for p, d := range files {
		full := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(full, d, 0o644); err != nil {
			return nil, err
		}
	}

	out := &ablate.Outcome{States: map[string]string{}, ExitCodes: map[string]int64{}, SourceStage: map[string]bool{}}

	runJSON := func(args ...string) (int, map[string]any, string) {
		cmd := exec.Command(aw, args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "SOURCE_DATE_EPOCH=0")
		stdout, err := cmd.Output()
		exit := 0
		stderr := ""
		if ee, ok := err.(*exec.ExitError); ok {
			exit = ee.ExitCode()
			stderr = string(ee.Stderr)
		}
		var doc map[string]any
		if len(stdout) > 0 {
			_ = json.Unmarshal(stdout, &doc)
		}
		return exit, doc, stderr
	}

	// Record which obligations are source stage so the source-only baseline
	// can ignore package-stage results.
	if c, perr := ceir.ParseContract(contract); perr == nil {
		for _, ob := range c.Obligations {
			out.SourceStage[ob.ID] = ob.ArtifactStage == ceir.StageSource
		}
	}

	// lint establishes parse validity separately from graph validity.
	exit, _, stderr := runJSON("--json", "lint", "--contract", "assureweave.json")
	out.ParseOK = exit == 0
	if !out.ParseOK {
		out.StageErr = firstLine(stderr)
	}

	exit, _, stderr = runJSON("--json", "compile", "--contract", "assureweave.json", "--out", "assureweave.lock.json")
	out.CompileOK = exit == 0
	if !out.CompileOK && out.StageErr == "" {
		out.StageErr = firstLine(stderr)
	}
	if !out.CompileOK {
		return out, nil
	}

	_, doc, _ := runJSON("--json", "verify", "--lock", "assureweave.lock.json")
	if doc != nil {
		if fails, ok := doc["failures"].([]any); ok {
			for _, f := range fails {
				fm := f.(map[string]any)
				out.States[str(fm["obligation_id"])] = str(fm["state"])
			}
		}
		// Fill in passes from the counts: obligations not listed as failures
		// and present in the contract passed.
		if counts, ok := doc["counts"].(map[string]any); ok {
			_ = counts
		}
	}
	// Read per-obligation evidence for the complete state map.
	collectStates(dir, out)

	exit, doc, stderr = runJSON("--json", "pack", "--lock", "assureweave.lock.json", "--out", "case.awc")
	out.Packed = exit == 0
	if doc != nil {
		if v, ok := doc["release_pass"].(bool); ok {
			out.ReleasePass = v
		}
		out.ArtifactSubject = str(doc["artifact_subject"])
	}
	if !out.Packed && out.PackError == "" {
		out.PackError = firstLine(stderr)
		if out.PackError == "" && doc != nil {
			out.PackError = "release gates not satisfied"
		}
	}
	// A capsule may exist even when release gates fail (diagnostic capsule).
	capsuleSrc := filepath.Join(dir, "case.awc")
	if data, rerr := os.ReadFile(capsuleSrc); rerr == nil && capsuleRel != "" {
		dst := filepath.Join(corpusDir, filepath.FromSlash(capsuleRel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return nil, err
		}
		out.CapsulePath = capsuleRel
	}
	return out, nil
}

// collectStates reads the run evidence directory to build the complete
// obligation → state map, including passes.
func collectStates(projectDir string, out *ablate.Outcome) {
	runsDir := filepath.Join(projectDir, ".assureweave", "runs")
	entries, err := os.ReadDir(runsDir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		evDir := filepath.Join(runsDir, e.Name(), "evidence")
		evs, err := os.ReadDir(evDir)
		if err != nil {
			continue
		}
		for _, ev := range evs {
			data, rerr := os.ReadFile(filepath.Join(evDir, ev.Name()))
			if rerr != nil {
				continue
			}
			val, derr := canon.DecodeStrict(data, canon.ContractLimits())
			if derr != nil {
				continue
			}
			obj := val.(*canon.Object)
			oid, state := "", ""
			if v, ok := obj.Get("obligation_id"); ok {
				oid, _ = v.(string)
			}
			if v, ok := obj.Get("state"); ok {
				state, _ = v.(string)
			}
			if oid != "" && state != "" {
				out.States[oid] = state
			}
			if v, ok := obj.Get("exit_code"); ok {
				if n, ok := v.(interface{ Int64() (int64, error) }); ok {
					if i, err := n.Int64(); err == nil && oid != "" {
						out.ExitCodes[oid] = i
					}
				}
			}
		}
	}
}

func str(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if len(s) > 200 {
		s = s[:200]
	}
	return s
}

func writeOutcome(corpusDir, rel string, o *ablate.Outcome) error {
	b, err := canon.MarshalCanonical(o.Value())
	if err != nil {
		return fmt.Errorf("outcome canonicalize: %w", err)
	}
	dst := filepath.Join(corpusDir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dst, append(b, '\n'), 0o644)
}
