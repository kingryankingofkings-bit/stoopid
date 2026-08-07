// SPDX-License-Identifier: Apache-2.0
package canon

import (
	"bytes"
	"testing"
)

// FuzzDecodeStrict exercises the duplicate-key bounded JSON decoder: it must
// never panic, hang, or OOM, and any accepted document must canonicalize and
// re-decode to identical canonical bytes (idempotence).
func FuzzDecodeStrict(f *testing.F) {
	seeds := []string{
		`{"a":1}`, `{"a":{"b":[1,2,3]}}`, `{"a":1,"a":2}`, `[1,2]`,
		`{"x":""}`, `{"n":9223372036854775807}`, `{"":""}`,
		`{"a":1.5}`, `{"deep":{"deep":{"deep":1}}}`,
	}
	for _, s := range seeds {
		f.Add([]byte(s))
	}
	lim := ContractLimits()
	f.Fuzz(func(t *testing.T, data []byte) {
		v, err := DecodeStrict(data, lim)
		if err != nil {
			return // rejection is fine; must not panic
		}
		c1, err := Canonicalize(v)
		if err != nil {
			t.Fatalf("accepted doc failed canonicalize: %v", err)
		}
		v2, err := DecodeStrict(c1, lim)
		if err != nil {
			t.Fatalf("canonical form rejected on re-decode: %v", err)
		}
		c2, err := Canonicalize(v2)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(c1, c2) {
			t.Fatalf("canonicalization not idempotent:\n%s\n%s", c1, c2)
		}
	})
}
