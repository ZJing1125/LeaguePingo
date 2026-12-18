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
	if r.hold.frame.packet(1).Rows["levels"] != "" {
		t.Fatal("corrected row still held")
	}
	r.QuickWhileHeld(s, false)
	r.queue = 2400
	r.recordLocked(raw, live, r.history.last)
	if r.quick.LevelGap != "" || r.quick.KillGap != "" {
		t.Fatal("ranked trends escaped")
	}
}
