package core

import "math"

// OpeningScore reads the individual score before any team ordering.
// It neither fills missing history nor modifies an existing rating.
func OpeningScore(p Participant, queue int) (score float64, upperTier, ok bool) {
	q := participantScoutQueue(p, queue)
	if q == nil || q.Analysis == nil {
		return
	}
	a := q.Analysis
	status := ScoutFetchStatus(p.Scout, q)
	if status != StatusSuccess && !(status == StatusPending && a.ScoredGames == horseRules.MaximumGames) {
		return
	}
	if a.Version != horseRules.Version || a.State != "ready" || a.Score == nil || a.ScoredGames < horseRules.MinimumGames || a.ScoredGames > horseRules.MaximumGames {
		return
	}
	v := *a.Score
	if math.IsNaN(v) || v < 0 || v > 100 {
		return
	}
	return v, v >= horseRules.Tiers[1], true
}
