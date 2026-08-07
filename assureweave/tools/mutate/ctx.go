// SPDX-License-Identifier: Apache-2.0
package main

import (
	"context"
	"time"
)

func timeoutCtx(d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), d)
}
