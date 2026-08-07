// SPDX-License-Identifier: Apache-2.0
package canon

import (
	"bytes"
	"strings"
	"testing"
)

func lims() Limits { return ContractLimits() }

func TestDuplicateKeyRejected(t *testing.T) {
	_, err := DecodeStrict([]byte(`{"a":1,"a":2}`), lims())
	if err == nil || !strings.Contains(err.Error(), "JSON_DUPLICATE_KEY") {
		t.Fatalf("want duplicate-key rejection, got %v", err)
	}
	_, err = DecodeStrict([]byte(`{"o":{"x":1,"x":2}}`), lims())
	if err == nil || !strings.Contains(err.Error(), "JSON_DUPLICATE_KEY") {
		t.Fatalf("want nested duplicate-key rejection, got %v", err)
	}
}

func TestDepthLimit(t *testing.T) {
	deep := strings.Repeat(`{"a":`, 40) + "1" + strings.Repeat("}", 40)
	_, err := DecodeStrict([]byte(deep), lims())
	if err == nil || !strings.Contains(err.Error(), "JSON_TOO_DEEP") {
		t.Fatalf("want depth rejection, got %v", err)
	}
}

func TestNonIntegerRejectedInIdentity(t *testing.T) {
	for _, doc := range []string{`{"a":1.5}`, `{"a":1e3}`, `{"a":9223372036854775808}`} {
		if _, err := DecodeStrict([]byte(doc), lims()); err == nil {
			t.Fatalf("want rejection for %s", doc)
		}
	}
	l := ImportLimits()
	if _, err := DecodeStrict([]byte(`{"a":1.5}`), l); err != nil {
		t.Fatalf("import limits must accept fractions: %v", err)
	}
}

func TestTrailingDataAndTopLevel(t *testing.T) {
	if _, err := DecodeStrict([]byte(`{"a":1} {"b":2}`), lims()); err == nil {
		t.Fatal("want trailing-data rejection")
	}
	if _, err := DecodeStrict([]byte(`[1,2]`), lims()); err == nil {
		t.Fatal("want top-level-object rejection")
	}
	if _, err := DecodeStrict([]byte("{\"a\":\"\xff\"}"), lims()); err == nil {
		t.Fatal("want invalid-UTF8 rejection")
	}
}

func TestCanonicalDeterminismUnderKeyPermutation(t *testing.T) {
	a, err := DecodeStrict([]byte(`{"b":2,"a":1,"nested":{"y":[1,2],"x":"s"}}`), lims())
	if err != nil {
		t.Fatal(err)
	}
	b, err := DecodeStrict([]byte(`{"nested":{"x":"s","y":[1,2]},"a":1,"b":2}`), lims())
	if err != nil {
		t.Fatal(err)
	}
	ca, _ := Canonicalize(a)
	cb, _ := Canonicalize(b)
	if !bytes.Equal(ca, cb) {
		t.Fatalf("canonical bytes differ:\n%s\n%s", ca, cb)
	}
	want := `{"a":1,"b":2,"nested":{"x":"s","y":[1,2]}}`
	if string(ca) != want {
		t.Fatalf("canonical form = %s, want %s", ca, want)
	}
}

func TestCanonicalStringEscaping(t *testing.T) {
	input := "{\"s\":\"ab\\\"c\\\\d\\ne\"}" // JSON: {"s":"ab\"c\\d\ne"}
	v, err := DecodeStrict([]byte(input), lims())
	if err != nil {
		t.Fatal(err)
	}
	c, _ := Canonicalize(v)
	want := "{\"s\":\"ab\\\"c\\\\d\\u000ae\"}" // control chars as \u00xx
	if string(c) != want {
		t.Fatalf("escaped form = %s, want %s", c, want)
	}
}

func TestArrayOrderPreserved(t *testing.T) {
	v, _ := DecodeStrict([]byte(`{"seq":[3,1,2]}`), lims())
	c, _ := Canonicalize(v)
	if string(c) != `{"seq":[3,1,2]}` {
		t.Fatalf("sequence order must be preserved, got %s", c)
	}
}

func TestDigestStability(t *testing.T) {
	v, _ := DecodeStrict([]byte(`{"a":1}`), lims())
	d1, _ := DigestValue(v)
	d2, _ := DigestValue(v)
	if d1 != d2 || len(d1) != 64 {
		t.Fatalf("digest unstable or malformed: %s %s", d1, d2)
	}
}

func TestSizeLimits(t *testing.T) {
	l := lims()
	l.MaxBytes = 10
	if _, err := DecodeStrict([]byte(`{"a":"very long"}`), l); err == nil {
		t.Fatal("want size rejection")
	}
	l = lims()
	l.MaxStrLen = 3
	if _, err := DecodeStrict([]byte(`{"a":"abcdef"}`), l); err == nil {
		t.Fatal("want string-length rejection")
	}
}
