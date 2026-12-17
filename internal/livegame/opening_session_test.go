package livegame

import (
	"context"
	"leaguepingo/internal/core"
	"testing"
	"time"
)

func TestRunnerOpeningArrivalOrders(t *testing.T) {
	for _, late := range []bool{false, true} {
		_, _, g := bindingFixture(t)
		g.UpdatedAt = time.Now()
		feed := &feedReader{make(chan Raw, 1)}
		events := make(chan Snapshot, 10)
		r := NewRunner(context.Background(), feed, func(_ string, v any) { events <- v.(Snapshot) })
		t.Cleanup(r.Close)
		scores := openingRows(92, 71, 65, 58, 50)
		supply := func() {
			for i, p := range scores {
				g.Participants[5+i].Scout = p.Scout
			}
		}
		if !late {
			supply()
		}
		r.Observe(g)
		if (<-events).Status != "loading" {
			t.Fatal("missing load")
		}
		feed.reads <- readTen(t, tenRows(true))
		select {
		case <-events:
		case <-time.After(3 * time.Second):
			t.Fatal("missing live read")
		}
		check := func(want int) {
			t.Helper()
			r.mu.Lock()
			defer r.mu.Unlock()
			pair := r.opening.active
			if pair == nil || pair.enemies.coverage != want || pair.enemies.hasOpening != (want == 5) || pair.allies.coverage != 0 {
				t.Fatal("unexpected coverage", want)
			}
		}
		if late {
			check(0)
			supply()
			g.UpdatedAt = g.UpdatedAt.Add(time.Second)
			r.Observe(g)
		}
		check(5)
		stale := g
		stale.UpdatedAt = g.UpdatedAt.Add(-time.Second)
		stale.Participants = nil
		r.Observe(stale)
		check(5)
		g.Participants[5].IdentityState = core.IdentityUnavailable
		g.Generation++
		r.Observe(g)
		check(4)
		exit := g
		exit.Generation++
		exit.Phase = "Reconnect"
		r.Observe(exit)
		r.Observe(g)
		r.mu.Lock()
		clear := r.opening == (openingSession{}) && r.game == 0
		r.mu.Unlock()
		if !clear {
			t.Fatal("stale callback revived session")
		}
		g.Generation = exit.Generation + 1
		r.Observe(g)
		r.Close()
		if r.opening != (openingSession{}) {
			t.Fatal("closed with pending scores")
		}
	}
}

func TestOpeningSessionInterruption(t *testing.T) {
	r, _, g := bindingFixture(t)
	r.observeOpeningLocked(g)
	if r.opening.active == nil {
		t.Fatal("missing pair")
	}
	r.emit = func(string, any) {}
	r.recordLocked(Raw{}, Snapshot{Status: "unavailable"}, time.Now())
	if !r.opening.interrupted || r.opening.active != nil {
		t.Fatal("stale projection")
	}
	r.observeOpeningLocked(g)
	raw := readTen(t, tenRows(false))
	r.recordLocked(raw, normalize(raw, g.QueueID, nil), time.Now())
	if r.opening.active != nil {
		t.Fatal("restarted history after lost continuity")
	}
}

func TestOpeningSameSecondCorrectionAndExpiredRing(t *testing.T) {
	r, _, g := bindingFixture(t)
	r.emit = func(string, any) {}
	r.observeOpeningLocked(g)
	original := r.opening.active
	raw := readTen(t, tenRows(false))
	*raw.Game.Time = 400
	raw.roster[0].level++
	s := normalize(raw, g.QueueID, nil)
	r.recordLocked(raw, s, r.history.last)
	if original == nil || r.opening.active != original {
		t.Fatal("ordinary correction reset opening")
	}
	r.recordLocked(raw, s, r.history.last.Add(observationLifetime))
	if r.opening.active != nil || !r.opening.interrupted {
		t.Fatal("expired same-second ring retained opening")
	}
}
