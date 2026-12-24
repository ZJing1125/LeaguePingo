package core

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func rankedHorsePlayers() []Participant {
	out := []Participant{}
	// Two players start in the same tier so the fixture exercises overflow and tie-breaking.
	for cell, score := range []float64{62, 85, 55, 66, 62} {
		a := BuildPlayerAnalysis(horseHistory(20, 420, score), 420, time.Now(), true)
		seat := cell
		out = append(out, Participant{Key: fmt.Sprint(cell), Team: "ally", CellID: &seat, IdentityState: IdentityKnown,
			Position: []string{"TOP", "JUNGLE", "MIDDLE", "BOTTOM", "UTILITY"}[cell],
			Scout:    &ScoutReport{State: "ready", Complete30: true, Queues: []ScoutQueue{{QueueID: 420, Analysis: a}}}})
	}
	return out
}

func TestTeamRankAssignsIndependentLabelsAndKeepsPhysicalFloors(t *testing.T) {
	players := rankedHorsePlayers()
	ApplyTeamRatings(players, 420)
	// V5 assigns personal horse tiers independently (allowing same-tier peers)
	// while keeping team Place distinct: 中等马 / 千里马 / 下等马 / 上等马 / 中等马.
	for i, label := range []string{"中等马", "千里马", "下等马", "上等马", "中等马"} {
		if players[i].TeamRating.Label != label {
			t.Fatalf("floor %d got %s want %s", i+1, players[i].TeamRating.Label, label)
		}
	}
	if players[0].TeamRating.Place != 3 || players[4].TeamRating.Place != 4 {
		t.Fatalf("expected distinct team places for equal-tier peers, got %d and %d", players[0].TeamRating.Place, players[4].TeamRating.Place)
	}
	lines, _, rated := HorseBriefLines(Snapshot{QueueID: 420, Participants: players}, true)
	body := AnalysisBriefBody(lines)
	if rated != 5 || !strings.Contains(body, "1楼(上) 🐎中等马") || !strings.Contains(body, "2楼(野) 🦄千里马") || !strings.Contains(body, "5楼(辅) 🐎中等马") || strings.Count(body, "\n") != 5 || !ValidAnalysisBriefBody(body) {
		t.Fatal("multiline format changed seats or lost grades", body)
	}
	players[0].Scout.Queues[0].FetchStatus = StatusPending
	players[0].Scout.Queues[0].Analysis.ScoredGames = 3
	ApplyTeamRatings(players, 420)
	for _, p := range players[1:] {
		if p.TeamRating.Label != "评分待齐" || p.TeamRating.Place != 0 {
			t.Fatal("incomplete team received final grades")
		}
	}
	// Once seat 1 finishes with a small sample (StatusSuccess, 3 games), it shows
	// 样本少 without blocking the remaining 4 teammates from receiving final tiers.
	players[0].Scout.Queues[0].FetchStatus = StatusSuccess
	players[0].Scout.Queues[0].Analysis.State = "sample"
	ApplyTeamRatings(players, 420)
	if players[0].TeamRating.Label != "样本少" {
		t.Fatalf("expected 样本少 for finished 3-game peer, got %+v", players[0].TeamRating)
	}
	for i, label := range map[int]string{1: "千里马", 2: "下等马", 3: "上等马", 4: "中等马"} {
		if players[i].TeamRating == nil || players[i].TeamRating.Label != label || players[i].TeamRating.Rated != 4 {
			t.Fatal("finished small-sample peer blocked visible team", i, players[i].TeamRating)
		}
	}

	players[0].IdentityState = IdentityUnavailable
	ApplyTeamRatings(players, 420)
	if players[0].TeamRating != nil {
		t.Fatal("hidden identity received a horse label")
	}
	for i, label := range map[int]string{1: "千里马", 2: "下等马", 3: "上等马", 4: "中等马"} {
		if players[i].TeamRating == nil || players[i].TeamRating.Label != label || players[i].TeamRating.Rated != 4 {
			t.Fatal("hidden identity occupied a ranking slot", i, players[i].TeamRating)
		}
	}
	// Streamer-mode hidden peer must never promote remaining low-score players into 千里马/上等马.
	for i, sc := range map[int]float64{1: 50, 2: 48, 3: 45, 4: 35} {
		val := sc
		players[i].Scout.Queues[0].Analysis.Score = &val
	}
	ApplyTeamRatings(players, 420)
	for i, label := range map[int]string{1: "下等马", 2: "下等马", 3: "下等马", 4: "纯牛马"} {
		if players[i].TeamRating.Label != label {
			t.Fatalf("hidden peer misrated low score at index %d: got %s want %s", i, players[i].TeamRating.Label, label)
		}
	}
	// Five identical 75-score peers must all receive 上等马 (never cascade to 4 tiers),
	// and swapping seats/positions must not alter any player's horse tier.
	equal := rankedHorsePlayers()
	for i := range equal {
		val := 75.0
		equal[i].Scout.Queues[0].Analysis.Score = &val
		equal[i].Scout.Queues[0].Analysis.Grade = "上等马"
	}
	ApplyTeamRatings(equal, 420)
	for i, p := range equal {
		if p.TeamRating.Label != "上等马" || p.TeamRating.Place != i+1 {
			t.Fatalf("equal 75-score seat %d: got %+v, want 上等马 place %d", i+1, p.TeamRating, i+1)
		}
	}
	// Swap seat cells & roles: every player's tier stays 上等马.
	*equal[0].CellID, *equal[4].CellID = *equal[4].CellID, *equal[0].CellID
	equal[0].Position, equal[4].Position = equal[4].Position, equal[0].Position
	ApplyTeamRatings(equal, 420)
	for i, p := range equal {
		if p.TeamRating.Label != "上等马" {
			t.Fatalf("seat swap changed horse tier at index %d: %+v", i, p.TeamRating)
		}
	}
}

func TestHorseTacticalLabelsNeedPerformanceAndChampionEvidence(t *testing.T) {
	players := rankedHorsePlayers()
	for i := range players {
		a := players[i].Scout.Queues[0].Analysis
		for g := range a.Recent {
			dpm, eff, part := 500.0, 1.0, .7
			won := true
			if i == 1 {
				dpm, eff = 1000, 1.3
			}
			a.Recent[g].DamagePerMinute = &dpm
			a.Recent[g].EfficiencyRatio = &eff
			a.Recent[g].Participation = &part
			a.Recent[g].Win = &won
		}
	}
	players[1].ChampionID = 64
	// Verify 院长级大腿 still triggers when a teammate uses streamer mode (hidden identity).
	players[0].IdentityState = IdentityUnavailable
	ApplyTeamRatings(players, 420)
	tags := strings.Join(players[1].TeamRating.Tags, "|")
	for _, want := range []string{"院长级大腿", "靠谱火力点", "绝活李青", "连胜"} {
		if !strings.Contains(tags, want) {
			t.Fatal("missing observed dimension", want, tags)
		}
	}
	if strings.Count(tags, "连胜") != 1 {
		t.Fatal("repeated the same form evidence", tags)
	}
	lines, _, _ := HorseBriefLines(Snapshot{QueueID: 420, Participants: players}, true)
	body := AnalysisBriefBody(lines)
	if !strings.Contains(body, "院长级大腿") || !strings.Contains(body, "靠谱火力点") || !ValidAnalysisBriefBody(body) {
		t.Fatal("compressed brief lost tactical dimensions", body)
	}
	players[1].Scout.Queues[0].Analysis.Score = new(float64)
	ApplyTeamRatings(players, 420)
	if strings.Contains(strings.Join(players[1].TeamRating.Tags, "|"), "院长级大腿") {
		t.Fatal("relative place invented dominance")
	}
}

func TestHorseScoreBucketBoundaries(t *testing.T) {
	for _, tc := range []struct {
		score float64
		index int
	}{{100, 0}, {80, 0}, {79.9, 1}, {68, 1}, {67.9, 2}, {52, 2}, {51.9, 3}, {40, 3}, {39.9, 4}, {0, 4}} {
		if horseScoreIndex(tc.score) != tc.index {
			t.Fatalf("score %v mapped to wrong bucket", tc.score)
		}
	}
}

func TestHorseRefinedChampionAndTacticalRiskTags(t *testing.T) {
	players := rankedHorsePlayers()
	// Floor 3 (index 2) has scaled score 46 (<52); Floor 2 (index 1) has scaled score 100 (>=52).
	lost, won := false, true
	for _, idx := range []int{1, 2} {
		a := players[idx].Scout.Queues[0].Analysis
		for g := range a.Recent {
			a.Recent[g].Deaths = 8
			switch {
			case g < 3:
				a.Recent[g].Win = &lost
			case g < 6:
				a.Recent[g].Win = &won
			case g < 10:
				a.Recent[g].Win = &lost
			default:
				a.Recent[g].ChampionID = 157
				a.Recent[g].Win = &won
			}
		}
	}
	players[2].ChampionID = 64
	players[3].ChampionID = 86
	players[3].Scout.Champions = []ScoutChampion{{ChampionID: 86, Mastery: &ChampionMastery{Points: 3200}}}
	// Floor 5 (index 4): Yasuo split across Solo/Duo (420: 5G 4W), Flex (440: 4G 3W), and Normal (430: 3G 2W) = 12G 9W (75%) across modes.
	players[4].ChampionID = 157
	players[4].Scout.Champions = []ScoutChampion{{ChampionID: 157, Queues: []ScoutHeroQueue{
		{QueueID: 420, Stats: Stats{Games: 5, Wins: 4, Losses: 1, OutcomeGames: 5}},
		{QueueID: 440, Stats: Stats{Games: 4, Wins: 3, Losses: 1, OutcomeGames: 4}},
		{QueueID: 430, Stats: Stats{Games: 3, Wins: 2, Losses: 1, OutcomeGames: 3}},
	}}}
	ApplyTeamRatings(players, 420)

	highTags := strings.Join(players[1].TeamRating.Tags, "|")
	if strings.Contains(highTags, "⚠️场均死亡") {
		t.Fatal("high-score player should not receive overall high-death warning", highTags)
	}
	if !strings.Contains(highTags, "⚠️3连败·场均死8.0") {
		t.Fatal("missing recent-5 lose-streak high-death factual tag", highTags)
	}
	lowTags := strings.Join(players[2].TeamRating.Tags, "|")
	for _, want := range []string{"⚠️场均死亡8.0", "⚠️3连败·场均死8.0", "⚠️李青(10场30%胜)"} {
		if !strings.Contains(lowTags, want) {
			t.Fatal("missing expected risk tag", want, lowTags)
		}
	}
	newChampTags := strings.Join(players[3].TeamRating.Tags, "|")
	if !strings.Contains(newChampTags, "⚠️盖伦0场·成就3200") || strings.Contains(newChampTags, "近20场未见本英雄") || strings.Contains(newChampTags, "英雄成就3200点") {
		t.Fatal("zero-game low-mastery tag not merged cleanly", newChampTags)
	}
	// If Garen was played in ARAM (450), Ranked (420) must not claim 0 games on Garen.
	players[3].Scout.Champions = []ScoutChampion{{ChampionID: 86, Mastery: &ChampionMastery{Points: 3200}, Queues: []ScoutHeroQueue{{QueueID: 450, Stats: Stats{Games: 3, Wins: 2, Losses: 1, OutcomeGames: 3}}}}}
	ApplyTeamRatings(players, 420)
	if strings.Contains(strings.Join(players[3].TeamRating.Tags, "|"), "盖伦0场") {
		t.Fatal("cross-mode ARAM games ignored when checking 0-game practice tag", players[3].TeamRating.Tags)
	}
	seasonChampTags := strings.Join(players[4].TeamRating.Tags, "|")
	if !strings.Contains(seasonChampTags, "🏆绝活亚索(12场75%胜)") {
		t.Fatal("cross-mode Scout.Champions stats not aggregated for proficiency", seasonChampTags)
	}
	// In non-role brawl (450), 8 avg deaths is below the 10.0 limit so it must not trigger.
	players[2].Scout.Queues[0].QueueID = 450
	ApplyTeamRatings(players, 450)
	if strings.Contains(strings.Join(players[2].TeamRating.Tags, "|"), "⚠️场均死亡") {
		t.Fatal("brawl mode triggered Rift 7-death threshold", players[2].TeamRating.Tags)
	}
}
