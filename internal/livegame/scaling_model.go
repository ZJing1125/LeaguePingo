package livegame

import (
	"errors"
	"strings"
)

// ScalingScope identifies one independently labelled comparison set. A new
// version is required when the labelling rubric or source population changes.
type ScalingScope struct {
	Patch, Region, Tier string
	Queue, Version      int
	MidAt, LateAt       int
}

// Only independent game-level annotations are eligible. A provider's
// duration-bucket win rate is conditional on when the game ended.
const PhaseStrength = "reviewed_phase_strength"

// ScalingLabel describes champion strength relative to peers in the same
// role and phase, on a common -2..2 scale. Match is an anonymous replay key.
// Never derive labels from this game's result, KDA, level or equipment.
type ScalingLabel struct {
	Scope    ScalingScope
	Match    uint64
	Champion int
	Role     string
	Phase    int
	Strength Contrast
	Basis    string
}

type curveKey struct {
	champion int
	role     string
	phase    int
}

type curveCell struct {
	n, sum, low, high int
}

// ScalingModel belongs to offline review only. Thresholds are hundredths
// of the mean per-role difference, not probabilities. No live defaults.
type ScalingModel struct {
	scope ScalingScope
	min   int
	scale RiftScale
	cells map[curveKey]curveCell
	games map[uint64]bool
}

func validPopulation(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "unknown", "missing", "n/a", "unverified":
		return false
	}
	return value == strings.TrimSpace(value)
}

func NewScalingModel(scope ScalingScope, minimum int, scale RiftScale, rows []ScalingLabel) (*ScalingModel, error) {
	if scope.Patch == "" || patch(scope.Patch) != scope.Patch || !validPopulation(scope.Region) || !validPopulation(scope.Tier) ||
		scope.Version <= 0 || scope.Queue != 420 && scope.Queue != 440 || scope.MidAt <= 0 || scope.LateAt <= scope.MidAt ||
		minimum < 2 || scale.Slight <= 0 || scale.Strong <= scale.Slight || scale.Strong > 400 || len(rows) == 0 {
		return nil, errors.New("invalid scaling policy or empty cohort")
	}
	model := &ScalingModel{scope: scope, min: minimum, scale: scale, cells: make(map[curveKey]curveCell), games: make(map[uint64]bool)}
	type labelKey struct {
		match           uint64
		champion, phase int
	}
	type playerKey struct {
		match    uint64
		champion int
	}
	seen := make(map[labelKey]bool)
	roles := make(map[playerKey]string)
	for _, row := range rows {
		switch row.Role {
		case "top", "jungle", "mid", "adc", "support":
		default:
			return nil, errors.New("unknown scaling role")
		}
		key := labelKey{row.Match, row.Champion, row.Phase}
		player := playerKey{row.Match, row.Champion}
		if row.Basis != PhaseStrength || row.Scope != scope || row.Match == 0 || row.Champion < 1 || row.Champion > 9999 || row.Phase < 1 || row.Phase > 3 ||
			!row.Strength.Known || row.Strength.Conflict || row.Strength.Value < -2 || row.Strength.Value > 2 ||
			seen[key] || roles[player] != "" && roles[player] != row.Role {
			return nil, errors.New("invalid, conflicting or duplicate scaling label")
		}
		seen[key], roles[player], model.games[row.Match] = true, row.Role, true
		k := curveKey{row.Champion, row.Role, row.Phase}
		c := model.cells[k]
		if c.n == 0 {
			c.low, c.high = row.Strength.Value, row.Strength.Value
		}
		c.low, c.high = min(c.low, row.Strength.Value), max(c.high, row.Strength.Value)
		c.n++
		c.sum += row.Strength.Value
		model.cells[k] = c
	}
	return model, nil
}

// A conservative sensitivity check: drop any one example from each
// champion's cell. Round endpoints outwards, including negative gaps.
// This is not a statistical confidence interval.
func (c curveCell) bounds() (int, int) {
	n := c.n - 1
	lo, hi := (c.sum-c.high)*100, (c.sum-c.low)*100
	if lo < 0 {
		lo -= n - 1
	}
	if hi > 0 {
		hi += n - 1
	}
	return lo / n, hi / n
}
