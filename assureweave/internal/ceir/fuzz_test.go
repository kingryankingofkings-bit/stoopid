// SPDX-License-Identifier: Apache-2.0
package ceir_test

import (
	"testing"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/fixture"
)

// FuzzParseContract must never panic on arbitrary input and must never
// accept a document that is not a well-formed contract.
func FuzzParseContract(f *testing.F) {
	f.Add(fixture.Marshal(fixture.BaseContract("")))
	f.Add([]byte(`{"schema_version":"1.0"}`))
	f.Add([]byte(`{}`))
	f.Add([]byte(`not json`))
	f.Add([]byte(`{"schema_version":"1.0","obligations":[{"id":"../x"}]}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		c, err := ceir.ParseContract(data)
		if err != nil {
			return
		}
		// Any accepted contract must satisfy its own invariants.
		if !ceir.ValidScopedID(c.ContractID) {
			t.Fatalf("accepted contract with invalid id %q", c.ContractID)
		}
		for _, o := range c.Obligations {
			if !ceir.ValidEntityID(o.ID) {
				t.Fatalf("accepted obligation with invalid id %q", o.ID)
			}
			if len(o.Command.Argv) == 0 {
				t.Fatalf("accepted obligation %q with empty argv", o.ID)
			}
		}
	})
}
