// SPDX-License-Identifier: Apache-2.0
// Package report renders the normalized result as stable JSON, plain text,
// and static no-script escaped HTML from one source (FR-025, M-08). The
// plain JSON/text forms are authoritative; HTML is a supporting view. No
// format may hide a critical failure behind a score (OB-005).
package report

import (
	"fmt"
	"html/template"
	"sort"
	"strings"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/canon"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/policy"
)

// Limitations is the bounded wording embedded in every result (AX-006,
// DOC-001, SC-18).
const Limitations = `AssureWeave verifies only the declared claims, obligations, and oracles in
this contract against the exact bound artifact. A passing capsule does not
establish universal correctness, security, absence of vulnerabilities,
regulatory compliance, or complete WCAG conformance; automated accessibility
checks cannot decide every criterion. Test validity remains a human review
concern: a vacuous declared oracle passes as declared. Evidence is local;
no external certification is implied. The working name AssureWeave is not
trademark-cleared.`

// Input is everything a report renders.
type Input struct {
	ToolVersion string
	ContractID  string
	ChangeID    string
	Verdict     *policy.Verdict
	Evidence    map[string]*policy.Evidence
	CapsulePath string
}

// Value assembles the canonical result document.
func Value(in Input) map[string]any {
	evs := make([]any, 0, len(in.Evidence))
	var ids []string
	for id := range in.Evidence {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		evs = append(evs, in.Evidence[id].Value())
	}
	return map[string]any{
		"schema_version": ceir.ResultSchemaCurrent,
		"tool":           map[string]any{"name": "assureweave", "version": in.ToolVersion},
		"contract_id":    in.ContractID,
		"change_id":      in.ChangeID,
		"verdict":        in.Verdict.Value(),
		"evidence":       evs,
		"capsule_path":   in.CapsulePath,
		"limitations":    Limitations,
	}
}

// JSON renders canonical result bytes.
func JSON(in Input) ([]byte, error) {
	b, err := canon.MarshalCanonical(Value(in))
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// Text renders the human plain-text report. Status is always words, never
// color alone (AX-002).
func Text(in Input) string {
	var b strings.Builder
	v := in.Verdict
	status := "RELEASE NOT PASSING"
	if v.ReleasePass {
		status = "RELEASE PASS"
	}
	fmt.Fprintf(&b, "assureweave result — %s\n", status)
	fmt.Fprintf(&b, "contract: %s  change: %s\n", in.ContractID, in.ChangeID)
	fmt.Fprintf(&b, "graph:    %s\n", v.GraphDigest)
	fmt.Fprintf(&b, "source:   %s\n", v.SourceDigest)
	if v.ArtifactSubject != "" {
		fmt.Fprintf(&b, "artifact: %s\n", v.ArtifactSubject)
	} else {
		fmt.Fprintf(&b, "artifact: (none bound)\n")
	}
	fmt.Fprintf(&b, "\nevidence states:\n")
	for _, s := range ceir.AllStates {
		fmt.Fprintf(&b, "  %-13s %d\n", s, v.Counts[s])
	}
	if len(v.CriticalFailures) > 0 {
		fmt.Fprintf(&b, "\ncritical non-pass obligations (each listed, none averaged away):\n")
		for _, f := range v.CriticalFailures {
			fmt.Fprintf(&b, "  %-16s %-13s %s\n", f.ObligationID, f.State, f.Reason)
		}
	}
	fmt.Fprintf(&b, "\nclaims:\n")
	for _, c := range v.Claims {
		mark := "pass"
		if !c.Pass {
			mark = "NOT PASSING"
			if c.Blocking != "" {
				mark += " (blocked by " + c.Blocking + ")"
			}
		}
		crit := "noncritical"
		if c.Critical {
			crit = "critical"
		}
		fmt.Fprintf(&b, "  %-18s %-11s %s\n", c.ClaimID, crit, mark)
	}
	fmt.Fprintf(&b, "\nlimitations:\n%s\n", Limitations)
	return b.String()
}

var htmlTmpl = template.Must(template.New("report").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>AssureWeave result — {{.Status}}</title>
<style>
:root { color-scheme: light dark; }
body { font-family: system-ui, sans-serif; margin: 0; padding: 1rem; max-width: 72rem; margin-inline: auto; line-height: 1.5; }
.skip { position: absolute; left: -999px; } .skip:focus { position: static; display: inline-block; padding: .25rem; }
h1, h2 { line-height: 1.2; }
table { border-collapse: collapse; width: 100%; }
caption { text-align: left; font-weight: 600; padding: .25rem 0; }
th, td { border: 1px solid #888; padding: .3rem .5rem; text-align: left; word-break: break-word; }
.tablewrap { overflow-x: auto; }
.state-pass::before { content: "PASS "; font-weight: 700; }
.state-fail::before { content: "NOT PASSING "; font-weight: 700; }
code { word-break: break-all; }
a:focus, button:focus { outline: 3px solid #4a90d9; outline-offset: 2px; }
</style>
</head>
<body>
<a class="skip" href="#main">Skip to main content</a>
<header>
<h1>AssureWeave result: <span class="{{.StatusClass}}"></span>{{.Status}}</h1>
<p>Contract <code>{{.ContractID}}</code>, change <code>{{.ChangeID}}</code>. Plain JSON and text reports are authoritative; this page is a supporting static view.</p>
</header>
<main id="main">
<section>
<h2 id="identity">Identity</h2>
<div class="tablewrap">
<table>
<caption>Release identity digests</caption>
<tr><th scope="row">Graph</th><td><code>{{.Graph}}</code></td></tr>
<tr><th scope="row">Source</th><td><code>{{.Source}}</code></td></tr>
<tr><th scope="row">Artifact subject</th><td><code>{{.Artifact}}</code></td></tr>
</table>
</div>
</section>
<section>
<h2 id="states">Evidence states</h2>
<div class="tablewrap">
<table>
<caption>Count of evidence records by state (all eight states always shown)</caption>
<thead><tr><th scope="col">State</th><th scope="col">Count</th></tr></thead>
<tbody>
{{range .Counts}}<tr><td>{{.Name}}</td><td>{{.Count}}</td></tr>
{{end}}</tbody>
</table>
</div>
</section>
{{if .Failures}}<section>
<h2 id="failures">Critical non-pass obligations</h2>
<div class="tablewrap">
<table>
<caption>Every critical non-pass listed individually</caption>
<thead><tr><th scope="col">Obligation</th><th scope="col">State</th><th scope="col">Reason</th></tr></thead>
<tbody>
{{range .Failures}}<tr><td>{{.ID}}</td><td>{{.State}}</td><td>{{.Reason}}</td></tr>
{{end}}</tbody>
</table>
</div>
</section>{{end}}
<section>
<h2 id="claims">Claims</h2>
<div class="tablewrap">
<table>
<caption>Per-claim verdicts</caption>
<thead><tr><th scope="col">Claim</th><th scope="col">Criticality</th><th scope="col">Verdict</th></tr></thead>
<tbody>
{{range .Claims}}<tr><td>{{.ID}}</td><td>{{.Criticality}}</td><td>{{.Verdict}}</td></tr>
{{end}}</tbody>
</table>
</div>
</section>
<section>
<h2 id="limitations">Limitations</h2>
<p>{{.Limitations}}</p>
</section>
</main>
</body>
</html>
`))

type htmlCount struct {
	Name  string
	Count int64
}
type htmlFailure struct{ ID, State, Reason string }
type htmlClaim struct{ ID, Criticality, Verdict string }

// HTML renders the static report. All values pass through contextual
// escaping; there is no script, no remote resource, and no color-only
// status (TH-12, AX-002..AX-005).
func HTML(in Input) ([]byte, error) {
	v := in.Verdict
	status := "RELEASE NOT PASSING"
	statusClass := "state-fail"
	if v.ReleasePass {
		status = "RELEASE PASS"
		statusClass = "state-pass"
	}
	var counts []htmlCount
	for _, s := range ceir.AllStates {
		counts = append(counts, htmlCount{Name: s, Count: v.Counts[s]})
	}
	var fails []htmlFailure
	for _, f := range v.CriticalFailures {
		fails = append(fails, htmlFailure{ID: f.ObligationID, State: f.State, Reason: f.Reason})
	}
	var claims []htmlClaim
	for _, c := range v.Claims {
		crit := "noncritical"
		if c.Critical {
			crit = "critical"
		}
		verdict := "pass"
		if !c.Pass {
			verdict = "NOT PASSING"
			if c.Blocking != "" {
				verdict += " (blocked by " + c.Blocking + ")"
			}
		}
		claims = append(claims, htmlClaim{ID: c.ClaimID, Criticality: crit, Verdict: verdict})
	}
	art := v.ArtifactSubject
	if art == "" {
		art = "(none bound)"
	}
	var b strings.Builder
	err := htmlTmpl.Execute(&b, map[string]any{
		"Status": status, "StatusClass": statusClass,
		"ContractID": in.ContractID, "ChangeID": in.ChangeID,
		"Graph": v.GraphDigest, "Source": v.SourceDigest, "Artifact": art,
		"Counts": counts, "Failures": fails, "Claims": claims,
		"Limitations": Limitations,
	})
	if err != nil {
		return nil, err
	}
	return []byte(b.String()), nil
}
