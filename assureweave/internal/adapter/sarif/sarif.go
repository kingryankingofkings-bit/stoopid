// SPDX-License-Identifier: Apache-2.0
// Package sarif imports SARIF 2.1.0 static-analysis results (exact version
// only). The imported verdict is pass iff no result at level "error"
// exists; findings and locations are preserved in normalized form.
package sarif

import (
	"fmt"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/adapter"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/canon"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
)

const Version = "2.1.0"

// Import validates and normalizes a SARIF 2.1.0 document.
func Import(data []byte, expectedSubject string) (*adapter.Result, error) {
	root, err := adapter.DecodeStrictImport(data)
	if err != nil {
		return nil, err
	}
	used := map[string]bool{"version": true, "runs": true, "$schema": true}
	if v := adapter.Str(root, "version"); v != Version {
		return nil, &adapter.InvalidError{Msg: fmt.Sprintf("sarif version %q unsupported (exact %s required)", v, Version)}
	}
	runs := adapter.Arr(root, "runs")
	if runs == nil {
		return nil, &adapter.InvalidError{Msg: "sarif document has no runs array"}
	}
	var findings []any
	errorCount, warnCount := 0, 0
	for ri, rv := range runs {
		ro, ok := rv.(*canon.Object)
		if !ok {
			return nil, &adapter.InvalidError{Msg: fmt.Sprintf("runs[%d] is not an object", ri)}
		}
		toolName := ""
		if tool := adapter.Obj(ro, "tool"); tool != nil {
			if driver := adapter.Obj(tool, "driver"); driver != nil {
				toolName = adapter.Str(driver, "name")
			}
		}
		if toolName == "" {
			return nil, &adapter.InvalidError{Msg: fmt.Sprintf("runs[%d] lacks tool.driver.name", ri)}
		}
		for _, resv := range adapter.Arr(ro, "results") {
			reso, ok := resv.(*canon.Object)
			if !ok {
				continue
			}
			level := adapter.Str(reso, "level")
			if level == "" {
				level = "warning" // SARIF default
			}
			switch level {
			case "error":
				errorCount++
			case "warning":
				warnCount++
			}
			msg := ""
			if mo := adapter.Obj(reso, "message"); mo != nil {
				msg = adapter.Str(mo, "text")
			}
			loc := ""
			if locs := adapter.Arr(reso, "locations"); len(locs) > 0 {
				if lo, ok := locs[0].(*canon.Object); ok {
					if phys := adapter.Obj(lo, "physicalLocation"); phys != nil {
						if art := adapter.Obj(phys, "artifactLocation"); art != nil {
							loc = adapter.Str(art, "uri")
						}
					}
				}
			}
			findings = append(findings, map[string]any{
				"tool": toolName, "rule": adapter.Str(reso, "ruleId"),
				"level": level, "message": msg, "location": loc,
			})
		}
	}
	verdict := ceir.StatePass
	detail := fmt.Sprintf("sarif 2.1.0: %d error(s), %d warning(s), %d finding(s)", errorCount, warnCount, len(findings))
	if errorCount > 0 {
		verdict = ceir.StateFail
	}
	losses := adapter.LossFromUnused(root, used, "")
	if findings == nil {
		findings = []any{}
	}
	return &adapter.Result{
		EvidenceType:   ceir.EvSARIF,
		AdapterVersion: Version,
		Verdict:        verdict,
		Detail:         detail,
		Subject:        expectedSubject, // SARIF has no artifact subject; binding is declared-level
		Normalized:     map[string]any{"findings": findings, "errors": errorCount, "warnings": warnCount},
		LossMap:        losses,
		OriginalSHA256: canon.SHA256Hex(data),
	}, nil
}
