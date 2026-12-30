package livegame

import (
	"testing"
	"time"
)

func TestLiveSituationLeadReversalAndSplitAxes(t *testing.T) {
	// Typical: strong lead across development, combat and both types of map events (Scaling stays unverified).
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
	if s1.Phase != "mid" || s1.State != "strongLead" || s1.Trend != "" || s1.Strengths != "development,combat,objectives" || s1.Shortfalls != "" {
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
	if s2.Phase != "mid" || s2.State != "strongDeficit" || s2.Trend != "worsening" || !s2.Reversal || s2.Shortfalls != "development,combat,objectives" {
		t.Fatalf("expected worsening reversal on flip: %+v", s2)
	}

	// A turret and dragon traded on opposite sides cancel on the map axis.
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
	if s3.Strengths != "development" || s3.Shortfalls != "combat" {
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
	// Crosses early (720s) -> mid (840s) with identical evidence.
	w1, _ := buildSituationWindow(2, 600, 720, ev)
	w2, p2 := buildSituationWindow(2, 720, 840, ev)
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

func TestRankedPowerWindows(t *testing.T) {
	early := [5]int{58, 64, 80, 119, 89}
	late := [5]int{10, 11, 38, 222, 40}
	assess := func(a, b [5]int, queue, minute, kills, levels int) (SituationWindow, SituationSummary) {
		var live roster
		for i := range a {
			live[i] = seat{team: 1, champion: a[i], self: i == 0}
			live[i+5] = seat{team: 2, champion: b[i]}
		}
		ev := RankedEvidence{Kills: GapFact{Known: true, End: kills}, Levels: GapFact{Known: true, End: levels}}
		ev.balance.complete = true
		end := minute * 60
		w, phase := buildSituationWindow(1, end-120, end, ev)
		r := Runner{queue: queue, gamePatch: "16.25"}
		r.contextualize(&w, ev, &live)
		return w, summarizeSituation(SituationWindow{}, w, phase)
	}
	for _, tc := range []struct {
		minute, power, remaining int
		hint                     string
	}{{8, 1, -17, "accelerate"}, {18, 0, -10, "accelerate"}, {28, -1, 0, ""}} {
		w, s := assess(early, late, 420, tc.minute, 4, 2)
		if w.Evidence.Scaling.Value != tc.power || w.remaining != tc.remaining || s.Growth != tc.hint {
			t.Errorf("%dm %+v %d %+v", tc.minute, w.Evidence.Scaling, w.remaining, s)
		}
	}
	_, behind := assess(late, early, 440, 8, -3, -2)
	if behind.Growth != "scale" {
		t.Fatal(behind)
	}
	unknown := [5]int{9999, 8888, 0, 64, 89}
	one := [5]int{12, 20, 25, 32, 10}
	flat := [5]int{33, 48, 54, 63, 72}
	for _, tc := range []struct {
		a, b                 [5]int
		queue, kills, levels int
	}{
		{late, early, 420, 4, 2}, {early, early, 440, 4, 2}, {unknown, late, 420, 4, 2}, {early, late, 480, 4, 2},
		{flat, one, 420, 4, 2}, {early, late, 420, 0, 4}, {late, early, 420, -8, -5}, {early, late, 420, 0, 0},
	} {
		if _, s := assess(tc.a, tc.b, tc.queue, 8, tc.kills, tc.levels); s.Growth != "" {
			t.Errorf("unexpected advice %+v: %+v", tc, s)
		}
	}
}

func TestGrowthNeedsMoreThanLevelsAndIsFrozenInQuick(t *testing.T) {
	w := SituationWindow{remaining: -4}
	w.Evidence.Development = Contrast{Known: true, Value: 1}
	w.Evidence.Combat = Contrast{Known: true}
	if growthAdvice(w, "lead") != "" {
		t.Fatal("level-only lead")
	}
	w.itemTempo = 2
	s := SituationSummary{Growth: growthAdvice(w, "lead"), State: "lead"}
	held := HeldQuick{ExpiresAt: time.Now().Add(time.Second), Facts: QuickFacts{Situation: s.quickStatus(), Growth: s.Growth}}
	packet := held.packet(1)
	if s.Growth != "accelerate" || packet.Rows["growth"] != s.Growth {
		t.Fatal("desktop and held quick disagree", s)
	}
	w.remaining = 0
	if growthAdvice(w, "lead") != "" || held.packet(1).Rows["growth"] != "accelerate" {
		t.Fatal("outlook changed a held frame")
	}
}
