package livegame

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"leaguepingo/internal/core"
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

func TestOpeningExpiresOnBothSurfacesWithoutInventingSuccessor(t *testing.T) {
	for _, start := range []int{118, 120} {
		r, _, game := bindingFixture(t)
		r.history = timeline{}
		r.connection, r.game = game.ConnectionID, game.GameID
		r.emit = func(string, any) {}
		scores := openingRows(92, 92, 65, 58, 50)
		for i := range game.Participants {
			game.Participants[i].Scout = scores[i%5].Scout
		}
		game.Participants[5].IdentityState = core.IdentityUnavailable
		r.observeOpeningLocked(game)
		raw := readTen(t, tenRows(true))
		for second := start; second <= 122; second++ {
			*raw.Game.Time = float64(second)
			r.recordLocked(raw, normalize(raw, game.QueueID, nil), time.Now())
			s := r.Snapshot()
			if second == 119 {
				var packet *NativeQuick
				r.PublishNativeHold(game.ConnectionID, game.GameID, true, func(p *NativeQuick) { packet = p })
				if packet == nil || s.Focus == nil || packet.Rows["allies"] != s.Focus.Allies || packet.Rows["opponents"] != s.Focus.Opponents {
					t.Fatal("opening not shared")
				}
				if !strings.HasPrefix(s.Focus.Allies, "seed5:") || strings.Count(s.Focus.Allies, ",") != 1 ||
					s.Focus.Opponents != fmt.Sprintf("seed4:%d", game.Participants[6].ChampionID) {
					t.Fatal("tied or hidden scores mishandled", s.Focus)
				}
			}
			if second >= 120 {
				if start == 120 && (s.Focus != nil || r.quick.Focus != [2]string{} || r.hold.frame.Facts.Focus != [2]string{}) {
					t.Fatal("late join invented opening baseline", start, second)
				}
				if start == 118 {
					if s.Focus == nil || !strings.HasPrefix(s.Focus.Allies, "push:") || !strings.Contains(s.Focus.Allies, "e") ||
						s.Focus.Opponents != fmt.Sprintf("push:%de", game.Participants[6].ChampionID) {
						t.Fatalf("opening expected core must persist past 120s with e marker: %+v", s.Focus)
					}
				}
			}
		}
		if start == 120 && r.opening.active.allies.hasOpening {
			t.Fatal("late join gained retrospective surprise baseline")
		}
	}
}

func TestRoleRecoversWithoutRecreatingOpening(t *testing.T) {
	r, _, game := bindingFixture(t)
	r.emit = func(string, any) {}
	for i, p := range game.Participants {
		if p.Key == game.SelfKey {
			game.Participants[i].Position = "jungle"
		}
	}
	r.observeOpeningLocked(game)
	r.recordLocked(Raw{}, Snapshot{Status: "unavailable"}, time.Now())
	r.observeOpeningLocked(game)
	raw := readTen(t, tenRows(false))
	raw.mapSides = map[int]string{7: "self"}
	raw.Events.Events = []Event{{7, "DragonKill", 505}}
	for sec := 400; sec <= 521; sec++ {
		*raw.Game.Time = float64(sec)
		r.recordLocked(raw, normalize(raw, game.QueueID, nil), time.Now())
	}
	f := r.Snapshot().Focus
	if r.opening.active != nil || f == nil || f.Role != "jungle" || f.Feedback != "objectiveClean" || f.Allies != "" || f.Opponents != "" {
		t.Fatalf("lost role or revived opening: %+v", f)
	}
	r.recordLocked(Raw{}, Snapshot{Status: "unavailable"}, time.Now())
	*raw.Game.Time = 522
	r.recordLocked(raw, normalize(raw, game.QueueID, nil), time.Now())
	if f := r.Snapshot().Focus; f != nil && f.Role != "" {
		t.Fatal("unverified role after second interruption")
	}
}

func TestUpdatedOpeningLeaderSurvivesHandoffAndSkippedSecond(t *testing.T) {
	r, _, g := bindingFixture(t)
	r.history = timeline{}
	r.connection, r.game = g.ConnectionID, g.GameID
	r.emit = func(string, any) {}
	raw := readTen(t, tenRows(true))
	publish := func(second int) {
		*raw.Game.Time = float64(second)
		r.recordLocked(raw, normalize(raw, g.QueueID, nil), time.Now())
	}
	supply := func(lead int) {
		scores := openingRows(92, 71, 65, 58, 50)
		for i := 0; i < 5; i++ {
			g.Participants[i].Scout = scores[(i-lead+5)%5].Scout
		}
		g.UpdatedAt = g.UpdatedAt.Add(time.Second)
		r.observeOpeningLocked(g)
		r.refreshFocus()
	}
	supply(0)
	publish(0)
	for sec := 1; sec < 120; sec++ {
		publish(sec)
	}
	supply(1)
	if !strings.HasPrefix(r.quick.Focus[0], "seed5:") {
		t.Fatal("no revised seed", r.quick.Focus)
	}
	want := "push:" + strings.TrimPrefix(r.quick.Focus[0], "seed5:") + "e"
	for _, sec := range []int{121, 122, 123} {
		publish(sec)
		if r.quick.Focus[0] != want {
			t.Errorf("at %d revised expectation = %q, want %q", sec, r.quick.Focus[0], want)
		}
	}
}
