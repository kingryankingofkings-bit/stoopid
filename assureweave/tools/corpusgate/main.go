// SPDX-License-Identifier: Apache-2.0
// corpusgate evaluates the frozen corpus against the full CEIR compiler and
// every ablation/baseline mode, then reports EP-01 through EP-05 as a
// machine-readable gate result with per-family confusion matrices.
//
// A case is "detected" when the mode produces a non-passing outcome. The
// full mode must detect every critical invalid case, at least 95% of all
// invalid cases with no family below 90%, and falsely reject at most one
// valid case. Baselines and ablations must degrade by the predeclared
// margins in at least three families.
//
// usage: corpusgate --corpus DIR [--out FILE]
package main

import (
	"flag"
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ablate"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/canon"
)

// Thresholds are fixed before measurement (14-validation-and-release-plan).
const (
	epCriticalRequired   = 1.0  // EP-01: 64/64
	epOverallRequired    = 0.95 // EP-02: >=152/160
	epFamilyFloor        = 0.90 // EP-02: no family below 36/40
	epMaxFalseRejects    = 1    // EP-03: <=1/80
	epAblationPointDrop  = 25.0 // EP-04: >=25 percentage points
	epAblationMinFams    = 3    // EP-04: in at least three families
	epBaselineLiftPoints = 20.0 // EP-05: >=20 points over strongest baseline
	epBaselineMinFams    = 2    // EP-05: in at least two families
)

func main() {
	corpus := flag.String("corpus", "testdata/corpus", "frozen corpus directory")
	out := flag.String("out", "", "write the gate result JSON here")
	at := flag.String("at", "2026-08-07T12:00:00Z", "evaluation instant (RFC 3339)")
	flag.Parse()

	evalAt, err := time.Parse(time.RFC3339, *at)
	if err != nil {
		fmt.Fprintln(os.Stderr, "corpusgate: --at:", err)
		os.Exit(2)
	}
	m, err := ablate.LoadCorpus(*corpus)
	if err != nil {
		fmt.Fprintln(os.Stderr, "corpusgate:", err)
		os.Exit(1)
	}
	study, err := ablate.Run(*corpus, m, evalAt)
	if err != nil {
		fmt.Fprintln(os.Stderr, "corpusgate:", err)
		os.Exit(1)
	}

	// Index outcomes by mode and case.
	byMode := map[string]map[string]bool{}
	for _, o := range study.Outcomes {
		if byMode[o.Mode] == nil {
			byMode[o.Mode] = map[string]bool{}
		}
		byMode[o.Mode][o.CaseID] = o.Detected
	}
	caseByID := map[string]ablate.Case{}
	families := map[string]bool{}
	for _, c := range m.Cases {
		caseByID[c.ID] = c
		families[c.Family] = true
	}
	var famList []string
	for f := range families {
		famList = append(famList, f)
	}
	sort.Strings(famList)

	full := byMode["full"]

	// EP-01 critical detection.
	criticalTotal, criticalDetected := 0, 0
	var criticalMisses []any
	for _, c := range m.Cases {
		if c.Kind != "invalid" || !c.Critical {
			continue
		}
		criticalTotal++
		if full[c.ID] {
			criticalDetected++
		} else {
			criticalMisses = append(criticalMisses, map[string]any{"case_id": c.ID, "family": c.Family, "class": c.Class})
		}
	}

	// EP-02 overall + per-family detection.
	invTotal, invDetected := 0, 0
	famInv := map[string]int{}
	famDet := map[string]int{}
	for _, c := range m.Cases {
		if c.Kind != "invalid" {
			continue
		}
		invTotal++
		famInv[c.Family]++
		if full[c.ID] {
			invDetected++
			famDet[c.Family]++
		}
	}

	// EP-03 false rejection.
	validTotal, falseRejects := 0, 0
	var falseRejectIDs []any
	for _, c := range m.Cases {
		if c.Kind != "invalid" {
			validTotal++
			if full[c.ID] {
				falseRejects++
				falseRejectIDs = append(falseRejectIDs, c.ID)
			}
		}
	}

	// EP-04/EP-05: per-family detection rate for every mode.
	modeFamRate := map[string]map[string]float64{}
	for _, mode := range ablate.Modes {
		modeFamRate[mode] = map[string]float64{}
		for _, fam := range famList {
			det, tot := 0, 0
			for _, c := range m.Cases {
				if c.Kind != "invalid" || c.Family != fam {
					continue
				}
				tot++
				if byMode[mode][c.ID] {
					det++
				}
			}
			if tot > 0 {
				modeFamRate[mode][fam] = 100 * float64(det) / float64(tot)
			}
		}
	}

	var ablationFamilies []any
	ablationQualifying := 0
	for _, fam := range famList {
		fullRate := modeFamRate["full"][fam]
		worstDrop := 0.0
		worstMode := ""
		for _, mode := range ablate.Modes {
			if mode == "full" {
				continue
			}
			drop := fullRate - modeFamRate[mode][fam]
			if drop > worstDrop {
				worstDrop = drop
				worstMode = mode
			}
		}
		qualifies := worstDrop >= epAblationPointDrop
		if qualifies {
			ablationQualifying++
		}
		ablationFamilies = append(ablationFamilies, map[string]any{
			"family": fam, "full_rate": int64(fullRate + 0.5),
			"largest_drop_points": int64(worstDrop + 0.5), "largest_drop_mode": worstMode,
			"meets_25_point_threshold": qualifies,
		})
	}

	// EP-05: lift over the strongest applicable baseline per family.
	baselineModes := []string{"ci_only", "link_only", "provenance_only", "unbound_evidence"}
	var baselineFamilies []any
	baselineQualifying := 0
	for _, fam := range famList {
		best, bestMode := 0.0, ""
		for _, mode := range baselineModes {
			if r := modeFamRate[mode][fam]; r > best {
				best, bestMode = r, mode
			}
		}
		lift := modeFamRate["full"][fam] - best
		qualifies := lift >= epBaselineLiftPoints
		if qualifies {
			baselineQualifying++
		}
		baselineFamilies = append(baselineFamilies, map[string]any{
			"family": fam, "strongest_baseline": bestMode,
			"baseline_rate": int64(best + 0.5), "full_rate": int64(modeFamRate["full"][fam] + 0.5),
			"lift_points": int64(lift + 0.5), "meets_20_point_threshold": qualifies,
		})
	}

	// No critical case the strongest baseline catches may be missed by full.
	var regressions []any
	for _, c := range m.Cases {
		if c.Kind != "invalid" || full[c.ID] {
			continue
		}
		for _, mode := range baselineModes {
			if byMode[mode][c.ID] {
				regressions = append(regressions, map[string]any{"case_id": c.ID, "caught_by": mode})
				break
			}
		}
	}

	ep01 := criticalDetected == criticalTotal
	overallRate := float64(invDetected) / float64(invTotal)
	famFloorOK := true
	var famRows []any
	for _, fam := range famList {
		rate := float64(famDet[fam]) / float64(famInv[fam])
		if rate < epFamilyFloor {
			famFloorOK = false
		}
		famRows = append(famRows, map[string]any{
			"family": fam, "invalid_cases": int64(famInv[fam]),
			"detected": int64(famDet[fam]), "rate_percent": int64(100*rate + 0.5),
		})
	}
	ep02 := overallRate >= epOverallRequired && famFloorOK
	ep03 := falseRejects <= epMaxFalseRejects
	ep04 := ablationQualifying >= epAblationMinFams
	ep05 := baselineQualifying >= epBaselineMinFams && len(regressions) == 0

	allPass := ep01 && ep02 && ep03 && ep04 && ep05

	// Per-mode matrix for the record.
	var modeRows []any
	for _, mode := range ablate.Modes {
		var rows []any
		for _, fam := range famList {
			rows = append(rows, map[string]any{"family": fam, "detection_percent": int64(modeFamRate[mode][fam] + 0.5)})
		}
		modeRows = append(modeRows, map[string]any{"mode": mode, "families": rows})
	}

	result := map[string]any{
		"schema_version": "1.0",
		"gate":           "G-05",
		"corpus_digest":  m.CorpusDigest,
		"evaluated_at":   evalAt.Format(time.RFC3339),
		"pass":           allPass,
		"endpoints": map[string]any{
			"EP-01_critical_detection": map[string]any{
				"detected": int64(criticalDetected), "total": int64(criticalTotal),
				"threshold": "64/64 (100%)", "pass": ep01, "misses": criticalMisses,
			},
			"EP-02_overall_detection": map[string]any{
				"detected": int64(invDetected), "total": int64(invTotal),
				"rate_percent": int64(100*overallRate + 0.5),
				"threshold":    ">=95% overall, >=90% per family",
				"families":     famRows, "pass": ep02,
			},
			"EP-03_false_rejection": map[string]any{
				"false_rejects": int64(falseRejects), "valid_total": int64(validTotal),
				"threshold": "<=1", "rejected_ids": falseRejectIDs, "pass": ep03,
			},
			"EP-04_ablation_degradation": map[string]any{
				"qualifying_families": int64(ablationQualifying),
				"threshold":           ">=25 points in >=3 families",
				"families":            ablationFamilies, "pass": ep04,
			},
			"EP-05_baseline_lift": map[string]any{
				"qualifying_families": int64(baselineQualifying),
				"threshold":           ">=20 points in >=2 families, no critical regression",
				"families":            baselineFamilies, "regressions": regressions, "pass": ep05,
			},
		},
		"mode_matrix": modeRows,
	}

	b, err := canon.MarshalCanonical(result)
	if err != nil {
		fmt.Fprintln(os.Stderr, "corpusgate:", err)
		os.Exit(1)
	}
	if *out != "" {
		if err := os.WriteFile(*out, append(b, '\n'), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "corpusgate:", err)
			os.Exit(1)
		}
	}

	fmt.Printf("EP-01 critical:   %d/%d  %s\n", criticalDetected, criticalTotal, verdict(ep01))
	fmt.Printf("EP-02 overall:    %d/%d (%.1f%%) %s\n", invDetected, invTotal, 100*overallRate, verdict(ep02))
	for _, fam := range famList {
		fmt.Printf("      %-6s     %d/%d (%.1f%%)\n", fam, famDet[fam], famInv[fam], 100*float64(famDet[fam])/float64(famInv[fam]))
	}
	fmt.Printf("EP-03 false rej:  %d/%d  %s\n", falseRejects, validTotal, verdict(ep03))
	fmt.Printf("EP-04 ablation:   %d families >=25pt  %s\n", ablationQualifying, verdict(ep04))
	fmt.Printf("EP-05 baseline:   %d families >=20pt lift, %d regressions  %s\n", baselineQualifying, len(regressions), verdict(ep05))
	fmt.Println("\nper-mode detection by family (percent):")
	fmt.Printf("%-18s", "mode")
	for _, fam := range famList {
		fmt.Printf("%8s", fam)
	}
	fmt.Println()
	for _, mode := range ablate.Modes {
		fmt.Printf("%-18s", mode)
		for _, fam := range famList {
			fmt.Printf("%8.0f", modeFamRate[mode][fam])
		}
		fmt.Println()
	}
	if !allPass {
		os.Exit(1)
	}
}

func verdict(ok bool) string {
	if ok {
		return "PASS"
	}
	return "FAIL"
}
