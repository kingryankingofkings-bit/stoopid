// SPDX-License-Identifier: Apache-2.0
package canon

import (
	"bytes"
	"fmt"
	"math/rand"
	"testing"
)

// TestCanonicalPermutationInvariant generates random nested objects and
// checks that key-order permutations always yield identical canonical bytes
// (FR-003 metamorphic property), across many generated cases.
func TestCanonicalPermutationInvariant(t *testing.T) {
	r := rand.New(rand.NewSource(42))
	for i := 0; i < 10000; i++ {
		obj := genObject(r, 0)
		a, err := Canonicalize(obj)
		if err != nil {
			t.Fatal(err)
		}
		// The actual metamorphic property (FR-003): a twin with identical
		// entries but every object's keys inserted in a shuffled order must
		// canonicalize to the same bytes. Without this the test only proved
		// idempotence of a single ordering and never exercised permutation.
		twin := permuteKeys(r, obj)
		c, err := Canonicalize(twin)
		if err != nil {
			t.Fatalf("case %d: permuted twin rejected: %v", i, err)
		}
		if !bytes.Equal(a, c) {
			t.Fatalf("case %d: key permutation changed canonical bytes:\n%s\n%s", i, a, c)
		}
		// Re-decode and re-canonicalize: must be stable.
		v, err := DecodeStrict(a, ContractLimits())
		if err != nil {
			t.Fatalf("case %d: canonical form rejected: %v", i, err)
		}
		b, _ := Canonicalize(v)
		if !bytes.Equal(a, b) {
			t.Fatalf("case %d: canonical not stable:\n%s\n%s", i, a, b)
		}
	}
}

// permuteKeys deep-copies v, re-inserting each object's keys in a shuffled
// order. Arrays keep their order -- element order is semantic and must not be
// permuted; only object key order is non-significant.
func permuteKeys(r *rand.Rand, v Value) Value {
	switch t := v.(type) {
	case *Object:
		keys := t.Keys()
		r.Shuffle(len(keys), func(i, j int) { keys[i], keys[j] = keys[j], keys[i] })
		n := NewObject()
		for _, k := range keys {
			val, _ := t.Get(k)
			n.Set(k, permuteKeys(r, val))
		}
		return n
	case []Value:
		out := make([]Value, len(t))
		for i, e := range t {
			out[i] = permuteKeys(r, e)
		}
		return out
	default:
		return v
	}
}

func genObject(r *rand.Rand, depth int) *Object {
	o := NewObject()
	n := r.Intn(5)
	for i := 0; i < n; i++ {
		key := fmt.Sprintf("k%d", r.Intn(1000))
		if o.Has(key) {
			continue
		}
		o.Set(key, genValue(r, depth))
	}
	return o
}

func genValue(r *rand.Rand, depth int) Value {
	if depth > 3 {
		return int64(r.Intn(100))
	}
	switch r.Intn(5) {
	case 0:
		return int64(r.Intn(1 << 20))
	case 1:
		return fmt.Sprintf("s%d", r.Intn(1000))
	case 2:
		return r.Intn(2) == 0
	case 3:
		var arr []Value
		for i := 0; i < r.Intn(4); i++ {
			arr = append(arr, genValue(r, depth+1))
		}
		if arr == nil {
			arr = []Value{}
		}
		return arr
	default:
		return genObject(r, depth+1)
	}
}
