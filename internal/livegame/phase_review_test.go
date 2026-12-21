package livegame

import "testing"

func TestPhaseReviewReweightsWithoutInventingReversal(t *testing.T) {
	policy := PhasePolicy{Patch: "16.24", Queue: 420, Version: 1, MidAt: 300, LateAt: 420, Scale: RiftScale{30, 100}, Window: 120, Confirmation: 2,
		Weights: [3]Dimensions[int]{{35, 30, 15, 10, 10}, {30, 20, 25, 15, 10}, {20, 15, 15, 25, 25}}}
	var r PhaseReviewer
	frame := func(end int) *Summary {
		return &Summary{Mode: "rift", HasPrevious: true, Previous: WindowSummary{Start: end - 240, End: end - 120, Samples: 121}, Recent: WindowSummary{Start: end - 120, End: end, Samples: 121}}
	}
	constant := trialWindow(0, 2, 2, 0, -2, -2).Evidence
	for _, end := range []int{299, 300, 419, 420} {
		got := r.Review(policy, "16.24.1", 420, 1, 1, frame(end), constant, constant)
		if !got.Comparison.TrendKnown || got.Comparison.Trend != 0 || got.ConfirmedReversal != 0 || got.Comparison.ReversalCandidate {
			t.Fatal(end, got)
		}
	}
	win := trialWindow(0, 2, 2, 2, 2, 2).Evidence
	loss := trialWindow(0, -2, -2, -2, -2, -2).Evidence
	for end := 421; end <= 423; end++ {
		got := r.Review(policy, "16.24", 420, 1, 1, frame(end), win, loss)
		if got.Phase != 3 || (got.ConfirmedReversal == -1) != (end == 423) {
			t.Fatal(end, got)
		}
	}
	conflict := loss
	conflict.Objectives.Conflict = true
	corrected := r.Review(policy, "16.24", 420, 1, 2, frame(423), win, conflict)
	if corrected.ConfirmedReversal != 0 || corrected.Comparison.Current.Kind != Conflicting || !corrected.Axes.Combat.TrendKnown {
		t.Fatal(corrected)
	}
	if got := r.Review(policy, "16.24", 420, 1, 1, frame(423), win, loss); got != corrected {
		t.Fatal("stale revision revived a reversal")
	}
	for end := 424; end <= 425; end++ {
		r.Review(policy, "16.24", 420, 1, 1, frame(end), win, loss)
	}
	policy.Version++
	if got := r.Review(policy, "16.24", 420, 1, 1, frame(426), win, loss); got.ConfirmedReversal != 0 {
		t.Fatal("policy inherited streak")
	}
	for _, mutate := range []func(*PhasePolicy){func(p *PhasePolicy) { p.Patch = "16.23" }, func(p *PhasePolicy) { p.Queue = 440 }, func(p *PhasePolicy) { p.Weights[0].Combat = 0 }, func(p *PhasePolicy) { p.MidAt = p.LateAt }} {
		invalid := policy
		mutate(&invalid)
		if got := r.Review(invalid, "16.24", 420, 2, 1, frame(427), win, loss); got != (PhaseReview{}) {
			t.Fatal(got)
		}
	}
	s := frame(430)
	s.HasPrevious = false
	if got := r.Review(policy, "16.24", 420, 3, 1, s, win, loss); got.Comparison.Current.Band != -2 || got.Comparison.TrendKnown {
		t.Fatal(got)
	}
	if got := r.Review(policy, "16.24", 440, 2, 1, frame(420), win, loss); got != (PhaseReview{}) || r.last.Comparison.Current.Band != -2 {
		t.Fatal("foreign stale segment exposed or reset current comparison")
	}
}
