package livegame

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"leaguepingo/internal/core"
)

// R3.04: Verify timer boundaries against observed 16.24 / 440 event timelines
// without extrapolating an Elder spawn.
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
		{ID: 0, Name: "GameStart", Time: 0.1},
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

func TestRuleRegistryExactScopeMatching(t *testing.T) {
	dragon := ObjectiveRule{Key: "dragon", Label: "小龙", KillEventNames: []string{"DragonKill"}, FirstSpawnSec: 300, RespawnSec: 300, StopAfterKills: 4}
	reg := NewRuleRegistry(RuleSet{
		Scope: RuleScope{QueueID: 420, Patch: "16.24.1", MapNumber: 11, Mode: "CLASSIC"},
		Rules: []ObjectiveRule{dragon},
	})
	// Exact major.minor + map + mode and queue must all match.
	if got := reg.Lookup("16.24.725", 11, "CLASSIC", 420); len(got) != 1 || got[0].Key != "dragon" {
		t.Fatalf("expected exact scope match, got %+v", got)
	}
	for _, queue := range []int{0, 490, 2400} {
		if got := reg.Lookup("16.24", 11, "CLASSIC", queue); len(got) != 0 {
			t.Fatalf("queue %d borrowed ranked timers", queue)
		}
	}
	dragon.KillEventNames[0] = "mutated"
	if got := reg.Lookup("16.24", 11, "CLASSIC", 420); got[0].KillEventNames[0] != "DragonKill" {
		t.Fatal("registry changed through caller-owned slice")
	}
	// Do not leak into other maps or modes.
	for _, tc := range []struct {
		name  string
		patch string
		m     int
		mode  string
	}{
		{"swiftplay mode", "16.24.1", 11, "SWIFTPLAY"},
		{"aram map", "16.24.1", 12, "ARAM"},
		{"missing patch", "", 11, "CLASSIC"},
	} {
		if got := reg.Lookup(tc.patch, tc.m, tc.mode, 420); len(got) != 0 {
			t.Fatalf("%s must fail closed, got %+v", tc.name, got)
		}
	}
}

func TestDefaultRiftClocks(t *testing.T) {
	reg := DefaultRuleRegistry()
	for _, id := range []int{400, 420, 430, 440, 480} {
		if len(reg.Lookup("16.25.1", 11, "CLASSIC", id)) != 4 {
			t.Fatal("missing seasonal timers", id)
		}
	}
	if len(reg.Lookup("16.25", 11, "SWIFTPLAY", 480))+len(reg.Lookup("16.25", 12, "ARAM", 2400))+len(reg.Lookup("16.25", 11, "CLASSIC", 490)) != 0 {
		t.Fatal("unexpected timer scope")
	}
	rules := reg.Lookup("16.25", 11, "CLASSIC", 420)
	reg.sets[RuleScope{420, "16.24", 11, "CLASSIC"}] = rules[:1]
	if len(reg.Lookup("16.24.3", 11, "CLASSIC", 420)) != 1 {
		t.Fatal("seasonal rules overrode exact patch")
	}
	cards := timers(200, nil, rules)
	for i, want := range []int{100, 1000, 700, 280} {
		if cards[i].RemainingSec != want {
			t.Fatal(cards)
		}
	}
	events := []Event{{0, "GameStart", 0}, {1, "DragonKill", 320}, {2, "HordeKill", 506.7}}
	cards = timers(510, events, rules)
	if cards[0].RemainingSec != 110 || len(cards) != 3 {
		t.Fatal(cards)
	}
	if timers(1185, events, rules)[2].State != "retired" {
		t.Fatal("herald still shown")
	}
	events = append(events, Event{3, "HordeKill", 517.3}, Event{4, "HeraldKill", 920}, Event{5, "BaronKill", 1240},
		Event{6, "DragonKill", 700}, Event{7, "DragonKill", 1050}, Event{8, "DragonKill", 1360})
	cards = timers(1400, events, rules)
	if len(cards) != 1 || cards[0].Key != "baron" || cards[0].RemainingSec != 200 {
		t.Fatal(cards)
	}
}

func TestNormalizeFailClosedOnIncompleteReconnectEvents(t *testing.T) {
	dragon := []ObjectiveRule{{Key: "dragon", Label: "小龙", KillEventNames: []string{"DragonKill"}, FirstSpawnSec: 300, RespawnSec: 300, StopAfterKills: 4}}
	now := 600.0
	makeRaw := func(events []Event) Raw {
		var raw Raw
		raw.Game.MapNumber = 11
		raw.Game.Mode = "CLASSIC"
		raw.Game.Time = &now
		raw.Events.Events = events
		return raw
	}
	// Truncated reconnect feed at 10:00 missing GameStart -> unverified, no fake "alive" timer.
	if s := normalize(makeRaw([]Event{{ID: 5, Name: "ChampionKill", Time: 590}}), 440, dragon); s.RulesStatus != "unverified" || len(s.Timers) != 0 {
		t.Fatalf("missing GameStart at 600s must fail closed to unverified: %+v", s)
	}
	// Duplicate EventID -> unverified.
	if s := normalize(makeRaw([]Event{{ID: 0, Name: "GameStart", Time: 0}, {ID: 5, Name: "DragonKill", Time: 400}, {ID: 5, Name: "DragonKill", Time: 400}}), 440, dragon); s.RulesStatus != "unverified" || len(s.Timers) != 0 {
		t.Fatalf("duplicate event ID must fail closed: %+v", s)
	}
	// Intact event log with GameStart -> configured with valid respawning countdown.
	s := normalize(makeRaw([]Event{{ID: 0, Name: "GameStart", Time: 0.1}, {ID: 16, Name: "DragonKill", Time: 443.4}}), 440, dragon)
	if s.RulesStatus != "configured" || len(s.Timers) != 1 || s.Timers[0].State != "respawning" || s.Timers[0].RemainingSec != 144 {
		t.Fatalf("intact event log must produce configured countdown: %+v", s)
	}
}

type scriptedReader struct {
	mu  sync.Mutex
	raw Raw
	err error
}

func (s *scriptedReader) Read(context.Context) (Raw, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.raw, s.err
}

func TestRunnerObjectiveRulesEndToEndAndWithdrawal(t *testing.T) {
	now := 600.0
	reader := &scriptedReader{}
	reader.raw.Game.MapNumber = 11
	reader.raw.Game.Mode = "CLASSIC"
	reader.raw.Game.Time = &now
	reader.raw.Events.Events = []Event{
		{ID: 0, Name: "GameStart", Time: 0.1},
		{ID: 16, Name: "DragonKill", Time: 443.4},
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan Snapshot, 16)
	r := NewRunner(ctx, reader, func(topic string, payload any) {
		if topic == "live.snapshot" {
			select {
			case done <- payload.(Snapshot):
			default:
			}
		}
	})
	dragon := ObjectiveRule{Key: "dragon", Label: "小龙", KillEventNames: []string{"DragonKill"}, FirstSpawnSec: 300, RespawnSec: 300, StopAfterKills: 4}
	r.SetObjectiveRules(NewRuleRegistry(RuleSet{
		Scope: RuleScope{QueueID: 420, Patch: "16.24", MapNumber: 11, Mode: "CLASSIC"},
		Rules: []ObjectiveRule{dragon},
	}))

	wantQueue := 420
	waitStatus := func(wantStatus, wantRules string, wantTimers int) Snapshot {
		t.Helper()
		deadline := time.After(3 * time.Second)
		for {
			select {
			case s := <-done:
				if (wantStatus != "active" || s.QueueID == wantQueue) && s.Status == wantStatus && s.RulesStatus == wantRules && len(s.Timers) == wantTimers {
					return s
				}
			case <-deadline:
				t.Fatalf("timed out waiting for status=%s rules=%s timers=%d; latest=%+v", wantStatus, wantRules, wantTimers, r.Snapshot())
			}
		}
	}

	// 1. Matching scope (16.24 / Map 11 / CLASSIC) -> configured + valid countdown (420 only).
	r.Observe(core.Snapshot{Connected: true, GameID: 101, ConnectionID: 1, QueueID: 420, Phase: "InProgress", GameVersion: "16.24.1", Generation: 1, UpdatedAt: time.Now()})
	got := waitStatus("active", "configured", 1)
	if got.Timers[0].State != "respawning" || got.Timers[0].RemainingSec != 144 {
		t.Fatalf("unexpected configured timer: %+v", got.Timers[0])
	}

	// 2. Disconnect / reader failure -> immediately withdraws to unavailable + unverified + empty timers.
	reader.mu.Lock()
	reader.err = errors.New("connection refused")
	reader.mu.Unlock()
	waitStatus("unavailable", "unverified", 0)

	// 3. The recovered feed uses the standard clocks on the next patch.
	reader.mu.Lock()
	reader.err = nil
	reader.mu.Unlock()
	r.Observe(core.Snapshot{Connected: true, GameID: 102, ConnectionID: 1, QueueID: 420, Phase: "InProgress", GameVersion: "16.25.1", Generation: 2, UpdatedAt: time.Now()})
	waitStatus("active", "configured", 4)

	// 4. Same verified patch, mode and map but another queue.
	wantQueue = 480
	r.Observe(core.Snapshot{Connected: true, GameID: 103, ConnectionID: 1, QueueID: 480, Phase: "InProgress", GameVersion: "16.24.1", Generation: 3, UpdatedAt: time.Now()})
	waitStatus("active", "configured", 4)
	r.Close()
}

func TestSameSecondKillAndFutureEvent(t *testing.T) {
	now := 443.7
	raw := Raw{Game: rawGame{Time: &now, MapNumber: 11, Mode: "CLASSIC"}}
	raw.Events.Events = []Event{{ID: 0, Name: "GameStart"}, {ID: 16, Name: "DragonKill", Time: 443.4}}
	rule := ObjectiveRule{Key: "dragon", Label: "小龙", KillEventNames: []string{"DragonKill"}, FirstSpawnSec: 300, RespawnSec: 300}
	s := normalize(raw, 440, []ObjectiveRule{rule})
	if len(s.Timers) != 1 || s.Timers[0].State != "respawning" {
		t.Fatalf("missed same-second kill: %+v", s)
	}
	now = 443.2
	if s = normalize(raw, 440, []ObjectiveRule{rule}); s.RulesStatus != "unverified" || len(s.Timers) != 0 {
		t.Fatal("accepted future kill")
	}
	scope := RuleScope{Patch: "16.24", MapNumber: 11, Mode: "CLASSIC", QueueID: 440}
	set := RuleSet{Scope: scope, Rules: []ObjectiveRule{rule}}
	if NewRuleRegistry(set, set).Lookup("16.24", 11, "CLASSIC", 440) != nil {
		t.Fatal("duplicate scope accepted")
	}
	if validRules([]ObjectiveRule{rule, rule}) {
		t.Fatal("ambiguous timer accepted")
	}
}

func TestDragonOwnershipAndElder(t *testing.T) {
	rules := DefaultRuleRegistry().Lookup("16.25", 11, "CLASSIC", 420)
	r := Raw{mapSides: map[int]string{}, dragonTypes: map[int]string{}}
	for i, side := range []string{"self", "opponents", "allies", "opponents", "allies", "opponents", "self", "opponents"} {
		now := float64(320 * (i + 1))
		if i == 7 {
			now += 60
			r.dragonTypes[i] = "Elder"
		}
		r.Events.Events = append(r.Events.Events, Event{i, "DragonKill", now})
		r.mapSides[i] = side
		got := timersAt(now, r, rules)[0]
		if i < 6 && (got.Key != "dragon" || got.RemainingSec != 300) {
			t.Fatal(i, got)
		}
		if i == 4 && got.Label != "小龙（我方魂点）" || i == 5 && got.Label != "小龙（双方魂点）" {
			t.Fatal(got)
		}
		if i >= 6 && (got.Key != "elder" || got.RemainingSec != 360) {
			t.Fatal(i, got)
		}
		if i == 3 {
			delete(r.mapSides, i)
			if timersAt(now, r, rules)[0].Key != "baron" {
				t.Fatal("ambiguous dragon")
			}
			r.mapSides[i] = side
		}
	}
	var decoded Raw
	for _, read := range []func([]byte) error{decoded.decodeRanked, decoded.decodeContribution} {
		if err := read([]byte(`{"events":{"Events":[{"EventID":9,"EventName":"DragonKill","EventTime":2100,"DragonType":"Elder"}]}}`)); err != nil || decoded.dragonPhase() != "elder" {
			t.Fatal(err)
		}
	}
}
