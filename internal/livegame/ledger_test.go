package livegame

import "testing"

func TestCoreLedgerNonAdjacentPromotionAndQuietRetention(t *testing.T) {
	var l coreLedger
	// Fight 1 at 10:00 (600s).
	l.add(0, coreEvidence{
		fight:  10,
		target: conversionEvent{kind: "TurretKilled", id: 12, at: 620, participants: 1},
		kills:  []killRecord{{id: 10, at: 600}, {id: 11, at: 605}},
	})
	if l.core != 0 {
		t.Fatal("single fight must not promote")
	}
	// Fight 2 at 17:00 (1020s) — 7 minutes later (3.5 windows apart).
	l.add(0, coreEvidence{
		fight:  20,
		target: conversionEvent{kind: "TurretKilled", id: 22, at: 1040, participants: 1},
		kills:  []killRecord{{id: 20, at: 1020}, {id: 21, at: 1025}},
	})
	if l.core != 1 {
		t.Fatalf("two fights 7 minutes apart must promote seat 0, got core=%b", l.core)
	}
	if start, end := l.span(1080); start != 600 || end != 1040 {
		t.Fatalf("unexpected span: %d..%d", start, end)
	}
	// Small 2-ally skirmish without seat 0 must NOT increment misses.
	l.observeFight([]killRecord{
		{id: 30, at: 1200, killer: 1 << 1, participants: (1 << 1) | (1 << 2), victim: 1 << 5},
	}, 0)
	if l.misses[0] != 0 || l.core != 1 {
		t.Fatalf("2-ally skirmish must not penalize seat 0: misses=%d core=%b", l.misses[0], l.core)
	}
}

func TestCoreLedgerThreeMissedTeamfightsExitAndClearEvidence(t *testing.T) {
	var l coreLedger
	l.add(0, coreEvidence{
		fight:  10,
		target: conversionEvent{kind: "TurretKilled", id: 12, at: 200, participants: 1},
		kills:  []killRecord{{id: 10, at: 180}, {id: 11, at: 185}},
	})
	l.add(0, coreEvidence{
		fight:  20,
		target: conversionEvent{kind: "TurretKilled", id: 22, at: 500, participants: 1},
		kills:  []killRecord{{id: 20, at: 480}, {id: 21, at: 485}},
	})
	// Fight A: 3 allies (seats 1,2,3) get kills, seat 0 is absent -> miss 1.
	l.observeFight([]killRecord{
		{id: 30, at: 600, killer: 1 << 1, participants: (1 << 1) | (1 << 2) | (1 << 3), victim: 1 << 5},
	}, 0)
	// Fight B: 3 allies (seats 1,2,3) get kills, seat 0 dies with 0 kills/assists -> miss 2.
	l.observeFight([]killRecord{
		{id: 40, at: 720, killer: 1 << 5, participants: 1 << 5, victim: 1 << 0},
		{id: 41, at: 722, killer: 1 << 1, participants: (1 << 1) | (1 << 2) | (1 << 3), victim: 1 << 6},
	}, 0)
	if l.core != 1 || l.misses[0] != 2 {
		t.Fatalf("two missed fights must keep core with misses=2, got core=%b misses=%d", l.core, l.misses[0])
	}
	// Participating in a teamfight resets misses back to 0.
	l.observeFight([]killRecord{
		{id: 50, at: 840, killer: 1 << 1, participants: (1 << 0) | (1 << 1) | (1 << 2), victim: 1 << 5},
	}, 0)
	if l.misses[0] != 0 || l.core != 1 {
		t.Fatalf("participation must reset misses, got misses=%d core=%b", l.misses[0], l.core)
	}
	// Three consecutive missed >=3-ally teamfights exit core and clear old evidence.
	for k := range 3 {
		l.observeFight([]killRecord{
			{id: 60 + k*10, at: float64(960 + k*120), killer: 1 << 1, participants: (1 << 1) | (1 << 2) | (1 << 3), victim: 1 << 5},
		}, 0)
	}
	if l.core != 0 || len(l.wins[0]) != 0 || l.misses[0] != 0 {
		t.Fatalf("3 missed teamfights must exit core and clear evidence: core=%b wins=%d misses=%d", l.core, len(l.wins[0]), l.misses[0])
	}
	// A single fresh fight after exit must NOT reuse old cleared evidence.
	l.add(0, coreEvidence{
		fight:  100,
		target: conversionEvent{kind: "TurretKilled", id: 102, at: 1400, participants: 1},
		kills:  []killRecord{{id: 100, at: 1380}, {id: 101, at: 1385}},
	})
	if l.core != 0 || len(l.wins[0]) != 1 {
		t.Fatalf("single fresh fight after exit must not immediately re-promote: core=%b wins=%d", l.core, len(l.wins[0]))
	}
}

func TestCoreLedgerSingleEvidenceExpiresAfterThreeMissedFights(t *testing.T) {
	var l coreLedger
	l.add(0, coreEvidence{
		fight:  10,
		target: conversionEvent{kind: "TurretKilled", id: 12, at: 200, participants: 1},
		kills:  []killRecord{{id: 10, at: 180}, {id: 11, at: 185}},
	})
	for k := range 3 {
		l.observeFight([]killRecord{
			{id: 30 + k*10, at: float64(360 + k*120), killer: 1 << 1, participants: (1 << 1) | (1 << 2) | (1 << 3), victim: 1 << 5},
		}, 0)
	}
	if len(l.wins[0]) != 0 {
		t.Fatalf("stale single evidence must clear after 3 missed teamfights, got %d", len(l.wins[0]))
	}
}

func TestCoreLedgerRevalidateWithdrawsTamperedEvidence(t *testing.T) {
	var l coreLedger
	raw := Raw{
		kills: []killRecord{
			{id: 10, at: 180, killer: 1, participants: 7, victim: 32},
			{id: 11, at: 185, killer: 2, participants: 7, victim: 64},
			{id: 20, at: 480, killer: 1, participants: 7, victim: 32},
			{id: 21, at: 485, killer: 2, participants: 7, victim: 64},
		},
		pushes: []conversionEvent{
			{kind: "TurretKilled", id: 12, at: 200, participants: 1},
			{kind: "TurretKilled", id: 22, at: 500, participants: 1},
		},
	}
	l.add(0, coreEvidence{fight: 10, target: raw.pushes[0], kills: raw.kills[:2]})
	l.add(0, coreEvidence{fight: 20, target: raw.pushes[1], kills: raw.kills[2:]})
	if l.core != 1 {
		t.Fatal("expected promotion")
	}
	if l.revalidate(raw) {
		t.Fatal("intact raw must not report change")
	}
	// Tamper target 0 -> drops to 1 evidence -> core withdrawn.
	raw.pushes[0].participants = 2
	if !l.revalidate(raw) || l.core != 0 || len(l.wins[0]) != 1 {
		t.Fatalf("tampered target must withdraw core: core=%b wins=%d", l.core, len(l.wins[0]))
	}
}
