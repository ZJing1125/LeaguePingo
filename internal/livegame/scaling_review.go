package livegame

import (
	"errors"
	"slices"
)

// Champion IDs in independently verified roles, never inferred from row order.
type RoleLineup struct {
	Top, Jungle, Mid, ADC, Support int
}

func (l RoleLineup) ids() [5]int {
	return [5]int{l.Top, l.Jungle, l.Mid, l.ADC, l.Support}
}

type ScalingMatch struct {
	Scope             ScalingScope
	Match             uint64
	Allies, Opponents RoleLineup
}

// One trial binds one held-out game, one model and one role assignment.
// Start a new trial on an assignment correction; do not inherit reversals.
type ScalingTrial struct {
	model  *ScalingModel
	game   ScalingMatch
	review PhaseReviewer
}

func (m *ScalingModel) Trial(game ScalingMatch) (*ScalingTrial, error) {
	if m == nil || m.cells == nil || game.Scope != m.scope || game.Match == 0 || m.games[game.Match] {
		return nil, errors.New("foreign or in-sample game")
	}
	var seen [10]int
	n := 0
	for _, team := range []RoleLineup{game.Allies, game.Opponents} {
		for _, hero := range team.ids() {
			if hero < 1 || hero > 9999 || slices.Contains(seen[:n], hero) {
				return nil, errors.New("unverified ranked lineup")
			}
			seen[n] = hero
			n++
		}
	}
	return &ScalingTrial{model: m, game: game}, nil
}

// Current and next-phase potential are kept separate. Only the current
// phase is eligible for the offline five-axis comparison.
type ScalingEstimate struct {
	Phase, CoveredPairs int
	Contrast            Contrast
}

func (t *ScalingTrial) Estimate(phase int) ScalingEstimate {
	if t == nil || t.model == nil || phase < 1 || phase > 3 {
		return ScalingEstimate{}
	}
	out := ScalingEstimate{Phase: phase}
	ours, theirs := t.game.Allies.ids(), t.game.Opponents.ids()
	low, high := 0, 0
	for i, role := range [...]string{"top", "jungle", "mid", "adc", "support"} {
		a := t.model.cells[curveKey{ours[i], role, phase}]
		b := t.model.cells[curveKey{theirs[i], role, phase}]
		if a.n < t.model.min || b.n < t.model.min {
			continue
		}
		out.CoveredPairs++
		al, ah := a.bounds()
		bl, bh := b.bounds()
		low += al - bh
		high += ah - bl
	}
	// Compare sums directly so integer division cannot erase a threshold.
	scale := RiftScale{Slight: 5 * t.model.scale.Slight, Strong: 5 * t.model.scale.Strong}
	if out.CoveredPairs == 5 && scale.band(low) == scale.band(high) {
		out.Contrast = Contrast{Known: true, Value: scale.band(low)}
	}
	return out
}

func (l RoleLineup) matches(team *TeamSummary) bool {
	for _, hero := range l.ids() {
		if team.index(hero) < 0 {
			return false
		}
	}
	return true
}

// Review reads the same window summaries as PhaseReviewer. A caller cannot
// fill missing scaling with a precomputed score or a later phase.
func (t *ScalingTrial) Review(policy PhasePolicy, game ScalingMatch, segment, revision uint64, s *Summary, prior, current Dimensions[Contrast]) PhaseReview {
	if t == nil || t.model == nil || game != t.game {
		return PhaseReview{}
	}
	scope := game.Scope
	matches := func(w *WindowSummary) bool {
		return game.Allies.matches(&w.Allies) && game.Opponents.matches(&w.Opponents)
	}
	if policy.MidAt != scope.MidAt || policy.LateAt != scope.LateAt || s == nil || !matches(&s.Recent) ||
		s.HasPrevious && !matches(&s.Previous) {
		t.review = PhaseReviewer{}
		return PhaseReview{}
	}
	prior.Scaling = t.Estimate(policy.phase(s.Previous.End)).Contrast
	current.Scaling = t.Estimate(policy.phase(s.Recent.End)).Contrast
	return t.review.Review(policy, scope.Patch, scope.Queue, segment, revision, s, prior, current)
}
