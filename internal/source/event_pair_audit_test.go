package source

import (
	"fmt"
	"testing"

	"leaguepingo/internal/core"
)

// Inputs were independently parsed on the same guarded connection.
// Never infer a participant ID translation from names or champions.
func sameAuditLineup(a, b *core.MatchDetail) bool {
	if a == nil || b == nil || a.GameID <= 0 || a.GameID != b.GameID || a.ConnectionID != b.ConnectionID || a.Partial || b.Partial ||
		a.MapID == nil || b.MapID == nil || *a.MapID != 11 || *b.MapID != 11 || len(a.Players) != 10 || len(b.Players) != 10 {
		return false
	}
	first := a.Players[0].Summary
	if first.QueueID != 420 && first.QueueID != 440 || !auditVersion.MatchString(first.GameVersion) {
		return false
	}
	type seat struct {
		team, champion int
		target         bool
	}
	index := map[int]seat{}
	for i, d := range []*core.MatchDetail{a, b} {
		for _, p := range d.Players {
			s := p.Summary
			if s.GameID != a.GameID || s.QueueID != first.QueueID || s.GameVersion != first.GameVersion || s.ChampionID <= 0 || core.IsRemake(s) {
				return false
			}
			v := seat{p.TeamID, s.ChampionID, p.Target}
			if i == 0 {
				index[p.ParticipantID] = v
				continue
			}
			if index[p.ParticipantID] != v {
				return false
			}
			delete(index, p.ParticipantID)
		}
	}
	return len(index) == 0
}

// Match only unique, exact millisecond events. Assists and coordinates are
// compared after matching and cannot be used to silently choose a candidate.
func auditEventPairs(left, right []core.TimelineEvent, c map[string]int) {
	type eventKey struct {
		at     int64
		kind   string
		victim int
	}
	type pair [2][]core.TimelineEvent
	pairs := map[eventKey]pair{}
	for i, events := range [][]core.TimelineEvent{left, right} {
		for _, e := range events {
			switch e.Type {
			case "CHAMPION_KILL", "BUILDING_KILL", "ELITE_MONSTER_KILL":
			default:
				continue
			}
			key := eventKey{e.Timestamp, e.Type, e.VictimID}
			group := pairs[key]
			group[i] = append(group[i], e)
			pairs[key] = group
		}
	}
	for key, p := range pairs {
		prefix := "pair_" + key.kind + "_"
		if len(p[0]) != 1 || len(p[1]) != 1 {
			reason := "unmatched"
			if len(p[0]) > 1 || len(p[1]) > 1 {
				reason = "ambiguous"
			}
			c[prefix+reason+"_lcu"] += len(p[0])
			c[prefix+reason+"_sgp"] += len(p[1])
			continue
		}
		a, b := p[0][0], p[1][0]
		x, y := a.Attribution(), b.Attribution()
		// Separate the lane comparison from the older event agreement
		// denominator. No empty lane can agree with another empty lane.
		if a.Building == "TOWER_BUILDING" && b.Building == "TOWER_BUILDING" && a.Type == "BUILDING_KILL" {
			switch {
			case !x.Usable() || !y.Usable() || a.Position == nil || b.Position == nil || x.TowerLane == "" || y.TowerLane == "":
				c["pair_tower_lane_unknown"]++
			case x.TowerLane != y.TowerLane || a.KillerID != b.KillerID || x.AssistIDs != y.AssistIDs || *a.Position != *b.Position:
				c["pair_tower_lane_different"]++
			default:
				c["pair_tower_lane_agree"]++
			}
		}
		switch {
		case !x.Usable() || !y.Usable() || a.Position == nil || b.Position == nil,
			(a.Type == "ELITE_MONSTER_KILL" && (a.Monster == "" || b.Monster == "")) || (a.Type == "BUILDING_KILL" && (a.Building == "" || b.Building == "")):
			c[prefix+"unknown"]++
		case a.KillerID != b.KillerID || a.Monster != b.Monster || a.Building != b.Building || x.AssistIDs != y.AssistIDs || *a.Position != *b.Position:
			c[prefix+"different"]++
		default:
			c[prefix+"agree"]++
		}
	}
}

func TestAuditEventPairsRequireUniqueTimeAndParticipants(t *testing.T) {
	d := core.MatchDetail{GameID: 42, MapID: new(11)}
	for i := 1; i <= 10; i++ {
		d.Players = append(d.Players, core.MatchPlayer{ParticipantID: i, Target: i == 1, TeamID: 100 * (1 + (i-1)/5), Summary: core.Match{GameID: 42, GameVersion: "16.24", ChampionID: 20 + i, QueueID: 440}})
	}
	if !sameAuditLineup(&d, &d) {
		t.Fatal("valid scope")
	}
	other := d
	other.Players = append([]core.MatchPlayer(nil), d.Players...)
	other.Players[0].Summary.ChampionID++
	if sameAuditLineup(&d, &other) {
		t.Fatal("roster mismatch")
	}
	event := func(at int, extra string) core.TimelineEvent {
		raw := fmt.Sprintf(`{"gameId":42,"frames":[{"timestamp":60000,"events":[{"type":"CHAMPION_KILL","timestamp":%d,"killerId":1,"victimId":6,"position":{"x":1200,"y":2400}%s}]}]}`, at, extra)
		tl, err := core.ParseMatchTimeline([]byte(raw), d)
		if err != nil {
			t.Fatal(err)
		}
		return tl.Events[0]
	}
	one := event(10, `,"assistingParticipantIds":[2,3]`)
	for _, tc := range []struct {
		want   string
		others []core.TimelineEvent
	}{
		{"agree", []core.TimelineEvent{event(10, `,"assistingParticipantIds":[3,2]`)}},
		{"different", []core.TimelineEvent{event(10, `,"assistingParticipantIds":[]`)}},
		{"unknown", []core.TimelineEvent{event(10, "")}},
		{"unmatched_lcu", []core.TimelineEvent{event(11, `,"assistingParticipantIds":[2,3]`)}},
		{"ambiguous_lcu", []core.TimelineEvent{one, one}},
	} {
		c := map[string]int{}
		auditEventPairs([]core.TimelineEvent{one}, tc.others, c)
		if c["pair_CHAMPION_KILL_"+tc.want] != 1 || tc.want != "agree" && c["pair_CHAMPION_KILL_agree"] != 0 {
			t.Error(tc.want, c)
		}
	}
}

func TestSideTowerRequiresLaneAndAttribution(t *testing.T) {
	d := core.MatchDetail{GameID: 42, MapID: new(11)}
	for i := 1; i <= 10; i++ {
		d.Players = append(d.Players, core.MatchPlayer{ParticipantID: i, Target: i == 1, TeamID: 100 * (1 + (i-1)/5), Summary: core.Match{GameID: 42, QueueID: 440}})
	}
	event := func(lane, assists string, team int) []core.TimelineEvent {
		raw := fmt.Sprintf(`{"gameId":42,"frames":[{"timestamp":60000,"events":[{"type":"BUILDING_KILL","timestamp":50000,"killerId":1,"teamId":%d,"buildingType":"TOWER_BUILDING","laneType":%s,"position":{"x":1200,"y":2400},"assistingParticipantIds":%s}]}]}`, team, lane, assists)
		tl, err := core.ParseMatchTimeline([]byte(raw), d)
		if err != nil || len(tl.Events) != 1 {
			t.Fatal("lost unrelated timeline data", err)
		}
		return tl.Events
	}
	top := event(`"TOP_LANE"`, "[]", 200)
	for _, tc := range []struct {
		lane, assists, result string
		team, side, empty     int
	}{
		{`"TOP_LANE"`, "[]", "agree", 200, 1, 1},
		{`"BOT_LANE"`, "[2]", "different", 200, 1, 0},
		{`"MID_LANE"`, "[]", "different", 200, 0, 0},
		{`"TOP_LANE"`, "null", "unknown", 200, 0, 0},
		{`"TOP_LANE"`, "[]", "unknown", 100, 0, 0},
		{`"BOT_LANE"`, "[]", "unknown", 0, 0, 0},
		{`"OTHER"`, "[]", "unknown", 200, 0, 0},
		{`{}`, "[]", "unknown", 200, 0, 0},
	} {
		b := event(tc.lane, tc.assists, tc.team)
		counts := map[string]int{}
		auditEventCoverage(counts, b[0])
		auditEventPairs(top, b, counts)
		if counts["tower_events"] != 1 || counts["side_tower_attributed"] != tc.side ||
			counts["side_tower_empty_assists"] != tc.empty || counts["pair_tower_lane_"+tc.result] != 1 {
			t.Fatal(tc, counts)
		}
	}
}
