package engine

import (
	"context"
	"testing"

	"leaguepingo/internal/core"
)

func reviewSnapshot(gameID int64) core.Snapshot {
	players := fullTestRoster()
	return core.Snapshot{ConnectionID: 7, Connected: true, Phase: "InProgress", Stage: "in-game", Region: "CN", GameID: gameID, SelfKey: players[0].Key, QueueID: 420, Participants: players}
}

func TestReviewStateKeepsPublishedViewsImmutable(t *testing.T) {
	var reviews reviewState
	snapshot := reviewSnapshot(42)
	reviews.live = &core.LiveReviewStore{}
	reviews.live.Publish(7, 42, &core.LiveReviewSummary{AllyPushChampions: []int{103}})
	reviews.observe(snapshot)
	snapshot.Phase = "EndOfGame"
	frozen := reviews.observe(snapshot)
	if frozen == nil || frozen.State != "waiting" || frozen.ModelVersion != core.ScoutStatsVersion {
		t.Fatal("finished candidate was not frozen")
	}
	ctx, cancel, token := reviews.begin()
	defer cancel()
	detail := core.MatchDetail{GameID: 42, Partial: true, Players: []core.MatchPlayer{{ParticipantID: 1, Target: true}}}
	reviews.live.Publish(7, 42, nil)
	if !reviews.merge(42, token, 7, detail, false) {
		t.Fatal("valid automatic partial result not accepted")
	}
	partial, _ := reviews.view()
	if partial.Result == nil || partial.State != "waiting" || frozen.Result != nil || partial.LiveJudgments == nil || len(partial.LiveJudgments.AllyPushChampions) != 1 {
		t.Fatal("partial update modified a previously published review or dropped live judgments")
	}
	reviews.stop()
	stopped, nextToken := reviews.view()
	if ctx.Err() != context.Canceled || nextToken == token || stopped.State != "partial" || partial.State != "waiting" {
		t.Fatal("stop changed an old view or failed to cancel/invalidate the task")
	}
	detail.Partial = false
	if reviews.merge(42, token, 7, detail, false) || reviews.finish(42, token) {
		t.Fatal("cancelled task changed the component")
	}
	// A new game retains the last completed review until it actually finishes.
	next := reviewSnapshot(43)
	reviews.observe(next)
	retained, _ := reviews.view()
	if retained.GameID != 42 {
		t.Fatal("new live candidate overwrote the archived game")
	}
	next.Phase = "EndOfGame"
	reviews.observe(next)
	if reviews.finish(42, token) {
		t.Fatal("old completion applied to the new review")
	}
	latest, _ := reviews.view()
	if latest.GameID != 43 || latest.State != "waiting" || latest.Result != nil {
		t.Fatal("new review inherited an old result/state")
	}
}

func TestReviewStateRequiresCompletionAndVerifiedNoneOwner(t *testing.T) {
	var reviews reviewState
	snapshot := reviewSnapshot(42)
	self := snapshot.SelfKey
	reviews.observe(snapshot)
	for _, state := range []struct {
		connected bool
		phase     string
		self      string
	}{{false, "EndOfGame", self}, {true, "Reconnect", self}, {true, "WatchInProgress", self}, {true, "None", ""}} {
		snapshot.Connected, snapshot.Phase, snapshot.SelfKey = state.connected, state.phase, state.self
		if reviews.observe(snapshot) != nil {
			t.Fatal("non-completion archived a game")
		}
		if frozen, _ := reviews.view(); frozen != nil {
			t.Fatal("non-completion exposed a review")
		}
	}
	snapshot.Phase, snapshot.SelfKey = "None", self
	if reviews.observe(snapshot) == nil {
		t.Fatal("verified normal return home lost the finished game")
	}
	snapshot.Phase, snapshot.SelfKey = "Lobby", "different-verified-account"
	reviews.observe(snapshot)
	if review, _ := reviews.view(); review != nil {
		t.Fatal("review leaked across account ownership")
	}
}

func TestOpeningReviewFillsPendingWithoutReplacingKnownSeats(t *testing.T) {
	var r reviewState
	s := reviewSnapshot(42)
	s.ScoutQueue = 420
	a, b := s.Participants[0].Key, s.Participants[1].Key
	s.Participants[0].TeamRating = &core.TeamRating{Label: "first"}
	s.Participants[1].TeamRating = &core.TeamRating{Label: "评分待齐"}
	r.observe(s)
	s.Participants[0].DisplayName = "changed"
	s.Participants[0].TeamRating = &core.TeamRating{Label: "later"}
	s.Participants[1].TeamRating = &core.TeamRating{Label: "filled"}
	s.Participants[1].HistoryState = core.HistoryReady
	s.Participants[0], s.Participants[1] = s.Participants[1], s.Participants[0]
	r.observe(s)
	s.Phase = "EndOfGame"
	got := r.observe(s).Participants
	if len(got) != 10 || got[0].Key != a || got[0].DisplayName == "changed" || got[0].TeamRating.Label != "first" || got[1].Key != b || got[1].TeamRating.Label != "filled" || got[1].HistoryState != core.HistoryReady {
		t.Fatal("opening seats replaced or missing")
	}
}
