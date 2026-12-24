package livegame

import "testing"

// R3.04: Verify timer boundaries against observed 16.24 / 440 event timelines
// without enabling unverified production rules.
func TestTimersStopAfterKillsPreventsPostSoulElderGuess(t *testing.T) {
	dragonRule := ObjectiveRule{
		Key:            "dragon",
		Label:          "小龙",
		KillEventNames: []string{"DragonKill"},
		FirstSpawnSec:  300,
		RespawnSec:     300,
		StopAfterKills: 4, // Cannot assume 5:00 respawn once Dragon Soul / Elder transition is possible.
	}
	// Observed 16.24/440 DragonKill timestamps: 443.4, 782.2, 1191.2, 1541.8, 1881.8.
	events := []Event{
		{ID: 16, Name: "DragonKill", Time: 443.4},
		{ID: 34, Name: "DragonKill", Time: 782.2},
		{ID: 57, Name: "DragonKill", Time: 1191.2},
		{ID: 82, Name: "DragonKill", Time: 1541.8},
		{ID: 106, Name: "DragonKill", Time: 1881.8},
	}
	// After 3 kills (1191.2s), respawn countdown (300s) is bounded and unambiguous.
	cards := timers(1250, events, []ObjectiveRule{dragonRule})
	if len(cards) != 1 || cards[0].State != "respawning" || cards[0].RemainingSec != 242 {
		t.Fatalf("expected 3rd-dragon respawning 242s, got %+v", cards)
	}
	// Once 4th kill occurs (1541.8s), Soul/Elder ambiguity halts the elemental timer.
	if cards := timers(1600, events, []ObjectiveRule{dragonRule}); len(cards) != 0 {
		t.Fatalf("expected post-4th-dragon timer to halt instead of guessing Elder respawn, got %+v", cards)
	}
}

func TestTimersRejectInvalidClockNegativeIDAndUnknownEvents(t *testing.T) {
	rule := ObjectiveRule{Key: "baron", Label: "大龙", KillEventNames: []string{"BaronKill"}, FirstSpawnSec: 1200, RespawnSec: 360}
	if cards := timers(-5, nil, []ObjectiveRule{rule}); len(cards) != 0 {
		t.Fatalf("negative clock must produce no timers: %+v", cards)
	}
	events := []Event{
		{ID: -1, Name: "BaronKill", Time: 1500},
		{ID: 50, Name: "UnknownMonsterKill", Time: 1510},
	}
	cards := timers(1520, events, []ObjectiveRule{rule})
	if len(cards) != 1 || cards[0].State != "alive" || cards[0].RemainingSec != 0 {
		t.Fatalf("invalid/unknown events must not start a fake respawn countdown: %+v", cards)
	}
}
