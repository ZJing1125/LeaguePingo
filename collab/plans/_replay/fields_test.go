// Run by filename from the repository root. No client, network or output files.
package livegame

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"maps"
	"os"
	"reflect"
	"testing"

	"leaguepingo/internal/core"
	"leaguepingo/internal/liveprobe"
)

type auditFrame struct {
	Observation *liveprobe.Observation
	Links       struct {
		Positions []string
		Roster    []struct{ Champion int }
	}
}

type roleKey struct {
	team     string
	champion int
}

func roleBit(s string) int {
	switch s {
	case "TOP":
		return 1
	case "JUNGLE":
		return 2
	case "MID", "MIDDLE":
		return 4
	case "BOTTOM", "ADC":
		return 8
	case "SUPPORT", "UTILITY":
		return 16
	}
	return 0
}

// Require both lineups. Compare by side and champion, never by response order.
func (f auditFrame) roles() map[roleKey]int {
	if f.Observation == nil || len(f.Observation.Players) != 10 || len(f.Links.Roster) != 10 || len(f.Links.Positions) != 10 {
		return nil
	}
	lineup := map[roleKey]int{}
	masks := map[string]int{}
	for i, p := range f.Observation.Players {
		key := roleKey{p.Team, f.Links.Roster[i].Champion}
		bit := roleBit(f.Links.Positions[i])
		if p.Index != i || bit == 0 || key.champion <= 0 || lineup[key] != 0 {
			return nil
		}
		masks[p.Team] |= bit
		lineup[key] = bit
	}
	if masks["ORDER"] != 31 || masks["CHAOS"] != 31 {
		return nil
	}
	return lineup
}

func TestRoleCoverage(t *testing.T) {
	var f auditFrame
	f.Observation = &liveprobe.Observation{}
	for i, role := range []string{"TOP", "JUNGLE", "MIDDLE", "BOTTOM", "UTILITY", "TOP", "JUNGLE", "MID", "ADC", "SUPPORT"} {
		team := "ORDER"
		if i >= 5 {
			team = "CHAOS"
		}
		f.Observation.Players = append(f.Observation.Players, liveprobe.Slot{Index: i, Team: team})
		f.Links.Roster = append(f.Links.Roster, struct{ Champion int }{i%5 + 1})
		f.Links.Positions = append(f.Links.Positions, role)
	}
	if len(f.roles()) != 10 {
		t.Fatal("opposite teams and aliases")
	}
	f.Links.Positions[9] = "ADC"
	if f.roles() != nil {
		t.Fatal("duplicate role")
	}
	f.Links.Positions[9] = "SUPPORT"
	f.Links.Roster[9].Champion = 1
	if f.roles() != nil {
		t.Fatal("ambiguous champion")
	}
	f.Links.Positions = nil
	if f.roles() != nil {
		t.Fatal("missing positions")
	}
}

func TestArchivedCoverage(t *testing.T) {
	path := os.Getenv("LP_SCHEMA4_ARCHIVE")
	if path == "" {
		t.Skip("optional local Schema 4 archive")
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal("archive unavailable")
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, (64<<20)+1))
	if err != nil || len(data) > 64<<20 {
		t.Fatal("invalid archive size")
	}
	report, err := liveprobe.ReplayMatch(bytes.NewReader(data))
	if err != nil {
		t.Fatal("archive failed replay validation")
	}
	z, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal("invalid compression")
	}
	defer z.Close()
	scan := bufio.NewScanner(io.LimitReader(z, 256<<20))
	scan.Buffer(nil, 2<<20)
	var first map[roleKey]int
	var frames, gold, events, ten, self, roles, stable, seats, kda, levels, items, cs, positive, offGrid int
	for scan.Scan() {
		var f auditFrame
		if json.Unmarshal(scan.Bytes(), &f) != nil {
			t.Fatal("invalid line")
		}
		o := f.Observation
		if o == nil {
			continue
		}
		frames++
		if o.Gold.Status == liveprobe.Present && o.Gold.Value != nil {
			gold++
		}
		if o.EventsStatus == liveprobe.Present {
			events++
		}
		if len(o.Players) == 10 {
			ten++
		}
		n := 0
		for _, p := range o.Players {
			seats++
			if p.Relation == "self" {
				n++
			}
			if p.Kills.Status == liveprobe.Present && p.Assists.Status == liveprobe.Present && p.Deaths.Status == liveprobe.Present {
				kda++
			}
			if p.Level.Status == liveprobe.Present {
				levels++
			}
			if p.ItemsStatus == liveprobe.Present {
				items++
			}
			if v := p.CreepScore; v.Status == liveprobe.Present && v.Value != nil {
				cs++
				if *v.Value > 0 {
					positive++
				}
				if int(*v.Value)%10 != 0 {
					offGrid++
				}
			}
		}
		if n == 1 {
			self++
		}
		if now := f.roles(); now != nil {
			roles++
			if first == nil {
				first = now
			}
			if maps.Equal(now, first) {
				stable++
			}
		}
	}
	if scan.Err() != nil || frames != report.Successes {
		t.Fatal("coverage denominator mismatch")
	}
	t.Logf("patch=%s queue=%d attempts=%d trailingFailures=%d frames=%d ten=%d self=%d gold=%d events=%d bothRoleSets=%d sameAsFirst=%d", report.Patch, report.Queue, report.Attempts, report.TrailingFailures, frames, ten, self, gold, events, roles, stable)
	t.Logf("seats=%d kda=%d level=%d inventory=%d cs=%d positiveCS=%d nonMultipleOfTen=%d", seats, kda, levels, items, cs, positive, offGrid)
}

// Report differences rather than permanently requiring a parser blind spot.
func TestTimelineProjection(t *testing.T) {
	d := core.MatchDetail{GameID: 42, MapID: new(11)}
	for i := 1; i <= 10; i++ {
		d.Players = append(d.Players, core.MatchPlayer{ParticipantID: i, TeamID: 100 * (1 + (i-1)/5), Target: i == 1, Summary: core.Match{GameID: 42, QueueID: 440}})
	}
	var baseline []core.TimelineEvent
	for _, test := range []struct{ name, extra string }{
		{"baseline", ""},
		{"assist", `,"assistingParticipantIds":[3]`},
		{"position", `,"position":{"x":4200,"y":5100}`},
		{"both", `,"position":{"x":4200,"y":5100},"assistingParticipantIds":[3]`},
		{"invalid_position", `,"position":{"x":99999,"y":5100}`},
	} {
		raw := `{"gameId":42,"participants":[{"participantId":1,"puuid":"fixture"}],"frames":[{"timestamp":60000,"events":[{"type":"CHAMPION_KILL","timestamp":32000,"killerId":1,"victimId":6` + test.extra + `}]}]}`
		data, err := core.ParseMatchTimeline([]byte(raw), d)
		sgp, otherErr := core.ParseSGPTimeline([]byte(`{"metadata":{"product":"lol","info_type":"details","match_id":"TEST_42"},"json":`+raw+`}`), d, "fixture", "TEST")
		if err != nil || otherErr != nil || len(data.Events) != 1 || len(sgp.Events) != 1 {
			t.Fatal("timeline fixture rejected")
		}
		if (data.Events[0].Position != nil) != (test.name == "position" || test.name == "both") {
			t.Fatal("coordinate validation")
		}
		if !reflect.DeepEqual(data.Events, sgp.Events) {
			t.Fatal("source projections differ")
		}
		if test.name == "baseline" {
			baseline = data.Events
		}
		a := data.Events[0].Attribution()
		if a.Usable() != (test.name == "both") {
			t.Fatal("spatial attribution requires position and participation")
		}
		t.Logf("%s position=%s assists=%s eligible=%t changed=%t", test.name, a.Position, a.Assists, a.Usable(), !reflect.DeepEqual(baseline, data.Events))
	}
}

// One synthetic player, one changed field per pass. Checks the public per-player
// summary only, independently from any cohort-derived history scores.
func TestDetailProjection(t *testing.T) {
	read := func(key string) core.Match {
		t.Helper()
		stats := map[string]int{}
		if key != "" {
			stats[key] = 17
		}
		participant := map[string]any{"participantId": 1, "puuid": "fixture", "teamId": 100, "championId": 23, "stats": stats}
		game := map[string]any{"gameId": 42, "platformId": "TEST", "queueId": 440, "participants": []any{participant}}
		encode := func(v any) []byte {
			b, err := json.Marshal(v)
			if err != nil {
				t.Fatal(err)
			}
			return b
		}
		local, err := core.ParseMatchDetail(encode(game), 42, "fixture")
		delete(participant, "stats")
		if key != "" {
			participant[key] = stats[key]
		}
		remote, otherErr := core.ParseSGPMatchDetail(encode(map[string]any{"metadata": map[string]string{"product": "lol", "info_type": "summary", "match_id": "TEST_42"}, "json": game}), 42, "fixture", "TEST")
		if err != nil || otherErr != nil || len(local.Players) != 1 || len(remote.Players) != 1 {
			t.Fatal("detail fixture rejected")
		}
		a, b := local.Players[0].Summary, remote.Players[0].Summary
		if !reflect.DeepEqual(a, b) {
			t.Fatalf("projections differ for %s", key)
		}
		return a
	}
	base := read("")
	for _, key := range []string{"totalDamageDealtToChampions", "totalDamageTaken", "visionScore", "totalHeal", "totalDamageShieldedOnTeammates", "timeCCingOthers", "totalTimeCrowdControlDealt", "damageDealtToTurrets", "damageDealtToObjectives", "damageSelfMitigated"} {
		changed := !reflect.DeepEqual(base, read(key))
		if key == "totalDamageDealtToChampions" && !changed {
			t.Fatal("positive control missing")
		}
		t.Logf("%s changed=%t", key, changed)
	}
}
