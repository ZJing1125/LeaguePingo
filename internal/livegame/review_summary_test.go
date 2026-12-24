package livegame

import (
	"slices"
	"testing"
)

func TestRunnerReviewSummaryMatchesScopeAndClears(t *testing.T) {
	r := &Runner{connection: 3, game: 42}
	r.quick.Focus = [2]string{"push:103sb,222", "push:238"}
	r.recordReviewFocusLocked()

	got := r.ReviewSummary(3, 42)
	if got == nil || !slices.Equal(got.AllyPushChampions, []int{103, 222}) ||
		!slices.Equal(got.AllySurpriseChampions, []int{103}) ||
		!slices.Equal(got.EnemyPushChampions, []int{238}) {
		t.Fatalf("unexpected review summary: %+v", got)
	}
	if r.ReviewSummary(3, 99) != nil || r.ReviewSummary(4, 42) != nil {
		t.Fatal("review summary must not leak across connection or game")
	}
	r.closed = true
	if r.ReviewSummary(3, 42) != nil {
		t.Fatal("closed runner must return nil review summary")
	}
}
