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
	// Fight A: 3 allies (seats 1,2,3) get 2 kills, seat 0 is absent -> miss 1.
	l.observeFight([]killRecord{
		{id: 30, at: 600, killer: 1 << 1, participants: (1 << 1) | (1 << 2) | (1 << 3), victim: 1 << 5},
		{id: 31, at: 602, killer: 1 << 2, participants: (1 << 1) | (1 << 2) | (1 << 3), victim: 1 << 6},
	}, 0)
	// Fight B: the allies kill the player who killed seat 0. Seat 0 has no takedowns.
	l.observeFight([]killRecord{
		{id: 40, at: 720, killer: 1 << 5, participants: 1 << 5, victim: 1 << 0},
		{id: 41, at: 722, killer: 1 << 1, participants: (1 << 1) | (1 << 2) | (1 << 3), victim: 1 << 5},
	}, 0)
	if l.core != 1 || l.misses[0] != 2 {
		t.Fatalf("two missed fights must keep core with misses=2, got core=%b misses=%d", l.core, l.misses[0])
	}
	// Participating in a teamfight resets misses back to 0.
	l.observeFight([]killRecord{
		{id: 50, at: 840, killer: 1 << 1, participants: (1 << 0) | (1 << 1) | (1 << 2), victim: 1 << 5},
		{id: 51, at: 842, killer: 1 << 0, participants: (1 << 0) | (1 << 1) | (1 << 2), victim: 1 << 6},
	}, 0)
	if l.misses[0] != 0 || l.core != 1 {
		t.Fatalf("participation must reset misses, got misses=%d core=%b", l.misses[0], l.core)
	}
	// Three consecutive missed >=3-ally teamfights exit core and clear old evidence.
	for k := range 3 {
		l.observeFight([]killRecord{
			{id: 60 + k*10, at: float64(960 + k*120), killer: 1 << 1, participants: (1 << 1) | (1 << 2) | (1 << 3), victim: 1 << 5},
			{id: 61 + k*10, at: float64(962 + k*120), killer: 1 << 2, participants: (1 << 1) | (1 << 2) | (1 << 3), victim: 1 << 6},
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
			{id: 31 + k*10, at: float64(362 + k*120), killer: 1 << 2, participants: (1 << 1) | (1 << 2) | (1 << 3), victim: 1 << 6},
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
	if l.revalidate(indexEvidence(raw)) {
		t.Fatal("intact raw must not report change")
	}
	// Tamper target 0 -> drops to 1 evidence -> core withdrawn.
	raw.pushes[0].participants = 2
	if !l.revalidate(indexEvidence(raw)) || l.core != 0 || len(l.wins[0]) != 1 {
		t.Fatalf("tampered target must withdraw core: core=%b wins=%d", l.core, len(l.wins[0]))
	}
}

func TestCoreLedgerMixedPushAndEpicObjectiveDedup(t *testing.T) {
	var l coreLedger
	// Same fight (id=10) takes both a turret and a dragon -> deduplicates to 1 entry.
	l.add(0, coreEvidence{
		fight:  10,
		target: conversionEvent{kind: "TurretKilled", id: 12, at: 200, participants: 1},
		kills:  []killRecord{{id: 10, at: 180}, {id: 11, at: 185}},
	})
	l.add(0, coreEvidence{
		fight:  10,
		target: conversionEvent{kind: "DragonKill", id: 13, at: 215, participants: 1},
		kills:  []killRecord{{id: 10, at: 180}, {id: 11, at: 185}},
	})
	if l.core != 0 || len(l.wins[0]) != 1 {
		t.Fatalf("same fight with turret+dragon must count as 1 entry: core=%b wins=%d", l.core, len(l.wins[0]))
	}
	// Second independent fight (id=20) converts to Baron -> promotes!
	l.add(0, coreEvidence{
		fight:  20,
		target: conversionEvent{kind: "BaronKill", id: 22, at: 640, participants: 1},
		kills:  []killRecord{{id: 20, at: 590}, {id: 21, at: 595}},
	})
	if l.core != 1 || len(l.wins[0]) != 2 {
		t.Fatalf("fight->tower + fight->baron must promote: core=%b wins=%d", l.core, len(l.wins[0]))
	}
}

func TestProjectObjectivesParsesAssistersAndKeepsKillerOnMalformed(t *testing.T) {
	id := 42
	aliases := map[string]uint16{
		"ally0":  1 << 0,
		"ally1":  1 << 1,
		"enemy0": 1 << 5,
	}
	events := []wireEvent{
		{
			Name:    "DragonKill",
			ID:      &id,
			Time:    1191.2,
			Killer:  []byte(`"ally0"`),
			Assists: []byte(`["-2","ally1","enemy0"]`),
		},
	}
	got := projectObjectives(events, aliases)
	if len(got) != 1 || got[0].participants != (1<<0)|(1<<1) {
		t.Fatalf("expected killer + valid same-team assister, ignoring -2 and enemy: got=%+v", got)
	}
}

func TestObjective60sWindowAndHordeExclusion(t *testing.T) {
	var l coreLedger

	raw := Raw{
		kills: []killRecord{
			{id: 10, at: 100, killer: 1, participants: 7, victim: 32},
			{id: 11, at: 105, killer: 2, participants: 7, victim: 64},
			{id: 20, at: 280, killer: 1, participants: 7, victim: 32},
			{id: 21, at: 285, killer: 2, participants: 7, victim: 64},
		},
		objectives: []conversionEvent{
			// +45s after fight 1 (crosses 120s window boundary: 105+45 = 150 <= 165).
			{kind: "DragonKill", id: 12, at: 150, participants: 7},
			// +45s after fight 2 -> promotes seats 0, 1, 2.
			{kind: "BaronKill", id: 22, at: 330, participants: 7},
			// HordeKill must NOT enter coreLedger.
			{kind: "HordeKill", id: 13, at: 115, participants: 7},
		},
	}
	// At 120s the dragon is still in the future. Grubs never count.
	l.creditFight(raw, raw.kills[:2], 0, 120, 0)
	if len(l.wins[0]) != 0 {
		t.Fatal("credited early or minor objective")
	}
	l.creditFight(raw, raw.kills[:2], 0, 150, 0)
	if len(l.wins[0]) != 1 || l.wins[0][0].target.kind != "DragonKill" {
		t.Fatalf("expected +45s DragonKill to credit ledger and ignore HordeKill: %+v", l.wins[0])
	}
	l.creditFight(raw, raw.kills[2:], 0, 330, 0)
	if l.core != 7 {
		t.Fatalf("expected seats 0,1,2 promoted via two +45s epic objectives, got core=%b", l.core)
	}
}

func TestNetWinFilterRejectsLosingAndEvenTrades(t *testing.T) {
	// Losing 2-for-4 trade: allies get 2 kills, enemies get 4 kills -> allies must NOT be eligible.
	losing := []killRecord{
		{id: 1, at: 100, killer: 1 << 0, participants: 7, victim: 1 << 5},
		{id: 2, at: 101, killer: 1 << 1, participants: 7, victim: 1 << 6},
		{id: 3, at: 102, killer: 1 << 5, participants: 7 << 5, victim: 1 << 0},
		{id: 4, at: 103, killer: 1 << 6, participants: 7 << 5, victim: 1 << 1},
		{id: 5, at: 104, killer: 1 << 7, participants: 7 << 5, victim: 1 << 2},
		{id: 6, at: 105, killer: 1 << 5, participants: 7 << 5, victim: 1 << 3},
	}
	if got := eligibleSeats(losing, 0); got&31 != 0 || got&(7<<5) == 0 {
		t.Fatalf("losing side must be excluded and winning side eligible, got=%b", got)
	}
	// Even 2-for-2 trade: neither side has net win -> neither eligible.
	even := losing[:4]
	if got := eligibleSeats(even, 0); got != 0 {
		t.Fatalf("even 2-for-2 trade must not be eligible, got=%b", got)
	}
}

func TestOpeningExpectedCoreTransitionAToABToB(t *testing.T) {
	var c contributionWindows
	var live roster
	for i := range live {
		live[i].champion = 100 + i
		live[i].team = 1
		live[i].self = i == 1
		if i >= 5 {
			live[i].team = 2
		}
	}
	h := &handoff{
		hasOpening: true,
		coverage:   5,
		seats: map[int]coreSeat{
			100: {history: true, seeded: true, expected: true}, // A: opening expected core
			101: {history: true, seeded: false},                // B: non-seeded ally (self)
		},
	}
	// Stage 1 (<120s): opening seed shows A.
	c.ledger.seedExpected(&live, 1, true, h)
	if got := c.focusSide(&live, 1, true, h, 90); got != "seed5:100" {
		t.Fatalf("stage 1 want seed5:100, got %q", got)
	}
	// Stage 2 (>=120s, no live core yet): A persists with e marker.
	c.anchor = 120
	if got := c.focusSide(&live, 1, true, h, 121); got != "push:100e" {
		t.Fatalf("stage 2 want push:100e, got %q", got)
	}
	r := Runner{connection: 1, game: 1, contributions: c}
	r.recordReviewFocusLocked(&live, 1, nil)
	if r.ReviewStore().Load(1, 1) != nil {
		t.Fatal("expected core entered review")
	}
	// Stage 3: B (seat 1) promotes via 2 conversions while A still has 0 misses -> A(e) + B(sb).
	c.ledger.add(1, coreEvidence{fight: 10, target: conversionEvent{id: 12, at: 200}, kills: []killRecord{{id: 10, at: 180}, {id: 11, at: 185}}})
	c.ledger.add(1, coreEvidence{fight: 20, target: conversionEvent{id: 22, at: 320}, kills: []killRecord{{id: 20, at: 300}, {id: 21, at: 305}}})
	c.rotation.visible = c.ledger.core
	c.anchor = 360
	if got := c.focusSide(&live, 1, true, h, 361); got != "push:100e,101sb" {
		t.Fatalf("stage 3 want push:100e,101sb, got %q", got)
	}
	// Stage 4: A misses 3 consecutive >=3-ally teamfights (>=2 victims) -> A exits, B remains alone.
	for k := range 3 {
		c.ledger.observeFight([]killRecord{
			{id: 50 + k*10, at: float64(400 + k*120), killer: 1 << 1, participants: (1 << 1) | (1 << 2) | (1 << 3), victim: 1 << 5},
			{id: 51 + k*10, at: float64(402 + k*120), killer: 1 << 2, participants: (1 << 1) | (1 << 2) | (1 << 3), victim: 1 << 6},
		}, 0)
	}
	c.rotation.visible = c.ledger.core
	c.anchor = 720
	if got := c.focusSide(&live, 1, true, h, 721); got != "push:101sb" {
		t.Fatalf("stage 4 want push:101sb, got %q", got)
	}
}

func TestObserveFightRejectsSinglePickAndPenalizesTeamWipe(t *testing.T) {
	var l coreLedger
	l.add(0, coreEvidence{fight: 1, target: conversionEvent{id: 3, at: 100}, kills: []killRecord{{id: 1, at: 80}, {id: 2, at: 82}}})
	l.add(0, coreEvidence{fight: 11, target: conversionEvent{id: 13, at: 220}, kills: []killRecord{{id: 11, at: 200}, {id: 12, at: 202}}})
	// 3-man pick on a single victim (1 enemy dead) must NOT count as a teamfight.
	for k := range 3 {
		l.observeFight([]killRecord{
			{id: 30 + k*10, at: float64(300 + k*60), killer: 1 << 1, participants: (1 << 1) | (1 << 2) | (1 << 3), victim: 1 << 5},
		}, 0)
	}
	if l.core != 1 || l.misses[0] != 0 {
		t.Fatalf("3-man pick with 1 victim must not penalize split-pushing core: core=%b misses=%d", l.core, l.misses[0])
	}
	// 0-for-3 team wipe (3 allies die with 0 kills/assists) DOES count as a teamfight and exits after 3 wipes.
	for k := range 3 {
		l.observeFight([]killRecord{
			{id: 100 + k*10, at: float64(600 + k*120), killer: 1 << 5, participants: 1 << 5, victim: 1 << 0},
			{id: 101 + k*10, at: float64(601 + k*120), killer: 1 << 5, participants: 1 << 5, victim: 1 << 1},
			{id: 102 + k*10, at: float64(602 + k*120), killer: 1 << 6, participants: (1 << 5) | (1 << 6), victim: 1 << 2},
		}, 0)
	}
	if l.core != 0 || len(l.wins[0]) != 0 {
		t.Fatalf("3 consecutive 0-for-3 team wipes must exit core: core=%b wins=%d", l.core, len(l.wins[0]))
	}
}

func TestTransientPollFailurePreservesLedger(t *testing.T) {
	var c contributionWindows
	c.ledger.add(0, coreEvidence{fight: 1, target: conversionEvent{id: 3, at: 100}, kills: []killRecord{{id: 1, at: 80}, {id: 2, at: 82}}})
	c.ledger.add(0, coreEvidence{fight: 11, target: conversionEvent{id: 13, at: 220}, kills: []killRecord{{id: 11, at: 200}, {id: 12, at: 202}}})
	// Empty Raw{} from a failed poll must NOT wipe the ledger.
	if c.ledger.revalidate(indexEvidence(Raw{})) {
		t.Fatal("empty poll Raw{} must not withdraw ledger")
	}
	// Empty timeline during a brief disconnect must preserve ledger and sealedEvents.
	c.sealedEvents = map[int]struct{}{1: {}}
	c.observe(&timeline{}, 1, 2, Raw{})
	if c.ledger.core != 1 || len(c.ledger.wins[0]) != 2 || len(c.sealedEvents) != 1 {
		t.Fatalf("transient disconnect must preserve ledger and sealedEvents: core=%b wins=%d sealed=%d", c.ledger.core, len(c.ledger.wins[0]), len(c.sealedEvents))
	}
}

func TestIsolatedKillCannotWinAnEvenFight(t *testing.T) {
	group := []killRecord{
		{id: 1, killer: 1, victim: 32, participants: 7},
		{id: 2, killer: 2, victim: 64, participants: 7},
		{id: 3, killer: 128, victim: 1, participants: 224},
		{id: 4, killer: 128, victim: 2, participants: 224},
		{id: 5, killer: 8, victim: 256, participants: 8},
	}
	if eligibleSeats(group, 0) != 0 {
		t.Fatal("isolated teammate's solo kill upgraded a tied 2-for-2")
	}
	group[4].participants |= 4
	if eligibleSeats(group, 0) != 7 {
		t.Fatal("a verified connecting assist should establish a 3-for-2")
	}
	if eligibleSeats(group, 4) != 0 {
		t.Fatal("uncertain assist cannot link the third kill")
	}
}

func TestWithdrawnPromotionDoesNotReopenExpectation(t *testing.T) {
	var l coreLedger
	var live roster
	live[0].champion, live[0].team = 103, 1
	h := &handoff{hasOpening: true, seats: map[int]coreSeat{103: {expected: true}}}
	l.seedExpected(&live, 1, true, h)
	if l.expected != 1 {
		t.Fatal("missing opening expectation")
	}
	for _, id := range []int{10, 20} {
		l.add(0, coreEvidence{fight: id, kills: []killRecord{{id: id}}, target: conversionEvent{id: id + 2}})
	}
	if l.core != 1 || l.expected != 0 {
		t.Fatal("expected confirmed promotion")
	}
	l.revalidate(indexEvidence(Raw{kills: []killRecord{}}))
	l.seedExpected(&live, 1, true, h)
	if l.expected != 0 || l.core != 0 {
		t.Fatal("withdrawn promotion revived a stale opening expectation")
	}
}

func TestUnconnectedPicksCannotRetireACore(t *testing.T) {
	for _, enemy := range []bool{false, true} {
		side, other := uint16(1), uint16(32)
		if enemy {
			side, other = other, side
		}
		l := coreLedger{expected: side}
		for k := range 3 {
			l.observeFight([]killRecord{
				{id: 10*k + 1, killer: 2 * side, participants: 6 * side, victim: other},
				{id: 10*k + 2, killer: 8 * side, participants: 8 * side, victim: 2 * other},
			}, 0)
		}
		if l.expected != side || l.misses != [10]uint8{} {
			t.Fatal("unrelated picks were counted as an absence")
		}
	}
	// A later assist joins two groups only while that seat is reliable.
	group := []killRecord{
		{id: 1, killer: 2, participants: 6, victim: 32},
		{id: 2, killer: 8, participants: 8, victim: 64},
		{id: 3, killer: 8, participants: 12, victim: 128},
	}
	if _, sides := fightParticipation(group, 0); sides != 3 {
		t.Fatal("later link not recognised")
	}
	if _, sides := fightParticipation(group, 4); sides != 0 {
		t.Fatal("unverified assist joined independent picks")
	}
}
