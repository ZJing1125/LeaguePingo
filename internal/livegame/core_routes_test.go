package livegame

import (
	"encoding/json"
	"testing"
	"time"
)

func TestCoreRoutesFollowLiveProofs(t *testing.T) {
	var c contributionWindows
	c.lastSample.seats[0].champion = 103
	c.lastSample.seats[1].champion = 222
	c.lastSample.seats[2].champion = 51
	c.ledger.expected = 4
	raw := Raw{roster: &c.lastSample.seats}
	for i, at := range []int{10, 100, 200} {
		addConversion(&raw, at, i*10, 1, 3)
		raw.pushes[i].kind = "TurretKilled"
	}
	raw.objectives = []conversionEvent{{kind: "DragonKill", id: 55, at: 118, participants: 3}}
	raw.pushes[1].participants = 2
	for group, nextAt := range fights(raw.kills) {
		c.ledger.creditFight(raw, group, 0, 250, nextAt)
	}
	c.refreshVisible()
	want := CoreRoutes{{ChampionID: 103, Structures: 2, Objectives: 1}, {ChampionID: 222, Structures: 3}}
	if got := c.routes(); got != want {
		t.Fatalf("one dragon and tower in same fight must count once: %+v", got)
	}
	c.lastSample.seats[1].champion = 103
	if c.routes() != (CoreRoutes{}) {
		t.Fatal("mirror matchup merged opposing conversion totals")
	}
	c.lastSample.seats[1].champion = 222
	encoded, err := json.Marshal(c.routes())
	var rows []CoreRoute
	if err != nil || json.Unmarshal(encoded, &rows) != nil || len(rows) != 2 {
		t.Fatal("unexpected wire rows", string(encoded))
	}
	raw.objectives = nil
	c.checkProofs(raw, nil)
	if c.routes()[0].Objectives != 0 || c.routes()[0].Structures != 2 || c.routes()[1] != want[1] {
		t.Fatal("correction did not reproject individual routes")
	}
	raw.pushes[0].participants = 2
	c.checkProofs(raw, nil)
	// Removing a member edits the proof for both participants. Only 222
	// still has two complete, unchanged fights.
	if got := c.routes(); got != (CoreRoutes{{ChampionID: 222, Structures: 2}}) {
		t.Fatalf("stale route after withdrawal: %+v", got)
	}
}

func TestNativeSituationIsFrozenAndTrimmedWithoutRefill(t *testing.T) {
	r, s, _, _ := preparedFixture(t)
	ev := RankedEvidence{Kills: GapFact{Known: true, End: 8}, Levels: GapFact{Known: true, End: 5}, Resource: "BaronKill", ResourceSide: "allies", Structure: "InhibKilled", StructureSide: "allies"}
	r.prepareFocusWith(401, ev)
	var packet *NativeQuick
	hold := func(down bool) {
		r.PublishNativeHold(s.ConnectionID, s.GameID, down, func(p *NativeQuick) { packet = p })
	}
	hold(true)
	if packet == nil || packet.Rows["situation"] != "strongLead" || packet.Rows["situation"] != r.focusWithEvidence(r.latest, ev).Situation.State {
		t.Fatalf("initial situation missing: %+v", packet)
	}
	before := r.hold.frame
	r.prepareFocusWith(401, RankedEvidence{})
	r.hold.withdraw(time.Now(), r.quick)
	if r.hold.frame.Facts.Situation != "" || before.Facts.Situation == "" {
		t.Fatal("withdrew wrong version")
	}
	r.prepareFocusWith(401, ev)
	hold(true)
	if packet == nil || packet.Rows["situation"] != "" {
		t.Fatal("same press refilled")
	}
	hold(false)
	hold(true)
	if packet == nil || packet.Rows["situation"] != "strongLead" {
		t.Fatal("new press lost current judgment")
	}
}

func TestNativeTrimRetractsUnchangedRowBounds(t *testing.T) {
	now := time.Now()
	f := QuickFacts{Recent: QuickWindow{Start: 240, End: 360}, Focus: [2]string{"push:103", ""}, PushStart: 1, PushEnd: 210, Feedback: "repeat:22", ExposureStart: 0, ExposureEnd: 240}
	before := HeldQuick{Facts: f, ExpiresAt: now.Add(time.Second)}
	r := Runner{press: 2, hold: quickHold{down: true, frame: before}}
	var trim struct{ DropPush, DropExposure bool }
	r.emit = func(topic string, data any) {
		b, _ := json.Marshal(data)
		if topic != "hold.trim" || json.Unmarshal(b, &trim) != nil {
			t.Fatal("bad withdrawal")
		}
	}
	f.PushEnd = 180
	f.ExposureStart = 20
	f.Recent.End++
	r.hold.withdraw(now, f)
	r.trimNative(before)
	if !trim.DropPush || !trim.DropExposure || r.hold.frame.Facts.Focus[0] == "" {
		t.Fatal("changed range must retract independently of hero")
	}
}
