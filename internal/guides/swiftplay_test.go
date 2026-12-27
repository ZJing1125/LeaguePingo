package guides

import (
	"testing"

	"leaguepingo/internal/core"
)

func TestSwiftGuideWithoutDraft(t *testing.T) {
	s := Service{snapshot: core.Snapshot{
		Connected: true, QueueID: 480, MapID: 11, GameMode: "SWIFTPLAY", SelfKey: "self",
		Participants: []core.Participant{{Key: "self", ChampionID: 103, Position: "mid", ChampionState: "intent"}},
	}}
	for _, phase := range []string{"Lobby", "Matchmaking", "ReadyCheck"} {
		s.snapshot.Phase = phase
		if g := s.selectionLocked(); !g.enabled || !g.reference || g.query.Champion != 103 || g.query.Position != "mid" {
			t.Fatal("missing swift reference", phase)
		}
	}
	s.snapshot.Phase = "ChampSelect"
	if s.selectionLocked().enabled {
		t.Fatal("swift draft should not run")
	}
	s.snapshot.Phase = "Lobby"
	s.snapshot.QueueID = 490
	if s.selectionLocked().enabled {
		t.Fatal("490 inherited swift prep")
	}
	s.snapshot.QueueID, s.snapshot.Phase = 480, "GameStart"
	s.snapshot.Participants[0] = core.Participant{Key: "self", ChampionID: 22, Position: "adc", ChampionState: "selected"}
	if g := s.selectionLocked(); !g.enabled || g.query.Champion != 22 || g.query.Position != "adc" {
		t.Fatal("first choice survived actual assignment")
	}
}
