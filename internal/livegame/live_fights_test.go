package livegame

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestLiveCorePromotionAndRevisionBeforeSeal(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r, _, g := bindingFixture(t)
		r.history = timeline{}
		r.connection, r.game, r.queue = 3, 42, 420
		r.emit = func(string, any) {}
		raw := readTen(t, tenRows(true))
		live := normalize(raw, g.QueueID, nil)
		now := time.Now()
		for sec := 0; sec <= 166; sec++ {
			*raw.Game.Time = float64(sec)
			live.GameTime = sec
			if sec == 14 || sec == 134 {
				addConversion(&raw, sec, sec*10, 1, 1)
			}
			r.recordLocked(raw, live, now)
			if sec < 166 && r.contributions.ledger.core != 0 {
				t.Fatalf("promoted before fight separation at %d", sec)
			}
		}
		f := r.Snapshot().Focus
		if f == nil || f.Push != (PushWindow{Start: 14, End: 140}) || f.Allies == "" || f.Allies != r.quick.Focus[0] || r.ReviewSummary(3, 42) == nil || r.contributions.anchor != 120 {
			t.Fatalf("missing live evidence before next seal: %+v", f)
		}
		raw.kills[0].at++
		r.recordLocked(raw, live, now)
		if r.ReviewSummary(3, 42) != nil || r.quick.Focus[0] != "" || r.contributions.ledger.core != 0 {
			t.Fatal("same-second correction did not withdraw review and live surfaces")
		}
	})
}

func TestLiveFightIndependentOfSealAndPersonalExposure(t *testing.T) {
	for _, offset := range []int{0, 30, 60, 90} {
		raw := readTen(t, tenRows(true))
		for i := range raw.roster {
			raw.roster[i].self = i == 0
		}
		var a ParticipationAudit
		now := time.Now()
		for sec := offset; sec <= 300; sec++ {
			if sec == 105 || sec == 165 {
				addConversion(&raw, sec, sec*10, 32, 3)
			}
			a.Observe(AuditSample{seats: raw.roster, kills: raw.kills, pushes: raw.pushes, validFeed: true}, float64(sec), "16.24", now)
			if sec == 197 && a.windows.ledger.core != 96 {
				t.Fatalf("offset %d missed early enemy promotion: %b", offset, a.windows.ledger.core)
			}
		}
		if a.windows.ledger.core != 96 || len(a.windows.ledger.wins[5]) != 2 {
			t.Fatalf("offset %d repeated or lost a conversion", offset)
		}
		if offset == 0 && a.windows.exposure.champion == 0 {
			t.Fatal("shared kill disappeared from exposure")
		}
		a.Interrupt()
		sample := AuditSample{seats: raw.roster, kills: raw.kills, pushes: raw.pushes, validFeed: true}
		a.Observe(sample, 310, "16.24", now)
		if a.windows.rotation.visible != 96 || a.windows.previous.Samples != 0 {
			t.Fatal("resume must keep only verified ledger, not bridge statistics")
		}
		a.Interrupt()
		a.Observe(sample, 10, "16.24", now)
		if a.windows.ledger.core != 0 {
			t.Fatal("clock rollback retained stale ledger")
		}
	}
}
