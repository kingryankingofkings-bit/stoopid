// SPDX-License-Identifier: Apache-2.0
// Package canon implements strict bounded JSON decoding with duplicate-key
// rejection and deterministic canonical JSON serialization. Canonical bytes
// are the identity basis for every digest in AssureWeave (TB-01, FR-003).
package canon

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Limits bounds untrusted JSON input before allocation-intensive work (DR-001).
type Limits struct {
	MaxBytes   int64 // total document size
	MaxDepth   int   // nesting depth
	MaxKeys    int   // total object keys across the document
	MaxItems   int   // total array items across the document
	MaxStrLen  int   // single string byte length
	IntsOnly   bool  // reject fractional/exponent numbers (identity documents)
	MaxNumLen  int   // number literal length
	TopObjOnly bool  // require the top-level value to be an object
}

// ContractLimits are the architecture's top-level limits for contract and
// native result documents: 16 MiB, nesting 32, strings 1 MiB.
func ContractLimits() Limits {
	return Limits{
		MaxBytes: 16 << 20,
		MaxDepth: 32,
		// A maximum contract (10,000 entities, ~30 keys each) must fit; the
		// 16 MiB byte cap remains the primary bound, and 500,000 keys is
		// still far below what those bytes could otherwise encode.
		MaxKeys:    500000,
		MaxItems:   500000,
		MaxStrLen:  1 << 20,
		IntsOnly:   true,
		MaxNumLen:  32,
		TopObjOnly: true,
	}
}

// ImportLimits are for imported structured evidence (adapters); fractional
// numbers are preserved as literals but never enter identity.
func ImportLimits() Limits {
	l := ContractLimits()
	l.IntsOnly = false
	l.MaxNumLen = 64
	return l
}

// Value is a decoded JSON value: nil, bool, json.Number, string,
// []Value, or *Object.
type Value any

// Object preserves a strict JSON object: unique keys with decode order
// retained for diagnostics; canonical serialization sorts by raw bytes.
type Object struct {
	keys []string
	m    map[string]Value
}

func NewObject() *Object { return &Object{m: map[string]Value{}} }

func (o *Object) Set(k string, v Value) {
	if _, ok := o.m[k]; !ok {
		o.keys = append(o.keys, k)
	}
	o.m[k] = v
}

func (o *Object) Get(k string) (Value, bool) { v, ok := o.m[k]; return v, ok }
func (o *Object) Has(k string) bool          { _, ok := o.m[k]; return ok }
func (o *Object) Len() int                   { return len(o.keys) }

// Keys returns keys in original decode order (for diagnostics only).
func (o *Object) Keys() []string { return append([]string(nil), o.keys...) }

// SortedKeys returns keys sorted by raw UTF-8 byte order (canonical order).
func (o *Object) SortedKeys() []string {
	ks := append([]string(nil), o.keys...)
	sort.Strings(ks)
	return ks
}

func (o *Object) Delete(k string) {
	if _, ok := o.m[k]; !ok {
		return
	}
	delete(o.m, k)
	for i, kk := range o.keys {
		if kk == k {
			o.keys = append(o.keys[:i], o.keys[i+1:]...)
			break
		}
	}
}

// DecodeError is a bounded, stable decode failure.
type DecodeError struct {
	Code string // stable machine code
	Path string // JSON-pointer-like location
	Msg  string
}

func (e *DecodeError) Error() string {
	if e.Path == "" {
		return fmt.Sprintf("%s: %s", e.Code, e.Msg)
	}
	return fmt.Sprintf("%s at %s: %s", e.Code, e.Path, e.Msg)
}

func decErr(code, path, msg string, a ...any) error {
	return &DecodeError{Code: code, Path: path, Msg: fmt.Sprintf(msg, a...)}
}

type decoder struct {
	dec   *json.Decoder
	lim   Limits
	keys  int
	items int
}

// DecodeStrict parses one complete JSON document under limits, rejecting
// duplicate object keys, invalid UTF-8, over-depth, over-count, over-size
// and trailing data. It never partially applies input.
func DecodeStrict(data []byte, lim Limits) (Value, error) {
	if int64(len(data)) > lim.MaxBytes {
		return nil, decErr("JSON_TOO_LARGE", "", "document is %d bytes; limit %d", len(data), lim.MaxBytes)
	}
	if !utf8.Valid(data) {
		return nil, decErr("JSON_INVALID_UTF8", "", "document is not valid UTF-8")
	}
	d := &decoder{dec: json.NewDecoder(bytes.NewReader(data)), lim: lim}
	d.dec.UseNumber()
	v, err := d.value("", 0)
	if err != nil {
		return nil, err
	}
	if _, err := d.dec.Token(); err != io.EOF {
		return nil, decErr("JSON_TRAILING_DATA", "", "unexpected data after top-level value")
	}
	if lim.TopObjOnly {
		if _, ok := v.(*Object); !ok {
			return nil, decErr("JSON_TOP_NOT_OBJECT", "", "top-level value must be an object")
		}
	}
	return v, nil
}

func (d *decoder) value(path string, depth int) (Value, error) {
	if depth > d.lim.MaxDepth {
		return nil, decErr("JSON_TOO_DEEP", path, "nesting exceeds %d", d.lim.MaxDepth)
	}
	tok, err := d.dec.Token()
	if err != nil {
		return nil, decErr("JSON_SYNTAX", path, "%v", err)
	}
	return d.fromToken(tok, path, depth)
}

func (d *decoder) fromToken(tok json.Token, path string, depth int) (Value, error) {
	switch t := tok.(type) {
	case json.Delim:
		switch t {
		case '{':
			obj := NewObject()
			for d.dec.More() {
				kt, err := d.dec.Token()
				if err != nil {
					return nil, decErr("JSON_SYNTAX", path, "%v", err)
				}
				key, ok := kt.(string)
				if !ok {
					return nil, decErr("JSON_SYNTAX", path, "object key is not a string")
				}
				if len(key) > d.lim.MaxStrLen {
					return nil, decErr("JSON_STRING_TOO_LONG", path, "key exceeds %d bytes", d.lim.MaxStrLen)
				}
				if obj.Has(key) {
					return nil, decErr("JSON_DUPLICATE_KEY", path+"/"+escapePtr(key), "duplicate object key %q", key)
				}
				d.keys++
				if d.keys > d.lim.MaxKeys {
					return nil, decErr("JSON_TOO_MANY_KEYS", path, "object keys exceed %d", d.lim.MaxKeys)
				}
				v, err := d.value(path+"/"+escapePtr(key), depth+1)
				if err != nil {
					return nil, err
				}
				obj.Set(key, v)
			}
			if _, err := d.dec.Token(); err != nil { // closing }
				return nil, decErr("JSON_SYNTAX", path, "%v", err)
			}
			return obj, nil
		case '[':
			var arr []Value
			i := 0
			for d.dec.More() {
				d.items++
				if d.items > d.lim.MaxItems {
					return nil, decErr("JSON_TOO_MANY_ITEMS", path, "array items exceed %d", d.lim.MaxItems)
				}
				v, err := d.value(path+"/"+strconv.Itoa(i), depth+1)
				if err != nil {
					return nil, err
				}
				arr = append(arr, v)
				i++
			}
			if _, err := d.dec.Token(); err != nil { // closing ]
				return nil, decErr("JSON_SYNTAX", path, "%v", err)
			}
			if arr == nil {
				arr = []Value{}
			}
			return arr, nil
		default:
			return nil, decErr("JSON_SYNTAX", path, "unexpected delimiter %q", string(rune(t)))
		}
	case string:
		if len(t) > d.lim.MaxStrLen {
			return nil, decErr("JSON_STRING_TOO_LONG", path, "string exceeds %d bytes", d.lim.MaxStrLen)
		}
		return t, nil
	case json.Number:
		s := t.String()
		if len(s) > d.lim.MaxNumLen {
			return nil, decErr("JSON_NUMBER_TOO_LONG", path, "number literal exceeds %d bytes", d.lim.MaxNumLen)
		}
		if d.lim.IntsOnly && (strings.ContainsAny(s, ".eE")) {
			return nil, decErr("JSON_NON_INTEGER", path, "non-integer number %q not permitted in identity document", s)
		}
		if !strings.ContainsAny(s, ".eE") {
			if _, err := strconv.ParseInt(s, 10, 64); err != nil {
				return nil, decErr("JSON_INT_RANGE", path, "integer %q outside signed 64-bit range", s)
			}
		}
		return t, nil
	case bool:
		return t, nil
	case nil:
		return nil, nil
	default:
		return nil, decErr("JSON_SYNTAX", path, "unexpected token %T", tok)
	}
}

func escapePtr(s string) string {
	s = strings.ReplaceAll(s, "~", "~0")
	s = strings.ReplaceAll(s, "/", "~1")
	return s
}

// Canonicalize serializes a Value as canonical JSON: object keys sorted by
// raw UTF-8 byte order, no insignificant whitespace, deterministic string
// escaping, base-10 integers, LF-free single line. Fractional numbers are
// rejected (identity documents contain integers only).
func Canonicalize(v Value) ([]byte, error) {
	var b bytes.Buffer
	if err := writeCanonical(&b, v); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func writeCanonical(b *bytes.Buffer, v Value) error {
	switch t := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		if t {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case string:
		writeCanonicalString(b, t)
	case json.Number:
		s := t.String()
		if strings.ContainsAny(s, ".eE") {
			return errors.New("CANON_FLOAT: fractional number cannot enter canonical identity")
		}
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return fmt.Errorf("CANON_INT_RANGE: %v", err)
		}
		b.WriteString(strconv.FormatInt(n, 10))
	case int:
		b.WriteString(strconv.Itoa(t))
	case int64:
		b.WriteString(strconv.FormatInt(t, 10))
	case []Value:
		b.WriteByte('[')
		for i, e := range t {
			if i > 0 {
				b.WriteByte(',')
			}
			if err := writeCanonical(b, e); err != nil {
				return err
			}
		}
		b.WriteByte(']')
	case []string:
		b.WriteByte('[')
		for i, e := range t {
			if i > 0 {
				b.WriteByte(',')
			}
			writeCanonicalString(b, e)
		}
		b.WriteByte(']')
	case *Object:
		b.WriteByte('{')
		for i, k := range t.SortedKeys() {
			if i > 0 {
				b.WriteByte(',')
			}
			writeCanonicalString(b, k)
			b.WriteByte(':')
			vv, _ := t.Get(k)
			if err := writeCanonical(b, vv); err != nil {
				return err
			}
		}
		b.WriteByte('}')
	default:
		return fmt.Errorf("CANON_TYPE: unsupported canonical type %T", v)
	}
	return nil
}

// writeCanonicalString escapes deterministically: `"` and `\` with short
// escapes, all control bytes as \u00XX lowercase-free hex, everything else
// as raw UTF-8 bytes.
func writeCanonicalString(b *bytes.Buffer, s string) {
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"':
			b.WriteString(`\"`)
		case r == '\\':
			b.WriteString(`\\`)
		case r < 0x20:
			fmt.Fprintf(b, `\u%04x`, r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
}

// MarshalCanonical converts a plain Go value (struct-free: maps, slices,
// strings, ints, bools) or json.Marshal-able value into canonical bytes by
// round-tripping through the strict decoder with relaxed counting limits.
func MarshalCanonical(v any) ([]byte, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	lim := Limits{MaxBytes: 1 << 30, MaxDepth: 64, MaxKeys: math.MaxInt32, MaxItems: math.MaxInt32, MaxStrLen: 1 << 28, IntsOnly: true, MaxNumLen: 32}
	val, err := DecodeStrict(raw, lim)
	if err != nil {
		return nil, fmt.Errorf("canonical round-trip: %w", err)
	}
	return Canonicalize(val)
}

// SHA256Hex returns the lowercase hex SHA-256 of b.
func SHA256Hex(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// DigestValue canonicalizes v and returns its lowercase hex SHA-256.
func DigestValue(v Value) (string, error) {
	b, err := Canonicalize(v)
	if err != nil {
		return "", err
	}
	return SHA256Hex(b), nil
}
