// Package wake tells when the computer wakes from sleep.
package wake

import (
	"context"
	"time"
)

// A gap between clock readings can indicate that Windows resumed from sleep.
const (
	clockStep = 5 * time.Second
	clockGap  = 15 * time.Second
)

// Watch calls woke after a resume until ctx ends.
func Watch(ctx context.Context, woke func()) {
	followClock(ctx, time.Now, woke)
}

// followClock reports gaps in the time now tells until ctx ends.
func followClock(ctx context.Context, now func() time.Time, woke func()) {
	tick := time.NewTicker(clockStep)
	defer tick.Stop()
	// Round(0) drops the monotonic reading, which may stop during sleep.
	last := now().Round(0)
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		if at := now().Round(0); at.Sub(last) > clockStep+clockGap {
			woke()
		}
		last = now().Round(0)
	}
}
