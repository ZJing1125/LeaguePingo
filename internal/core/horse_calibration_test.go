package core

import (
	"math"
	"testing"
	"time"
)

func TestPeerBaselinePreservesNeutralAndSeparatesStablePerformance(t *testing.T) {
	for _, mode := range []struct{ queue, mapID int }{{420, 11}, {450, 12}, {2400, 12}} {
		for _, ratio := range []float64{.5, .8, 1, 1.2, 1.5} {
			game := performanceGame()
			game["queueId"], game["mapId"] = mode.queue, mode.mapID
			target := game["participants"].([]any)[4].(map[string]any)["stats"].(map[string]any)
			target["assists"], target["visionScore"], target["totalDamageDealtToChampions"] = int(20*ratio), int(40*ratio), int(3000*ratio)
			match := parsePerformanceGame(t, game)
			wantSingle := clampScore(60+math.Log(ratio)*60, 20, 100)
			if match.Performance == nil || match.Performance.Horse == nil || math.Abs(match.Performance.Horse.Score-wantSingle) > .01 {
				t.Fatalf("queue=%d ratio=%v peer comparison not calibrated: got %+v want %.2f", mode.queue, ratio, match.Performance, wantSingle)
			}
			history := []Match{}
			for i := range 20 {
				copy := match
				copy.GameID = int64(i + 1)
				history = append(history, copy)
			}
			analysis := BuildPlayerAnalysis(history, mode.queue, time.Now(), true)
			// The per-game score follows 60 + 60*ln(ratio); the rescale maps the
			// 20-game mean around the 60 baseline before tiering.
			want := math.Round(clampScore(60+(wantSingle-60)*horseRules.ScoreScale, 0, 100)*10) / 10
			if analysis.Version != 5 || analysis.Score == nil || math.Abs(*analysis.Score-want) > .01 || analysis.Grade != HorseTier(want) {
				t.Fatal("weighted history lost the calibrated score", analysis)
			}
		}
	}
	t.Log("synthetic stable performance at 0.5x / 1.0x / 1.5x of peers scores 0 / 60 / 100 after the log-ratio rescale")
}

func TestLogRatioIsSymmetricAroundBaselineAndNonRoleFallsBackToFullMatch(t *testing.T) {
	// 1.5x and (1/1.5)x of peer stats must be equidistant from the 60 baseline.
	highGame, lowGame := performanceGame(), performanceGame()
	highGame["queueId"], highGame["mapId"] = 2400, 12
	lowGame["queueId"], lowGame["mapId"] = 2400, 12
	highTarget := highGame["participants"].([]any)[4].(map[string]any)["stats"].(map[string]any)
	lowTarget := lowGame["participants"].([]any)[4].(map[string]any)["stats"].(map[string]any)
	highTarget["assists"], highTarget["totalDamageDealtToChampions"] = 30, 4500
	lowTarget["assists"], lowTarget["totalDamageDealtToChampions"] = 13, 2000
	highMatch := parsePerformanceGame(t, highGame)
	lowMatch := parsePerformanceGame(t, lowGame)
	if highMatch.Performance == nil || highMatch.Performance.Horse == nil || lowMatch.Performance == nil || lowMatch.Performance.Horse == nil {
		t.Fatal("missing horse performance in symmetry check")
	}
	if math.Abs((highMatch.Performance.Horse.Score+lowMatch.Performance.Horse.Score)/2-60) > 1.0 {
		t.Fatalf("log-ratio not symmetric around 60: high=%.2f low=%.2f", highMatch.Performance.Horse.Score, lowMatch.Performance.Horse.Score)
	}

	// Non-role mode (Mayhem ARAM 2400): when target is the sole champion of its class,
	// performanceCohort must fall back to the full 10-player match instead of returning nil.
	soloClass := performanceGame()
	soloClass["queueId"], soloClass["mapId"] = 2400, 12
	players := soloClass["participants"].([]any)
	// Make participant 9 (the other Support) a Marksman so participant 4 is the sole Support.
	players[9].(map[string]any)["championId"] = 222
	players[9].(map[string]any)["stats"].(map[string]any)["championId"] = 222
	match := parsePerformanceGame(t, soloClass)
	if match.Performance == nil || match.Performance.Basis != "match" || match.Performance.Horse == nil {
		t.Fatalf("non-role sole class should fall back to full-match cohort, got %+v", match.Performance)
	}
}

func TestRescaledScoresSpreadAcrossTiersWhenGamesVary(t *testing.T) {
	for _, mode := range []struct{ queue, mapID int }{{420, 11}, {450, 12}, {2400, 12}} {
		grades := map[string]bool{}
		for _, tc := range []struct {
			name   string
			ratios [2]float64
			grade  string
		}{
			{"strong", [2]float64{1.3, 1.1}, "千里马"},
			{"average", [2]float64{1.1, 0.9}, "中等马"},
			{"weak", [2]float64{0.9, 0.7}, "纯牛马"},
		} {
			history := []Match{}
			for i := range 20 {
				game := performanceGame()
				game["queueId"], game["mapId"] = mode.queue, mode.mapID
				ratio := tc.ratios[i%2]
				target := game["participants"].([]any)[4].(map[string]any)["stats"].(map[string]any)
				target["assists"], target["visionScore"], target["totalDamageDealtToChampions"] = int(20*ratio), int(40*ratio), int(3000*ratio)
				match := parsePerformanceGame(t, game)
				match.GameID = int64(i + 1)
				history = append(history, match)
			}
			analysis := BuildPlayerAnalysis(history, mode.queue, time.Now(), true)
			if analysis.Score == nil || analysis.Grade != tc.grade {
				t.Fatalf("queue=%d %s: got grade %s score %v, want %s", mode.queue, tc.name, analysis.Grade, analysis.Score, tc.grade)
			}
			grades[analysis.Grade] = true
		}
		if len(grades) != 3 {
			t.Fatalf("queue=%d: varying histories collapsed to %v", mode.queue, grades)
		}
	}
}

func TestBaseTierCascadesDownwardAndAllowsMultipleLowestTier(t *testing.T) {
	players := rankedHorsePlayers()
	for i := range players {
		score := 60.0 + float64(i)
		players[i].Scout.Queues[0].Analysis.Score = &score
		players[i].Scout.Queues[0].Analysis.Grade = "中等马"
	}
	ApplyTeamRatings(players, 420)
	// Scores 60..64 all start at base tier 中等马: seat 5 (64) gets 中等马, seat 4 (63)
	// cascades to 下等马, and seats 3/2/1 cascade to 纯牛马 (only pure cattle can repeat).
	wantCascade := []string{"纯牛马", "纯牛马", "纯牛马", "下等马", "中等马"}
	for i, p := range players {
		if p.TeamRating.Label != wantCascade[i] || p.TeamRating.Place != 5-i {
			t.Fatalf("seat %d: got %+v want %s", i+1, p.TeamRating, wantCascade[i])
		}
	}
	for i := range players {
		players[i].Scout.Queues[0].Analysis.Version = 3
		players[i].Scout.Queues[0].Analysis.Grade = ""
	}
	ApplyTeamRatings(players, 420)
	if players[0].TeamRating.Label != "纯牛马" || players[4].TeamRating.Label != "千里马" {
		t.Fatal("archived v3 was reinterpreted")
	}
}

func TestPeerBaselineExplicitZerosStayFinite(t *testing.T) {
	game := performanceGame()
	players := game["participants"].([]any)
	own := players[4].(map[string]any)["stats"].(map[string]any)
	peer := players[9].(map[string]any)["stats"].(map[string]any)
	for _, value := range []int{0, 40} {
		own["visionScore"], peer["visionScore"] = value, 0
		match := parsePerformanceGame(t, game)
		if match.Performance == nil || match.Performance.Horse == nil {
			t.Fatal("zero comparator dropped known metrics")
		}
		want := 60.0
		if value > 0 {
			want = 100
		}
		found := false
		for _, metric := range match.Performance.Horse.Metrics {
			if metric.Key == "vision" {
				found = true
				if metric.Score != want || math.IsNaN(metric.Score) || math.IsInf(metric.Score, 0) {
					t.Fatal("zero comparator corrupted metric")
				}
			}
		}
		if !found {
			t.Fatal("known zero treated as missing")
		}
	}
}
