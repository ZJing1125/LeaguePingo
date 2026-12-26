package livegame

import (
	"strings"
	"testing"
	"time"
)

func TestObjectiveFollowupUsesOnlyExplicitLastHitter(t *testing.T) {
	body := tenRows(false)
	dragon := func(base int) string {
		return strings.Replace(strings.Replace(conversionEvents(base), "TurretKilled", "DragonKill", 1), `,"Assisters":["private1#X"]`, "", 1)
	}
	first := killSample(t, body, dragon(0))
	if len(first.objectives) != 1 || len(first.pushes) != 0 {
		t.Fatal("missing neutral event")
	}
	for _, tc := range []struct {
		name, from, to string
		ok             bool
	}{
		{"unchanged", "", "", true},
		{"correction", "DragonKill", "BaronKill", false},
		{"another teammate", `"private0#X"}`, `"private2#X"}`, false},
		{"unresolved", `"private0#X"}`, `"unknown"}`, false},
		{"missing", `,"KillerName":"private0#X"}`, "}", false},
		{"wrong route", "DragonKill", "TurretKilled", false},
		{"late", `"EventTime":47`, `"EventTime":99`, false},
		{"before fight ends", `"EventTime":47`, `"EventTime":38`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var c contributionWindows
			c.latest.recentKills.known = true
			c.updatePressure(first, 0, 120)
			if c.objectives.paired != 0 {
				t.Fatal("one fight counted twice")
			}
			c.latest.previousKills.known = true
			second := killSample(t, body, strings.Replace(dragon(0), tc.from, tc.to, 1)+","+dragon(120))
			c.updatePressure(second, 120, 240)
			var want uint16
			if tc.ok {
				want = first.objectives[0].participants
			}
			if c.objectives.paired != want || c.pressure.paired != 0 {
				t.Fatalf("objective=%d want=%d push=%d", c.objectives.paired, want, c.pressure.paired)
			}
		})
	}
}

func TestCoreObjectivesPromoteAndHordeStaysOffHUD(t *testing.T) {
	r, _, game := bindingFixture(t)
	r.history = timeline{}
	r.emit = func(string, any) {}
	raw := readTen(t, tenRows(true))
	live := normalize(raw, game.QueueID, nil)
	now := time.Now()
	for sec := 0; sec <= 361; sec++ {
		*raw.Game.Time = float64(sec)
		live.GameTime = sec
		if sec%120 == 14 {
			addConversion(&raw, sec, sec*10, 1, 1)
			e := raw.pushes[0]
			e.kind = "DragonKill"
			raw.objectives = append(raw.objectives, e)
			raw.pushes = nil
		}
		if sec%120 == 54 {
			addConversion(&raw, sec, sec*10+3, 32, 2)
			enemy := raw.pushes[0]
			enemy.kind = "HordeKill"
			raw.objectives = append(raw.objectives, enemy)
			raw.pushes = nil
		}
		if sec == 360 {
			raw.objectives[2].participants = 0
		}
		r.recordLocked(raw, live, now)
		if sec%120 != 1 || sec < 121 {
			continue
		}
		c := r.contributions.latest
		wantVisible := uint16(0)
		if sec >= 241 {
			wantVisible = 1 // seat 0 promoted via DragonKill (still has 2 intact at 361); seat 6 HordeKill stays off HUD
		}
		if c.HasObjectiveFollowup(true, raw.roster[0].champion) != (sec == 241) ||
			c.HasObjectiveFollowup(false, raw.roster[6].champion) != (sec >= 241) ||
			c.HasObjectiveFollowup(true, raw.roster[6].champion) ||
			c.HasObjectiveFollowup(false, raw.roster[0].champion) || c.HasObjectiveFollowup(true, raw.roster[1].champion) ||
			r.contributions.rotation.visible != wantVisible {
			t.Fatalf("second %d finishers=%v visible=%d wantVisible=%d", sec, c.objectiveFinishers, r.contributions.rotation.visible, wantVisible)
		}
	}
}

func TestConversionRoutesDoNotBorrowOrMultiplyEpisodes(t *testing.T) {
	for _, tc := range []struct {
		name                                                 string
		firstPush, secondPush, firstResource, secondResource bool
		push, resource                                       uint16
	}{
		{"push then objective", true, false, false, true, 0, 0},
		{"objective then push", false, true, true, false, 0, 0},
		{"both then neither", true, false, true, false, 0, 0},
		{"both twice", true, true, true, true, 3, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var c contributionWindows
			c.latest.recentKills.known = true
			raw := readTen(t, tenRows(true))
			for i := 0; i < 2; i++ {
				start := i * 120
				addConversion(&raw, start+15, 10*i, 1, 3)
				if []bool{tc.firstResource, tc.secondResource}[i] {
					raw.objectives = append(raw.objectives, conversionEvent{kind: "DragonKill", id: 10*i + 3, at: float64(start + 25), participants: 1})
				}
				if ![]bool{tc.firstPush, tc.secondPush}[i] {
					raw.pushes = raw.pushes[:len(raw.pushes)-1]
				}
				c.latest.previousKills.known = i > 0
				c.updatePressure(raw, float64(start), float64(start+120))
				if i == 0 && (c.pressure.paired != 0 || c.objectives.paired != 0) {
					t.Fatal("single fight became repeated evidence")
				}
			}
			if c.pressure.paired != tc.push || c.objectives.paired != tc.resource {
				t.Fatalf("push=%d objective=%d", c.pressure.paired, c.objectives.paired)
			}
			if tc.push != 0 && c.pressure.proofs[0].kills[0].id != c.objectives.proofs[0].kills[0].id {
				t.Fatal("same fight split by outcome")
			}
		})
	}
}

func TestObjectiveCorrectionSameSecond(t *testing.T) {
	r, g := summaryFixture(t, timeline{})
	r.emit = func(string, any) {}
	raw := readTen(t, tenRows(true))
	live := normalize(raw, g.QueueID, nil)
	now := time.Now()
	for sec := 0; sec <= 241; sec++ {
		*raw.Game.Time = float64(sec)
		live.GameTime = sec
		switch sec % 120 {
		case 14:
			addConversion(&raw, sec, sec*10, 1, 1)
		case 64:
			addConversion(&raw, sec, sec*10, 32, 1)
		default:
			r.recordLocked(raw, live, now)
			continue
		}
		e := raw.pushes[0]
		e.kind = "DragonKill"
		raw.objectives = append(raw.objectives, e)
		raw.pushes = nil
		r.recordLocked(raw, live, now)
	}
	first, ok := r.ContributionAfter(g, 0)
	ally, enemy := raw.roster[0].champion, raw.roster[5].champion
	if !ok || !first.HasObjectiveFollowup(true, ally) || !first.HasObjectiveFollowup(false, enemy) || !r.needsKillEvents(241) {
		t.Fatal("missing pair or stopped revalidation")
	}
	raw.objectives[0].participants = 2
	r.recordLocked(raw, live, now)
	revised, ok := r.ContributionAfter(g, first.Revision)
	if !ok || revised.Summary != first.Summary || revised.Segment != first.Segment ||
		revised.HasObjectiveFollowup(true, ally) || revised.HasObjectiveFollowup(true, raw.roster[1].champion) ||
		!revised.HasObjectiveFollowup(false, enemy) {
		t.Fatal("same-second correction failed")
	}
	raw.objectives[0].participants = 1
	r.recordLocked(raw, live, now)
	if _, ok := r.ContributionAfter(g, revised.Revision); ok {
		t.Fatal("old feed resurrected or republished corrected fact")
	}
	raw.kills = nil
	r.recordLocked(raw, live, now)
	revoked, ok := r.ContributionAfter(g, revised.Revision)
	if !ok || revoked.HasObjectiveFollowup(false, enemy) || !r.needsKillEvents(241) {
		t.Fatal("lost fight did not retire remaining evidence")
	}
}
