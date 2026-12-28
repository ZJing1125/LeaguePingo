package liveprobe

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
	"time"
)

const hit = `{"EventID":4,"EventName":"ChampionKill","EventTime":120.25,"KillerName":"PRIVATE0","VictimName":"PRIVATE5","Assisters":["PRIVATE1"]}`

func auditFrame(t *testing.T, sec int, scenario string) Observation {
	t.Helper()
	return decodeAuditFrame(t, sec, scenario, nil)
}
func decodeAuditFrame(t *testing.T, sec int, scenario string, links *links) Observation {
	t.Helper()
	var rows []string
	for i, champ := range []string{"Ahri", "Jinx", "Lux", "Garen", "Ashe", "Ahri", "Ekko", "Jax", "Ziggs", "Leona"} {
		team := "ORDER"
		if i >= 5 {
			team = "CHAOS"
		}
		k, d, a := 0, 0, 0
		if sec >= 120 && scenario != "quiet" {
			switch i {
			case 0:
				k++
			case 5:
				d++
			case 1:
				if scenario != "mismatch" {
					a++
				}
			}
		}
		if scenario == "incomplete-kda" && sec == 42 && i == 8 {
			d = -1
		}
		if scenario == "roster" && sec == 42 && i == 8 {
			champ = ""
		}
		if scenario == "unlisted" && i == 8 {
			champ = "PRIVATE"
		}
		rows = append(rows, fmt.Sprintf(`{"riotId":"PRIVATE%d","team":"%s","rawChampionName":"game_character_displayname_%s","scores":{"kills":%d,"deaths":%d,"assists":%d}}`, i, team, champ, k, d, a))
	}
	if sec%2 == 1 {
		slices.Reverse(rows)
	}
	events := ""
	if sec >= 120 && scenario != "quiet" {
		events = hit
		switch scenario {
		case "buildings", "event-names":
			buildings := `,{"EventID":5,"EventName":"TurretKilled","EventTime":110,"KillerName":"PRIVATE0","Assisters":["PRIVATE1"]},{"EventID":6,"EventName":"InhibKilled","EventTime":118,"KillerName":"PRIVATE0"},{"EventID":7,"EventName":"TurretKilled","EventTime":119,"KillerName":"minion","Assisters":[]}`
			if sec > 121 {
				buildings = strings.Replace(buildings, "110", "150", 1)
			}
			resources := `,{"EventID":8,"EventName":"DragonKill","EventTime":99,"KillerName":"PRIVATE6"},{"EventID":9,"EventName":"HeraldKill","EventTime":101}`
			if sec > 121 {
				resources = strings.Replace(resources, "99", "199", 1)
			}
			events += buildings + resources
		case "unmatched":
			events = strings.Replace(hit, "PRIVATE1", "PRIVATE-UNKNOWN", 1)
		case "retimed":
			if sec > 121 {
				events = strings.Replace(hit, "120.25", "180.25", 1)
			}
		case "invalid-feed":
			events += "," + hit
		}
	}
	body := fmt.Sprintf(`{"activePlayer":{"riotId":"PRIVATE0"},"allPlayers":[%s],"gameData":{"gameTime":%d.5,"mapNumber":11,"gameMode":"CLASSIC"},"events":{"Events":[%s]}}`, strings.Join(rows, ","), sec, events)
	if scenario == "event-names" {
		// Only the event aliases are untagged. The active player binding still uses the full Riot ID.
		body = strings.Replace(body, `"activePlayer":{"riotId":"PRIVATE0"}`, `"activePlayer":{"riotId":"PRIVATE0#TAG"}`, 1)
		for i := range 10 {
			full := fmt.Sprintf(`"riotId":"PRIVATE%d","team"`, i)
			aliases := fmt.Sprintf(`"riotId":"PRIVATE%d#TAG","summonerName":"legacy%d","riotIdGameName":"PRIVATE%d","team"`, i, i, i)
			body = strings.Replace(body, full, aliases, 1)
		}
	}
	o, err := decode([]byte(body), links)
	if err != nil {
		t.Fatal("synthetic sample rejected")
	}
	return o
}

func TestClosedParticipationOutcomes(t *testing.T) {
	for _, scenario := range []string{"consistent", "retimed", "mismatch", "quiet", "invalid-feed", "unmatched", "incomplete-kda", "roster", "unlisted", "failure", "gap"} {
		t.Run(scenario, func(t *testing.T) {
			var b bytes.Buffer
			r := newRecorder(&b)
			r.patch = "16.23"
			stats := &ParticipationStats{}
			r.summary.Participation = stats
			for sec := 0; sec <= 241; sec++ {
				if scenario == "gap" && sec >= 42 && sec <= 46 {
					continue
				}
				var fail error
				if scenario == "failure" && sec == 42 {
					fail = errors.New("PRIVATE")
				}
				if stop, err := r.sample(int64(sec)*1000, auditFrame(t, sec, scenario), fail); stop != "" || err != nil {
					t.Fatal(stop, err)
				}
			}
			if strings.Contains(b.String(), "PRIVATE") || strings.Contains(b.String(), "Ahri") || strings.Contains(b.String(), "Assisters") {
				t.Fatal("raw identifier or participant list leaked")
			}
			switch scenario {
			case "unlisted":
				if stats.MissingRoster != 0 || stats.Windows != 2 || stats.Outcomes["consistent"] != 1 || stats.Matched != 1 {
					t.Fatal("new champion disrupted other seats", stats)
				}
			case "gap", "failure", "roster":
				if stats.Windows != 1 || stats.Outcomes["consistent"] != 1 || scenario == "gap" && stats.Resets != 1 || scenario == "roster" && stats.MissingRoster != 1 {
					t.Fatal(stats)
				}
			default:
				if stats.Windows != 2 || stats.Outcomes[scenario] == 0 {
					t.Fatal(stats)
				}
				if scenario == "consistent" && (stats.Matched != 1 || stats.Events != 1 || stats.Outcomes["quiet"] != 1) {
					t.Fatal("repeated event double counted", stats)
				}
				if scenario == "retimed" && (stats.Events != 1 || stats.Matched != 1 || stats.Outcomes["consistent"] != 1) {
					t.Fatal("retimed kill counted twice", stats)
				}
				if scenario == "unmatched" && (stats.Matched != 0 || stats.Events != 1) {
					t.Fatal(stats)
				}
				if scenario == "invalid-feed" && stats.Events != 0 {
					t.Fatal(stats)
				}
			}
			if strings.Count(b.String(), `"participation":`) != stats.Windows {
				t.Fatal("unsealed window exported")
			}
		})
	}
}

func TestProbeAuditScope(t *testing.T) {
	for _, o := range []Options{{Queue: 420}, {Patch: "16.23"}, {Patch: "16.23", Queue: 2400}, {Patch: "16.23", Queue: 440}} {
		ctx, cancel := context.WithCancel(context.Background())
		o.Duration = time.Second
		var b bytes.Buffer
		s, err := Record(ctx, &b, readerFunc(func(context.Context) (Observation, error) {
			cancel()
			obs := auditFrame(t, 0, "quiet")
			obs.Mode = "ARAM"
			return obs, nil
		}), o)
		cancel()
		if err != nil || (s.Participation != nil) != (o.Queue == 440) {
			t.Fatal("unexpected audit scope")
		}
		if s.Participation != nil && (s.Participation.Unsupported != 1 || s.Participation.Windows != 0) {
			t.Fatal("unsupported mode")
		}
		var header struct{ Schema int }
		if json.NewDecoder(&b).Decode(&header) != nil || header.Schema != 3 {
			t.Fatal("schema version")
		}
	}
	r := newRecorder(io.Discard)
	r.patch = "16.23"
	r.summary.Participation = &ParticipationStats{}
	for sec := 0; sec <= 120; sec++ {
		r.sample(int64(sec)*1000, auditFrame(t, sec, "consistent"), nil)
	}
	r.encoder = json.NewEncoder(brokenWriter{})
	if _, err := r.sample(121000, auditFrame(t, 121, "consistent"), nil); err == nil || r.summary.Participation.Windows != 0 {
		t.Fatal("counted unwritten result")
	}
}
