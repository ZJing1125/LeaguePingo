package livegame

import (
	"context"
	"math"
	"testing"
	"time"

	"leaguepingo/internal/core"
)

func summaryFixture(t testing.TB, h timeline) (*Runner, core.Snapshot) {
	t.Helper()
	s, _ := guideFixture()
	r := NewRunner(context.Background(), nil, nil)
	t.Cleanup(r.Close)
	r.owner, r.queue, r.gamePatch, r.champion = owner(s), s.QueueID, fixturePatch, "Ahri"
	r.history = h
	return r, s
}

func checkTotal(t *testing.T, total TeamTotal, coverage, want int) {
	t.Helper()
	got, ok := total.Value()
	if total.Coverage != coverage || ok != (coverage == 5) || got != want {
		t.Fatalf("got %d seats, value %d known=%t; want %d seats, value %d", total.Coverage, got, ok, coverage, want)
	}
}

func TestSummaryAdjacent(t *testing.T) {
	h := measuredHistory(t, func(i int, p *roster) {
		switch i {
		case 280, 320, 375:
			p[0].scores.Kills++
			p[5].scores.Deaths++
			for j := range p {
				if p[j].self {
					p[j].scores.Assists++
				}
			}
		case 330, 380:
			p[1].scores.Kills++
			p[6].scores.Deaths++
		case 340:
			p[5].scores.Kills++
			p[5].level++
			for j := range p {
				if p[j].self {
					p[j].scores.Deaths++
					p[j].level++
				}
			}
		}
	})
	r, s := summaryFixture(t, h)
	a, ok := r.SummaryFor(s, 120)
	if !ok || a.Mode != "rift" || !a.HasPrevious || !a.SelfChangeKnown || a.SelfChange != (RateChange{.5, .5}) {
		t.Fatal("missing comparison")
	}
	old, cur := a.Previous, a.Recent
	if old.Start != 160 || old.End != 280 || cur.Start != 280 || cur.End != 400 || cur.Samples != 121 {
		t.Fatal("wrong window")
	}
	if old.Self.Participation != 1 || cur.Self.Participation != .5 || !cur.Self.ParticipationKnown || cur.Self.Takedowns != 2 || !cur.Self.Self {
		t.Fatal("wrong self")
	}
	checkTotal(t, old.Allies.Kills, 5, 1)
	checkTotal(t, cur.Allies.Kills, 5, 4)
	checkTotal(t, cur.Opponents.Kills, 5, 1)
	checkTotal(t, cur.Allies.EndLevels, 5, 51)
	checkTotal(t, cur.Opponents.LevelsGained, 5, 1)
	single, ok := r.SummaryFor(s, 300)
	if !ok || single.HasPrevious || single.SelfChangeKnown || single.Previous != (WindowSummary{}) {
		t.Fatal("invented trend")
	}
}

func TestSummaryIndependentCoverage(t *testing.T) {
	for _, missing := range []string{"kills", "assists", "self", "none"} {
		t.Run(missing, func(t *testing.T) {
			h := measuredHistory(t, func(i int, p *roster) {
				if i == 330 {
					p[1].scores.Kills++
					p[6].scores.Deaths++
				}
				if i != 350 {
					return
				}
				p[5].level = 0
				p[2].gearKnown = false
				switch missing {
				case "kills":
					p[0].scores.Kills = 0
				case "assists":
					p[0].scores.Assists = 0
				case "self":
					for j := range p {
						if p[j].self {
							p[j].scores.Deaths = 0
						}
					}
				}
			})
			r, s := summaryFixture(t, h)
			a, ok := r.SummaryFor(s, 120)
			if !ok {
				t.Fatal("lost entire snapshot")
			}
			w := a.Recent
			if missing == "kills" {
				checkTotal(t, w.Allies.Kills, 4, 0)
			} else {
				checkTotal(t, w.Allies.Kills, 5, 1)
			}
			if w.Self.ParticipationKnown != (missing != "kills" && missing != "self") || a.SelfChangeKnown != (missing != "self") {
				t.Fatal("wrong personal availability")
			}
			checkTotal(t, w.Opponents.Kills, 5, 0)
			checkTotal(t, w.Opponents.LevelsGained, 4, 0)
			checkTotal(t, w.Opponents.EndLevels, 4, 0)
			checkTotal(t, w.Allies.EndLevels, 5, 50)
			if w.Allies.Gear[2].Known || !w.Opponents.Gear[2].Known {
				t.Fatal("equipment coverage")
			}
		})
	}
}

func TestSummaryUnequalHexWindows(t *testing.T) {
	raw := readTen(t, tenRows(false))
	var h timeline
	now := time.Now()
	for _, sec := range []int{0, 2, 5, 7, 10, 12, 15} {
		if sec == 2 || sec == 12 {
			for j := range raw.roster {
				if raw.roster[j].self {
					raw.roster[j].scores.Kills++
				}
			}
			raw.roster[5].scores.Deaths++
		}
		if sec == 12 {
			raw.roster[0].gear = [7]int32{1058, 1058}
			raw.roster[5].gear = [7]int32{1001}
		}
		*raw.Game.Time = float64(sec)
		raw.Game.MapNumber, raw.Game.Mode = 12, "ARAM"
		h.observe(raw, normalize(raw, 2400, nil), "Ahri", fixturePatch, now.Add(time.Duration(sec-15)*time.Second))
	}
	r, s := summaryFixture(t, h)
	s.QueueID, r.queue = 2400, 2400
	a, ok := r.SummaryFor(s, 6)
	if !ok || a.Mode != "hextech_aram" || a.Recent.Start != 7 || a.Previous.Start != 0 || !a.SelfChangeKnown || math.Abs(a.SelfChange.TakedownsPerMinute-(60.0/8-60.0/7)) > 1e-9 {
		t.Fatal("mode or duration")
	}
	ally, enemy := a.Recent.Allies.Gear[0], a.Recent.Opponents.Gear[0]
	if !ally.Known || ally.Added != [7]int32{1058, 1058} || ally.Removed != [7]int32{0, 1001} || !enemy.Known || enemy.Added != [7]int32{} || enemy.Removed != [7]int32{} {
		t.Fatal("physical slot changes")
	}
	a.Recent.Allies.Gear[0].Added[0] = 0
	again, _ := r.SummaryFor(s, 6)
	if again.Recent.Allies.Gear[0] != ally {
		t.Fatal("snapshot not isolated")
	}
}

func TestSummaryAvailability(t *testing.T) {
	h := measuredHistory(t, func(int, *roster) {})
	r, s := summaryFixture(t, h)
	a, ok := r.SummaryFor(s, 120)
	if !ok || a.Recent.Self.ParticipationKnown || !a.SelfChangeKnown {
		t.Fatal("zero kills vs unknown")
	}
	checkTotal(t, a.Recent.Allies.Kills, 5, 0)
	absent := func(next core.Snapshot) {
		t.Helper()
		if got, ok := r.SummaryFor(next, 120); ok || got != (Summary{}) {
			t.Fatal("stale result")
		}
	}
	for _, change := range []func(*core.Snapshot){
		func(v *core.Snapshot) { v.GameID++ }, func(v *core.Snapshot) { v.ConnectionID++ },
		func(v *core.Snapshot) { v.QueueID = 2400 }, func(v *core.Snapshot) { v.Connected = false },
		func(v *core.Snapshot) { v.Phase = "Lobby" }, func(v *core.Snapshot) { v.GameVersion = "99.99.1" },
		func(v *core.Snapshot) { v.SelfKey = "other" }, func(v *core.Snapshot) { v.Participants = nil },
	} {
		next := s
		change(&next)
		absent(next)
	}
	r.history.last = r.history.last.Add(-4 * time.Second)
	absent(s)
	r.history = h
	r.history.observe(Raw{}, Snapshot{Status: "unavailable"}, "Ahri", fixturePatch, time.Now())
	absent(s)
	r.history = h
	r.Close()
	absent(s)
}

func TestSummaryOtherSideAndFieldRecovery(t *testing.T) {
	// The same champion is present on both teams. Only the chaos copy is self.
	h := measuredHistory(t, func(i int, p *roster) {
		for j := range p {
			p[j].self = p[j].champion == 103 && p[j].team == 2
		}
		switch i {
		case 200:
			p[0].level = 0
			p[6].scores.Kills = 0
		case 201:
			p[0].level = 11
			p[6].scores.Kills = 7
		case 350:
			p[6].scores.Kills++
			p[0].scores.Deaths++
			for j := range p {
				if p[j].self {
					p[j].scores.Assists++
				}
			}
		}
	})
	r, s := summaryFixture(t, h)
	a, ok := r.SummaryFor(s, 120)
	if !ok || !a.HasPrevious || a.Previous.Self.ParticipationKnown ||
		!a.Recent.Self.ParticipationKnown || a.Recent.Self.Participation != 1 {
		t.Fatal("mirrored champion or interval recovery")
	}
	checkTotal(t, a.Previous.Allies.Kills, 4, 0)
	checkTotal(t, a.Recent.Allies.Kills, 5, 1)
	checkTotal(t, a.Recent.Opponents.Kills, 5, 0)
	checkTotal(t, a.Previous.Opponents.LevelsGained, 4, 0)
	checkTotal(t, a.Previous.Opponents.EndLevels, 5, 50)
	checkTotal(t, a.Recent.Opponents.LevelsGained, 5, 0)
}

func BenchmarkSummaryFor(b *testing.B) {
	r, s := summaryFixture(b, measuredHistory(b, func(int, *roster) {}))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if i%1024 == 0 {
			r.history.last = time.Now() // Keep long benchmark runs within the freshness gate.
		}
		if _, ok := r.SummaryFor(s, 120); !ok {
			b.Fatal("expired sample")
		}
	}
}
