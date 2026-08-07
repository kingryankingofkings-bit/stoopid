// SPDX-License-Identifier: Apache-2.0
package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"time"
)

func timeoutCtx(d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), d)
}

// isolateTree copies the repository into a temporary directory so mutations
// never touch the working tree. Only tracked source is needed; build output
// and local state are excluded.
func isolateTree() (string, error) {
	dir, err := os.MkdirTemp("", "aw-mutate-*")
	if err != nil {
		return "", err
	}
	cmd := exec.Command("bash", "-c",
		`tar --exclude=./dist --exclude=./.git --exclude=./.assureweave `+
			`--exclude=./validation/raw/logs --exclude=./testdata/corpus -cf - . | tar -xf - -C "$1"`,
		"_", dir)
	if out, err := cmd.CombinedOutput(); err != nil {
		_ = os.RemoveAll(dir)
		return "", fmt.Errorf("copy tree: %v: %s", err, out)
	}
	return dir, nil
}
