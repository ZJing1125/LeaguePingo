package livegame

import "testing"

func TestPartialTrendsRequireStrictSeparationUnderBothPhases(t *testing.T) {
	for _, sign := range []int{-1, 1} {
		event := func(n int) RankedEvidence {
			side := "allies"
			if n < 0 {
				side = "opponents"
			}
			return RankedEvidence{
				Levels: GapFact{Known: true, End: 4 * n}, Kills: GapFact{Known: true, End: 6 * n},
				Resource: "BaronKill", ResourceSide: side,
			}
		}
		before, _ := buildSituationWindow(7, 720, 840, event(-sign))
		current, phase := buildSituationWindow(7, 840, 960, event(sign))
		got := summarizeSituation(before, current, phase)
		want := "strongLead:improving"
		if sign < 0 {
			want = "strongDeficit:worsening"
		}
		if got.quickStatus() != want || got.Reversal || current.Evidence.Scaling.Known {
			t.Fatalf("unsupported projection %+v", got)
		}
		// Buildings now contribute to the map axis. Replay every possible
		// building result on both sides, including a fully cancelling trade.
		for a := -2; a <= 2; a++ {
			for b := -2; b <= 2; b++ {
				x, y := before, current
				x.Evidence.Objectives.Value = max(-2, min(2, -2*sign+a))
				y.Evidence.Objectives.Value = max(-2, min(2, 2*sign+b))
				result := liveRiftScale.Compare(x, y)
				if !result.TrendKnown || result.Trend != sign {
					t.Fatal("completion contradicts projected direction")
				}
			}
		}
		before.partialMap = false
		if got := summarizeSituation(before, current, phase); got.Trend != "" {
			t.Fatal("changed coverage must withdraw the trend")
		}
	}
}

func TestTrendOverlapTouchAndUnverifiedScaling(t *testing.T) {
	// The unknown scaling axis spans 60 points from low to high.
	before := trialWindow(0, -1, 2, 2, 0, 2)
	now := trialWindow(120, 1, 2, 2, 0, 2)
	before.Evidence.Scaling, now.Evidence.Scaling = Contrast{}, Contrast{}
	for _, previous := range []int{-1, 0, 1} {
		before.Evidence.Development.Value = previous
		if got := liveRiftScale.Compare(before, now); got.TrendKnown || got.Current.Kind != ExactBand {
			t.Fatalf("touching, overlapping or identical ranges: %+v", got)
		}
	}
	before.Evidence.Development.Value = -2
	if got := liveRiftScale.Compare(before, now); !got.TrendKnown || got.Trend != 1 || got.ReversalCandidate {
		t.Fatal(got)
	}
	// Phase change alone leaves the old reference conclusive but the
	// new reference overlaps. Do not choose the more favorable result.
	now.Weights = Dimensions[int]{15, 35, 25, 15, 10}
	if got := liveRiftScale.Compare(before, now); got.TrendKnown || got.Current.Kind != ExactBand {
		t.Fatal(got)
	}
}

func TestPriorMapCorrectionWithdrawsTrend(t *testing.T) {
	var h situationHistory
	s := Summary{Mode: "rift", HasPrevious: true,
		Previous: WindowSummary{Start: 0, End: 120}, Recent: WindowSummary{Start: 120, End: 240}}
	r := Raw{mapSides: map[int]string{1: "opponents", 2: "allies"}}
	r.Events.Events = []Event{{1, "BaronKill", 120}, {2, "BaronKill", 240}}
	old, _ := buildSituationWindow(1, 0, 120, RankedEvidence{
		Resource: "BaronKill", ResourceSide: "opponents",
		Levels: GapFact{Known: true, End: -4}, Kills: GapFact{Known: true, End: -6},
	})
	h.observe(old, "early")
	check := func() SituationSummary {
		ev := h.evidenceFor(1, s, r)
		ev.Levels, ev.Kills = GapFact{Known: true, End: 4}, GapFact{Known: true, End: 6}
		return h.observe(buildSituationWindow(1, 120, 240, ev))
	}
	if got := check(); got.quickStatus() != "strongLead:improving" {
		t.Fatal(got)
	}
	r.Events.Events = append(r.Events.Events, Event{3, "DragonKill", 110})
	r.mapSides[3] = "allies"
	if got := check(); got.quickStatus() != "strongLead" || got.Reversal {
		t.Fatalf("old conflict leaked through rolling history: %+v", got)
	}
}
