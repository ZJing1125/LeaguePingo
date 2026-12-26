package livegame

import "testing"

func TestLiveSituationLeadReversalAndSplitAxes(t *testing.T) {
	// Typical: strong lead across all 4 observable axes (Scaling stays unverified).
	leadEv := RankedEvidence{
		Levels:        GapFact{Known: true, End: 5},
		Kills:         GapFact{Known: true, End: 7},
		Resource:      "DragonKill",
		ResourceSide:  "allies",
		Structure:     "TurretKilled",
		StructureSide: "allies",
	}
	w1, p1 := buildSituationWindow(1, 720, 840, leadEv)
	s1 := summarizeSituation(SituationWindow{}, w1, p1)
	if s1.Phase != "early" || s1.State != "strongLead" || s1.Trend != "" || s1.Strengths != "development,combat,objectives,structure" || s1.Shortfalls != "" {
		t.Fatalf("unexpected strong lead summary: %+v", s1)
	}

	// Contrast: adjacent window flips to deficit -> worsening + reversal candidate.
	flipEv := RankedEvidence{
		Levels:        GapFact{Known: true, End: -3},
		Kills:         GapFact{Known: true, End: -6},
		Resource:      "BaronKill",
		ResourceSide:  "opponents",
		Structure:     "InhibKilled",
		StructureSide: "opponents",
	}
	w2, p2 := buildSituationWindow(1, 840, 960, flipEv)
	s2 := summarizeSituation(w1, w2, p2)
	if s2.Phase != "mid" || s2.State != "strongDeficit" || s2.Trend != "worsening" || !s2.Reversal || s2.Shortfalls != "development,combat,objectives,structure" {
		t.Fatalf("expected worsening reversal on flip: %+v", s2)
	}

	// Contrast: split axes (leading development & structure, behind combat & objectives).
	splitEv := RankedEvidence{
		Levels:        GapFact{Known: true, End: 4},
		Kills:         GapFact{Known: true, End: -6},
		Resource:      "DragonKill",
		ResourceSide:  "opponents",
		Structure:     "TurretKilled",
		StructureSide: "self",
	}
	w3, p3 := buildSituationWindow(1, 960, 1080, splitEv)
	s3 := summarizeSituation(SituationWindow{}, w3, p3)
	if s3.Strengths != "development,structure" || s3.Shortfalls != "combat,objectives" {
		t.Fatalf("expected split strengths/shortfalls: %+v", s3)
	}
}

func TestLiveSituationPhaseShiftAloneNeverInventsTrend(t *testing.T) {
	ev := RankedEvidence{
		Levels:        GapFact{Known: true, End: 2},
		Kills:         GapFact{Known: true, End: 3},
		Resource:      "DragonKill",
		ResourceSide:  "allies",
		Structure:     "TurretKilled",
		StructureSide: "allies",
	}
	// Crosses early (840s) -> mid (960s) with identical evidence.
	w1, _ := buildSituationWindow(2, 720, 840, ev)
	w2, p2 := buildSituationWindow(2, 840, 960, ev)
	s := summarizeSituation(w1, w2, p2)
	if s.Phase != "mid" || s.Trend != "flat" || s.Reversal {
		t.Fatalf("phase weight change alone must report flat trend without reversal: %+v", s)
	}
}

func TestLiveSituationHonestUnknownAndDiscontinuityWithdrawal(t *testing.T) {
	// Counterexample: only slight level lead known, other 3 axes unknown -> state unknown, still lists development edge.
	sparse := RankedEvidence{Levels: GapFact{Known: true, End: 2}}
	w1, p1 := buildSituationWindow(3, 120, 240, sparse)
	s1 := summarizeSituation(SituationWindow{}, w1, p1)
	if s1.State != "unknown" || s1.Strengths != "development" || s1.Shortfalls != "" {
		t.Fatalf("sparse evidence must not fabricate overall lead: %+v", s1)
	}

	// Discontinuity: non-adjacent window or generation change must withhold trend.
	full := RankedEvidence{
		Levels:        GapFact{Known: true, End: 4},
		Kills:         GapFact{Known: true, End: 6},
		Resource:      "BaronKill",
		ResourceSide:  "allies",
		Structure:     "TurretKilled",
		StructureSide: "allies",
	}
	prev, _ := buildSituationWindow(3, 120, 240, full)
	cur, p2 := buildSituationWindow(4, 240, 360, full) // new generation
	s2 := summarizeSituation(prev, cur, p2)
	if s2.Trend != "" || s2.Reversal {
		t.Fatalf("generation discontinuity must withhold trend: %+v", s2)
	}
}

func TestRollingSituationUsesAdjacentHistory(t *testing.T) {
	var history situationHistory
	for end := 840; end <= 960; end++ {
		if end == 880 {
			continue
		}
		ev := RankedEvidence{Levels: GapFact{Known: true, End: 5}, Kills: GapFact{Known: true, End: 7}, Resource: "DragonKill", ResourceSide: "allies", Structure: "TurretKilled", StructureSide: "allies"}
		if end >= 900 {
			ev.Levels.End = -5
			ev.Kills.End = -7
			ev.ResourceSide = "opponents"
			ev.StructureSide = "opponents"
		}
		w, phase := buildSituationWindow(3, end-120, end, ev)
		got := history.observe(w, phase)
		if end == 960 && (got.Trend != "worsening" || !got.Reversal || history.observe(w, phase) != got) {
			t.Fatalf("lost rolling reversal %+v", got)
		}
		if end < 960 && got.Trend != "" {
			t.Fatal("overlapping windows compared")
		}
	}
	w, phase := buildSituationWindow(4, 841, 961, RankedEvidence{})
	if history.observe(w, phase).Trend != "" {
		t.Fatal("trend crossed generations")
	}
}
