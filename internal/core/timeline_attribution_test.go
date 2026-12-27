package core

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func rankedTimelineDetail() MatchDetail {
	d := MatchDetail{GameID: 42, MapID: new(11)}
	for i := 1; i <= 10; i++ {
		d.Players = append(d.Players, MatchPlayer{ParticipantID: i, TeamID: 100 * (1 + (i-1)/5), Target: i == 1, Summary: Match{QueueID: 440, GameID: 42}})
	}
	return d
}

func TestRankedEventAttribution(t *testing.T) {
	d := rankedTimelineDetail()
	for _, c := range []struct {
		name, kind, extra, owner, assists, position string
		usable                                      bool
	}{
		{"complete", "CHAMPION_KILL", `"victimId":6,"assistingParticipantIds":[3,2],"position":{"x":4200,"y":5100}`, "valid", "valid", "valid", true},
		{"solo", "CHAMPION_KILL", `"victimId":6,"assistingParticipantIds":[],"position":{"x":1,"y":9}`, "valid", "empty", "valid", true},
		{"same side", "CHAMPION_KILL", `"victimId":2,"assistingParticipantIds":[3]`, "conflict", "valid", "missing", false},
		{"missing", "CHAMPION_KILL", `"victimId":6,"position":{"x":10,"y":5}`, "valid", "missing", "valid", false},
		{"bad coordinate", "CHAMPION_KILL", `"victimId":6,"assistingParticipantIds":[2],"position":{"x":"1","y":3}`, "valid", "valid", "invalid", false},
		{"placeholder", "CHAMPION_KILL", `"victimId":6,"assistingParticipantIds":null,"position":{"x":0,"y":0}`, "valid", "null", "placeholder", false},
		{"bad list", "CHAMPION_KILL", `"victimId":6,"assistingParticipantIds":"2","position":null`, "valid", "invalid", "null", false},
		{"unknown", "CHAMPION_KILL", `"victimId":6,"assistingParticipantIds":[11],"position":{"x":40000,"y":8}`, "valid", "unknown_id", "range", false},
		{"repeated", "CHAMPION_KILL", `"victimId":6,"assistingParticipantIds":[2,2]`, "valid", "duplicate", "missing", false},
		{"enemy", "CHAMPION_KILL", `"victimId":6,"assistingParticipantIds":[7]`, "valid", "conflict", "missing", false},
		{"killer", "CHAMPION_KILL", `"victimId":6,"assistingParticipantIds":[1]`, "valid", "conflict", "missing", false},
		{"own building", "BUILDING_KILL", `"teamId":100,"assistingParticipantIds":[2]`, "conflict", "valid", "missing", false},
		{"enemy building", "BUILDING_KILL", `"teamId":200,"assistingParticipantIds":[2],"position":{"x":19,"y":55}`, "valid", "valid", "valid", true},
		{"wrong side", "ELITE_MONSTER_KILL", `"killerTeamId":200,"assistingParticipantIds":[2]`, "conflict", "valid", "missing", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			raw := fmt.Sprintf(`{"gameId":42,"participants":[{"participantId":1,"puuid":"fixture"}],"frames":[{"timestamp":60000,"events":[{"timestamp":20000,"type":"%s","killerId":1,%s}]}]}`, c.kind, c.extra)
			l, err := ParseMatchTimeline([]byte(raw), d)
			s, other := ParseSGPTimeline([]byte(`{"metadata":{"product":"lol","info_type":"details","match_id":"TEST_42"},"json":`+raw+`}`), d, "fixture", "TEST")
			if err != nil || other != nil || len(l.Events) != 1 || len(s.Events) != 1 {
				t.Fatal("unexpected loss of events", err, other)
			}
			e := l.Events[0].Attribution()
			if e != s.Events[0].Attribution() || e.Owner != c.owner || e.Assists != c.assists || e.Position != c.position || e.Usable() != c.usable {
				t.Fatalf("evidence %+v", e)
			}
			if c.name == "complete" && e.AssistIDs != [4]int{2, 3} {
				t.Fatal("validated contributors lost")
			}
			if c.owner != "valid" && e.AssistIDs != [4]int{} {
				t.Fatal("uncertain credit retained")
			}
			payload, _ := json.Marshal(l)
			if strings.Contains(strings.ToLower(string(payload)), "assist") {
				t.Fatal("audit crossed IPC")
			}
		})
	}
}

func TestAttributionRequiresBoundRankedRoster(t *testing.T) {
	for _, tc := range []string{"missing game", "partial", "missing map", "remake", "wrong map", "no target", "entertainment", "mixed", "unowned", "bad ids", "too many", "no coordinates"} {
		t.Run(tc, func(t *testing.T) {
			d := rankedTimelineDetail()
			game, killer, assist, pos := 42, 1, "[2,3]", `,"position":{"x":500,"y":400}`
			switch tc {
			case "missing game":
				game = 0
			case "missing map":
				d.MapID = nil
			case "wrong map":
				d.MapID = new(12)
			case "remake":
				d.Players[0].Summary.Duration = new(90)
				d.Players[0].Summary.EarlyEnd = new(true)
			case "no target":
				d.Players[0].Target = false
			case "partial":
				d.Partial = true
			case "entertainment":
				for i := range d.Players {
					d.Players[i].Summary.QueueID = 2400
				}
			case "mixed":
				d.Players[9].Summary.QueueID = 420
			case "unowned":
				killer = 0
			case "bad ids":
				d.Players[8].ParticipantID = 1
			case "too many":
				assist = "[2,3,4,5,6]"
			case "no coordinates":
				pos = ""
			}
			raw := fmt.Sprintf(`{"gameId":%d,"frames":[{"timestamp":90000,"events":[{"timestamp":5000,"type":"ELITE_MONSTER_KILL","killerId":%d,"assistingParticipantIds":%s%s}]}]}`, game, killer, assist, pos)
			tl, err := ParseMatchTimeline([]byte(raw), d)
			if tc == "bad ids" {
				if err == nil {
					t.Fatal("duplicate roster accepted")
				}
				return
			}
			if err != nil || len(tl.Events) != 1 {
				t.Fatal("wiped ordinary timeline", err)
			}
			a := tl.Events[0].Attribution()
			if a.Usable() {
				t.Fatal("unconfirmed spatial credit")
			}
			if tc == "no coordinates" {
				if a.Owner != "valid" || a.AssistIDs != [4]int{2, 3} {
					t.Fatal("missing coordinates erased participant evidence")
				}
			} else if a.AssistIDs != [4]int{} {
				t.Fatal("unverified contributors retained")
			}
		})
	}
}

func TestTowerLaneStaysBackendOnly(t *testing.T) {
	d := rankedTimelineDetail()
	raw := `{"gameId":42,"participants":[{"participantId":1,"puuid":"fixture"}],"frames":[{"timestamp":60000,"events":[{"timestamp":20000,"type":"BUILDING_KILL","killerId":1,"buildingType":"TOWER_BUILDING","teamId":200,"laneType":"BOT_LANE","assistingParticipantIds":[],"position":{"x":1200,"y":1300}}]}]}`
	tl, err := ParseSGPTimeline([]byte(`{"metadata":{"product":"lol","info_type":"details","match_id":"TEST_42"},"json":`+raw+`}`), d, "fixture", "TEST")
	if err != nil || len(tl.Events) != 1 || tl.Events[0].Attribution().TowerLane != "BOT_LANE" {
		t.Fatal("missing tower evidence", err)
	}
	encoded, err := json.Marshal(tl)
	if err != nil || strings.Contains(string(encoded), "BOT_LANE") {
		t.Fatal("lane escaped backend")
	}
}
