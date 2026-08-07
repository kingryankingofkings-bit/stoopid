// SPDX-License-Identifier: Apache-2.0
// assureweave is the local-first executable change-evidence compiler.
package main

import (
	"fmt"
	"os"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/cli"
)

func main() {
	defer func() {
		// A panic is an internal invariant failure: never a pass (M-01).
		if r := recover(); r != nil {
			fmt.Fprintf(os.Stderr, "assureweave: [INTERNAL_ERROR] unexpected fault: %v\n", r)
			os.Exit(cli.ExitInternal)
		}
	}()
	os.Exit(cli.Main(os.Args[1:]))
}
