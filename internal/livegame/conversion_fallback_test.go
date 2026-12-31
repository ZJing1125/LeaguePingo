package livegame

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestConversionFallbackAcrossLiveHeldAndReview(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r, _, g := bindingFixture(t)
		r.history = timeline{}
		r.connection, r.game, r.queue = 3, 42, 420
		r.emit = func(string, any) {}
		raw := readTen(t, tenRows(true))
		live := normalize(raw, g.QueueID, nil)
		for sec := 0; sec <= 180; sec++ {
			*raw.Game.Time, live.GameTime = float64(sec), sec
			switch sec {
			case 14, 134:
				addConversion(&raw, sec, sec*10, 1, 1)
				raw.pushes[len(raw.pushes)-1].kind = "TurretKilled"
			case 175:
				// This dragon arrives after the second win is already visible.
				raw.objectives = []conversionEvent{{kind: "DragonKill", at: 175, id: 4000, participants: 1}}
			}
			r.recordLocked(raw, live, time.Now())
		}
		r.hold = quickHold{down: true, frame: r.captureQuick(r.quick, time.Now().Add(observationLifetime))}
		check := func(structures, objectives, end int) {
			t.Helper()
			f := r.Snapshot().Focus
			if f == nil || f.Allies == "" || f.Allies != r.quick.Focus[0] || f.Push.End != end ||
				f.Push.Routes[0].Structures != structures || f.Push.Routes[0].Objectives != objectives ||
				r.ReviewStore().Load(3, 42) == nil || len(r.contributions.ledger.wins[0]) != 2 {
				t.Fatalf("inconsistent live or review evidence: %+v", f)
			}
		}
		check(2, 0, 140)
		if got := r.ReviewStore().Load(3, 42).Nodes; len(got) != 1 || got[0].Route != "turret" || got[0].Second < 140 {
			t.Fatal(got)
		}
		raw.pushes = raw.pushes[:1]
		r.recordLocked(raw, live, time.Now())
		check(1, 1, 175)
		if got := r.ReviewStore().Load(3, 42).Nodes; len(got) != 1 || got[0].Route != "both" || got[0].Second < 175 {
			t.Fatal(got)
		}
		if r.hold.frame.Facts.PushEnd != 140 {
			t.Fatal("held time range was replaced")
		}
		raw.objectives = nil
		r.recordLocked(raw, live, time.Now())
		if r.contributions.ledger.core != 0 || r.quick.Focus[0] != "" || r.hold.frame.Facts.Focus[0] == "" ||
			r.ReviewStore().Load(3, 42) != nil {
			t.Fatal("last proof withdrawn but promotion or review survived")
		}
	})
}

func TestAlternateTargetsCannotReassignOrDuplicateCredit(t *testing.T) {
	for _, tc := range []struct {
		name   string
		kind   string
		at     float64
		mask   uint16
		remain bool
	}{
		{"verified", "BaronKill", 75, 1, true},
		{"other seat", "BaronKill", 75, 2, false},
		{"minor", "HordeKill", 45, 1, false},
		{"late", "DragonKill", 75.1, 1, false},
		{"revised", "DragonKill", 55, 1, false},
		{"intervening", "DragonKill", 55, 1, false},
		{"removed first", "DragonKill", 55, 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var l coreLedger
			raw := readTen(t, tenRows(true))
			addConversion(&raw, 14, 10, 1, 1)
			raw.pushes[0].kind = "InhibKilled"
			raw.objectives = []conversionEvent{{kind: tc.kind, at: tc.at, id: 20, participants: tc.mask}}
			l.creditFight(raw, raw.kills, 0, 76, 0)
			if len(l.wins[0]) != 1 || l.core != 0 {
				t.Fatal("one fight must never promote")
			}
			switch tc.name {
			case "revised":
				raw.kills[0].at++
			case "intervening":
				raw.kills = append(raw.kills, killRecord{at: 49, id: 100})
			case "removed first":
				raw.objectives = nil
				l.revalidate(indexEvidence(raw))
				raw.objectives = []conversionEvent{{kind: tc.kind, at: tc.at, id: 20, participants: tc.mask}}
			}
			raw.pushes = nil
			l.revalidate(indexEvidence(raw))
			if (len(l.wins[0]) == 1) != tc.remain || l.core != 0 {
				t.Fatal("incorrect credit after revision")
			}
		})
	}
}
