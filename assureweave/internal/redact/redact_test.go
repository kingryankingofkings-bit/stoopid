// SPDX-License-Identifier: Apache-2.0
package redact

import (
	"strings"
	"testing"
)

func TestBuiltinPatterns(t *testing.T) {
	r, err := New(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	cases := []string{
		"AKIAIOSFODNN7EXAMPLE",
		"ghp_0123456789abcdefghijklmnopqrstuvwxyz",
		"-----BEGIN RSA PRIVATE KEY-----\nabc\n-----END RSA PRIVATE KEY-----",
	}
	for _, secret := range cases {
		out, n := r.Apply([]byte("prefix " + secret + " suffix"))
		if n == 0 {
			t.Errorf("secret %q not redacted", secret[:10])
		}
		if strings.Contains(string(out), secret) {
			t.Errorf("secret %q survived redaction", secret[:10])
		}
		if !strings.Contains(string(out), "[REDACTED:") {
			t.Errorf("no redaction marker for %q", secret[:10])
		}
	}
}

func TestExactValueRedaction(t *testing.T) {
	r, err := New(nil, map[string]string{"MY_SECRET": "s3cr3t-value-xyz"})
	if err != nil {
		t.Fatal(err)
	}
	out, n := r.Apply([]byte("token=s3cr3t-value-xyz end"))
	if n != 1 || strings.Contains(string(out), "s3cr3t-value-xyz") {
		t.Fatalf("exact value not redacted: %s (n=%d)", out, n)
	}
	if !strings.Contains(string(out), "MY_SECRET") {
		t.Fatalf("marker must carry rule id: %s", out)
	}
}

func TestContractPatternCompileError(t *testing.T) {
	if _, err := New([]string{"("}, nil); err == nil {
		t.Fatal("bad pattern must error")
	}
}

func TestMarkerHasNoSecretHash(t *testing.T) {
	// Short secret must not be hashed into the marker (guessing risk).
	r, _ := New(nil, map[string]string{"K": "abc"})
	out, _ := r.Apply([]byte("abc"))
	if string(out) != "[REDACTED:K]" {
		t.Fatalf("marker leaked structure: %s", out)
	}
}
