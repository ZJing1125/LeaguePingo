package livegame

import (
	"testing"
	"time"
)

func TestQuickHoldCorrectionsAndRepress(t *testing.T) {
	r, current, raw, live := preparedFixture(t)
	p, ok := r.PreparedFor(current)
	first, shown := r.QuickWhileHeld(current, true)
	if !ok || !shown || first.Facts != p.Quick || first.ExpiresAt != p.ExpiresAt || !first.Facts.Recent.TeamKills.Known {
		t.Fatal("press must copy the complete prepared frame")
	}
	// Evidence disappears and recovers between two reads of the held key.
	kills := raw.roster[6].scores.Kills
	raw.roster[6].scores.Kills = 0
	r.recordLocked(raw, live, time.Now())
	raw.roster[6].scores.Kills = kills
	r.recordLocked(raw, live, time.Now())
	want := first
	want.Facts.Recent.TeamKills = TeamPair{}
	want.Facts.KillGap = ""
	if got, ok := r.QuickWhileHeld(current, true); !ok || got != want {
		t.Fatal("withdrawal lost or unrelated facts erased")
	}
	raw.roster[1].level++
	r.recordLocked(raw, live, time.Now())
	want.Facts.Recent.LevelsGained = TeamPair{}
	want.Facts.LevelGap = ""
	if got, ok := r.QuickWhileHeld(current, true); !ok || got != want {
		t.Fatal("correction changed text or added content")
	}
	if got, ok := r.QuickWhileHeld(current, false); ok || got != (HeldQuick{}) {
		t.Fatal("release retained frame")
	}
	latest, _ := r.PreparedFor(current)
	if got, ok := r.QuickWhileHeld(current, true); !ok || got.Facts != latest.Quick || got.Facts.Recent.LevelsGained.Allies != 1 {
		t.Fatal("next press missing corrected data")
	}
}

func TestQuickHoldEmptyPressAndScope(t *testing.T) {
	r, current, _, _ := preparedFixture(t)
	wrong := current
	wrong.GameID++
	if _, ok := r.QuickWhileHeld(wrong, true); ok {
		t.Fatal("wrong match")
	}
	if _, ok := r.QuickWhileHeld(current, true); ok {
		t.Fatal("filled empty press")
	}
	r.QuickWhileHeld(current, false)
	if _, ok := r.QuickWhileHeld(current, true); !ok {
		t.Fatal("repress")
	}
	r.reader = &feedReader{make(chan Raw)}
	r.Observe(wrong)
	if !r.hold.down || r.hold.frame != (HeldQuick{}) {
		t.Fatal("match change released key or retained content")
	}
	r.QuickWhileHeld(wrong, false)
	if r.hold != (quickHold{}) {
		t.Fatal("release")
	}
}

func TestQuickHoldRollingClockAndDeadline(t *testing.T) {
	r, current, raw, live := preparedFixture(t)
	first, ok := r.QuickWhileHeld(current, true)
	if !ok {
		t.Fatal("not ready")
	}
	live.GameTime++
	raw.roster[1].level++
	r.recordLocked(raw, live, time.Now())
	if got, ok := r.QuickWhileHeld(current, true); !ok || got != first {
		t.Fatal("rolling window changed frozen interval")
	}
	r.hold.withdraw(first.ExpiresAt, r.quick)
	if _, ok := r.QuickWhileHeld(current, true); ok {
		t.Fatal("fresh evidence extended first deadline")
	}
}

func TestQuickHoldPersonalAndBuild(t *testing.T) {
	now := time.Now()
	q := QuickFacts{
		Recent:      QuickWindow{End: 401, Self: QuickActivity{Known: true, Takedowns: 2, ParticipationKnown: true, Participation: 0.5}},
		Previous:    QuickWindow{End: 281, Self: QuickActivity{Known: true}},
		HasPrevious: true, SelfChangeKnown: true,
		Build: QuickBuild{ItemID: 3006, Gold: 100, GoldKnown: true, Gap: 200, ExpiresAt: now.Add(time.Second)},
	}
	h := quickHold{true, HeldQuick{Facts: q, ExpiresAt: now.Add(3 * time.Second)}}
	next := q
	next.Build.Gold++
	next.Recent.Self.Participation = 0.4
	h.withdraw(now, next)
	kept := h.frame.Facts
	if kept.Build.GoldKnown || kept.Build.Gap != 0 || kept.Build.ItemID != 3006 ||
		kept.Recent.Self.ParticipationKnown || !kept.Recent.Self.Known || !kept.SelfChangeKnown {
		t.Fatal("dependent facts")
	}
	h.withdraw(now, q)
	if h.frame.Facts != kept {
		t.Fatal("restored a withdrawn field")
	}
	next.Recent.Self.Deaths++
	h.withdraw(q.Build.ExpiresAt, next)
	if h.frame.Facts.Build != (QuickBuild{}) || h.frame.Facts.Recent.Self.Known || h.frame.Facts.SelfChangeKnown || h.frame.Facts.Previous != q.Previous {
		t.Fatal("stale dependencies")
	}
}

func TestQuickHoldWarmupAndLoss(t *testing.T) {
	r, current, raw, live := preparedFixture(t)
	history := r.history
	r.recordLocked(Raw{}, Snapshot{Status: "unavailable"}, time.Now())
	if _, ok := r.QuickWhileHeld(current, true); ok {
		t.Fatal("initial unavailable press")
	}
	for i := 0; i < 2; i++ {
		r.history = history
		r.prepared = Summary{}
		raw.roster[1].level++
		r.recordLocked(raw, live, time.Now())
		if _, ok := r.PreparedFor(current); !ok {
			t.Fatal("recovery fixture")
		}
		if _, ok := r.QuickWhileHeld(current, true); ok {
			t.Fatal("recovery filled held frame")
		}
		r.QuickWhileHeld(current, false)
		if _, ok := r.QuickWhileHeld(current, true); !ok {
			t.Fatal("repress after recovery")
		}
		r.recordLocked(Raw{}, Snapshot{Status: "unavailable"}, time.Now())
	}
}

func BenchmarkQuickHoldPressRelease(b *testing.B) {
	r, current, _, _ := preparedFixture(b)
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := r.QuickWhileHeld(current, true); !ok {
			b.Fatal("no first frame")
		}
		r.QuickWhileHeld(current, false)
	}
}
