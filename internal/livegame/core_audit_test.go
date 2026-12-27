package livegame

import (
	"testing"
	"time"
)

// Synthetic 440 regression. Only the observation start, three target
// timestamps and expected entry second follow the published field summary.
// The fight times, participants and counters here are invented controls.
func TestReplayCoreClockIndependentOfAnchor(t *testing.T) {
	for _, offset := range []int{0, 30, 60, 90} {
		var audit ParticipationAudit
		raw := readTen(t, tenRows(true))
		observe := func(sec int) {
			audit.Observe(AuditSample{
				seats: raw.roster, kills: raw.kills, pushes: raw.pushes,
				objectives: raw.objectives, validFeed: true,
			}, float64(sec), "16.24", time.Unix(int64(sec), 0))
		}
		for sec := 186 + offset; sec <= 1900; sec++ {
			switch sec {
			case 1260, 1720, 1851:
				addConversion(&raw, sec, sec*10, 1, 1)
				raw.pushes = raw.pushes[:len(raw.pushes)-1]
			case 1278:
				raw.pushes = append(raw.pushes, conversionEvent{kind: "TurretKilled", id: 1, at: 1277.8, participants: 3})
			case 1742:
				raw.pushes = append(raw.pushes, conversionEvent{kind: "InhibKilled", id: 2, at: 1741.2, participants: 4})
			case 1882:
				raw.objectives = []conversionEvent{{kind: "DragonKill", id: 3, at: 1881.8, participants: 4}}
			}
			observe(sec)
		}
		want := CoreAudit{ObservedFrames: 1900 - (186 + offset) + 1, FirstAt: 1883, Entered: 1}
		if got := audit.CoreTransitions(); got != want {
			t.Fatalf("anchor +%d: %+v", offset, got)
		}
		raw.objectives = nil
		observe(1900)
		observe(1900)
		want.ObservedFrames += 2
		want.Retracted = 1
		if got := audit.CoreTransitions(); got != want {
			t.Fatalf("correction confused with exit or counted twice: %+v", got)
		}
	}
}

func TestCoreAuditSeparatesTeamsLossAndCorrection(t *testing.T) {
	var a ParticipationAudit
	for i, pair := range [][2]uint16{{0, 1}, {1, 3}, {3, 3}, {3, 2}, {2, 34}, {34, 98}, {98, 66}} {
		a.trace.observe(pair[0], pair[1], float64(301+i))
	}
	want := CoreAudit{FirstAt: 301, Entered: 4, Exited: 2, SoloTransfers: 2, MultiCoreEntries: 2}
	if got := a.CoreTransitions(); got != want {
		t.Fatal(got)
	}
	a.trace.correct(66, 64)
	a.Interrupt()
	a.trace.observe(0, 129, 400)
	want.Retracted++
	want.Entered += 2
	if got := a.CoreTransitions(); got != want {
		t.Fatal("a missing span cannot prove a transfer", got)
	}
}
