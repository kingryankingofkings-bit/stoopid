// SPDX-License-Identifier: Apache-2.0
// Package redact removes configured exact secret values and high-confidence
// token patterns from output before storage and again before packaging
// (SR-007). Markers carry a stable rule id and count — never a hash of the
// secret.
package redact

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Built-in high-confidence token patterns; contract patterns extend these.
var builtins = []rule{
	{"AWS-ACCESS-KEY", regexp.MustCompile(`AKIA[0-9A-Z]{16}`)},
	{"GITHUB-TOKEN", regexp.MustCompile(`gh[pousr]_[A-Za-z0-9]{36,}`)},
	{"PRIVATE-KEY-BLOCK", regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----[\s\S]*?-----END [A-Z ]*PRIVATE KEY-----`)},
	{"BEARER-JWT", regexp.MustCompile(`eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}`)},
}

type rule struct {
	id string
	re *regexp.Regexp
}

// Redactor applies exact values and patterns.
type Redactor struct {
	rules  []rule
	exacts map[string]string // value -> rule id
}

// New builds a redactor from contract patterns plus built-ins and exact
// values (held in memory only). Invalid contract patterns are reported.
func New(patterns []string, exactValues map[string]string) (*Redactor, error) {
	r := &Redactor{exacts: map[string]string{}}
	r.rules = append(r.rules, builtins...)
	for i, p := range patterns {
		re, err := regexp.Compile(p)
		if err != nil {
			return nil, fmt.Errorf("redact pattern %d %q: %w", i, p, err)
		}
		r.rules = append(r.rules, rule{fmt.Sprintf("CONTRACT-%03d", i), re})
	}
	for id, v := range exactValues {
		if v != "" {
			r.exacts[v] = id
		}
	}
	return r, nil
}

// Apply redacts data and returns the result plus total replacement count.
func (r *Redactor) Apply(data []byte) ([]byte, int64) {
	s := string(data)
	var count int64
	// Exact values first (longest first so overlaps redact fully).
	vals := make([]string, 0, len(r.exacts))
	for v := range r.exacts {
		vals = append(vals, v)
	}
	sort.Slice(vals, func(i, j int) bool { return len(vals[i]) > len(vals[j]) })
	for _, v := range vals {
		n := strings.Count(s, v)
		if n > 0 {
			s = strings.ReplaceAll(s, v, marker(r.exacts[v]))
			count += int64(n)
		}
	}
	for _, ru := range r.rules {
		s = ru.re.ReplaceAllStringFunc(s, func(string) string {
			count++
			return marker(ru.id)
		})
	}
	return []byte(s), count
}

func marker(id string) string { return "[REDACTED:" + id + "]" }
