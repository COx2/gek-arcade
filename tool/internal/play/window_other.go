//go:build !windows

package play

import "time"

// untilWindow always returns nil (unknown), because this can't be measured on macOS yet.
func untilWindow(int, time.Time, <-chan struct{}) *int { return nil }
