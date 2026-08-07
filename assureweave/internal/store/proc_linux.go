// SPDX-License-Identifier: Apache-2.0
package store

import "syscall"

// processAliveOS reports whether pid exists (signal 0 probe).
func processAliveOS(pid int) bool {
	return syscall.Kill(pid, 0) == nil
}
