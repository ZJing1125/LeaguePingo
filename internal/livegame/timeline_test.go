package livegame

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func tenRows(reverse bool) string {
	var rows []string
	for i, hero := range []string{"Ahri", "Jinx", "Ashe", "Garen", "Lux", "Ahri", "Ekko", "Jax", "Leona", "Ziggs"} {
		team := "ORDER"
		if i >= 5 {
			team = "CHAOS"
		}
		rows = append(rows, fmt.Sprintf(`{"riotId":"private%d#X","team":"%s","rawChampionName":"game_character_displayname_%s","level":10,"scores":{"kills":%d,"deaths":0,"assists":2,"creepScore":40},"items":[{"itemID":1001,"slot":1,"count":1}]}`, i, team, hero, i))
	}
	if reverse {
		slices.Reverse(rows)
	}
	return `{"activePlayer":{"riotId":"private0#X"},"allPlayers":[` + strings.Join(rows, ",") + `],"gameData":{"gameTime":1,"mapNumber":11,"gameMode":"CLASSIC"}}`
}
func readTen(t testing.TB, body string) Raw {
	t.Helper()
	r, err := decode(strings.NewReader(body))
	if err != nil || r.roster == nil {
		t.Fatal("expected anonymous roster", err)
	}
	return r
}
func TestTenSeats(t *testing.T) {
	a, b := readTen(t, tenRows(false)), readTen(t, tenRows(true))
	if *a.roster != *b.roster {
		t.Fatal("row order changed association")
	}
	seen := false
	for _, s := range a.roster {
		if s.self {
			seen = true
			if s.team != 1 || s.scores.Kills != 1 || !s.gearKnown || s.gear[1] != 1001 || s.level != 11 || s.scores.CreepScore != 41 {
				t.Fatal("self fields")
			}
		}
	}
	if !seen {
		t.Fatal("self")
	}
	data, _ := json.Marshal(a)
	if strings.Contains(string(data), "private") || strings.Contains(string(data), "kills") {
		t.Fatal("roster escaped")
	}
	for _, body := range []string{strings.Replace(tenRows(false), "_Jinx", "_Ahri", 1), strings.Replace(tenRows(false), "ORDER", "CHAOS", 1), strings.Replace(tenRows(false), "private1", "private0", 1)} {
		r, e := decode(strings.NewReader(body))
		if e != nil || r.roster != nil {
			t.Fatal("ambiguous group")
		}
	}
}
func TestNewChampionsDoNotEraseKnownPlayers(t *testing.T) {
	body := strings.NewReplacer("_Jinx", "_NewHero", "_Ashe", "_NextHero").Replace(tenRows(false))
	raw := readTen(t, body)
	var known, unknown int
	for _, s := range raw.roster {
		if s.champion > 0 {
			known++
		} else if s.unlisted != "" {
			unknown++
		}
	}
	if known != 8 || unknown != 2 {
		t.Fatal("roster lost known players", known, unknown)
	}
}

func TestIntervals(t *testing.T) {
	r := readTen(t, tenRows(false))
	var h timeline
	now := time.Unix(0, 0)
	push := func(i int) {
		h.observe(r, Snapshot{Status: "active", Mode: "rift", GameTime: i}, "Ahri", "16.24", now.Add(time.Duration(i)*time.Second))
	}
	for i := 1; i <= 400; i++ {
		if i == 250 {
			r.roster[2].scores.Assists = 0
		}
		if i == 251 {
			r.roster[2].scores.Assists = 3
		}
		push(i)
	}
	push(400)
	end := now.Add(400 * time.Second)
	w, ok := h.window(300, end)
	if !ok || w.start.at != 100 || w.end.at != 400 || w.valid[2] || !w.valid[3] || cap(h.frames) != 301 {
		t.Fatal("bounded window or missing data")
	}
	w, ok = h.window(60, end)
	if !ok || !w.valid[2] {
		t.Fatal("recovery")
	}
	if _, ok = h.window(60, end.Add(4*time.Second)); ok {
		t.Fatal("stale")
	}
	push(405)
	if len(h.frames) != 1 {
		t.Fatal("gap")
	}
	push(406)
	r.roster[0].scores.Assists = 1
	push(407)
	if len(h.frames) != 1 {
		t.Fatal("counter reset")
	}
	push(408)
	push(1)
	if len(h.frames) != 1 {
		t.Fatal("clock reset")
	}
	h.observe(Raw{}, Snapshot{}, "", "", end)
	if len(h.frames) != 0 {
		t.Fatal("disconnect")
	}
	t.Log("ring payload bytes", reflect.TypeOf(moment{}).Size()*capacityFrames)
}
func BenchmarkTenPlayerHistory(b *testing.B) {
	body := tenRows(false)
	var h timeline
	now := time.Now()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		raw, err := decode(strings.NewReader(body))
		if err != nil {
			b.Fatal(err)
		}
		h.observe(raw, Snapshot{Status: "active", Mode: "rift", GameTime: i}, "Ahri", "16.24", now.Add(time.Duration(i)*time.Second))
	}
}

func TestHistoryRunnerSwitch(t *testing.T) {
	feed := &feedReader{make(chan Raw, 1)}
	feed.reads <- readTen(t, tenRows(true))
	ready := make(chan struct{}, 1)
	runner := NewRunner(context.Background(), feed, func(_ string, v any) {
		if v.(Snapshot).Status == "active" {
			ready <- struct{}{}
		}
	})
	defer runner.Close()
	s, _ := guideFixture()
	runner.Observe(s)
	select {
	case <-ready:
	case <-time.After(2 * time.Second):
		t.Fatal("no live sample")
	}
	count := func() int {
		runner.mu.Lock()
		defer runner.mu.Unlock()
		return len(runner.history.frames)
	}
	if count() != 1 {
		t.Fatal("active game not sampled")
	}
	s.GameID++
	runner.Observe(s)
	if count() != 0 {
		t.Fatal("prior game retained")
	}
}
func TestBadScoresDoNotBreakInventory(t *testing.T) {
	for _, value := range []string{"null", "-1", "1.2", "1000001", `"private"`} {
		r := readTen(t, strings.Replace(tenRows(false), `"kills":0`, `"kills":`+value, 1))
		if r.inventory == nil {
			t.Fatal("lost inventory")
		}
		for _, p := range r.roster {
			if p.self && p.complete() {
				t.Fatal("accepted invalid kills")
			}
		}
	}
}

func TestAudioEvidenceExpiry(t *testing.T) {
	var h timeline
	a := seat{self: true, champion: 1, scores: scoreFields{Assists: 1}}
	h.frames = []moment{{at: 1, seats: roster{a}}}
	a.scores.Assists++
	h.frames = append(h.frames, moment{at: 2, seats: roster{a}})
	if joined, recent := h.audioEvidence(); !joined || !recent {
		t.Fatal("participation")
	}
	h.frames = append(h.frames, moment{at: 4, seats: roster{a}})
	if joined, recent := h.audioEvidence(); joined || !recent {
		t.Fatal("duplicate")
	}
	h.frames = append(h.frames, moment{at: 13, seats: roster{a}})
	if joined, recent := h.audioEvidence(); joined || recent {
		t.Fatal("expired")
	}
}
