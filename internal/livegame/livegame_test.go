package livegame

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"leaguepingo/internal/core"
)

func TestDecodeAndModeBoundaries(t *testing.T) {
	for _, bad := range []string{"{}", `{"gameData":{"gameTime":-1,"mapNumber":11,"gameMode":"CLASSIC"}}`, `{"gameData":{"mapNumber":11,"gameMode":"CLASSIC"}}`, strings.Repeat(" ", (2<<20)+1)} {
		if _, err := decode(strings.NewReader(bad)); err == nil {
			t.Fatal("accepted missing or oversized data")
		}
	}
	raw, err := decode(strings.NewReader(`{"activePlayer":{"riotId":"private#123","currentGold":875},"allPlayers":[{"riotId":"private#123","championName":"Ahri","team":"ORDER"}],"gameData":{"gameTime":100.5,"mapNumber":12,"gameMode":"ARAM"}}`))
	if err != nil {
		t.Fatal(err)
	}
	s := normalize(raw, 2400, nil)
	data, _ := json.Marshal(s)
	if s.Mode != "hextech_aram" || s.Gold == nil || *s.Gold != 875 || len(s.Timers) > 0 || s.RulesStatus != "unverified" {
		t.Fatalf("bad snapshot: %s", data)
	}
	if strings.Contains(string(data), "private") {
		t.Fatal("identity leaked into live snapshot")
	}
	if mode(11, "CLASSIC", 2400) != "other" || mode(11, "CLASSIC", 900) != "other" || mode(12, "ARAM", 450) != "aram" {
		t.Fatal("mode conflict or entertainment mode treated as rift")
	}
}

func TestSyntheticTimerRulesReplayAndRetirement(t *testing.T) {
	// These are synthetic numbers, with no claim about the current season.
	rule := ObjectiveRule{Key: "test", Label: "test", FirstSpawnSec: 100, RespawnSec: 50, RetireAtSec: 250, KillEventNames: []string{"TestKill"}}
	if got := timers(80, nil, []ObjectiveRule{rule})[0]; got.State != "upcoming" || got.RemainingSec != 20 || !got.Urgent {
		t.Fatal(got)
	}
	events := []Event{{1, "TestKill", 110.5}, {1, "TestKill", 110.5}, {2, "TestKill", 900}}
	if got := timers(120, events, []ObjectiveRule{rule})[0]; got.State != "respawning" || got.RemainingSec != 41 {
		t.Fatal(got)
	}
	if got := timers(161, events, []ObjectiveRule{rule})[0]; got.State != "alive" {
		t.Fatal(got)
	}
	if got := timers(250, events, []ObjectiveRule{rule})[0]; got.State != "retired" || got.RemainingSec != 0 {
		t.Fatal(got)
	}
}

type delayedRead struct {
	started chan struct{}
	release chan struct{}
}

func (d *delayedRead) Read(ctx context.Context) (Raw, error) {
	close(d.started)
	<-d.release // deliberately simulate a late result from an old session
	time := 100.0
	var raw Raw
	raw.Game.Time = &time
	raw.Game.MapNumber = 11
	raw.Game.Mode = "CLASSIC"
	return raw, nil
}

func TestLeavingGameRejectsLateLiveData(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	d := &delayedRead{make(chan struct{}), make(chan struct{})}
	updates := make(chan Snapshot, 8)
	r := NewRunner(ctx, d, func(_ string, value any) { updates <- value.(Snapshot) })
	r.Observe(core.Snapshot{Connected: true, ConnectionID: 1, GameID: 10, QueueID: 420, Phase: "InProgress"})
	select {
	case <-d.started:
	case <-time.After(time.Second):
		t.Fatal("collector did not start")
	}
	if got := r.Snapshot(); got.ConnectionID != 1 || got.GameID != 10 || got.QueueID != 420 || got.CapturedAt <= 0 {
		t.Fatal("loading snapshot missing current scope or timestamp")
	}
	r.Observe(core.Snapshot{Connected: true, ConnectionID: 1, Phase: "Lobby"})
	r.Observe(core.Snapshot{Connected: true, ConnectionID: 1, Phase: "Lobby"})
	close(d.release)
	r.Close()
	if len(updates) != 2 || (<-updates).Status != "loading" || (<-updates).Status != "idle" {
		t.Fatal("late data replaced idle state or idle events repeated")
	}
	if got := r.Snapshot(); got.Status != "idle" || got.GameID != 0 || got.ConnectionID != 0 || got.QueueID != 0 {
		t.Fatal("stale bootstrap")
	}
}
