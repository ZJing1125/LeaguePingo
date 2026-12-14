package livegame

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

// One synthetic wire fixture goes through decode for every observation.
// Vary only fields available on the simulated client side of that boundary.
func auditInput(t *testing.T, scenario string, sec int) Raw {
	t.Helper()
	var wire map[string]any
	if err := json.Unmarshal([]byte(tenRows(false)), &wire); err != nil {
		t.Fatal(err)
	}
	game := wire["gameData"].(map[string]any)
	game["gameTime"] = sec
	if scenario == "hex" || scenario == "mismatch" {
		game["mapNumber"] = 12
		game["gameMode"] = "ARAM"
	}
	active := wire["activePlayer"].(map[string]any)
	if scenario != "noGold" {
		active["currentGold"] = 125.8
	}
	if scenario == "unknownSelf" {
		delete(active, "riotId")
	}
	players := wire["allPlayers"].([]any)
	self := players[0].(map[string]any)
	self["position"] = "MIDDLE"
	actor := self["riotId"]
	if scenario == "otherActor" {
		actor = players[5].(map[string]any)["riotId"]
	}
	if scenario == "otherLane" {
		self["position"] = "TOP"
	}
	if sec >= 4 {
		event := map[string]any{
			"EventID": 1, "EventName": "BaronKill", "EventTime": 4,
			"KillerName": actor, "Assisters": []string{},
		}
		wire["events"] = map[string]any{"Events": []any{event}}
		if scenario == "allyGear" {
			players[1].(map[string]any)["items"] = []any{map[string]any{"itemID": 1058, "slot": 1, "count": 1}}
		}
		if scenario != "flat" {
			self["scores"].(map[string]any)["assists"] = 3
			self["level"] = 11
			players[1].(map[string]any)["scores"].(map[string]any)["kills"] = 2
			players[5].(map[string]any)["scores"].(map[string]any)["deaths"] = 1
		}
	}
	if scenario == "partial" && sec == 3 {
		delete(players[2].(map[string]any)["scores"].(map[string]any), "kills")
	}
	bytes, err := json.Marshal(wire)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := decode(strings.NewReader(string(bytes)))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

type auditReader struct{ next chan Raw }

func (a auditReader) Read(ctx context.Context) (Raw, error) {
	select {
	case raw := <-a.next:
		return raw, nil
	case <-ctx.Done():
		return Raw{}, ctx.Err()
	}
}

func auditRun(t *testing.T, scenario string, offset int) (Snapshot, Measurements, bool) {
	t.Helper()
	s, guide := guideFixture()
	switch scenario {
	case "hex":
		s.QueueID = 2400
	case "wrongPatch":
		s.GameVersion = "99.99.0"
	case "noPatch":
		s.GameVersion = ""
	}
	// Optionally prepend unchanged history to compare cold and prepared reads.
	// The real runner appends the final decoded sample and publishes the HUD.
	now := time.Now()
	var h timeline
	raw := auditInput(t, scenario, 0)
	for sec := -offset; sec < 4; sec++ {
		if sec > 0 {
			raw = auditInput(t, scenario, sec)
		}
		*raw.Game.Time = float64(offset + sec)
		h.observe(raw, normalize(raw, s.QueueID, nil), selfChampion(s), patch(s.GameVersion), now.Add(time.Duration(sec-4)*time.Second))
	}
	input := auditReader{make(chan Raw, 1)}
	emitted := make(chan Snapshot, 1)
	r := NewRunner(context.Background(), input, func(topic string, v any) {
		snap := v.(Snapshot)
		if topic == "live.snapshot" && snap.Status == "active" {
			emitted <- snap
		}
	})
	defer r.Close()
	r.Observe(s)
	if scenario != "noGuide" {
		r.SetGuide(guide)
	}
	r.mu.Lock()
	r.history = h
	r.mu.Unlock()
	raw = auditInput(t, scenario, 4)
	*raw.Game.Time += float64(offset)
	input.next <- raw
	select {
	case snap := <-emitted:
		if r.SnapshotFor(s).Seq != snap.Seq {
			t.Fatal("bootstrap skew")
		}
		m, ok := r.MeasurementsFor(s, 2)
		summary, available := r.SummaryFor(s, 2)
		if available != ok || (ok && summary != m.summary(snap.Mode)) {
			t.Fatal("summary diverged from the active timeline")
		}
		if available {
			checkAuditSummary(t, scenario, summary, offset)
		}
		pair, ready := r.PreparedFor(s)
		if ready != (offset > 0 && available) {
			t.Fatal(scenario, "wrong prepared readiness")
		}
		if ready {
			facts := pair.Quick
			if !facts.HasPrevious || !facts.SelfChangeKnown || facts.Recent.End != snap.GameTime ||
				facts.Recent.TeamKills.Known != (scenario != "partial") ||
				facts.Recent.Self.ParticipationKnown != (scenario != "partial" && scenario != "flat") {
				t.Fatal(scenario, "wrong quick facts")
			}
			want, valid := r.SummaryFor(s, previewSeconds)
			if !valid || pair.Summary != want || !pair.Summary.HasPrevious || pair.Live.Seq != snap.Seq || pair.Live.GameTime != snap.GameTime {
				t.Fatal(scenario, "prepared frame skew")
			}
		}
		s.GameID++
		if _, stale := r.PreparedFor(s); stale {
			t.Fatal("stale prepared scope")
		}
		if _, stale := r.SummaryFor(s, 2); stale || r.SnapshotFor(s).Status != "loading" {
			t.Fatal("stale scope")
		}
		if snap.RulesStatus != "unverified" || len(snap.Timers) != 0 {
			t.Fatal("unexpected timer")
		}
		snap.CapturedAt = 0 // compare content independently of machine time
		return snap, m, ok
	case <-time.After(3 * time.Second):
		t.Fatal("no active publication")
	}
	return Snapshot{}, Measurements{}, false
}

func checkAuditSummary(t *testing.T, scenario string, summary Summary, offset int) {
	t.Helper()
	w := summary.Recent
	if !summary.HasPrevious || !summary.SelfChangeKnown || !w.Self.Self || w.Start != offset+2 || w.End != offset+4 {
		t.Fatal(scenario, "measurement boundary")
	}
	if scenario == "partial" {
		checkTotal(t, w.Allies.Kills, 4, 0)
	} else if scenario == "flat" {
		checkTotal(t, w.Allies.Kills, 5, 0)
	} else {
		checkTotal(t, w.Allies.Kills, 5, 1)
	}
	checkTotal(t, w.Opponents.Kills, 5, 0)
	changed := false
	for _, g := range w.Allies.Gear {
		if g.Known && g.Added[1] == 1058 && g.Removed[1] == 1001 {
			changed = true
		}
	}
	if changed != (scenario == "allyGear") {
		t.Fatal(scenario, "unexpected ally equipment")
	}
}

func TestAudit31(t *testing.T) {
	frames := map[string]Snapshot{}
	var reference Measurements
	for _, scenario := range []string{"otherActor", "otherLane"} {
		a, b := auditInput(t, "rift", 4), auditInput(t, scenario, 4)
		if len(a.Events.Events) != 1 || len(b.Events.Events) != 1 || a.Events.Events[0] != b.Events.Events[0] || *a.roster != *b.roster {
			t.Fatal("recheck event and position support")
		}
	}
	for _, tc := range []struct {
		name, mode, build string
		measured          bool
	}{
		{"rift", "rift", "ready", true}, {"flat", "rift", "ready", true},
		{"otherActor", "rift", "ready", true}, {"otherLane", "rift", "ready", true}, {"partial", "rift", "ready", true},
		{"allyGear", "rift", "ready", true}, {"noGold", "rift", "ready", true}, {"unknownSelf", "rift", "inventory-unavailable", false},
		{"hex", "hextech_aram", "unsupported", true}, {"mismatch", "other", "unsupported", false},
		{"wrongPatch", "rift", "version-mismatch", true}, {"noPatch", "rift", "version-mismatch", false},
		{"noGuide", "rift", "baseline-unavailable", true},
	} {
		frame, m, ok := auditRun(t, tc.name, 0)
		warm, _, warmOK := auditRun(t, tc.name, 2*previewSeconds)
		warm.GameTime -= 2 * previewSeconds
		if ok != warmOK || !reflect.DeepEqual(frame, warm) {
			t.Fatal(tc.name, "warmup changed HUD")
		}
		if frame.Mode != tc.mode || frame.Builds.Status != tc.build || ok != tc.measured || (ok && !m.HasPrevious) {
			t.Fatalf("%s mode=%s build=%s measured=%v", tc.name, frame.Mode, frame.Builds.Status, ok)
		}
		frames[tc.name] = frame
		if !ok {
			continue
		}
		if tc.name == "rift" {
			reference = m
		}
		if (tc.name == "otherActor" || tc.name == "otherLane") && m != reference {
			t.Fatal("unexpected attribution")
		}
		self, teamKills, knownKills, gearChange := 0, 0, 0, false
		for _, v := range m.Recent.Seats {
			if v.Allied && v.KDAKnown {
				teamKills += v.Kills
				knownKills++
			}
			if v.Allied && !v.Self && v.EquipmentKnown && v.Added[1] == 1058 && v.Removed[1] == 1001 {
				gearChange = true
			}
			if !v.Self {
				continue
			}
			self++
			want := 1
			if tc.name == "flat" {
				want = 0
			}
			if !v.KDAKnown || v.Takedowns != want || !v.LevelsKnown || v.Levels != want ||
				v.ParticipationKnown != (want == 1 && tc.name != "partial") {
				t.Fatal(tc.name, "personal facts")
			}
		}
		if (tc.name == "allyGear") != gearChange {
			t.Fatal("inventory delta")
		}
		if (tc.name == "partial") != (knownKills != 5) || (tc.name != "flat" && teamKills != 1) || (tc.name == "flat" && teamKills != 0) {
			t.Fatal("team coverage")
		}
		if self != 1 {
			t.Fatal("self mapping")
		}
	}
	data, err := json.Marshal(frames)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("AUDIT31=%s", data)
}
