package livegame

import (
	"slices"
	"testing"
)

func TestRunnerReviewSummaryMatchesScopeAndClears(t *testing.T) {
	r := &Runner{connection: 3, game: 42}
	var live roster
	pair := &openingPair{allies: &handoff{hasOpening: true, seats: map[int]coreSeat{103: {history: true}}}}
	for i, id := range []int{103, 222, 238} {
		live[i].champion = id
		if i < 2 {
			live[i].team = 1
		}
		for _, fight := range []int{1, 11} {
			r.contributions.ledger.add(i, coreEvidence{fight: fight, kills: []killRecord{{id: fight}}, target: conversionEvent{id: fight + 2}})
		}
	}
	r.contributions.refreshVisible()
	r.recordReviewFocusLocked(&live, 1, pair)
	got := r.ReviewStore().Load(3, 42)
	if got == nil || !slices.Equal(got.AllyPushChampions, []int{103, 222}) ||
		!slices.Equal(got.AllySurpriseChampions, []int{103}) ||
		!slices.Equal(got.EnemyPushChampions, []int{238}) {
		t.Fatalf("unexpected review summary: %+v", got)
	}
	if r.ReviewStore().Load(3, 99) != nil || r.ReviewStore().Load(4, 42) != nil {
		t.Fatal("review summary must not leak across connection or game")
	}
	r.contributions.ledger = coreLedger{}
	r.contributions.refreshVisible()
	pair.allies.hasOpening = false
	r.reviewMem.retractSurprises(pair.allies)
	after := r.ReviewStore().Load(3, 42)
	if after == nil || len(after.AllySurpriseChampions) != 0 || len(after.AllyPushChampions) != 2 || len(got.AllySurpriseChampions) != 1 {
		t.Fatal("withdrawal should drop retired surprise only, preserving prior snapshot")
	}
	r.Close()
	if r.ReviewStore().Load(3, 42) != nil {
		t.Fatal("closed runner must return nil review summary")
	}
}

func TestReviewKeepsNaturalExitButRetractsMergedFight(t *testing.T) {
	r := Runner{connection: 1, game: 2}
	var live roster
	live[0].champion, live[0].team = 103, 1
	raw := Raw{roster: &live}
	addConversion(&raw, 10, 10, 1, 1)
	addConversion(&raw, 60, 20, 1, 1)
	l := &r.contributions.ledger
	for group, nextAt := range fights(raw.kills) {
		l.creditFight(raw, group, 0, 110, nextAt)
	}
	r.contributions.refreshVisible()
	r.recordReviewFocusLocked(&live, 1, nil)
	for i := range 3 {
		l.observeFight([]killRecord{{id: 30 + 2*i, killer: 2, participants: 14, victim: 32}, {id: 31 + 2*i, killer: 4, participants: 14, victim: 64}}, 0)
	}
	r.contributions.checkProofs(Raw{}, &r.reviewMem)
	if l.core != 0 || r.ReviewStore().Load(1, 2) == nil {
		t.Fatal("natural exit must keep historical contribution")
	}
	for group, nextAt := range fights(raw.kills) {
		l.creditFight(raw, group, 0, 110, nextAt)
	}
	if len(l.wins[0]) > 0 {
		t.Fatal("retired credit was replayed")
	}
	raw.kills = append(raw.kills, killRecord{at: 35, id: 100, killer: 1, participants: 7, victim: 128})
	r.contributions.checkProofs(raw, &r.reviewMem)
	if r.ReviewStore().Load(1, 2) != nil {
		t.Fatal("late bridging event left a false two-fight badge")
	}
}

func TestReviewSignalConfirmationAndCorrection(t *testing.T) {
	r := Runner{connection: 1, game: 2}
	r.recordReviewFocusLocked(&roster{}, 1, nil)
	raw := Raw{}
	raw.Events.Events = []Event{{0, "GameStart", 1}, {1, "DragonKill", 350}}
	raw.mapSides = map[int]string{1: "allies"}
	s := Snapshot{Status: "active", Mode: "rift", GameTime: 400}
	cur := SituationSummary{Reversal: true, State: "lead", Growth: "accelerate"}
	for i := range 4 {
		s.GameTime = 400 + i
		r.reviewMem.observeSignals(raw, s, cur)
		got := r.reviewStore.Load(1, 2)
		if got == nil || len(got.Nodes) != 1+i/3 || got.Nodes[0].Second != 400 {
			t.Fatal(got)
		}
		got.Nodes[0].Second = 0
	}
	raw.mapSides[1] = "opponents"
	s.GameTime++
	r.reviewMem.observeSignals(raw, s, SituationSummary{})
	if r.reviewStore.Load(1, 2) != nil {
		t.Fatal("corrected signal survived")
	}
}

func TestExpectedExitNeedsThreeProvenFights(t *testing.T) {
	r := Runner{connection: 1, game: 2}
	r.quick.Recent.End = 370
	l := &r.contributions.ledger
	l.expected = 1
	live := roster{{champion: 103, team: 1}}
	pair := &openingPair{allies: &handoff{hasOpening: true, seats: map[int]coreSeat{103: {seeded: true}}}}
	for i := range 3 {
		l.observeFight([]killRecord{{id: 10 + 2*i, killer: 2, participants: 14, victim: 32}, {id: 11 + 2*i, killer: 4, participants: 14, victim: 64}}, 0)
		r.recordReviewFocusLocked(&live, 1, pair)
		if i < 2 && r.reviewStore.Load(1, 2) != nil {
			t.Fatal("early exit")
		}
	}
	got := r.reviewStore.Load(1, 2)
	if got == nil || len(got.Nodes) != 1 || got.Nodes[0].Kind != "exit" {
		t.Fatal(got)
	}
	r.contributions.checkProofs(Raw{kills: []killRecord{}}, &r.reviewMem)
	if r.reviewStore.Load(1, 2) != nil {
		t.Fatal("exit survived withdrawal")
	}
}
