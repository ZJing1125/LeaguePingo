package livegame

import (
	"leaguepingo/internal/core"
	"math"
	"slices"
	"testing"
)

func openingRows(scores ...float64) []core.Participant {
	var rows []core.Participant
	for i, v := range scores {
		a := &core.PlayerAnalysis{Version: 5, State: "ready", Score: &v, ScoredGames: 10}
		q := core.ScoutQueue{QueueID: 420, Analysis: a, FetchStatus: core.StatusSuccess}
		rows = append(rows, core.Participant{ChampionID: i + 1, Team: "ally", IdentityState: core.IdentityKnown, Scout: &core.ScoutReport{Queues: []core.ScoutQueue{q}}})
	}
	return rows
}

func trialOpening(rows []core.Participant) *handoff {
	p, _ := trialCarry()
	return opening(rows, 420, 1, true, p, 10, 8)
}

func TestOpeningGroup(t *testing.T) {
	for _, tc := range []struct {
		scores []float64
		count  int
	}{
		{[]float64{92, 71, 65, 58, 50}, 1}, {[]float64{92, 89, 68, 61, 55}, 2},
		{[]float64{85, 83, 81, 63, 55}, 3}, {[]float64{61, 60, 59, 58, 57}, 0},
		{[]float64{90, 90, 70, 65, 50}, 2}, {[]float64{76, 68, 58, 50, 42}, 2},
		{[]float64{76, 68, 58.1, 50, 42}, 0}, {[]float64{91, 85, 79, 73, 30}, 0},
	} {
		rows := openingRows(tc.scores...)
		slices.Reverse(rows)
		h := trialOpening(rows)
		for id, s := range h.seats {
			if s.current || s.expected != (id <= tc.count) {
				t.Fatal(tc, id, s)
			}
		}
	}
	rows := openingRows(95, 90, 76, 62, 58)
	rows[0].IdentityState = core.IdentityUnavailable
	rows[1].Scout.Queues[0].QueueID = 440
	h := trialOpening(rows)
	if h.coverage != 3 || !h.seats[3].expected {
		t.Fatal(h)
	}
	for _, v := range []float64{math.NaN(), 101, -1} {
		rows[2].Scout.Queues[0].Analysis.Score = &v
		h = trialOpening(rows)
		if h.coverage != 2 || h.hasOpening {
			t.Fatal(h)
		}
	}
	rows[0] = rows[1]
	if trialOpening(rows) != nil {
		t.Fatal("duplicate champion")
	}
}

func replayCarry(id, n int, score int) carryWindow {
	_, w := trialCarry()
	w.allied = true
	w.start, w.end = n*120, (n+1)*120
	w.champion = id
	v := carryScore{score, true}
	w.factors = carryFactors[carryScore]{v, v, v, v, v}
	w.proofs[teamfight].group = uint64(n + 1)
	return w
}

func TestHandoffSharedCoreAndExit(t *testing.T) {
	rows := openingRows(92, 71, 65, 58, 50)
	rows[2].IdentityState = core.IdentityUnavailable
	h := trialOpening(rows)
	for i := 0; i < 4; i++ {
		a := replayCarry(1, i, 60)
		a.steady = i < 2
		b := replayCarry(2, i, 90)
		c := replayCarry(3, i, 90)
		if i < 2 {
			c = replayCarry(3, i, 35)
		}
		batch := []carryWindow{a, b, c}
		for range 2 {
			h.advance(1, a.start, a.end, batch)
		}
		if h.seats[1].current != (i == 1 || i == 2) || h.seats[2].current != (i >= 1) || h.seats[3].current != (i == 3) {
			t.Fatal(i, h)
		}
		if h.reviewSurprise(2) != (i >= 1) || h.reviewSurprise(3) {
			t.Fatal("wrong historical comparison")
		}
	}
	h.advance(1, 480, 600, nil)
	for _, s := range h.seats {
		if s.current || s.expected {
			t.Fatal("stale core")
		}
	}
}

func TestHandoffIncompleteAndForeignEvidence(t *testing.T) {
	h := trialOpening(openingRows(92, 71, 65, 58, 50))
	for n := 0; n < 2; n++ {
		w := replayCarry(1, n, 90)
		h.advance(1, w.start, w.end, []carryWindow{w})
	}
	w := replayCarry(1, 2, 20)
	w.allied = false
	h.advance(1, w.start, w.end, []carryWindow{w})
	if h.end != 240 {
		t.Fatal("cross-team window")
	}
	for n := 2; n <= 4; n++ {
		w = replayCarry(1, n, 20)
		if n == 3 {
			w.factors.finish = carryScore{}
		}
		h.advance(1, w.start, w.end, []carryWindow{w})
		if !h.seats[1].current || h.seats[1].reasons != ([routeCount]bool{}) {
			t.Fatal(n, h)
		}
	}
	w = replayCarry(1, 6, 90)
	h.advance(1, w.start, w.end, []carryWindow{w})
	if h.seats[1].current || h.seats[1].expected {
		t.Fatal("restarted from history")
	}
}

func TestOpeningQueueAndSampleBoundaries(t *testing.T) {
	rows := openingRows(92, 71, 65, 58, 50)
	for _, tc := range []struct {
		games  int
		status core.FetchStatus
		ok     bool
	}{
		{4, core.StatusSuccess, false}, {5, core.StatusSuccess, true}, {15, core.StatusSuccess, true},
		{20, core.StatusSuccess, true}, {21, core.StatusSuccess, false}, {19, core.StatusPending, false}, {20, core.StatusPending, true},
		{15, core.StatusTimeoutOrError, false},
	} {
		q := &rows[0].Scout.Queues[0]
		q.Analysis.ScoredGames = tc.games
		q.FetchStatus = tc.status
		if got := trialOpening(rows).seats[1].expected; got != tc.ok {
			t.Fatal(tc, got)
		}
	}
	rows[0].Scout.Queues[0].Analysis.Version = 4
	rows[0].Scout.Queues[0].FetchStatus = core.StatusSuccess
	if trialOpening(rows).seats[1].history {
		t.Fatal("old model seeded opening")
	}
}

func TestEnemyCoreWithoutHistory(t *testing.T) {
	rows := openingRows(92, 71, 65, 58, 50)
	for i := range rows {
		rows[i].Team = "enemy"
		rows[i].IdentityState = core.IdentityUnavailable
	}
	p, _ := trialCarry()
	h := opening(rows, 440, 1, false, p, 10, 8)
	if h.coverage != 0 || h.hasOpening {
		t.Fatal("history invented")
	}
	for n := 0; n < 3; n++ {
		w := replayCarry(1, n, 90)
		w.allied = false
		if n == 1 {
			w.proofs[teamfight].group = 1
		}
		h.advance(1, w.start, w.end, []carryWindow{w})
		if h.seats[1].current != (n == 2) || h.reviewSurprise(1) {
			t.Fatal(n, h)
		}
	}
}

func TestCoreRotationAndRetractableSurprise(t *testing.T) {
	h := trialOpening(openingRows(92, 71, 65, 58, 50))
	// A leads, B joins, A loses support while C emerges, then B fades.
	for n, mask := range []int{1, 3, 6, 6, 4, 4} {
		var batch []carryWindow
		for id := 1; id <= 3; id++ {
			score := 20
			if mask&(1<<(id-1)) != 0 {
				score = 90
			}
			batch = append(batch, replayCarry(id, n, score))
		}
		h.advance(1, n*120, (n+1)*120, batch)
		var got int
		for id, s := range h.seats {
			if s.current {
				got |= 1 << (id - 1)
			}
		}
		if got != []int{0, 1, 3, 6, 6, 4}[n] {
			t.Fatalf("window %d mask %d", n, got)
		}
		if h.reviewSurprise(1) || h.reviewSurprise(2) != (n == 2 || n == 3) || h.reviewSurprise(3) != (n >= 3) {
			t.Fatalf("surprise %d", n)
		}
	}
	h.advance(1, 720, 840, nil)
	if h.reviewSurprise(3) || h.seats[3].current || h.seats[3].weak {
		t.Fatal("interruption treated as weakness or retained stale lead")
	}
}
