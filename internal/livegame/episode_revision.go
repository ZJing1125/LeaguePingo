package livegame

import (
	"maps"
	"slices"
)

// episodeReview owns a fixed offline clip on a single replay lane. Only the
// annotations change. No extra frames are retained by the live Runner.
type episodeReview struct {
	opening     handoff
	frames      []ClosedContribution
	assessments [][]carryWindow
	version     uint64
	result      *handoff
}

func newEpisodeReview(h *handoff, frames []ClosedContribution, assessments [][]carryWindow) *episodeReview {
	if h == nil || h.end != 0 || len(frames) == 0 || len(frames) != len(assessments) {
		return nil
	}
	r := &episodeReview{opening: *h, frames: slices.Clone(frames), assessments: make([][]carryWindow, len(frames))}
	r.opening.seats = maps.Clone(h.seats)
	for i, batch := range assessments {
		r.assessments[i] = slices.Clone(batch)
	}
	return r
}

// replace accepts a complete, versioned set of side-specific annotations.
// An explicit empty slice retracts all claims. Missing input is not a
// retraction. Rebuild from opening because current can outlive its proofs.
func (r *episodeReview) replace(generation, segment, version uint64, claims []episodeClaim) bool {
	if r == nil || len(r.frames) == 0 || claims == nil || version <= r.version || generation != r.opening.generation || segment != r.frames[0].Segment {
		return false
	}
	for _, v := range claims {
		if _, ok := r.opening.seats[v.champion]; !ok || v.generation != generation || v.segment != segment ||
			v.allied != r.opening.allied || v.group == 0 || v.path >= routeCount || v.start < 0 || v.end < v.start {
			return false
		}
	}
	h := r.opening
	h.seats = maps.Clone(h.seats)
	replay := episodeTracker{team: &h}
	for i, c := range r.frames {
		if !replay.apply(c, r.assessments[i], claims) {
			return false
		}
	}
	r.version, r.result = version, &h
	return true
}
