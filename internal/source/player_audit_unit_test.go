package source

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"leaguepingo/internal/core"
)

func auditFixtureSource(t *testing.T, repeat bool) (*TencentLCU, *int) {
	t.Helper()
	s, _, _ := rankedTestSource(t, syntheticRanked)
	participants := []any{}
	frames := map[string]any{}
	for i := 1; i <= 10; i++ {
		id := fmt.Sprintf("private-participant-%d", i)
		if i == 1 {
			id = "target"
		}
		team := 100
		if i > 5 {
			team = 200
		}
		p := map[string]any{"participantId": i, "puuid": id, "teamId": team, "championId": 1, "riotIdGameName": "private-display-name", "riotIdTagline": "PRIVATE", "kills": 1, "deaths": 0, "assists": 1, "win": i <= 5, "goldEarned": 200, "totalDamageDealtToChampions": 100, "totalDamageTaken": 50, "totalMinionsKilled": 10, "neutralMinionsKilled": 0, "champLevel": 2, "visionScore": 0, "wardsPlaced": 0, "wardsKilled": 0, "visionWardsBoughtInGame": 0, "spell1Id": 4, "spell2Id": 14, "teamPosition": "MIDDLE"}
		p["totalHeal"], p["timeCCingOthers"] = 0, -1
		p["damageDealtToTurrets"], p["damageDealtToObjectives"] = nil, 3000
		for slot := 0; slot < 7; slot++ {
			p[fmt.Sprintf("item%d", slot)] = 0
		}
		participants = append(participants, p)
		frames[strconv.Itoa(i)] = map[string]any{"participantId": i, "totalGold": 200, "minionsKilled": 10, "jungleMinionsKilled": 0, "level": 2, "position": map[string]int{"x": 1000, "y": 2000}}
	}
	stamp := time.Now().Add(-time.Hour).UnixMilli()
	game := map[string]any{"gameId": 42, "platformId": "NJ100", "gameVersion": "16.24.1.2", "queueId": 420, "mapId": 11, "gameCreation": stamp, "gameDuration": 600, "participants": participants}
	gameRaw, _ := json.Marshal(game)
	detail, _ := core.ParseSGPMatchDetail([]byte(`{"metadata":{"product":"lol","info_type":"summary","match_id":"NJ100_42"},"json":`+string(gameRaw)+`}`), 42, "target", "NJ100")
	// Convert the same flat source to its LCU representation, independently of
	// normalizeSGPGame: the source comparison must exercise both parsers.
	localPlayers := []any{}
	for _, item := range participants {
		p := item.(map[string]any)
		out := map[string]any{}
		for k, v := range p {
			out[k] = v
		}
		out["stats"] = p
		localPlayers = append(localPlayers, out)
	}
	localGame := map[string]any{}
	for k, v := range game {
		localGame[k] = v
	}
	localGame["participants"] = localPlayers
	localRaw, _ := json.Marshal(localGame)
	timeline := map[string]any{"gameId": 42, "participants": []any{map[string]any{"participantId": 1, "puuid": "target"}}, "frames": []any{map[string]any{"timestamp": 0, "participantFrames": frames, "events": []any{}}, map[string]any{"timestamp": 60000, "participantFrames": frames, "events": []any{map[string]any{"timestamp": 30000, "type": "SKILL_LEVEL_UP", "participantId": 1, "skillSlot": 1},
		map[string]any{"type": "CHAMPION_KILL", "timestamp": 31000, "killerId": 1, "victimId": 6, "assistingParticipantIds": []int{2, 3}, "position": map[string]int{"x": 1000, "y": 1234}},
		map[string]any{"type": "CHAMPION_KILL", "timestamp": 32000, "killerId": 1, "victimId": 7, "assistingParticipantIds": []int{2, 2}, "position": map[string]int{"x": 1000, "y": 1234}},
		map[string]any{"type": "CHAMPION_KILL", "timestamp": 33000, "killerId": 0, "victimId": 8, "position": map[string]int{"x": 0, "y": 0}},
	}}}}
	timelineRaw, _ := json.Marshal(timeline)
	original := s.client.HTTP.Transport
	s.client.HTTP.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/lol-gameflow/v1/session":
			return jsonResponse(`{"gameData":{"queue":{"id":420}}}`), nil
		case "/lol-seasons/v1/season/product/LOL":
			return jsonResponse(fmt.Sprintf(`{"seasonStart":%d,"seasonEnd":%d}`, stamp-60*24*60*60*1000, stamp+60*24*60*60*1000)), nil
		case "/lol-match-history/v1/games/42":
			return jsonResponse(string(localRaw)), nil
		case "/lol-match-history/v1/game-timelines/42":
			return jsonResponse(string(timelineRaw)), nil
		}
		return original.RoundTrip(r)
	})
	requests := new(int)
	s.sgp.http = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		*requests++
		switch r.URL.Path {
		case "/leagues-ledge/v2/rankedStats/puuid/target":
			return jsonResponse(syntheticRanked), nil
		case "/match-history-query/v1/products/lol/NJ100_42/SUMMARY":
			return jsonResponse(`{"metadata":{"product":"lol","info_type":"summary","match_id":"NJ100_42"},"json":` + string(gameRaw) + `}`), nil
		case "/match-history-query/v1/products/lol/NJ100_42/DETAILS":
			return jsonResponse(`{"metadata":{"product":"lol","info_type":"details","match_id":"NJ100_42"},"json":` + string(timelineRaw) + `}`), nil
		case "/match-history-query/v1/products/lol/player/target/SUMMARY":
			offset, _ := strconv.Atoi(r.URL.Query().Get("startIndex"))
			if repeat {
				offset = 0
			}
			n := 20
			if offset == 40 {
				n = 2
			}
			games := []any{}
			for i := 0; i < n; i++ {
				id := 42 + offset + i
				g := map[string]any{}
				for k, v := range game {
					g[k] = v
				}
				g["gameId"] = id
				g["gameCreation"] = stamp - int64(offset+i)*3600000
				games = append(games, map[string]any{"metadata": map[string]any{"product": "lol", "info_type": "summary", "match_id": fmt.Sprintf("NJ100_%d", id)}, "json": g})
			}
			b, _ := json.Marshal(map[string]any{"games": games})
			return jsonResponse(string(b)), nil
		default:
			t.Fatal("unexpected audit destination (redacted)")
			return nil, nil
		}
	})}
	if detail.Partial {
		t.Fatal("invalid full-team fixture")
	}
	return s, requests
}

func TestPlayerAuditUsesBoundedRealPathsAndOnlyAllowListedReport(t *testing.T) {
	s, requests := auditFixtureSource(t, false)
	r := runPlayerAudit(context.Background(), s, "target", "all", func() error { return nil })
	if *requests != 6 {
		t.Fatal("unexpected remote count", *requests)
	}
	for _, step := range r.Steps {
		if step.Section == "rank_compare" {
			if step.State != "different" || len(step.Different) != 4 || step.Counts["same_known_season"] != 0 {
				t.Fatal("ranked source disagreement or unknown season was hidden", step)
			}
			continue
		}
		if step.State != "verified" {
			t.Fatalf("%s %s", step.Section, step.State)
		}
		if step.Section == "sample_analysis" && (step.Counts["unique_games"] != 42 || step.Counts["days30_boundary_reached"] != 0 || step.Counts["hours12_boundary_reached"] != 1 || step.Counts["queue420_month_wins"] != 42) {
			t.Fatal("coverage claimed a complete month or mixed queues", step.Counts)
		}
		if strings.HasPrefix(step.Section, "detail_") && step.Section != "detail_compare" && (step.Counts["players"] != 10 || step.Counts["targets"] != 1 || step.Counts["participation"] != 10 || step.Counts["seven_item_slots"] != 10 || step.Counts["vision"] != 10) {
			t.Fatal("detail coverage lost zero values", step.Counts)
		}
		if strings.HasPrefix(step.Section, "timeline_") && (step.Counts["full_team_gold_frames"] != 2 || step.Counts["SKILL_LEVEL_UP"] != 1) {
			t.Fatal("timeline coverage incorrect", step.Counts)
		}
	}
	raw, _ := json.Marshal(r)
	for _, forbidden := range []string{"private-", "PRIVATE", "NJ100", "puuid", "https:", "synthetic-ranked-token"} {
		if strings.Contains(string(raw), forbidden) {
			t.Fatal("report leaked a non-allow-listed field")
		}
	}
}

func TestPlayerAuditRepeatedPagesAndSourceDifferencesStayVisible(t *testing.T) {
	s, requests := auditFixtureSource(t, true)
	r := runPlayerAudit(context.Background(), s, "target", "history", func() error { return nil })
	if *requests != 2 {
		t.Fatal("repeated pages continued scanning", *requests)
	}
	for _, step := range r.Steps {
		if step.Section == "history_page_2" && (step.State != "partial" || step.Counts["duplicates"] != 20) {
			t.Fatal("duplicate evidence hidden")
		}
		if step.Section == "sample_analysis" && (step.State != "partial" || step.Counts["hours12_boundary_reached"] != 0) {
			t.Fatal("broken cursor claimed complete range")
		}
	}
	a := core.MatchDetail{Players: []core.MatchPlayer{{ParticipantID: 1, Summary: core.Match{Gold: intValue(0)}}}}
	b := core.MatchDetail{Players: []core.MatchPlayer{{ParticipantID: 1}}}
	if got := auditDetailDifferences(a, b); len(got) != 1 || got[0] != "gold" {
		t.Fatal("missing versus zero source difference hidden", got)
	}
}

func TestPlayerAuditStopsAfterAccountOrPhaseChangeAndHasNoAutoRetries(t *testing.T) {
	s, requests := auditFixtureSource(t, false)
	checks := 0
	r := runPlayerAudit(context.Background(), s, "target", "all", func() error {
		checks++
		if checks >= 2 {
			return fmt.Errorf("private-identity-error")
		}
		return nil
	})
	if *requests != 0 || r.Steps[0].State != "interrupted" {
		t.Fatal("audit continued after context changed")
	}
	for _, step := range r.Steps[1:] {
		if step.State != "not_run" {
			t.Fatal("later check executed")
		}
	}
	s, requests = auditFixtureSource(t, false)
	s.sgp.http.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
		*requests++
		return nil, fmt.Errorf("private-network-response")
	})
	r = runPlayerAudit(context.Background(), s, "target", "rank", func() error { return nil })
	if *requests != 1 || r.Steps[1].State != "failed" {
		t.Fatal("failure retried or presented as verified")
	}
	raw, _ := json.Marshal(r)
	if strings.Contains(string(raw), "private-") {
		t.Fatal("raw error in report")
	}
}

func intValue(n int) *int { return &n }

func TestAuditAttributionBySource(t *testing.T) {
	s, _ := auditFixtureSource(t, false)
	report := runPlayerAudit(context.Background(), s, "target", "match", func() error { return nil })
	var seen int
	for _, step := range report.Steps {
		c := step.Counts
		switch step.Section {
		case "detail_lcu", "detail_sgp":
			if c["queue_420"] != 1 || c["patch_major"] != 16 || c["patch_minor"] != 24 || c["heal_present"] != 10 || c["heal_zero"] != 10 || c["shield_missing"] != 10 || c["cc_invalid"] != 10 || c["turret_damage_null"] != 10 || c["objective_damage_present"] != 10 {
				t.Fatal("missing detail coverage", step.Section)
			}
		case "timeline_lcu", "timeline_sgp":
			if c["CHAMPION_KILL"] != 3 || c["CHAMPION_KILL_position_valid"] != 2 || c["CHAMPION_KILL_assists_duplicate"] != 1 || c["CHAMPION_KILL_owner_unowned"] != 1 || c["CHAMPION_KILL_spatial_attribution"] != 1 {
				t.Fatal("missing event coverage", step.Section)
			}
			if step.Section == "timeline_sgp" && (c["pair_scope"] != 1 || c["pair_CHAMPION_KILL_agree"] != 1 || c["pair_CHAMPION_KILL_unknown"] != 2) {
				t.Fatal("unexpected event pairs", c)
			}
		default:
			continue
		}
		seen++
	}
	if seen != 4 {
		t.Fatal("incomplete coverage")
	}
}

func TestAuditWrongSourceOrSchemaDoesNotInventZero(t *testing.T) {
	for _, source := range []string{"lcu", "sgp", "unknown"} {
		c := map[string]int{}
		if auditContributionFields([]byte(`{"participants":[]}`), source, 1, c) == nil || len(c) != 0 {
			t.Fatal("misleading coverage")
		}
	}
}

func TestAuditTimelineRequiresSameSourceDetail(t *testing.T) {
	s, _ := auditFixtureSource(t, false)
	base := s.client.HTTP.Transport
	s.client.HTTP.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/lol-match-history/v1/games/42":
			return jsonResponse(`{"gameId":41}`), nil
		case "/lol-match-history/v1/game-timelines/42":
			t.Fatal("borrowed remote roster for rejected local match")
		}
		return base.RoundTrip(r)
	})
	report := runPlayerAudit(context.Background(), s, "target", "match", func() error { return nil })
	states := map[string]string{}
	for _, step := range report.Steps {
		states[step.Section] = step.State
	}
	if states["detail_lcu"] != "failed" || states["timeline_lcu"] != "not_available" || states["timeline_sgp"] != "verified" {
		t.Fatal(states)
	}
}

func TestContributionAuditNeverExportsStatsOrUntrustedKeys(t *testing.T) {
	c := map[string]int{}
	raw := []byte(`{"participants":[{"stats":{"private-field":123456,"totalHeal":123456,"turretKills":1.5}}]}`)
	if auditContributionFields(raw, "lcu", 1, c) != nil || c["heal_present"] != 1 || c["turret_kills_invalid"] != 1 {
		t.Fatal("field audit")
	}
	out, _ := json.Marshal(c)
	if strings.Contains(string(out), "private") || strings.Contains(string(out), "123456") {
		t.Fatal("untrusted key or value in report")
	}
}

func TestAuditTimelineMissingGameIDCannotPair(t *testing.T) {
	s, _ := auditFixtureSource(t, false)
	base := s.client.HTTP.Transport
	s.client.HTTP.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/lol-match-history/v1/game-timelines/42" {
			return jsonResponse(`{"frames":[{"timestamp":60000,"events":[{"type":"CHAMPION_KILL","timestamp":32000,"killerId":1,"victimId":7}]}]}`), nil
		}
		return base.RoundTrip(r)
	})
	report := runPlayerAudit(context.Background(), s, "target", "match", func() error { return nil })
	var seen int
	for _, step := range report.Steps {
		switch step.Section {
		case "timeline_lcu":
			if step.Counts["CHAMPION_KILL_owner_unverified"] != 1 {
				t.Fatal("missing id silently trusted or event erased")
			}
		case "timeline_sgp":
			if scope, ok := step.Counts["pair_scope"]; !ok || scope != 0 {
				t.Fatal("paired without explicit timeline id")
			}
		default:
			continue
		}
		seen++
	}
	if seen != 2 {
		t.Fatal("missing timeline checks")
	}
}
