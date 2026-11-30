package source

import (
	"context"
	"testing"
	"time"
)

// sgpAttemptWindow is the guard that keeps one SGP attempt plus the LCU
// fallback inside the caller budget: never more than the 4s attempt cap,
// and never more than half of the remaining caller budget.
func TestSGPAttemptWindowBounds(t *testing.T) {
	cases := []struct {
		name     string
		deadline time.Duration // 0 means no deadline
		want     time.Duration
		slack    time.Duration // allowed shortfall (wall-clock jitter)
	}{
		{"no deadline", 0, sgpAttemptCap, 0},
		{"12s caller", 12 * time.Second, sgpAttemptCap, 0},
		{"6s caller", 6 * time.Second, 3 * time.Second, 200 * time.Millisecond},
		{"2s caller", 2 * time.Second, time.Second, 200 * time.Millisecond},
		{"past deadline", -time.Second, time.Millisecond, 0},
	}
	for _, c := range cases {
		ctx := context.Background()
		if c.deadline != 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(context.Background(), c.deadline)
			defer cancel()
		}
		got := sgpAttemptWindow(ctx)
		if got > c.want || got < c.want-c.slack {
			t.Fatalf("%s: window = %v; want %v (±%v)", c.name, got, c.want, c.slack)
		}
	}
}
