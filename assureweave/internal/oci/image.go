// SPDX-License-Identifier: Apache-2.0
// Package oci builds the deterministic runner image as an OCI image layout
// archive from in-repo bytes only (ADR-002): a scratch rootfs containing the
// static awtool binary and a fixed passwd/group for the nonroot user. No
// third-party bytes enter the runner image. It also wraps the local
// Docker-compatible engine CLI (the M-05 engine adapter).
package oci

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Epoch is the fixed timestamp for reproducible image metadata.
var Epoch = time.Unix(0, 0).UTC()

const (
	mediaManifest = "application/vnd.oci.image.manifest.v1+json"
	mediaConfig   = "application/vnd.oci.image.config.v1+json"
	mediaLayerGz  = "application/vnd.oci.image.layer.v1.tar+gzip"
)

// BuildResult records the deterministic identities of a built image.
type BuildResult struct {
	ConfigDigest   string `json:"config_digest"`   // sha256:<hex> — classic engine image ID
	ManifestDigest string `json:"manifest_digest"` // sha256:<hex> — containerd-store image ID
	LayoutSHA256   string `json:"layout_sha256"`   // digest of the layout tar bytes
	RefName        string `json:"ref_name"`
}

// BuildRunnerImageLayout writes an OCI image layout tar at outPath
// containing /bin/awtool (bytes from awtoolPath), /etc/passwd, /etc/group,
// and a /work directory owned by the nonroot user.
func BuildRunnerImageLayout(awtoolPath, outPath, refName string) (*BuildResult, error) {
	awtool, err := os.ReadFile(awtoolPath)
	if err != nil {
		return nil, fmt.Errorf("read awtool: %w", err)
	}

	layerTar, err := rootfsTar(awtool)
	if err != nil {
		return nil, err
	}
	diffID := digestOf(layerTar)

	var gzBuf bytes.Buffer
	gz, err := gzip.NewWriterLevel(&gzBuf, gzip.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := gz.Write(layerTar); err != nil {
		return nil, err
	}
	if err := gz.Close(); err != nil {
		return nil, err
	}
	layerGz := gzBuf.Bytes()
	layerDigest := digestOf(layerGz)

	config := map[string]any{
		"architecture": "amd64",
		"os":           "linux",
		"created":      Epoch.Format(time.RFC3339),
		"config": map[string]any{
			"Env":        []string{"PATH=/bin"},
			"WorkingDir": "/work",
			"User":       "65532:65532",
		},
		"rootfs": map[string]any{
			"type":     "layers",
			"diff_ids": []string{"sha256:" + diffID},
		},
		"history": []map[string]any{{
			"created":    Epoch.Format(time.RFC3339),
			"created_by": "assureweave build (deterministic scratch rootfs)",
		}},
	}
	configBytes, err := json.Marshal(config)
	if err != nil {
		return nil, err
	}
	configDigest := digestOf(configBytes)

	manifest := map[string]any{
		"schemaVersion": 2,
		"mediaType":     mediaManifest,
		"config": map[string]any{
			"mediaType": mediaConfig,
			"digest":    "sha256:" + configDigest,
			"size":      len(configBytes),
		},
		"layers": []map[string]any{{
			"mediaType": mediaLayerGz,
			"digest":    "sha256:" + layerDigest,
			"size":      len(layerGz),
		}},
	}
	manifestBytes, err := json.Marshal(manifest)
	if err != nil {
		return nil, err
	}
	manifestDigest := digestOf(manifestBytes)

	index := map[string]any{
		"schemaVersion": 2,
		"manifests": []map[string]any{{
			"mediaType": mediaManifest,
			"digest":    "sha256:" + manifestDigest,
			"size":      len(manifestBytes),
			"platform":  map[string]string{"architecture": "amd64", "os": "linux"},
			"annotations": map[string]string{
				"org.opencontainers.image.ref.name": refName,
			},
		}},
	}
	indexBytes, err := json.Marshal(index)
	if err != nil {
		return nil, err
	}

	entries := []layoutEntry{
		{"oci-layout", []byte(`{"imageLayoutVersion":"1.0.0"}`)},
		{"index.json", indexBytes},
		{"blobs/sha256/" + layerDigest, layerGz},
		{"blobs/sha256/" + configDigest, configBytes},
		{"blobs/sha256/" + manifestDigest, manifestBytes},
	}
	layout, err := layoutTar(entries)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(outPath, layout, 0o644); err != nil {
		return nil, err
	}
	return &BuildResult{
		ConfigDigest:   "sha256:" + configDigest,
		ManifestDigest: "sha256:" + manifestDigest,
		LayoutSHA256:   digestOf(layout),
		RefName:        refName,
	}, nil
}

type layoutEntry struct {
	name string
	data []byte
}

func layoutTar(entries []layoutEntry) ([]byte, error) {
	sort.Slice(entries, func(i, j int) bool { return entries[i].name < entries[j].name })
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	seenDirs := map[string]bool{}
	for _, e := range entries {
		dir := filepath.Dir(e.name)
		var parents []string
		for dir != "." && dir != "/" {
			parents = append([]string{dir}, parents...)
			dir = filepath.Dir(dir)
		}
		for _, p := range parents {
			if !seenDirs[p] {
				seenDirs[p] = true
				if err := tw.WriteHeader(&tar.Header{Name: p + "/", Typeflag: tar.TypeDir, Mode: 0o755, ModTime: Epoch}); err != nil {
					return nil, err
				}
			}
		}
		if err := tw.WriteHeader(&tar.Header{Name: e.name, Typeflag: tar.TypeReg, Mode: 0o644, Size: int64(len(e.data)), ModTime: Epoch}); err != nil {
			return nil, err
		}
		if _, err := tw.Write(e.data); err != nil {
			return nil, err
		}
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func rootfsTar(awtool []byte) ([]byte, error) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	passwd := "root:x:0:0:root:/:/sbin/nologin\nnonroot:x:65532:65532:nonroot:/work:/sbin/nologin\n"
	group := "root:x:0:\nnonroot:x:65532:\n"
	type ent struct {
		name string
		mode int64
		typ  byte
		data []byte
		uid  int
	}
	ents := []ent{
		{"bin/", 0o755, tar.TypeDir, nil, 0},
		{"bin/awtool", 0o755, tar.TypeReg, awtool, 0},
		{"etc/", 0o755, tar.TypeDir, nil, 0},
		{"etc/group", 0o644, tar.TypeReg, []byte(group), 0},
		{"etc/passwd", 0o644, tar.TypeReg, []byte(passwd), 0},
		{"work/", 0o777, tar.TypeDir, nil, 65532},
	}
	for _, e := range ents {
		hdr := &tar.Header{
			Name: e.name, Mode: e.mode, Typeflag: e.typ, ModTime: Epoch,
			Uid: e.uid, Gid: e.uid,
		}
		if e.typ == tar.TypeReg {
			hdr.Size = int64(len(e.data))
		}
		if err := tw.WriteHeader(hdr); err != nil {
			return nil, err
		}
		if e.typ == tar.TypeReg {
			if _, err := tw.Write(e.data); err != nil {
				return nil, err
			}
		}
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func digestOf(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
