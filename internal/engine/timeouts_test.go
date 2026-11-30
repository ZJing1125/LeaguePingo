package engine

import (
	"testing"
	"time"

	"leaguepingo/internal/diagnostics"
	"leaguepingo/internal/source"
)

// collectorWithP95 returns a collector whose sgp-history P95 is exactly
// the given milliseconds, so the adaptive page timeout can be probed.
func collectorWithP95(t *testing.T, ms int) *diagnostics.Collector {
	t.Helper()
	c := &diagnostics.Collector{}
	for i := 0; i < 100; i++ {
		c.Record("/sgp-history", time.Duration(ms)*time.Millisecond, 200, false)
	}
	if p95, ok := c.Percentile("sgp-history", 95); !ok || p95 != int64(ms) {
		t.Fatalf("p95 = %d, %v; want %d", p95, ok, ms)
	}
	return c
}

// The adaptive page timeout must stay inside [floor, ceiling] whatever the
// recent latency was: twice the P95, never below 4s and never above 8s.
func TestScoutPageTimeoutStaysWithinBounds(t *testing.T) {
	if got := scoutPageTimeout(nil); got != scoutPageFloor {
		t.Fatalf("no collector: timeout = %v; want %v", got, scoutPageFloor)
	}
	cases := []struct {
		p95  int
		want time.Duration
	}{
		{500, scoutPageFloor},   // 2x500ms = 1s, below the floor
		{1500, scoutPageFloor},  // 2x1500ms = 3s, below the floor
		{2000, scoutPageFloor},  // 2x2000ms = 4s, exactly the floor
		{3000, 6 * time.Second}, // 2x3000ms = 6s, inside the range
		{4000, scoutPageCeiling},
		{10000, scoutPageCeiling}, // 2x10000ms = 20s, capped at the ceiling
	}
	for _, c := range cases {
		if got := scoutPageTimeout(collectorWithP95(t, c.p95)); got != c.want {
			t.Fatalf("p95=%dms: timeout = %v; want %v", c.p95, got, c.want)
		}
	}
}

// The two sub-reads inside one Profile call (basic 1500ms + mastery 300ms)
// must fit the smallest profile caller budget (the manual query's 2s).
// If either sub-budget grows past the sum, the later read is cut off by
// the caller's context instead of running.
func TestProfileSubBudgetsFitSmallestCallerBudget(t *testing.T) {
	sum := source.BasicProfileBudget + source.ProfileMasteryBudget
	if sum > queryProfileBudget {
		t.Fatalf("profile sub-budgets sum = %v; exceeds smallest caller budget %v", sum, queryProfileBudget)
	}
}

// The readiness retries must fit the review window: with at most 3
// attempts spaced 5s apart, the last retry starts at 10s, inside the 15s
// review budget.
func TestReviewRetriesFitBudget(t *testing.T) {
	lastStart := reviewReadinessStep * time.Duration(maxReviewAttempts-1)
	if lastStart > reviewBudget {
		t.Fatalf("last readiness retry starts at %v; exceeds review budget %v", lastStart, reviewBudget)
	}
}
