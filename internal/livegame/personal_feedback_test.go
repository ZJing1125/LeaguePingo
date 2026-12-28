package livegame

import (
	"testing"
	"time"
)

func TestRoleFeedbackUsesSpecificEvidence(t *testing.T) {
	q := QuickFacts{Recent: QuickWindow{Start: 120, End: 240, Self: QuickActivity{Known: true, Takedowns: 2, ParticipationKnown: true}}}
	s := Summary{Mode: "rift", HasPrevious: true, Previous: WindowSummary{End: 120, Self: SeatChanges{KDAKnown: true}},
		Recent: WindowSummary{Start: 120, End: 240, Self: SeatChanges{KDAKnown: true, Takedowns: 2, Assists: 2}}}
	own := RankedEvidence{Resource: "DragonKill", ResourceSide: "self", Structure: "InhibKilled", StructureSide: "self"}
	for role, want := range map[string]string{"top": "pushClean", "jungle": "objectiveClean", "support": "assistClean", "mid": "tempoClean", "adc": "surviveClean", "": "clean"} {
		if got := personalFeedback(&q, &s, role, 0, own); got != want {
			t.Fatal(role, got)
		}
	}
	// ADC without verified participation share falls back to generic clean.
	noShare := q
	noShare.Recent.Self.ParticipationKnown = false
	if got := personalFeedback(&noShare, &s, "adc", 0, own); got != "clean" {
		t.Fatalf("adc without participation share should fall back to clean, got %q", got)
	}
	// The team took the objective. No evidence that self did.
	own.ResourceSide = "allies"
	own.StructureSide = ""
	s.HasPrevious = false
	s.Recent.Self.Assists = 0
	for _, role := range []string{"jungle", "top", "mid", "support"} {
		if got := personalFeedback(&q, &s, role, 0, own); got != "clean" {
			t.Fatal(role, got)
		}
	}
	q.Recent.Self.Deaths = 1
	q.SelfChangeKnown = true
	q.SelfChange.DeathsPerMinute = -1
	if got := personalFeedback(&q, &s, "adc", 22, own); got != "repeat:22" {
		t.Fatal("steady hid a repeated personal risk", got)
	}
	q.Recent.Self.Takedowns = 0
	if got := personalFeedback(&q, &s, "mid", 0, own); got != "" {
		t.Fatal("inactivity counted as improvement", got)
	}
}

func TestPersonalRoleWithdrawalDuringHold(t *testing.T) {
	r, _, game := bindingFixture(t)
	r.emit = func(string, any) {}
	r.connection, r.game = game.ConnectionID, game.GameID
	for i, p := range game.Participants {
		if p.Key == game.SelfKey {
			game.Participants[i].Position = "jungle"
		}
	}
	r.observeOpeningLocked(game)
	raw := readTen(t, tenRows(false))
	*raw.Game.Time = 401
	raw.Events.Events = []Event{{7, "BaronKill", 355}}
	raw.mapSides = map[int]string{7: "self"}
	live := normalize(raw, game.QueueID, nil)
	r.recordLocked(raw, live, time.Now())
	f := r.SnapshotFor(game).Focus
	if f == nil || f.Feedback != "objectiveClean" || f.Role != "jungle" {
		t.Fatalf("missing role feedback: %+v", f)
	}
	held, ok := r.QuickWhileHeld(game, true)
	if !ok || held.packet(1).Rows["feedback"] != f.Feedback {
		t.Fatal("first frame disagrees")
	}
	for i := range game.Participants {
		game.Participants[i].Position = ""
	}
	r.observeOpeningLocked(game)
	r.refreshFocus()
	after := r.SnapshotFor(game).Focus
	if after == nil || after.Feedback != "" || after.Role != "" || after.Evidence != f.Evidence || after.ExpiresAt != f.ExpiresAt ||
		r.hold.frame.packet(1).Rows["feedback"] != held.Facts.Feedback {
		t.Fatalf("stale projection: %+v", after)
	}
}
