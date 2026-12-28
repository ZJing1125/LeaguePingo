package livegame

import (
	"testing"
	"time"
)

func TestExposureIsPersonalAndRetractable(t *testing.T) {
	for _, scenario := range []string{"verified", "correction", "one fight", "other victim", "unverified", "ambiguous", "recycled"} {
		var c contributionWindows
		p := Period{End: 120}
		p.Seats[0].Self = true
		p.Seats[5].ChampionID = 22
		p.Seats[6].ChampionID = 103
		a := killRecord{id: 1, at: 94, killer: 32, victim: 1}
		b := killRecord{id: 2, at: 149, killer: 32, victim: 1}
		d := killRecord{id: 3, at: 5, killer: 64, victim: 1}
		c.latest.recentKills.known = true
		c.observeExposure([]killRecord{a, d}, p, 0, 120)
		c.previous = p
		p.Start, p.End = 120, 240
		c.latest.previousKills.known = scenario != "unverified"
		if scenario == "recycled" {
			c.exposureIDs = map[int]struct{}{b.id: {}}
		}
		if scenario == "correction" {
			a.at++
		}
		if scenario == "other victim" {
			b.victim = 2
		}
		events := []killRecord{b, d, a}
		if scenario == "one fight" {
			events = append(events, killRecord{at: 120, killer: 2, victim: 64})
		}
		if scenario == "ambiguous" {
			events = append(events, killRecord{id: 4, at: 230, killer: 64, victim: 1})
		}
		c.observeExposure(events, p, 120, 240)
		id, start, end := c.exposureAt(241)
		if scenario == "verified" {
			if id != 22 || start != 0 || end != 240 {
				t.Fatal(id, start, end)
			}
		} else if id != 0 {
			t.Fatal(scenario, id)
		}
		if id, _, _ := c.exposureAt(361); id != 0 {
			t.Fatal("expired")
		}
	}
}

func TestPersonalFocusRoleAndTrendWithdrawal(t *testing.T) {
	r, _, g := bindingFixture(t)
	for i, p := range g.Participants {
		if p.Key == g.SelfKey {
			g.Participants[i].Position = "adc"
		}
	}
	r.observeOpeningLocked(g)
	r.quick = QuickFacts{Recent: QuickWindow{Start: 280, End: 400}, Feedback: "clean"}
	r.prepared.HasPrevious = true
	a, b := &r.prepared.Previous, &r.prepared.Recent
	a.Start, a.End, b.Start, b.End = 160, 280, 280, 400
	a.Self.KDAKnown, b.Self.KDAKnown = true, true
	a.Self.Deaths, b.Self.Takedowns = 2, 2
	f := r.focusSnapshot(r.latest)
	if f.Role != "adc" || f.ActivityTrend != "up" || f.DeathTrend != "down" {
		t.Fatal(f)
	}
	for i := range g.Participants {
		g.Participants[i].Position = "UNVERIFIED"
	}
	r.observeOpeningLocked(g)
	a.Self.KDAKnown = false
	f = r.focusSnapshot(r.latest)
	if f.Role != "" || f.ActivityTrend != "" || f.DeathTrend != "" {
		t.Fatal(f)
	}
	r.quick.Recent.Self = QuickActivity{Known: true}
	r.quick.SelfChangeKnown = true
	r.quick.SelfChange.DeathsPerMinute = -1
	r.prepareFocus(400)
	if r.quick.Feedback != "" {
		t.Fatal("disengagement is not improvement")
	}
}

func TestQuickExposureIsWithdrawOnly(t *testing.T) {
	r, _, g := bindingFixture(t)
	r.observeOpeningLocked(g)
	r.contributions.exposure = exposure{champion: 22, start: 120, end: 360}
	r.quick.Recent = QuickWindow{Start: 280, End: 400, Self: QuickActivity{Known: true, Deaths: 1}}
	r.opening.active.role = "support"
	r.prepareFocus(400)
	if r.quick.Feedback != "" {
		t.Fatal("single recent death displaced team context")
	}
	r.opening.active.role = "adc"
	r.prepareFocus(400)
	if r.quick.Feedback != "repeat:22" || r.focusSnapshot(r.latest).Feedback != "" {
		t.Fatal("bad personal projection")
	}
	now := time.Now()
	hold := quickHold{down: true, frame: HeldQuick{Facts: r.quick, ExpiresAt: now.Add(time.Second)}}
	if hold.frame.packet(1).Rows["feedback"] != "repeat:22" {
		t.Fatal("missing first frame")
	}
	r.contributions.exposure = exposure{}
	r.quick.Recent.End++
	r.prepareFocus(401)
	hold.withdraw(now, r.quick)
	if hold.frame.Facts.Feedback != "repeat:22" {
		t.Fatal("held risk changed")
	}
	r.quick.Feedback = "repeat:22"
	hold.withdraw(now, r.quick)
	if hold.frame.Facts.Feedback != "repeat:22" {
		t.Fatal("added while held")
	}
}
