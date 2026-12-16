package livegame

import (
	"leaguepingo/internal/core"
	"testing"
	"time"
)

func enemyOpening(t *testing.T) (*Runner, core.Snapshot, core.Snapshot, *handoff) {
	t.Helper()
	r, d, g := bindingFixture(t)
	g.UpdatedAt = time.Unix(100, 0)
	policy, _ := trialCarry()
	h := r.bindOpening(d, g, false, policy, 10, 8)
	if h == nil || h.coverage != 0 {
		t.Fatal("expected no initial enemy history")
	}
	for i, row := range openingRows(92, 71, 65, 58, 50) {
		g.Participants[5+i].Scout = row.Scout
	}
	g.UpdatedAt = g.UpdatedAt.Add(time.Second)
	return r, d, g, h
}

func enemyInterval(h *handoff, id, n int) {
	w := replayCarry(id, n, 90)
	w.generation = h.generation
	w.allied = false
	h.advance(h.generation, w.start, w.end, []carryWindow{w})
}

func TestLateHistoryKeepsLiveEvidence(t *testing.T) {
	r, d, g, h := enemyOpening(t)
	leader, rising := g.Participants[5].ChampionID, g.Participants[6].ChampionID
	enemyInterval(h, rising, 0)
	before := h.seats[rising].previous
	if !h.refresh(r, d, g) || h.coverage != 5 || !h.seats[leader].expected || h.seats[rising].previous != before {
		t.Fatal("lost live window")
	}
	enemyInterval(h, rising, 1)
	if !h.reviewSurprise(rising) || h.seats[leader].expected || !h.seats[rising].current {
		t.Fatal("missing handoff")
	}
	kept := h.seats[rising]
	g.UpdatedAt = g.UpdatedAt.Add(time.Second)
	for i, row := range openingRows(50, 99, 40, 30, 20) {
		g.Participants[5+i].Scout = row.Scout
	}
	if !h.refresh(r, d, g) || h.seats[rising] != kept || !h.reviewSurprise(rising) {
		t.Fatal("late scores rewrote opening")
	}
	g.Participants[6].IdentityState = core.IdentityUnavailable
	g.UpdatedAt = g.UpdatedAt.Add(time.Second)
	if !h.refresh(r, d, g) || h.reviewSurprise(rising) || !h.seats[rising].current || h.coverage != 4 {
		t.Fatal("withdrawal affected live core")
	}
}

func TestNoRetrospectiveOpening(t *testing.T) {
	for _, gap := range []bool{false, true} {
		r, d, g, h := enemyOpening(t)
		id := g.Participants[6].ChampionID
		enemyInterval(h, id, 0)
		if gap {
			h.advance(h.generation, 120, 240, nil)
		} else {
			enemyInterval(h, id, 1)
		}
		if !h.refresh(r, d, g) || h.coverage != 0 || h.hasOpening || h.reviewSurprise(id) || h.seats[id].current == gap {
			t.Fatal("late history reactivated", gap)
		}
	}
}

func TestOpeningRefreshScopeAndOrdering(t *testing.T) {
	r, d, g, h := enemyOpening(t)
	for _, mutate := range []func(*core.Snapshot){
		func(s *core.Snapshot) { s.UpdatedAt = h.binding.updated },
		func(s *core.Snapshot) { s.ConnectionID++ },
		func(s *core.Snapshot) { s.Generation++ },
		func(s *core.Snapshot) { s.GameID++ },
		func(s *core.Snapshot) { s.QueueID = 440 },
	} {
		bad := g
		mutate(&bad)
		if h.refresh(r, d, bad) || h.coverage != 0 {
			t.Fatal("invalid update accepted")
		}
	}
	if !h.refresh(r, d, g) || h.refresh(r, d, g) {
		t.Fatal("duplicate not rejected")
	}
	r.generation++
	g.UpdatedAt = g.UpdatedAt.Add(time.Second)
	if h.refresh(r, d, g) {
		t.Fatal("runner replaced")
	}
}
