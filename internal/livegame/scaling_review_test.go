package livegame

import (
	"strings"
	"testing"
)

func scalingFixture() (ScalingMatch, []ScalingLabel) {
	scope := ScalingScope{Patch: "16.24", Region: "KR", Tier: "synthetic", Queue: 420, Version: 1, MidAt: 900, LateAt: 1500}
	game := ScalingMatch{scope, 99, RoleLineup{1, 2, 3, 4, 5}, RoleLineup{6, 7, 8, 9, 10}}
	var rows []ScalingLabel
	for phase := 1; phase <= 3; phase++ {
		for i, role := range []string{"top", "jungle", "mid", "adc", "support"} {
			for id := uint64(1); id <= 3; id++ {
				rows = append(rows,
					ScalingLabel{scope, id, i + 1, role, phase, Contrast{Known: true, Value: phase - 2}, PhaseStrength},
					ScalingLabel{scope, id, i + 6, role, phase, Contrast{Known: true}, PhaseStrength})
			}
		}
	}
	return game, rows
}

func trialFor(t *testing.T, game ScalingMatch, rows []ScalingLabel) *ScalingTrial {
	t.Helper()
	model, err := NewScalingModel(game.Scope, 3, RiftScale{30, 80}, rows)
	if err != nil {
		t.Fatal(err)
	}
	trial, err := model.Trial(game)
	if err != nil {
		t.Fatal(err)
	}
	return trial
}

func TestScalingComparesRolesAndKeepsFutureOutOfCurrent(t *testing.T) {
	game, labels := scalingFixture()
	trial := trialFor(t, game, labels)
	for i, want := range []int{-2, 0, 2} {
		got := trial.Estimate(i + 1)
		if got.CoveredPairs != 5 || !got.Contrast.Known || got.Contrast.Value != want {
			t.Fatal(i, got)
		}
	}
	game.Allies, game.Opponents = game.Opponents, game.Allies
	if trialFor(t, game, labels).Estimate(1).Contrast.Value != 2 {
		t.Fatal("side swap did not reverse the comparison")
	}
	game.Allies.Top, game.Allies.Mid = game.Allies.Mid, game.Allies.Top
	if got := trialFor(t, game, labels).Estimate(1); got.Contrast.Known || got.CoveredPairs != 3 {
		t.Fatal("borrowed a baseline from another lane", got)
	}
}

func TestScalingRejectsContaminationAndUnstableEstimates(t *testing.T) {
	game, rows := scalingFixture()
	for _, edit := range []func(*ScalingLabel){
		func(l *ScalingLabel) { l.Basis = "duration_win_rate" },
		func(l *ScalingLabel) { l.Basis = "" },
		func(l *ScalingLabel) { l.Scope.Patch = "16.25" },
		func(l *ScalingLabel) { l.Scope.Queue = 440 },
		func(l *ScalingLabel) { l.Scope.Region = "CN" },
		func(l *ScalingLabel) { l.Scope.Tier = "other" },
		func(l *ScalingLabel) { l.Role = "unknown" },
		func(l *ScalingLabel) { l.Strength = Contrast{} },
		func(l *ScalingLabel) { l.Strength.Conflict = true },
		func(l *ScalingLabel) { l.Match = 2 },
	} {
		first := rows[0]
		edit(&first)
		if _, err := NewScalingModel(game.Scope, 3, RiftScale{30, 80}, append([]ScalingLabel{first}, rows[1:]...)); err == nil {
			t.Fatal("accepted inconsistent labels", first)
		}
	}
	trial := trialFor(t, game, rows[1:])
	if got := trial.Estimate(1); got.Contrast.Known || got.CoveredPairs != 4 || !trial.Estimate(2).Contrast.Known {
		t.Fatal("missing evidence counted as even or leaked to another phase", got)
	}
	for _, id := range []uint64{0, 1, 2, 3} {
		other := game
		other.Match = id
		if _, err := trial.model.Trial(other); err == nil {
			t.Fatal("accepted in-sample game")
		}
	}
	rows[0].Strength.Value = 2
	if got := trialFor(t, game, rows).Estimate(1); got.Contrast.Known || got.CoveredPairs != 5 {
		t.Fatal("single outlier changed band without triggering uncertainty", got)
	}
}

func TestScalingReviewUsesBothWindowPhases(t *testing.T) {
	game, labels := scalingFixture()
	trial := trialFor(t, game, labels)
	policy := PhasePolicy{Patch: "16.24", Queue: 420, Version: 1, MidAt: 900, LateAt: 1500,
		Scale: RiftScale{30, 80}, Window: 120, Confirmation: 2}
	for i := range policy.Weights {
		policy.Weights[i] = Dimensions[int]{20, 20, 20, 20, 20}
	}
	s := Summary{Mode: "rift", HasPrevious: true}
	for i, window := range []*WindowSummary{&s.Previous, &s.Recent} {
		window.Start, window.End, window.Samples = 660+i*120, 780+i*120, 121
		for j := range 5 {
			window.Allies.Gear[j].ChampionID = 5 - j
			window.Opponents.Gear[j].ChampionID = j + 6
		}
	}
	input := trialWindow(0, 0, 0, 0, 2, 0).Evidence
	result := trial.Review(policy, game, 1, 1, &s, input, input)
	axis := result.Axes.Scaling
	if !axis.Current.Known || axis.Current.Value != 0 || !axis.TrendKnown || axis.Trend != 1 || result.Comparison.Current.Band != 0 {
		t.Fatal("expected early disadvantage to become even", result)
	}
	s.Recent.Opponents.Gear[0].ChampionID = 11
	if got := trial.Review(policy, game, 1, 2, &s, input, input); got != (PhaseReview{}) {
		t.Fatal("stale lineup survived", got)
	}
	if _, weights := riftPhase(1500); weights.Scaling != 0 {
		t.Fatal("offline trial changed the live weights")
	}
}

func TestScalingImportBindsActualMetadataAndReviewBasis(t *testing.T) {
	game, _ := scalingFixture()
	header := "basis,patch,region,tier,queue,version,midAt,lateAt,match,champion,role,phase,strength\n"
	row := "reviewed_phase_strength,16.24,KR,synthetic,420,1,900,1500,g01,103,mid,1,-1\n"
	read := func(raw string) (*ScalingModel, error) {
		return ReadScalingModel(strings.NewReader(raw), game.Scope, 2, RiftScale{30, 80})
	}
	m, err := read(header + row)
	if err != nil || !m.games[1] {
		t.Fatal("eligible row lost", err)
	}
	for _, bad := range []string{
		header + row + strings.Replace(row, "g01", "g1", 1),
		header + strings.Replace(row, "16.24", "16.15", 1),
		header + strings.Replace(row, PhaseStrength, "duration_win_rate", 1),
		header + strings.Replace(row, ",KR,", ",GLOBAL,", 1),
		header + strings.Replace(row, ",g01,", ",PRIVATE,", 1),
		header + strings.Replace(row, ",-1", ",", 1),
		header + row + "incomplete",
	} {
		if _, err := read(bad); err == nil || strings.Contains(err.Error(), "PRIVATE") {
			t.Fatal("accepted mismatched source or disclosed input")
		}
	}
}
