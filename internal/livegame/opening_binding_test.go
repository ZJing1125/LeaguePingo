package livegame

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"

	"leaguepingo/internal/core"
)

func bindingFixture(t *testing.T) (*Runner, core.Snapshot, core.Snapshot) {
	t.Helper()
	h := measuredHistory(t, func(int, *roster) {})
	r, g := summaryFixture(t, h)
	g.MapID, g.GameMode, g.Region, g.Generation = 11, "CLASSIC", "test", 7
	r.generation = 3
	r.latest = Snapshot{Status: "active", Mode: "rift", GameTime: 400}
	type row struct {
		PUUID string `json:"puuid"`
		ID    int    `json:"championId"`
		Cell  int    `json:"cellId"`
	}
	allies, enemies := []row{}, []row{}
	for i, p := range h.frames[0].seats {
		id := fmt.Sprintf("test-%d", i)
		if p.self {
			id = g.SelfKey
		}
		v := row{id, p.champion, i}
		if p.team == 1 {
			allies = append(allies, v)
		} else {
			enemies = append(enemies, v)
		}
	}
	d := g
	d.Phase, d.Generation = "ChampSelect", 6
	old := slices.Clone(allies)
	old[0].ID, old[1].ID = old[1].ID, old[0].ID
	old[0].Cell, old[1].Cell = old[1].Cell, old[0].Cell
	raw, _ := json.Marshal(map[string]any{"gameId": g.GameID, "myTeam": old, "theirTeam": []row{}})
	_, draft, err := core.ParseChampSelectSession(raw)
	if err != nil {
		t.Fatal(err)
	}
	scores := openingRows(92, 71, 65, 58, 50)
	for i := range draft {
		draft[i].Scout = scores[i].Scout
	}
	d.Participants = draft
	slices.Reverse(allies)
	raw, _ = json.Marshal(map[string]any{"gameData": map[string]any{"gameId": g.GameID, "teamOne": enemies, "teamTwo": allies}})
	_, g.Participants, err = core.ParseGameflowRosterForPlayer(raw, g.SelfKey)
	if err != nil {
		t.Fatal(err)
	}
	return r, d, g
}

func TestOpeningBindingUsesFinalChampion(t *testing.T) {
	r, d, g := bindingFixture(t)
	p, _ := trialCarry()
	h := r.bindOpening(d, g, true, p, 10, 8)
	if h == nil || h.coverage != 5 || !h.seats[g.Participants[4].ChampionID].expected || h.seats[d.Participants[0].ChampionID].expected {
		t.Fatal(h)
	}
	enemy := r.bindOpening(d, g, false, p, 10, 8)
	if enemy == nil || enemy.coverage != 0 {
		t.Fatal(enemy)
	}
	for i, row := range openingRows(95, 75, 63, 60, 48) {
		g.Participants[i+5].Scout = row.Scout
	}
	enemy = r.bindOpening(d, g, false, p, 10, 8)
	if enemy.coverage != 5 || !enemy.seats[g.Participants[5].ChampionID].expected {
		t.Fatal(enemy)
	}
	g.Participants[4].IdentityState = core.IdentityUnavailable
	g.Participants[4].Scout = d.Participants[0].Scout
	h = r.bindOpening(d, g, true, p, 10, 8)
	if h == nil || h.coverage != 4 || h.seats[g.Participants[4].ChampionID].history {
		t.Fatal(h)
	}
}

func TestOpeningBindingIsolation(t *testing.T) {
	r, d, g := bindingFixture(t)
	p, _ := trialCarry()
	for _, change := range []func(*core.Snapshot){
		func(s *core.Snapshot) { s.ConnectionID++ }, func(s *core.Snapshot) { s.GameID++ },
		func(s *core.Snapshot) { s.QueueID = 440 }, func(s *core.Snapshot) { s.SelfKey = "other" },
		func(s *core.Snapshot) { s.Generation = g.Generation }, func(s *core.Snapshot) { s.Region = "other" },
		func(s *core.Snapshot) { s.Participants[0] = s.Participants[1] },
	} {
		old := d
		old.Participants = slices.Clone(d.Participants)
		change(&old)
		if h := r.bindOpening(old, g, true, p, 10, 8); h == nil || h.coverage != 0 {
			t.Fatal(h)
		}
	}
	for _, change := range []func(*core.Snapshot){
		func(s *core.Snapshot) { s.Phase = "Reconnect" }, func(s *core.Snapshot) { s.GameID++ },
		func(s *core.Snapshot) { s.Participants[1].ChampionState = "intent" },
		func(s *core.Snapshot) { s.Participants[0] = s.Participants[1] },
		func(s *core.Snapshot) { s.Participants[0].Team = "enemy" },
		func(s *core.Snapshot) { s.Participants[0].ChampionID = 99999 },
	} {
		bad := g
		bad.Participants = slices.Clone(g.Participants)
		change(&bad)
		if r.bindOpening(d, bad, true, p, 10, 8) != nil {
			t.Fatal("invalid binding")
		}
	}
	r.history.last = time.Now().Add(-observationLifetime)
	if r.bindOpening(d, g, true, p, 10, 8) != nil {
		t.Fatal("expired roster")
	}
}

func TestOpeningNeverFallsBackByCellOrName(t *testing.T) {
	r, d, g := bindingFixture(t)
	policy, _ := trialCarry()
	for _, mutate := range []func(*core.Participant){
		func(v *core.Participant) { v.Key = "replacement"; v.PUUID = v.Key },
		func(v *core.Participant) { v.Stale = true },
		func(v *core.Participant) { v.Scout = &core.ScoutReport{State: "loading"} },
		func(v *core.Participant) { v.Scout = &core.ScoutReport{Reason: "unavailable"} },
	} {
		next := g
		next.Participants = slices.Clone(g.Participants)
		v := &next.Participants[4]
		v.CellID = d.Participants[0].CellID
		v.DisplayName = d.Participants[0].DisplayName
		mutate(v)
		h := r.bindOpening(d, next, true, policy, 10, 8)
		if h == nil || h.coverage != 4 || h.seats[v.ChampionID].history {
			t.Fatal("unexpected inherited score")
		}
	}
}

func TestOpeningHiddenEnemyBecomesVisible(t *testing.T) {
	r, d, g := bindingFixture(t)
	policy, _ := trialCarry()
	for i, row := range openingRows(92, 71, 65, 58, 50) {
		g.Participants[5+i].Scout = row.Scout
	}
	v := &g.Participants[5]
	v.IdentityState = core.IdentityUnavailable
	old := r.bindOpening(d, g, false, policy, 10, 8)
	v.IdentityState = core.IdentityKnown
	fresh := r.bindOpening(d, g, false, policy, 10, 8)
	if old == nil || fresh == nil || old.coverage != 4 || old.seats[v.ChampionID].history || !fresh.seats[v.ChampionID].expected {
		t.Fatal("delayed identity not isolated")
	}
}
