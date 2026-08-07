// SPDX-License-Identifier: Apache-2.0
// Package schemas embeds the versioned JSON Schemas published with every
// release and inside every capsule (IN-001, A-09).
package schemas

import "embed"

//go:embed *.json
var fs embed.FS

// Files maps schema filename to bytes.
var Files = func() map[string][]byte {
	out := map[string][]byte{}
	entries, err := fs.ReadDir(".")
	if err != nil {
		return out
	}
	for _, e := range entries {
		data, err := fs.ReadFile(e.Name())
		if err == nil {
			out[e.Name()] = data
		}
	}
	return out
}()
