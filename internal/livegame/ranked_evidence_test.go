package livegame

import "testing"

func TestRankedEvidenceUsesOnlyCurrentUnambiguousEvents(t *testing.T) {
	r, s, raw, live := preparedFixture(t)
	events := []Event{{1, "DragonKill", 281}, {2, "TurretKilled", 399}, {3, "BaronKill", 400}, {4, "InhibKilled", 402}}
	raw.Events.Events = events
	r.recordLocked(raw, live, r.history.last)
	f := r.SnapshotFor(s).Focus
	if f == nil || f.Evidence.Resource != "BaronKill" || f.Evidence.Structure != "TurretKilled" || !f.Evidence.Levels.Known {
		t.Fatal(f)
	}
	r.refreshFocus()
	if r.Snapshot().Focus.Evidence != f.Evidence {
		t.Fatal("LCU refresh erased live evidence")
	}
	raw.Events.Events = append(events, events[2])
	r.recordLocked(raw, live, r.history.last)
	e := r.Snapshot().Focus.Evidence
	if e.Resource != "" || e.Structure != "" || !e.Levels.Known {
		t.Fatal(e)
	}
	if rankedEvidence(Summary{Mode: "hextech_aram", Recent: r.prepared.Recent}, raw) != (RankedEvidence{}) {
		t.Fatal("ranked context leaked")
	}
}

func TestEmptyRankedProjectionIsOmitted(t *testing.T) {
	r, _, _, live := preparedFixture(t)
	r.quick.Focus = [2]string{}
	r.quick.Feedback = ""
	if r.prepared.Recent.Samples == 0 || r.focusWithEvidence(live, RankedEvidence{Structure: "TurretKilled", StructureAt: 399}) == nil || r.focusWithEvidence(live, RankedEvidence{}) != nil {
		t.Fatal("empty projection must be omitted without suppressing structure evidence")
	}
}

func TestGapLanguageAndFirstFrame(t *testing.T) {
	for _, c := range []struct {
		start, end int
		text       string
	}{
		{1, 1, "flat"}, {-2, 0, "caughtUp"}, {2, 0, "caught"}, {0, 1, "ahead"}, {0, -1, "behind"},
		{-1, 1, "overtook"}, {1, -1, "overtaken"}, {1, 2, "leadGrew"}, {2, 1, "leadShrank"},
		{-1, -2, "deficitGrew"}, {-2, -1, "closing"},
	} {
		g := gapOver(TeamPair{Allies: 10 + c.end, Opponents: 10, Known: true}, TeamPair{Allies: 5 + c.end - c.start, Opponents: 5, Known: true})
		if v := gapFact(g); v.Movement != c.text || v.Start != c.start || v.End != c.end {
			t.Fatal(c, v)
		}
	}
	r, s, raw, live := preparedFixture(t)
	raw.roster[1].level++
	raw.roster[0].scores.Kills++
	raw.roster[1].scores.Assists++
	r.recordLocked(raw, live, r.history.last)
	f := r.SnapshotFor(s).Focus
	h, ok := r.QuickWhileHeld(s, true)
	if !ok || f == nil || f.Evidence.Spread != (TeamSpread{Known: true, Allies: 2, Opponents: 0}) {
		t.Fatal(f)
	}
	rows := h.packet(1).Rows
	if rows["levels"] != "gap:ahead:0:1" || rows["kills"] != "gap:closing:-25:-24" || rows["kills"] != f.Evidence.Kills.quick() {
		t.Fatal(rows)
	}
	raw.roster[1].scores.Assists++
	r.recordLocked(raw, live, r.history.last)
	if r.SnapshotFor(s).Focus.Evidence.Spread.Known {
		t.Fatal("conflicting assist count accepted")
	}
	raw.roster[1].level++
	r.recordLocked(raw, live, r.history.last)
	if r.hold.frame.packet(1).Rows["levels"] != rows["levels"] {
		t.Fatal("correction rewrote press")
	}
	r.QuickWhileHeld(s, false)
	r.queue = 2400
	r.recordLocked(raw, live, r.history.last)
	if r.quick.LevelGap != "" || r.quick.KillGap != "" {
		t.Fatal("ranked trends escaped")
	}
}

func TestContradictoryMapEventsCannotDeclareAWinningSide(t *testing.T) {
	r, _, raw, live := preparedFixture(t)
	raw.Events.Events = []Event{{1, "DragonKill", 311}, {2, "BaronKill", 354}, {3, "TurretKilled", 366}, {4, "InhibKilled", 390}}
	raw.mapSides = map[int]string{1: "opponents", 2: "self", 3: "allies", 4: "opponents"}
	r.recordLocked(raw, live, r.history.last)
	for i := 0; i < 2; i++ {
		if i == 1 {
			r.refreshFocus()
		}
		f := r.Snapshot().Focus
		if f == nil || f.Situation.State != "conflicting" || f.Situation.Trend != "" || r.quick.Situation != "" || f.Evidence.Resource != "BaronKill" || f.Evidence.Structure != "InhibKilled" {
			t.Fatalf("last hit alone decided mixed objectives: %+v", f)
		}
	}
	raw.mapSides[1] = "allies"
	raw.mapSides[4] = "self"
	r.recordLocked(raw, live, r.history.last)
	if r.Snapshot().Focus.Situation.State == "conflicting" {
		t.Fatal("own and allied events should agree")
	}
}

func TestDelayedAssistsCannotFabricateCleanParticipation(t *testing.T) {
	r, _, raw, live := preparedFixture(t)
	var self uint16
	for i, p := range raw.roster {
		if p.self {
			self = 1 << i
			raw.roster[i].scores.Assists += 2
		}
	}
	actor := uint16(1)
	if self == actor {
		actor = 2
	}
	for i := range raw.roster {
		if uint16(1<<i) == actor {
			raw.roster[i].scores.Kills += 2
		}
	}
	raw.roster[5].scores.Deaths++
	raw.roster[6].scores.Deaths++
	raw.kills = []killRecord{{id: 1, at: 321, killer: actor, participants: actor | self, victim: 32}, {id: 2, at: 325, killer: actor, participants: actor | self, victim: 64}}
	r.recordLocked(raw, live, r.history.last)
	if r.quick.Feedback != "clean" || !r.quick.Recent.Self.ParticipationKnown {
		t.Fatal("matched participation not visible", r.quick)
	}
	r.hold = quickHold{down: true, frame: r.captureQuick(r.quick, r.history.last.Add(observationLifetime))}
	raw.kills[0].at = 279
	raw.kills[1].at = 280
	r.recordLocked(raw, live, r.history.last)
	f := r.Snapshot().Focus
	if f == nil || f.Feedback != "" || f.Evidence.Spread.Known || f.ActivityTrend != "" || r.quick.Feedback != "" || r.quick.Recent.Self.ParticipationKnown || r.hold.frame.Facts.Feedback != "clean" {
		t.Fatalf("old assists mislabeled as recent positive participation: %+v", f)
	}
	raw.kills[0].at = 321
	raw.kills[1].at = 325
	r.recordLocked(raw, live, r.history.last)
	if r.quick.Feedback != "clean" || !r.quick.Recent.Self.ParticipationKnown || r.hold.frame.Facts.Feedback != "clean" {
		t.Fatal("must recover only for a new press")
	}
}

func TestAssistConflictIsolationAndFractionalBoundaries(t *testing.T) {
	raw := readTen(t, tenRows(true))
	var self int
	for i, s := range raw.roster {
		if s.self {
			self = i
		}
	}
	var w WindowSummary
	w.Start, w.End, w.Samples = 120, 240, 120
	w.sampleStart, w.sampleEnd = 120.5, 240.5
	selfBit := uint16(1 << self)
	mate := (self + 1) % 5
	actor := uint16(1 << mate)
	w.Allies.members[self%5] = member{known: true, takedowns: 1}
	w.Allies.members[mate] = member{known: true, takedowns: 1, kills: 1}
	w.Opponents.members[0] = member{known: true, takedowns: 1}
	raw.kills = []killRecord{
		{id: 1, at: 120.5, killer: actor, participants: actor | selfBit},
		{id: 2, at: 240.5, killer: actor, participants: actor | selfBit},
		{id: 3, at: 240.6, killer: actor, participants: actor | selfBit},
	}
	if team, own := assistConflicts(&w, raw); !team || own {
		t.Fatal("another participant suppressed my verified feedback")
	}
	w.Opponents.members[0] = member{known: true}
	if team, own := assistConflicts(&w, raw); team || own {
		t.Fatal("fractional event counted in wrong window")
	}
	w.Allies.members[self%5] = member{known: true, takedowns: 2}
	if team, own := assistConflicts(&w, raw); !team || !own {
		t.Fatal("own assist discrepancy lost")
	}
}
