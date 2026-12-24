package livegame

import (
	"strconv"
	"testing"
	"testing/synctest"
	"time"
)

// Both sides convert independently. The same three players share both
// takedowns, but only the credited structure participants can enter the row.
func addConversion(raw *Raw, at, id int, side, credited uint16) {
	victim := uint16(32)
	if side == 32 {
		victim = 1
	}
	for k := range 2 {
		e := killRecord{id: id + k, at: float64(at + k), killer: side << k, participants: 7 * side, victim: victim << k}
		raw.kills = append(raw.kills, e)
		for i := range raw.roster {
			s := &raw.roster[i].scores
			bit := uint16(1 << i)
			switch {
			case bit == e.killer:
				s.Kills++
			case bit == e.victim:
				s.Deaths++
			case bit&e.participants != 0:
				s.Assists++
			}
		}
	}
	raw.pushes = append(raw.pushes, conversionEvent{id: id + 2, at: float64(at + 6), participants: side * credited})
}

func TestRunnerLiveRotationBothSides(t *testing.T) {
	// Match time advances via the replay. CPU load must not expire the snapshot.
	synctest.Test(t, replayRunnerLiveRotationBothSides)
}

func replayRunnerLiveRotationBothSides(t *testing.T) {
	r, _, game := bindingFixture(t)
	r.history = timeline{}
	r.emit = func(string, any) {}
	raw := readTen(t, tenRows(true))
	live := normalize(raw, game.QueueID, nil)
	first := strconv.Itoa(raw.roster[0].champion)
	second := strconv.Itoa(raw.roster[1].champion)
	third := strconv.Itoa(raw.roster[2].champion)
	enemy := strconv.Itoa(raw.roster[5].champion)
	ally := []string{"", "push:" + first, "push:" + first + "," + second, "push:" + second + "," + third, "push:" + third}
	kept := []string{"", "", first + "," + enemy, second + "," + enemy, third + "," + enemy}
	now := time.Now()
	for sec := 0; sec <= 601; sec++ {
		*raw.Game.Time = float64(sec)
		live.GameTime = sec
		i := sec / 120
		switch sec % 120 {
		case 14:
			addConversion(&raw, sec, i*10, 1, []uint16{1, 3, 7, 6, 4}[i])
		case 65:
			addConversion(&raw, sec, i*10+3, 32, 1)
		}
		sample := raw
		if !r.needsKillEvents(sec - 1) {
			sample.kills, sample.pushes = nil, nil
		}
		r.recordLocked(sample, live, now)
		if sec == 360 {
			if _, ok := r.QuickWhileHeld(game, true); !ok {
				t.Fatal("hold before rotation")
			}
		}
		if sec < 121 || sec%120 != 1 {
			continue
		}
		f := r.Snapshot().Focus
		if f == nil || f.Allies != ally[i-1] || f.Allies != r.quick.Focus[0] || f.Opponents != r.quick.Focus[1] {
			t.Fatalf("second %d: %+v", sec, f)
		}
		if i == 1 {
			if f.Opponents != "" || f.Push != (PushWindow{}) {
				t.Fatal("single conversion promoted")
			}
			continue
		}
		if f.Opponents != "push:"+enemy || f.Push != (PushWindow{Start: sec - 241, End: sec - 1, Continuing: kept[i-1]}) {
			t.Fatalf("second %d: %+v", sec, f)
		}
		if sec == 361 {
			if r.hold.frame.Facts.Focus != [2]string{"", "push:" + enemy} {
				t.Fatal("held roster changed in place")
			}
			r.QuickWhileHeld(game, false)
			raw.kills[0].at++
			r.recordLocked(raw, live, now)
			revised := r.Snapshot().Focus
			if revised == nil || revised.Push.Continuing != "" || revised.Allies != f.Allies || revised.Opponents != f.Opponents || revised.Push.Start != 120 || revised.Push.End != 360 {
				t.Fatalf("older correction must only retire continuity: %+v", revised)
			}
		}
		if sec == 601 {
			raw.pushes[len(raw.pushes)-1].participants ^= 64
			r.recordLocked(raw, live, now)
			f = r.Snapshot().Focus
			if f == nil || f.Push != (PushWindow{}) || f.Allies != "" || f.Opponents != "" {
				t.Fatal("stale comparison after correction")
			}
		}
	}
}

func TestLiveRotationUnknownIsNotAConfirmedLoss(t *testing.T) {
	h := handoff{pushOnly: true, allied: true, generation: 2, seats: map[int]coreSeat{22: {}}}
	step := func(start int, group uint64, absent bool) coreSeat {
		w := carryWindow{mode: "rift", allied: true, generation: 2, champion: 22, start: start, end: start + 120}
		w.proofs[teamfight] = routeProof{group: group, ruledOut: absent}
		h.advance(2, w.start, w.end, []carryWindow{w})
		return h.seats[22]
	}
	step(0, 1, false)
	if s := step(120, 2, false); !s.current || !s.reasons[teamfight] {
		t.Fatal("missing promotion")
	}
	step(240, 0, true)
	if s := step(360, 0, false); !s.current || s.weak || s.reasons[teamfight] {
		t.Fatal("unknown treated as confirmed loss or shown as current evidence")
	}
	if !step(480, 0, true).current || step(600, 0, true).current {
		t.Fatal("loss requires two consecutive exclusions")
	}
	if step(720, 3, false).current {
		t.Fatal("one fresh fight reused old contribution")
	}
}

// A revised event can move to a later window with new timestamps. A pair
// check alone cannot tell it was already used outside the current pair.
func TestLiveRotationRejectsRecycledGroup(t *testing.T) {
	var c contributionWindows
	for i, id := range []int{0, 10, 0, 30, 40} {
		p := Period{Start: i * 120, End: (i + 1) * 120, Samples: 121}
		for j := range p.Seats {
			p.Seats[j] = SeatChanges{ChampionID: j + 1, Self: j == 0, Allied: j < 5, KDAKnown: true, Takedowns: 2}
		}
		m := Measurements{Recent: p, Previous: c.previous, HasPrevious: i > 0}
		c.latest = ClosedContribution{Generation: 7, Segment: 2, Revision: uint64(i + 1), Summary: m.summary("rift"), recentKills: killGroups{known: true}}
		c.pressure.proofs[0] = conversionProof{kills: []killRecord{{id: id, at: float64(p.Start + 20)}, {id: id + 1, at: float64(p.Start + 21)}}}
		if i > 0 {
			c.pressure.paired = 1
		}
		c.advanceRotation(&p)
		if (c.rotation.visible != 0) != (i == 1 || i == 4) || c.rotation.window.Continuing != "" {
			t.Fatalf("window %d reused an old fight or carried stale evidence: %+v", i, c.rotation.window)
		}
		c.previous = p
	}
}

func TestRetimedAssistCannotKeepQuickCandidate(t *testing.T) {
	// Match time advances via the replay. CPU load must not expire the snapshot.
	synctest.Test(t, replayRetimedAssistCannotKeepQuickCandidate)
}

func replayRetimedAssistCannotKeepQuickCandidate(t *testing.T) {
	r, _, game := bindingFixture(t)
	r.history = timeline{}
	r.emit = func(string, any) {}
	raw := readTen(t, tenRows(true))
	live := normalize(raw, game.QueueID, nil)
	now := time.Now()
	for sec := 0; sec <= 721; sec++ {
		*raw.Game.Time = float64(sec)
		live.GameTime = sec
		if sec%120 == 14 {
			addConversion(&raw, sec, (sec/120)*10, 1, 1)
			if sec == 374 {
				// The second kill of the first fight moved past both sealed windows.
				raw.kills = append(raw.kills[:1], raw.kills[2:]...)
				raw.kills[len(raw.kills)-1].id = 1
			}
		}
		sample := raw
		if !r.needsKillEvents(sec - 1) {
			sample.kills, sample.pushes = nil, nil
		}
		r.recordLocked(sample, live, now)
		if sec < 121 || sec%120 != 1 {
			continue
		}
		want := sec == 241 || sec == 361 || sec == 721
		focus := r.Snapshot().Focus
		if (r.quick.Focus[0] != "") != want || (focus != nil && focus.Allies != "") != want ||
			(focus != nil && focus.Push.Continuing != "") != (sec == 361) {
			t.Fatalf("second %d: quick=%v focus=%+v", sec, r.quick.Focus, focus)
		}
	}
}

func TestCrossBoundaryFightPairsWithNextWindow(t *testing.T) {
	run := func(priorVerified, tamperFirstKill bool) uint16 {
		var c contributionWindows
		raw := Raw{
			kills: []killRecord{
				{id: 1, at: 105, killer: 1, participants: 7, victim: 32},
				{id: 2, at: 110, killer: 2, participants: 7, victim: 64},
			},
		}
		// Window 1 (0, 120]: fight at 105..110 stays open (110+30 > 120).
		c.latest.recentKills = killGroups{known: priorVerified, killsKnown: priorVerified}
		c.updatePressure(raw, 0, 120)
		c.previousStart = 0
		c.priorKills = killGroups{}

		// Window 2 (120, 240]: turret falls at 125; cross-boundary fight closes and credits seat 0.
		raw.pushes = append(raw.pushes, conversionEvent{id: 3, at: 125, participants: 1})
		c.latest.previousKills = killGroups{known: priorVerified, killsKnown: priorVerified}
		c.latest.recentKills = killGroups{known: true, killsKnown: true}
		c.updatePressure(raw, 120, 240)
		if priorVerified && len(c.pressure.proofs[0].kills) == 0 {
			t.Fatal("expected cross-boundary fight to credit seat 0 in window 2")
		}
		c.previousStart = 120
		c.priorKills = c.latest.previousKills

		// Window 3 (240, 360]: fresh fight at 280..282 + turret at 290 must pair with window 2's cross-boundary fight.
		if tamperFirstKill {
			raw.kills[0].at = 106
		}
		raw.kills = append(raw.kills,
			killRecord{id: 10, at: 280, killer: 1, participants: 7, victim: 32},
			killRecord{id: 11, at: 282, killer: 2, participants: 7, victim: 64},
		)
		raw.pushes = append(raw.pushes, conversionEvent{id: 12, at: 290, participants: 1})
		c.latest.previousKills = killGroups{known: true, killsKnown: true}
		c.latest.recentKills = killGroups{known: true, killsKnown: true}
		c.updatePressure(raw, 240, 360)
		return c.pressure.paired
	}
	if paired := run(true, false); paired&1 == 0 {
		t.Fatalf("expected cross-boundary fight in window 2 to pair with fresh fight in window 3, got paired=%b", paired)
	}
	if paired := run(false, false); paired&1 != 0 {
		t.Fatalf("unverified prior window must not pair cross-boundary fight, got paired=%b", paired)
	}
	if paired := run(true, true); paired&1 != 0 {
		t.Fatalf("tampered cross-boundary fight must fail recheck, got paired=%b", paired)
	}
}

func TestPerSeatExclusionUnderSingleSeatAssistMismatch(t *testing.T) {
	run := func(uncertainMask uint16) (lost uint16, stillCurrent bool) {
		var c contributionWindows
		for i := range 4 {
			p := Period{Start: i * 120, End: (i + 1) * 120, Samples: 121}
			for j := range p.Seats {
				td := 2
				if i >= 2 && j == 0 {
					td = 0
				}
				p.Seats[j] = SeatChanges{ChampionID: j + 1, Self: j == 0, Allied: j < 5, KDAKnown: true, Takedowns: td}
			}
			m := Measurements{Recent: p, Previous: c.previous, HasPrevious: i > 0}
			kg := killGroups{known: true, killsKnown: true}
			if i >= 2 {
				kg = killGroups{known: false, killsKnown: true, uncertainAssists: uncertainMask}
			}
			c.latest = ClosedContribution{Generation: 9, Segment: 1, Revision: uint64(i + 1), Summary: m.summary("rift"), recentKills: kg}
			if i < 2 {
				c.pressure.proofs[0] = conversionProof{kills: []killRecord{{id: i*10 + 1, at: float64(p.Start + 20)}, {id: i*10 + 2, at: float64(p.Start + 21)}}}
				if i == 1 {
					c.pressure.paired = 1
				}
			} else {
				c.pressure = pressureState{}
			}
			c.advanceRotation(&p)
			c.previous = p
		}
		return c.rotation.changes.lost, c.rotation.sides[0].team.seats[1].current
	}
	// Seat 4 has uncertain assists; seat 0 is strictly verified with 0 takedowns in windows 2 & 3 -> confirmed loss.
	if lost, cur := run(1 << 4); lost&1 == 0 || cur {
		t.Fatalf("unrelated seat mismatch must not block verified loss for seat 0: lost=%b cur=%v", lost, cur)
	}
	// Seat 0 itself has uncertain assists -> missing evidence, must NOT be declared lost.
	if lost, cur := run(1 << 0); lost&1 != 0 || !cur {
		t.Fatalf("uncertain seat must stay unconfirmed rather than lost: lost=%b cur=%v", lost, cur)
	}
}
