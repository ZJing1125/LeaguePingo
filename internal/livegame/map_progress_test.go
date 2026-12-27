package livegame

import (
	"strconv"
	"testing"
	"time"
)

func TestIndependentProgressFollowsLiveCorrection(t *testing.T) {
	r, g := summaryFixture(t, timeline{})
	r.emit = func(string, any) {}
	raw := readTen(t, tenRows(false))
	live := normalize(raw, g.QueueID, nil)
	now := time.Now()
	for sec := 0; sec <= 241; sec++ {
		*raw.Game.Time, live.GameTime = float64(sec), sec
		switch sec {
		case 14, 134:
			addConversion(&raw, sec, sec*10, 1, 1)
			raw.pushes = raw.pushes[:len(raw.pushes)-1]
		case 90, 210:
			kind := "DragonKill"
			if sec == 210 {
				kind = "HeraldKill"
			}
			raw.objectives = append(raw.objectives, conversionEvent{kind: kind, id: sec, at: float64(sec), participants: 3})
		case 95, 215:
			raw.pushes = append(raw.pushes, conversionEvent{kind: "TurretKilled", id: sec, at: float64(sec), participants: 1})
		}
		r.recordLocked(raw, live, now)
		if sec == 240 && r.latest.Focus != nil && r.latest.Focus.Progress != (progressSummary{}) {
			t.Fatal("unsealed second window")
		}
	}
	want := progressSummary{Start: 0, End: 240, Allies: strconv.Itoa(raw.roster[0].champion)}
	if r.latest.Focus == nil || r.latest.Focus.Progress != want || r.contributions.ledger.core != 0 {
		t.Fatalf("independent sequences lost or promoted a core: %+v", r.latest.Focus)
	}
	if got := r.contributions.mapSummary(361); got != (progressSummary{}) {
		t.Fatal("expired pair")
	}
	raw.pushes[0].participants = 2
	r.recordLocked(raw, live, now)
	if r.latest.Focus == nil || r.latest.Focus.Progress != (progressSummary{}) {
		t.Fatal("same-second correction retained a claim")
	}
	raw.pushes[0].participants = 1
	r.recordLocked(raw, live, now)
	if r.latest.Focus.Progress != (progressSummary{}) {
		t.Fatal("withdrawn sequence restored without a new window")
	}
}

func TestMapProgressNeedsIndependentAttributedEvents(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*Raw)
	}{
		{"uncredited", func(r *Raw) { r.pushes[0].participants = 2 }},
		{"too late", func(r *Raw) { r.pushes[0].at = 100.1 }},
		{"equal", func(r *Raw) { r.pushes[0].at = 70 }},
		{"reversed", func(r *Raw) { r.pushes[0].at = 69 }},
		{"minor", func(r *Raw) { r.objectives[0].kind = "HordeKill" }},
		{"fight overlap", func(r *Raw) { r.kills = []killRecord{{id: 4, at: 10}} }},
		{"intervening", func(r *Raw) { r.kills = []killRecord{{id: 4, at: 80}} }},
		{"same ID", func(r *Raw) { r.objectives[0].id = 2 }},
		{"duplicate", func(r *Raw) { r.pushes = append(r.pushes, r.pushes[0]) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var c contributionWindows
			c.latest.recentKills.known = true
			raw := Raw{
				objectives: []conversionEvent{{kind: "BaronKill", id: 1, at: 70, participants: 1}},
				pushes:     []conversionEvent{{kind: "InhibKilled", id: 2, at: 100, participants: 1}},
			}
			c.observeMapProgress(raw, 0, 120)
			if c.progress.current[0].resource.id != 1 {
				t.Fatal("missing control")
			}
			tc.edit(&raw)
			c.observeMapProgress(raw, 0, 120)
			if c.progress.current != ([10]mapStep{}) {
				t.Fatal("accepted ambiguous or overlapping sequence")
			}
		})
	}
}

func TestOrderedConversionIsOneWinAndCanLoseEitherLeg(t *testing.T) {
	for _, at := range []float64{18, 20, 21} {
		var c contributionWindows
		raw := readTen(t, tenRows(true))
		c.lastSample.seats = *raw.roster
		for _, sec := range []int{14, 134} {
			addConversion(&raw, sec, sec*10, 1, 1)
			raw.pushes[len(raw.pushes)-1].kind = "TurretKilled"
		}
		raw.objectives = []conversionEvent{{kind: "DragonKill", at: at, id: 44, participants: 1}}
		for group, next := range fights(raw.kills) {
			c.ledger.creditFight(raw, group, 0, 180, next)
		}
		c.refreshVisible()
		got := c.routes()[0]
		if got.Structures != 2 || got.Objectives != 0 || (got.AfterEpic == 1) != (at < 20) {
			t.Fatal("double counted or wrong ordering", at, got)
		}
		raw.objectives = nil
		c.checkProofs(raw, nil)
		if got := c.routes()[0]; got.Structures != 2 || got.AfterEpic != 0 {
			t.Fatal("withdrawal damaged other leg", got)
		}
	}
}
