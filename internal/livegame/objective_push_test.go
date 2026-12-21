package livegame

import (
	"fmt"
	"testing"
	"time"
)

func TestObjectivePushRequiresSameFightAndOrderInBothIntervals(t *testing.T) {
	for _, tc := range []struct {
		name          string
		first, second float64
		hitter        int
		want          bool
	}{
		{"ordered", 46.9, 166.9, 0, true},
		{"credited assistant", 41, 161, 1, true},
		{"first reversed", 48, 161, 0, false},
		{"second reversed", 41, 168, 0, false},
		{"equal time", 47, 161, 0, false},
		{"different player", 41, 161, 3, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var c contributionWindows
			c.latest.recentKills.known = true
			first := conversionEvents(0) + fmt.Sprintf(`,{"EventName":"DragonKill","EventID":7,"EventTime":%g,"KillerName":"private%d#X"}`, tc.first, tc.hitter)
			second := conversionEvents(120) + fmt.Sprintf(`,{"EventName":"HeraldKill","EventID":127,"EventTime":%g,"KillerName":"private%d#X"}`, tc.second, tc.hitter)
			c.updatePressure(killSample(t, tenRows(true), first), 0, 120)
			if c.latest.objectivePushes != 0 {
				t.Fatal("single episode")
			}
			c.latest.previousKills.known = true
			raw := killSample(t, tenRows(false), second+","+first)
			c.updatePressure(raw, 120, 240)
			if c.pressure.paired == 0 || len(raw.objectives) != 2 {
				t.Fatal("missing baseline")
			}
			var want uint16
			if tc.want {
				want = raw.objectives[0].participants
			}
			if c.latest.objectivePushes != want {
				t.Fatalf("got %d want %d", c.latest.objectivePushes, want)
			}
		})
	}
}

func TestObjectivePushDoesNotJoinDistinctFights(t *testing.T) {
	var c contributionWindows
	c.latest.recentKills.known = true
	raw := readTen(t, tenRows(true))
	for start := 0; start <= 120; start += 120 {
		addConversion(&raw, start+10, start, 1, 1)
		raw.objectives = append(raw.objectives, conversionEvent{kind: "DragonKill", id: start + 3, at: float64(start + 20), participants: 1})
		addConversion(&raw, start+65, start+5, 1, 1)
		c.latest.previousKills.known = start > 0
		c.updatePressure(raw, float64(start), float64(start+120))
	}
	if c.pressure.paired != 1 || c.objectives.paired != 1 || c.latest.objectivePushes != 0 {
		t.Fatal("distinct episodes joined")
	}
}

func TestObjectivePushRevision(t *testing.T) {
	for _, edit := range []string{"tower", "resource", "kill"} {
		t.Run(edit, func(t *testing.T) {
			r, g := summaryFixture(t, timeline{})
			r.emit = func(string, any) {}
			raw := readTen(t, tenRows(false))
			live := normalize(raw, g.QueueID, nil)
			now := time.Now()
			for sec := 0; sec <= 241; sec++ {
				*raw.Game.Time = float64(sec)
				live.GameTime = sec
				if sec%120 == 15 {
					addConversion(&raw, sec, sec*10, 1, 3)
					raw.objectives = append(raw.objectives, conversionEvent{kind: "DragonKill", id: sec*10 + 3, at: float64(sec + 4), participants: 1})
				}
				r.recordLocked(raw, live, now)
			}
			id := raw.roster[0].champion
			first, ok := r.ContributionAfter(g, 0)
			if !ok || !first.HasObjectivePush(true, id) || first.HasObjectivePush(false, id) || first.HasObjectivePush(true, 0) || first.HasObjectivePush(true, raw.roster[1].champion) {
				t.Fatal("wrong seat")
			}
			changed := raw
			switch edit {
			case "tower":
				changed.pushes = nil
			case "resource":
				changed.objectives = nil
			case "kill":
				changed.kills = nil
			}
			r.recordLocked(changed, live, now)
			next, ok := r.ContributionAfter(g, first.Revision)
			if !ok || next.Summary != first.Summary || next.HasObjectivePush(true, id) ||
				next.HasObjectiveFollowup(true, id) != (edit == "tower") || (r.contributions.rotation.visible != 0) != (edit == "resource") {
				t.Fatal("withdrawal crossed routes")
			}
			r.recordLocked(raw, live, now)
			if _, ok := r.ContributionAfter(g, next.Revision); ok || r.contributions.latest.HasObjectivePush(true, id) {
				t.Fatal("stale data restored evidence")
			}
		})
	}
}

// A later response may move only part of an old fight to a new window.
// Neither a different first kill ID nor a different route makes it fresh.
func TestRetimedConversionCannotRenewCandidates(t *testing.T) {
	for _, field := range []string{"second kill", "tower", "objective", "changed type"} {
		t.Run(field, func(t *testing.T) {
			var c contributionWindows
			var prior Raw
			for i := 0; i < 5; i++ {
				start := i * 120
				raw := readTen(t, tenRows(true))
				addConversion(&raw, start+15, 10*i, 1, 1)
				raw.objectives = []conversionEvent{{kind: "DragonKill", id: 10*i + 3, at: float64(start + 19), participants: 1}}
				if i == 2 {
					switch field {
					case "second kill":
						raw.kills[1].id = 1
					case "tower":
						raw.pushes[0].id = 2
					case "objective":
						raw.objectives[0].id = 3
					case "changed type":
						raw.objectives[0].id = 2
					}
				}
				feed := Raw{kills: append(prior.kills, raw.kills...), pushes: append(prior.pushes, raw.pushes...), objectives: append(prior.objectives, raw.objectives...)}
				c.previousStart = float64(start - 120)
				c.latest.recentKills.known = true
				c.latest.previousKills.known = i > 0
				c.updatePressure(feed, float64(start), float64(start+120))
				invalid := i == 2 || i == 3
				wantPush := i > 0 && !(invalid && (field == "second kill" || field == "tower"))
				wantObjective := i > 0 && !(invalid && field != "tower")
				if (c.pressure.paired != 0) != wantPush || (c.objectives.paired != 0) != wantObjective || (c.latest.objectivePushes != 0) != (wantPush && wantObjective) {
					t.Fatalf("interval %d: push=%d objective=%d linked=%d", i, c.pressure.paired, c.objectives.paired, c.latest.objectivePushes)
				}
				prior = raw
			}
		})
	}
}

func TestSealedEventLimitAndSegmentReset(t *testing.T) {
	var c contributionWindows
	raw := Raw{kills: make([]killRecord, sealedEventLimit+1)}
	for i := range raw.kills {
		raw.kills[i] = killRecord{id: i, at: 1}
	}
	c.updatePressure(raw, 0, 120)
	if len(c.sealedEvents) != sealedEventLimit {
		t.Fatal("unbounded segment")
	}
	if _, ok := c.sealedEvents[0]; !ok {
		t.Fatal("oldest ID evicted")
	}
	fresh := readTen(t, tenRows(true))
	addConversion(&fresh, 135, 5000, 1, 1)
	c.latest.recentKills.known = true
	c.updatePressure(fresh, 120, 240)
	if len(c.pressure.proofs[0].kills) != 0 {
		t.Fatal("saturated ledger admitted a proof")
	}
	c.observe(&timeline{}, 2, 4, Raw{})
	if c.sealedEvents != nil {
		t.Fatal("IDs crossed a reset")
	}
	c.latest.recentKills.known = true
	addConversion(&fresh, 255, 5010, 1, 1)
	c.updatePressure(fresh, 120, 240)
	if _, seen := c.sealedEvents[5010]; seen {
		t.Fatal("future event retired too early")
	}
	c.latest.previousKills.known = true
	c.previousStart = 120
	c.updatePressure(fresh, 240, 360)
	if c.pressure.paired != 1 {
		t.Fatal("new segment did not recover")
	}
}

func TestEarlierObjectivePushSurvivesLaterUnlinkedEvents(t *testing.T) {
	for _, edit := range []string{"none", "earlier tower", "earlier resource", "reused resource"} {
		t.Run(edit, func(t *testing.T) {
			var c contributionWindows
			c.latest.recentKills.known = true
			raw := readTen(t, tenRows(true))
			for start := 0; start <= 120; start += 120 {
				addConversion(&raw, start+10, start, 1, 1)
				id := start + 3
				if start > 0 && edit == "reused resource" {
					id = 4
				}
				raw.objectives = append(raw.objectives, conversionEvent{kind: "DragonKill", id: id, at: float64(start + 13), participants: 1}, conversionEvent{kind: "HeraldKill", id: start + 4, at: float64(start + 18), participants: 1})
				addConversion(&raw, start+65, start+5, 1, 1)
				if start > 0 {
					switch edit {
					case "earlier tower":
						raw.pushes[0].at++
					case "earlier resource":
						raw.objectives[0].at++
					case "reused resource":
						raw.objectives = append(raw.objectives[:1], raw.objectives[2:]...)
					}
				}
				c.latest.previousKills.known = start > 0
				c.updatePressure(raw, float64(start), float64(start+120))
			}
			if (c.latest.objectivePushes == 1) != (edit == "none") || c.pressure.proofs[0].target.id != 127 {
				t.Fatalf("linked %d, push %d", c.latest.objectivePushes, c.pressure.proofs[0].target.id)
			}
		})
	}
}
