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
	if rankedEvidence(Summary{Mode: "hextech_aram", Recent: r.prepared.Recent}, events) != (RankedEvidence{}) {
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
