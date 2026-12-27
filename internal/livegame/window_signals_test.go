package livegame

import "testing"

func TestProgressSignalsRequireVersionAndCoverage(t *testing.T) {
	r := Runner{queue: 420, gamePatch: patch(bundledItems.Version)}
	r.quick.Recent = QuickWindow{Start: 120, End: 240}
	w := &r.prepared.Recent
	w.Start, w.End, w.Samples = 120, 240, 121
	for i := 0; i < 5; i++ {
		w.Allies.Gear[i] = GearObservation{ChampionID: i + 1, Known: true}
		w.Opponents.Gear[i] = GearObservation{ChampionID: i + 11, Known: true}
		w.Allies.members[i].known = true
		w.Opponents.members[i].known = true
	}
	w.Allies.members[0].deaths = 2
	w.Allies.Gear[0].Added[0] = 3089
	w.Allies.Gear[0].Removed[0] = 1058
	ev := RankedEvidence{Spread: TeamSpread{Known: true}}
	got := r.windowSignals(ev)
	if !got.GearKnown || got.AllyDelta != 1 || got.EnemyDelta != 0 || got.AllyRisk != 1 {
		t.Fatalf("completed item or risk missing: %+v", got)
	}
	r.gamePatch = "99.9"
	if got := r.windowSignals(ev); got.GearKnown || got.AllyRisk != 1 {
		t.Fatal("patch mismatch leaked gear or hid independent observation")
	}
	r.gamePatch = patch(bundledItems.Version)
	w.Opponents.Gear[2].Known = false
	w.Allies.members[1].deaths = 2
	if got := r.windowSignals(ev); got != (windowSignals{}) {
		t.Fatal("incomplete gear or tied deaths created a leader", got)
	}
	w.Allies.members[1].deaths = 0
	w.Allies.members[0].takedowns = 1
	if isolatedRisk(&w.Allies) != 0 {
		t.Fatal("participant labelled inactive")
	}
	w.Allies.members[0].takedowns = 0
	if got := r.windowSignals(RankedEvidence{}); got.AllyRisk != 0 {
		t.Fatal("incomplete participation trusted")
	}
}

func TestCoreThreatAndContextualPurchase(t *testing.T) {
	if !confirmedCoreThreat(238, 120, 360, "push:238b,103") ||
		confirmedCoreThreat(238, 120, 360, "push:238e,103") ||
		confirmedCoreThreat(238, 120, 120, "push:238") ||
		confirmedCoreThreat(238, 120, 360, "push:103") {
		t.Fatal("threat must have independent personal and team evidence")
	}
	a := BuildAlternative{ID: 1, Name: "A", Defensive: true, ReusesHeldComponent: true, Armor: true, TotalGold: 3000, OwnedCredit: 1200, Remaining: 1800}
	b := a
	b.ID, b.TotalGold, b.OwnedCredit, b.Remaining = 2, 2400, 1000, 1400
	for _, tc := range []struct {
		urgent bool
		gold   int
		want   int
	}{{false, 1400, 1}, {true, 1400, 2}, {true, -1, 1}, {true, 1800, 1}} {
		got, ok := selectSituationalAlt([]BuildAlternative{a, b}, "physical", tc.urgent, tc.gold)
		if !ok || got.ID != tc.want {
			t.Fatal(tc, got)
		}
	}
	q := QuickBuild{AltItemID: 1, AltReason: "repeat", AltPhase: "late"}
	other := q
	other.AltPhase = "mid"
	if q.sameAlt(other) {
		t.Fatal("old phase survived")
	}
	other = q
	other.AltReason = "coreDeaths"
	if q.sameAlt(other) {
		t.Fatal("old reason survived")
	}
}

func TestRecoveryNeedsRealParticipation(t *testing.T) {
	q := QuickFacts{SelfChangeKnown: true, Recent: QuickWindow{Self: QuickActivity{Known: true, ParticipationKnown: true, Takedowns: 2}}}
	q.SelfChange.DeathsPerMinute = -1
	if personalFeedback(&q, &Summary{}, "", 0, RankedEvidence{}) != "steady" {
		t.Fatal("missed recovery")
	}
	q.Recent.Self.Takedowns = 0
	if personalFeedback(&q, &Summary{}, "", 0, RankedEvidence{}) != "" {
		t.Fatal("sitting out is not recovery")
	}
}
