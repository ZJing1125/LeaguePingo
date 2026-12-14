package livegame

import (
	"testing"
	"time"
)

func TestQuickFactsCoverage(t *testing.T) {
	// A partial sum must not leak either side of a comparison. A complete
	// zero, on the other hand, is a valid value.
	for left := 0; left <= 5; left++ {
		for right := 0; right <= 5; right++ {
			w := WindowSummary{Start: 100, End: 220}
			for i := 0; i < 5; i++ {
				w.Allies.Kills.add(1, i < left)
				w.Opponents.Kills.add(0, i < right)
				w.Allies.LevelsGained.add(0, true)
				w.Opponents.LevelsGained.add(1, true)
			}
			got := quickWindow(&w)
			want := TeamPair{}
			if left == 5 && right == 5 {
				want = TeamPair{Allies: 5, Known: true}
			}
			if got.TeamKills != want || got.LevelsGained != (TeamPair{Opponents: 5, Known: true}) {
				t.Fatalf("incorrect comparison with coverage %d/%d", left, right)
			}
		}
	}
}

func TestQuickFactsCorrections(t *testing.T) {
	r, s, raw, live := preparedFixture(t)
	read := func() QuickFacts {
		t.Helper()
		p, ok := r.PreparedFor(s)
		if !ok || p.Quick.Recent.End != live.GameTime {
			t.Fatal("missing same-frame facts")
		}
		return p.Quick
	}
	empty := read()
	if !empty.HasPrevious || !empty.SelfChangeKnown || !empty.Recent.Self.Known ||
		empty.Recent.Self.ParticipationKnown || empty.Recent.TeamKills != (TeamPair{Known: true}) {
		t.Fatal("zero activity should not imply zero participation share")
	}
	self := -1
	for j, p := range raw.roster {
		if p.self {
			self = j
		}
	}
	raw.roster[self].scores.Assists++
	raw.roster[0].scores.Kills++
	raw.roster[5].scores.Deaths++
	r.recordLocked(raw, live, time.Now())
	good := read()
	if good.Recent.Self != (QuickActivity{Known: true, Takedowns: 1, ParticipationKnown: true, Participation: 1}) ||
		good.SelfChange.TakedownsPerMinute != .5 || good.Recent.TeamKills != (TeamPair{Allies: 1, Known: true}) {
		t.Fatal("missing personal activity or comparison")
	}
	raw.roster[6].scores.Kills = 0
	r.recordLocked(raw, live, time.Now())
	partial := read()
	if partial.Recent.TeamKills != (TeamPair{}) || partial.Recent.Self != good.Recent.Self {
		t.Fatal("opponent gap should only withdraw kill comparison")
	}
	raw.roster[0].scores.Kills = 0
	r.recordLocked(raw, live, time.Now())
	partial = read()
	if partial.Recent.Self != (QuickActivity{Known: true, Takedowns: 1}) || !partial.SelfChangeKnown {
		t.Fatal("lost independent activity or retained stale fraction")
	}
	raw.roster[self].scores.Deaths = 0
	raw.roster[7].level = 0
	r.recordLocked(raw, live, time.Now())
	partial = read()
	if partial.Recent.Self != (QuickActivity{}) || partial.SelfChangeKnown || partial.SelfChange != (RateChange{}) ||
		partial.Recent.LevelsGained != (TeamPair{}) || partial.Previous != good.Previous {
		t.Fatal("stale facts or lost previous observation")
	}
	r.recordLocked(Raw{}, Snapshot{Status: "unavailable"}, time.Now())
	if r.quick != (QuickFacts{}) {
		t.Fatal("retained facts after loss")
	}
	assertNoPair(t, r, s)
}

func TestQuickFactsOneWindowAndIsolation(t *testing.T) {
	r, s, raw, live := preparedFixture(t)
	m, ok := r.SummaryFor(s, 300)
	if !ok {
		t.Fatal("missing single window")
	}
	one := m.quickFacts()
	if one.HasPrevious || one.Previous != (QuickWindow{}) || one.SelfChangeKnown || !one.Recent.Self.Known ||
		one.Recent.End-one.Recent.Start != 300 {
		t.Fatal("invented history")
	}
	before, _ := r.PreparedFor(s)
	raw.roster[0].gear = [7]int32{1058}
	raw.roster[0].scores.CreepScore += 10
	r.recordLocked(raw, live, time.Now())
	after, ok := r.PreparedFor(s)
	if !ok || after.SummaryRevision <= before.SummaryRevision || after.Quick != before.Quick {
		t.Fatal("gear or CS changed first-frame observations")
	}
}
