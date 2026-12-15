package livegame

import "cmp"

// Each contrast is independent evidence, not an individual player's rating.
// Callers must establish the contrasts before scoring. There is deliberately
// no conversion from a kill or level gap to a whole dimension.
type Contrast struct {
	Value    int // -2..2 from the local team's perspective
	Known    bool
	Conflict bool
}

type Dimensions[T any] struct {
	Development, Combat, Objectives, Scaling, Structure T
}

func (d Dimensions[T]) axes() [5]T {
	return [5]T{d.Development, d.Combat, d.Objectives, d.Scaling, d.Structure}
}

// No live weights, cutoffs or phase boundaries are configured here.
type RiftScale struct {
	Slight, Strong int
}

type EvidenceKind uint8

const (
	Insufficient EvidenceKind = iota
	Conflicting
	DirectionOnly
	ExactBand
)

type Assessment struct {
	Kind EvidenceKind
	Band int // exact -2..2, or sign only for DirectionOnly
}

type SituationWindow struct {
	Mode       string
	Generation uint64 // continuous evidence segment, reset on loss of continuity
	Start, End int
	Evidence   Dimensions[Contrast]
	Weights    Dimensions[int]
}

func (s RiftScale) band(score int) int {
	switch {
	case score >= s.Strong:
		return 2
	case score >= s.Slight:
		return 1
	case score <= -s.Strong:
		return -2
	case score <= -s.Slight:
		return -1
	default:
		return 0
	}
}

// Missing dimensions range over every legal value. If the extremes agree on
// the leader but not the band, only the direction is defensible.
func (s RiftScale) evaluate(d Dimensions[Contrast], w Dimensions[int]) (Assessment, int, bool) {
	if s.Slight <= 0 || s.Strong <= s.Slight || s.Strong > 200 {
		return Assessment{}, 0, false
	}
	weights := w.axes()
	var total, score, margin int
	for i, v := range d.axes() {
		weight := weights[i]
		if weight < 0 || weight > 100 {
			return Assessment{}, 0, false
		}
		total += weight
		if weight == 0 {
			continue
		}
		if v.Conflict {
			return Assessment{Kind: Conflicting}, 0, false
		}
		if !v.Known {
			margin += weight * 2
			continue
		}
		if v.Value < -2 || v.Value > 2 {
			return Assessment{}, 0, false
		}
		score += weight * v.Value
	}
	if total != 100 {
		return Assessment{}, 0, false
	}
	lo, hi := s.band(score-margin), s.band(score+margin)
	switch {
	case lo == hi:
		return Assessment{ExactBand, lo}, score, margin == 0
	case lo > 0 || hi < 0:
		return Assessment{DirectionOnly, cmp.Compare(lo, 0)}, 0, false
	default:
		return Assessment{}, 0, false
	}
}

type RiftComparison struct {
	Current    Assessment
	Trend      int // -1 worsening, 0 unchanged, +1 improving
	TrendKnown bool
	// A sign change across both fixed references still needs temporal confirmation.
	ReversalCandidate bool
}

// Compare recomputes both observations under each phase's weights. A phase
// change alone must not create a trend. Unknown trends never erase an
// independently supported current assessment.
func (s RiftScale) Compare(before, now SituationWindow) RiftComparison {
	if now.Mode != "rift" || now.Generation == 0 || now.Start < 0 || now.End <= now.Start {
		return RiftComparison{}
	}
	current, _, complete := s.evaluate(now.Evidence, now.Weights)
	result := RiftComparison{Current: current}
	if !complete || before.Mode != now.Mode || before.Generation != now.Generation || before.Start < 0 || before.Start >= before.End || before.End != now.Start {
		return result
	}
	var trends [2]int
	reversed := true
	for i, w := range [2]Dimensions[int]{before.Weights, now.Weights} {
		a, x, okA := s.evaluate(before.Evidence, w)
		b, y, okB := s.evaluate(now.Evidence, w)
		if !okA || !okB {
			return result
		}
		trends[i] = cmp.Compare(y, x)
		reversed = reversed && a.Band*b.Band < 0
	}
	if trends[0] == trends[1] {
		result.TrendKnown = true
		result.Trend = trends[0]
		result.ReversalCandidate = reversed
	}
	return result
}
