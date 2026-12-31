package wake

import (
	"context"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestFollowClock(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var slept atomic.Int64 // timers stand still while asleep, the clock does not
		now := func() time.Time { return time.Now().Add(time.Duration(slept.Load())) }
		var woke atomic.Int64
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan struct{})
		go func() {
			defer close(done)
			followClock(ctx, now, func() {
				woke.Add(1)
				time.Sleep(time.Minute) // a slow reconnect is not another sleep
			})
		}()
		step := func(what string, sleep time.Duration, want int64) {
			t.Helper()
			synctest.Wait()
			slept.Add(int64(sleep))
			time.Sleep(3 * time.Minute)
			synctest.Wait()
			if n := woke.Load(); n != want {
				t.Fatalf("%s: %d wakes, want %d", what, n, want)
			}
		}
		step("awake", 0, 0)
		step("a second lost", time.Second, 0)
		step("an hour asleep", time.Hour, 1)
		step("the clock set back", -2*time.Hour, 1)
		step("another night", 8*time.Hour, 2)
		cancel()
		<-done
	})
}
