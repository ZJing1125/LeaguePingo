package livegame

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestRankedEventSidesFromSingleResponse(t *testing.T) {
	body := strings.Replace(tenRows(true), `"gameData":`, `"events":{"Events":[
 {"EventID":0,"EventTime":330,"EventName":"DragonKill","KillerName":"private0#X"},
 {"EventID":1,"EventTime":390,"EventName":"TurretKilled","KillerName":"private6#X"}]},"gameData":`, 1)
	body = strings.Replace(body, `"gameTime":1`, `"gameTime":401`, 1)
	for _, tc := range []struct{ name, body, side string }{
		{"regular", body, "self"},
		{"ally", strings.Replace(body, `"KillerName":"private0#X"`, `"KillerName":"private4#X"`, 1), "allies"},
		{"opponent", strings.Replace(body, `"KillerName":"private0#X"`, `"KillerName":"private7#X"`, 1), "opponents"},
		{"reversed perspective", strings.Replace(body, `"activePlayer":{"riotId":"private0#X"`, `"activePlayer":{"riotId":"private5#X"`, 1), "opponents"},
		{"ambiguous", strings.Replace(body, `"riotId":"private2#X"`, `"riotId":"private2#X","summonerName":"private0#X"`, 1), ""},
		{"npc", strings.Replace(body, `"KillerName":"private0#X"`, `"KillerName":"Minion"`, 1), ""},
		{"bad actor", strings.Replace(body, `"KillerName":"private0#X"`, `"KillerName":{}`, 1), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			transport := &localSampleTransport{body: tc.body}
			client := &Client{http: &http.Client{Transport: transport}}
			plain, err := client.Read(t.Context())
			if err != nil || plain.mapSides != nil {
				t.Fatal("ordinary feed changed")
			}
			for i, read := range []func(context.Context) (Raw, error){client.readRanked, client.readContribution} {
				raw, err := read(t.Context())
				if err != nil || transport.requests != i+2 {
					t.Fatal("unexpected request")
				}
				s := Summary{Mode: "rift", Recent: WindowSummary{Start: 281, End: 401}}
				e := rankedEvidence(s, raw)
				want := "opponents"
				if tc.name == "reversed perspective" {
					want = "allies"
				}
				if e.Resource != "DragonKill" || e.ResourceSide != tc.side || e.StructureSide != want {
					t.Fatalf("projection %d: %+v", i, e)
				}
				data, err := json.Marshal(raw)
				if err != nil || strings.Contains(string(data), "private") {
					t.Fatal("raw identity leaked")
				}
			}
		})
	}
}

func TestMapEventAttributionWithdrawsOnCorrection(t *testing.T) {
	r, s, raw, live := preparedFixture(t)
	raw.mapSides = map[int]string{0: "allies", 1: "opponents"}
	raw.Events.Events = []Event{{0, "DragonKill", 380}, {1, "InhibKilled", 392}}
	submit := func() RankedEvidence {
		r.recordLocked(raw, live, r.history.last)
		return r.SnapshotFor(s).Focus.Evidence
	}
	if e := submit(); e.ResourceSide != "allies" || e.StructureSide != "opponents" {
		t.Fatal(e)
	}
	raw.mapSides = nil
	if e := submit(); e.ResourceSide != "" || e.Resource != "DragonKill" {
		t.Fatal(e)
	}
	raw.Events.Events = append(raw.Events.Events, Event{2, "BaronKill", 380})
	if e := submit(); e.Resource != "" || e.Structure == "" {
		t.Fatal(e)
	}
	raw.Events.Events[2].ID = 1
	if e := submit(); e.Resource != "" || e.Structure != "" || !e.Levels.Known {
		t.Fatal(e)
	}
}
