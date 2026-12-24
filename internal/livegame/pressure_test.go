package livegame

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func conversionEvents(base int) string {
	return fmt.Sprintf(`{"EventID":%d,"EventName":"ChampionKill","EventTime":%d,"KillerName":"private0#X","VictimName":"private5#X","Assisters":["private1#X","private2#X"]},
 {"EventID":%d,"EventName":"ChampionKill","EventTime":%d,"KillerName":"private1#X","VictimName":"private6#X","Assisters":["private0#X"]},
 {"EventID":%d,"EventName":"TurretKilled","EventTime":%d,"KillerName":"private0#X","Assisters":["private1#X"]}`, base+1, base+32, base+2, base+38, base+3, base+47)
}

func TestCandidateFromOpeningThroughPushAndWithdrawal(t *testing.T) {
	r, _, game := bindingFixture(t)
	r.history = timeline{}
	r.emit = func(string, any) {}
	scores := openingRows(92, 71, 65, 58, 50)
	for i, p := range game.Participants {
		v := scores[1].Scout
		if p.ChampionID == championIDs["Jinx"] {
			v = scores[0].Scout
		}
		game.Participants[i].Scout = v
	}
	r.observeOpeningLocked(game)
	raw := readTen(t, tenRows(true))
	live := normalize(raw, game.QueueID, nil)
	now := time.Now()
	for sec := 0; sec <= 361; sec++ {
		*raw.Game.Time = float64(sec)
		live.GameTime = sec
		if sec == 38 || sec == 158 {
			for i, v := range raw.roster {
				scores := &raw.roster[i].scores
				switch bundledItems.Champions[v.champion] {
				case "Ahri", "Jinx", "Ekko":
					if v.team == 1 {
						scores.Kills++
						scores.Assists++
					} else {
						scores.Deaths++
					}
				case "Ashe":
					scores.Assists++
				}
			}
		}
		raw.kills, raw.pushes = nil, nil
		if r.needsKillEvents(sec - 1) {
			events := conversionEvents(0)
			if sec > 240 {
				events += "," + conversionEvents(120)
			}
			detail := killSample(t, tenRows(false), events)
			raw.kills, raw.pushes = detail.kills, detail.pushes
		}
		r.recordLocked(raw, live, now)
		switch sec {
		case 15:
			if r.quick.Focus[0] != "seed5:222" {
				t.Fatal("opening", r.quick.Focus)
			}
		case 121:
			if r.quick.Focus[0] != "push:222e" || r.quick.Feedback != "clean" {
				t.Fatal("expected opening core to persist with e marker and single episode not to promote", r.quick)
			}
		case 241:
			if r.quick.Focus[0] != "push:103sb,222" || r.quick.Focus[1] != "" {
				t.Fatal("expected two cores including local surprise", r.quick.Focus)
			}
			published := r.Snapshot()
			if published.Focus == nil || published.Focus.Allies != r.quick.Focus[0] || published.Focus.Feedback != r.quick.Feedback {
				t.Fatal("inconsistent projections")
			}
			published.Focus.Allies = ""
			if r.Snapshot().Focus.Allies == "" {
				t.Fatal("mutable snapshot escaped")
			}
			h, ok := r.QuickWhileHeld(game, true)
			if !ok || h.packet(7).Rows["allies"] != r.quick.Focus[0] {
				t.Fatal("missing first frame")
			}
			for i := range game.Participants {
				if game.Participants[i].Key == game.SelfKey {
					game.Participants[i].Scout = nil
				}
			}
			r.observeOpeningLocked(game)
			r.refreshFocus()
			corrected := r.Snapshot()
			if corrected.Focus == nil || corrected.Focus.Allies != "push:103s,222" || corrected.Seq <= published.Seq || corrected.CapturedAt != published.CapturedAt {
				t.Fatal("correction missing or renewed stale data")
			}
			if r.quick.Focus[0] != "push:103s,222" || r.hold.frame.Facts.Focus[0] != "" {
				t.Fatal("lost history did not revoke comparison", r.quick.Focus)
			}
			r.QuickWhileHeld(game, false)
			if !r.needsKillEvents(sec) {
				t.Fatal("active evidence lost its correction lane")
			}
			if _, ok := r.QuickWhileHeld(game, true); !ok {
				t.Fatal("new hold")
			}
			raw.kills[0].at++
			r.recordLocked(raw, live, now)
			after := r.Snapshot()
			if after.Focus == nil || after.Focus.Allies != "" || after.Seq <= corrected.Seq || r.hold.frame.Facts.Focus[0] != "" || r.needsKillEvents(sec) {
				t.Fatal("same second revision did not retire both surfaces and release detail decoding")
			}
			r.QuickWhileHeld(game, false)
		case 361:
			if r.quick.Focus != [2]string{} {
				t.Fatal("stale candidates")
			}
		}
	}
}

func TestPressureRequiresTwoIndependentConversions(t *testing.T) {
	events := conversionEvents(0) + "," + conversionEvents(120)
	for _, tc := range []struct {
		name, body string
		expected   bool
	}{
		{"verified", events, true},
		{"minion", strings.ReplaceAll(events, `"KillerName":"private0#X","Assisters"`, `"KillerName":"minion","Assisters"`), false},
		{"no objective", strings.ReplaceAll(events, "TurretKilled", "DragonKill"), false},
		{"bad assist", strings.ReplaceAll(events, `"Assisters":["private1#X"]`, `"Assisters":["private5#X"]`), false},
		{"late", strings.ReplaceAll(events, `"EventTime":167`, `"EventTime":219`), false},
		{"one victim", strings.ReplaceAll(events, "private6#X", "private5#X"), false},
		{"one group across boundary", events + "," + strings.Join([]string{
			strings.ReplaceAll(conversionEvents(28), `"TurretKilled"`, `"Other"`),
			conversionEvents(56), conversionEvents(84), conversionEvents(110)}, ","), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := killSample(t, tenRows(true), tc.body)
			var c contributionWindows
			c.latest.recentKills.known = true
			c.updatePressure(raw, 0, 120)
			c.latest.previousKills.known = true
			c.updatePressure(raw, 120, 240)
			if (c.pressure.paired != 0) != tc.expected {
				t.Fatal(c.pressure)
			}
		})
	}
}

func TestCorrectionWithdrawsPressure(t *testing.T) {
	raw := killSample(t, tenRows(false), conversionEvents(0)+","+conversionEvents(120))
	for _, change := range []string{"counter", "old structure", "same event", "retimed kill", "changed assists", "changed structure type"} {
		c := contributionWindows{}
		c.latest.recentKills.known = true
		c.updatePressure(raw, 0, 120)
		corrected := raw
		corrected.pushes = append([]conversionEvent(nil), raw.pushes...)
		c.latest.previousKills.known = change != "counter"
		if change == "retimed kill" {
			corrected.kills = append([]killRecord(nil), raw.kills...)
			corrected.kills[0].at++
		}
		if change == "changed assists" {
			corrected.pushes[0].participants |= 4
		}
		if change == "changed structure type" {
			corrected.pushes[0].kind = "InhibKilled"
		}
		if change == "old structure" {
			corrected.pushes[0].at++
		}
		if change == "same event" {
			corrected.pushes[1].id = raw.pushes[0].id
		}
		c.updatePressure(corrected, 120, 240)
		if c.pressure.paired != 0 {
			t.Fatal(change)
		}
	}
}

func TestPressureRotationAndSideIsolation(t *testing.T) {
	// An apparent new lead in a single interval is insufficient. A+B, then
	// B+C, then C alone have two consecutive conversions for each cited seat.
	var raw Raw
	var c contributionWindows
	c.latest.recentKills.known = true
	for i, mask := range []uint16{3, 3, 7, 6, 4} {
		at := float64(i * 120)
		raw.kills = append(raw.kills,
			killRecord{id: 10*i + 1, at: at + 34, killer: 1, victim: 32, participants: 7},
			killRecord{id: 10*i + 2, at: at + 39, killer: 2, victim: 64, participants: 7})
		raw.pushes = append(raw.pushes, conversionEvent{id: 10*i + 3, at: at + 50, participants: mask})
		c.latest.previousKills.known = i > 0
		c.previousStart = at - 120
		c.updatePressure(raw, at, at+120)
		if got := c.pressure.paired; got != []uint16{0, 3, 3, 6, 4}[i] {
			t.Fatalf("window %d: %d", i, got)
		}
	}
	// Test only the perspective filter here. Runner tests exercise admission.
	c.rotation.visible = c.pressure.paired
	c.anchor = 600
	seats := readTen(t, tenRows(false)).roster
	if c.focusSide(seats, 2, true, nil, 602) != "" || !strings.HasPrefix(c.focusSide(seats, 2, false, nil, 602), "push:") {
		t.Fatal("perspective crossed sides")
	}
	if c.focusSide(seats, 1, true, nil, 721) != "" {
		t.Fatal("expired")
	}
}

func TestQuickFeedbackScopeAndTrim(t *testing.T) {
	r, _, _ := bindingFixture(t)
	r.quick = QuickFacts{Recent: QuickWindow{Start: 280, End: 400, Self: QuickActivity{Known: true, Takedowns: 2, Deaths: 1}}, SelfChangeKnown: true, HasPrevious: true, SelfChange: RateChange{DeathsPerMinute: -1}}
	r.prepareFocus(400)
	if r.quick.Feedback != "steady" {
		t.Fatal("steady participation")
	}
	r.quick.SelfChangeKnown = false
	r.quick.Recent.Self.Deaths = 2
	r.prepareFocus(400)
	if r.quick.Feedback != "deaths" {
		t.Fatal("death observation")
	}
	hold := quickHold{down: true, frame: HeldQuick{Facts: r.quick, ExpiresAt: time.Now().Add(time.Second)}}
	r.quick.Recent.Self.Deaths = 0
	r.prepareFocus(400)
	hold.withdraw(time.Now(), r.quick)
	if hold.frame.Facts.Feedback != "" || r.quick.Feedback != "clean" {
		t.Fatal("updated in place")
	}
	r.queue = 2400
	r.prepareFocus(400)
	if r.quick.Feedback != "" || r.quick.Focus != [2]string{} {
		t.Fatal("ranked hints in entertainment mode")
	}
}

func TestQuietBoundaryAndReorderedFeed(t *testing.T) {
	for _, gap := range []float64{29, 30, 31} {
		var c contributionWindows
		c.latest.recentKills.known = true
		var raw Raw
		for i := range 2 {
			base := float64(i * 120)
			raw.kills = append(raw.kills, killRecord{id: 3*i + 2, at: base + 10 + gap, killer: 2, victim: 64, participants: 7}, killRecord{id: 3*i + 1, at: base + 10, killer: 1, victim: 32, participants: 7})
			raw.pushes = append(raw.pushes, conversionEvent{id: 3*i + 3, at: base + 50, participants: 3})
			c.latest.previousKills.known = i > 0
			c.updatePressure(raw, base, base+120)
		}
		if (c.pressure.paired != 0) != (gap <= 30) {
			t.Fatalf("gap %.0f mask %d", gap, c.pressure.paired)
		}
	}
}

func TestPushRequiresConnectedParticipants(t *testing.T) {
	for _, tc := range []struct {
		name                      string
		side, second, third, want uint16
	}{
		{"unrelated solo cannot complete duo", 1, 3, 4, 0},
		{"linked by shared assist", 1, 3, 6, 3},
		{"other fight does not cancel a valid trio", 1, 7, 8, 3},
		{"enemy duo and unrelated solo", 32, 3, 4, 0},
		{"enemy linked by shared assist", 32, 3, 6, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var c contributionWindows
			var raw Raw
			v := uint16(32)
			if tc.side == 32 {
				v = 1
			}
			for i := range 2 {
				base := float64(120 * i)
				for j, mask := range []uint16{3, tc.second, tc.third} {
					raw.kills = append(raw.kills, killRecord{id: 10*i + j, at: base + 20 + float64(j), killer: (mask & -mask) * tc.side, participants: mask * tc.side, victim: v << j})
				}
				raw.pushes = append(raw.pushes, conversionEvent{id: 10*i + 4, at: base + 34, participants: 3 * tc.side})
				c.latest.recentKills.known = true
				c.latest.previousKills.known = i > 0
				c.updatePressure(raw, base, base+120)
			}
			if c.pressure.paired != tc.want*tc.side {
				t.Fatalf("got %d want %d", c.pressure.paired, tc.want*tc.side)
			}
		})
	}
}

func TestFiveKillsAndMultipleTowersRemainOneProof(t *testing.T) {
	var raw Raw
	for i := range 5 {
		raw.kills = append(raw.kills, killRecord{id: i, at: float64(60 + i), killer: 1, participants: 7, victim: 32 << i})
	}
	raw.pushes = []conversionEvent{{id: 6, at: 68, participants: 7}, {id: 7, at: 73, participants: 7}}
	var c contributionWindows
	c.latest.recentKills.known = true
	c.updatePressure(raw, 0, 120)
	if c.pressure.paired != 0 || len(c.pressure.proofs[0].kills) != 5 {
		t.Fatal("single fight must yield one proof only")
	}
	c.latest.previousKills.known = true
	c.updatePressure(raw, 120, 240)
	if c.pressure.paired != 0 {
		t.Fatal("replay promoted one fight")
	}
}

func TestLateAssistJoinsTwoGroups(t *testing.T) {
	var dst [10]conversionProof
	group := []killRecord{
		{id: 1, at: 20, killer: 1, participants: 3, victim: 32},
		{id: 2, at: 22, killer: 4, participants: 12, victim: 64},
		{id: 3, at: 24, killer: 2, participants: 6, victim: 128},
	}
	fight := conversionFight{group: group, eligible: eligibleSeats(group, 0)}
	fight.credit([]conversionEvent{{id: 4, at: 25, participants: 15}}, 60, quietSeconds, &dst)
	for i, p := range dst {
		if (p.target.id == 4) != (i == 1 || i == 2) {
			t.Fatalf("seat %d received wrong credit", i)
		}
	}
}

func TestSingleSeatAssistDriftIsolatesUncertainSeat(t *testing.T) {
	// Typical & contrast: 10 seats match Kills & Deaths, only seat 4 (unrelated) has
	// assist drift -> known stays false (honest 10-seat audit), killsVerified is true,
	// unaffected seats 0 & 1 still earn push proofs, and direct-kill exposure stays active.
	events := []killRecord{
		{id: 1, at: 30, killer: 1 << 0, victim: 1 << 5, participants: (1 << 0) | (1 << 1) | (1 << 2)},
		{id: 2, at: 36, killer: 1 << 1, victim: 1 << 6, participants: (1 << 0) | (1 << 1) | (1 << 2)},
	}
	period := Period{}
	for i := range period.Seats {
		period.Seats[i].KDAKnown = true
		period.Seats[i].Allied = i < 5
		period.Seats[i].ChampionID = 100 + i
	}
	period.Seats[0].Kills, period.Seats[0].Assists = 1, 1
	period.Seats[1].Kills, period.Seats[1].Assists = 1, 1
	period.Seats[2].Assists = 2
	period.Seats[5].Deaths = 1
	period.Seats[6].Deaths = 1
	// Unrelated seat 4 drifts by +1 assist.
	period.Seats[4].Assists = 1

	g := checkedGroups(events, &period, 0, 120)
	if g.known || !g.killsVerified() || g.uncertainAssists != 1<<4 {
		t.Fatalf("expected isolated assist uncertainty on seat 4, got %+v", g)
	}
	raw := Raw{
		kills:  events,
		pushes: []conversionEvent{{id: 3, at: 48, kind: "TurretKilled", participants: (1 << 0) | (1 << 1)}},
	}
	c := contributionWindows{latest: ClosedContribution{recentKills: g}}
	c.updatePressure(raw, 0, 120)
	if len(c.pressure.proofs[0].kills) == 0 || len(c.pressure.proofs[1].kills) == 0 {
		t.Fatalf("unaffected seats lost push proof on unrelated assist drift: %+v", c.pressure.proofs)
	}

	// Contrast: assist drift on seat 0 itself excludes seat 0 from eligibility and
	// strips seat 0's assist from contributing toward teammates' 3-player threshold.
	period.Seats[4].Assists = 0
	period.Seats[0].Assists = 2 // drift on seat 0
	g0 := checkedGroups(events, &period, 0, 120)
	if g0.uncertainAssists != 1<<0 {
		t.Fatalf("expected seat 0 uncertain, got %+v", g0)
	}
	c0 := contributionWindows{latest: ClosedContribution{recentKills: g0}}
	c0.updatePressure(raw, 0, 120)
	if len(c0.pressure.proofs[0].kills) != 0 {
		t.Fatal("uncertain seat 0 must not receive push proof")
	}

	// Counterexample: kill or death mismatch on ANY seat fails closed completely.
	period.Seats[0].Assists = 1
	period.Seats[5].Deaths = 0
	if gBad := checkedGroups(events, &period, 0, 120); gBad.known || gBad.killsVerified() {
		t.Fatalf("kill/death mismatch must fail closed: %+v", gBad)
	}
}

func TestCrossBoundaryFightCreditedOnce(t *testing.T) {
	// Fight spans boundary at 120s: kill 1 at 110s, kill 2 at 125s, turret at 138s.
	raw1 := Raw{
		kills: []killRecord{
			{id: 10, at: 110, killer: 1 << 0, victim: 1 << 5, participants: (1 << 0) | (1 << 1) | (1 << 2)},
		},
	}
	raw2 := Raw{
		kills: []killRecord{
			{id: 10, at: 110, killer: 1 << 0, victim: 1 << 5, participants: (1 << 0) | (1 << 1) | (1 << 2)},
			{id: 11, at: 125, killer: 1 << 1, victim: 1 << 6, participants: (1 << 0) | (1 << 1) | (1 << 2)},
		},
		pushes: []conversionEvent{
			{id: 12, at: 138, kind: "TurretKilled", participants: (1 << 0) | (1 << 1)},
		},
	}
	var c contributionWindows
	c.latest.recentKills.known = true
	// Window 1 (0, 120]: fight is still open (110 + 30 > 120), must NOT credit or seal id 10.
	c.updatePressure(raw1, 0, 120)
	if len(c.pressure.proofs[0].kills) != 0 {
		t.Fatal("unfinished boundary fight credited early")
	}
	if _, sealed := c.sealedEvents[10]; sealed {
		t.Fatal("unfinished boundary kill prematurely sealed")
	}
	// Window 2 (120, 240]: fight closes (125 + 30 <= 240), must credit ONCE.
	c.previousStart = 0
	c.latest.previousKills.known = true
	c.latest.recentKills.known = true
	c.updatePressure(raw2, 120, 240)
	if len(c.pressure.proofs[0].kills) != 2 || c.pressure.proofs[0].target.id != 12 {
		t.Fatalf("cross-boundary fight dropped by both windows: %+v", c.pressure.proofs[0])
	}
	if c.pressure.paired != 0 {
		t.Fatal("single cross-boundary fight must not self-pair")
	}
	// Window 3 (240, 360]: already sealed, must NOT credit again.
	c.previousStart = 120
	c.updatePressure(raw2, 240, 360)
	if len(c.pressure.proofs[0].kills) != 0 || c.pressure.paired != 0 {
		t.Fatalf("cross-boundary fight credited twice: %+v paired=%b", c.pressure.proofs[0], c.pressure.paired)
	}
}
