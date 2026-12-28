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
	patchPairs int
	partialMap bool // incomplete event coverage or uncertain ownership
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
	b := s.bounds(d, w)
	if !b.exact() {
		return b.assessment, 0, false
	}
	return b.assessment, b.low, true
}

type scoreBounds struct {
	assessment Assessment
	low, high  int
	valid      bool
}

func (b scoreBounds) exact() bool { return b.valid && b.low == b.high }

func (s RiftScale) bounds(d Dimensions[Contrast], w Dimensions[int]) scoreBounds {
	if s.Slight <= 0 || s.Strong <= s.Slight || s.Strong > 200 {
		return scoreBounds{}
	}
	weights := w.axes()
	var total, score, margin int
	for i, v := range d.axes() {
		weight := weights[i]
		if weight < 0 || weight > 100 {
			return scoreBounds{}
		}
		total += weight
		if weight == 0 {
			continue
		}
		if v.Conflict {
			return scoreBounds{assessment: Assessment{Kind: Conflicting}}
		}
		if !v.Known {
			margin += weight * 2
			continue
		}
		if v.Value < -2 || v.Value > 2 {
			return scoreBounds{}
		}
		score += weight * v.Value
	}
	if total != 100 {
		return scoreBounds{}
	}
	b := scoreBounds{low: score - margin, high: score + margin, valid: true}
	lo, hi := s.band(b.low), s.band(b.high)
	switch {
	case lo == hi:
		b.assessment = Assessment{ExactBand, lo}
	case lo > 0 || hi < 0:
		b.assessment = Assessment{DirectionOnly, cmp.Compare(lo, 0)}
	}
	return b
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
	if !now.validScope() {
		return RiftComparison{}
	}
	current, _, _ := s.evaluate(now.Evidence, now.Weights)
	result := RiftComparison{Current: current}
	if current.Kind != ExactBand || !now.follows(before) {
		return result
	}
	// Losing or gaining an input is not an observed change in play.
	previous, present := before.Evidence.axes(), now.Evidence.axes()
	pw, nw := before.Weights.axes(), now.Weights.axes()
	for i, v := range previous {
		if (pw[i] > 0 || nw[i] > 0) && v.Known != present[i].Known {
			return result
		}
	}
	var trends [2]int
	reversed := true
	for i, w := range [2]Dimensions[int]{before.Weights, now.Weights} {
		a, b := s.bounds(before.Evidence, w), s.bounds(now.Evidence, w)
		if !a.valid || !b.valid {
			return result
		}
		// Every legal completion must agree. Touching intervals cannot
		// distinguish a change from parity. Only exact scores prove flat.
		switch {
		case b.low > a.high:
			trends[i] = 1
		case b.high < a.low:
			trends[i] = -1
		case !a.exact() || !b.exact():
			return result
		}
		reversed = reversed && a.exact() && b.exact() && a.assessment.Band*b.assessment.Band < 0
	}
	if trends[0] == trends[1] {
		result.TrendKnown = true
		result.Trend = trends[0]
		result.ReversalCandidate = reversed
	}
	return result
}

// AxisEvidence distinguishes a present deficit from a decline. A negative
// current value is our shortfall, a positive value the opponent's. Unknown
// or conflicting evidence never implies parity.
type AxisEvidence struct {
	Current    Contrast
	Trend      int
	TrendKnown bool
}

// Explain preserves independent observations when the aggregate trend
// cannot be justified. No player attribution or phase weights are inferred.
func (s RiftScale) Explain(before, now SituationWindow) (RiftComparison, Dimensions[AxisEvidence]) {
	if !now.validScope() {
		return RiftComparison{}, Dimensions[AxisEvidence]{}
	}
	adjacent := now.follows(before)
	axis := func(a, b Contrast) AxisEvidence {
		if b.Conflict {
			return AxisEvidence{Current: Contrast{Conflict: true}}
		}
		if !b.Known || b.Value < -2 || b.Value > 2 {
			return AxisEvidence{}
		}
		e := AxisEvidence{Current: b}
		if adjacent && a.Known && !a.Conflict && a.Value >= -2 && a.Value <= 2 {
			e.TrendKnown = true
			e.Trend = cmp.Compare(b.Value, a.Value)
		}
		return e
	}
	a, b := before.Evidence, now.Evidence
	return s.Compare(before, now), Dimensions[AxisEvidence]{
		Development: axis(a.Development, b.Development),
		Combat:      axis(a.Combat, b.Combat),
		Objectives:  axis(a.Objectives, b.Objectives),
		Scaling:     axis(a.Scaling, b.Scaling),
		Structure:   axis(a.Structure, b.Structure),
	}
}

func (w SituationWindow) validScope() bool {
	return w.Mode == "rift" && w.Generation != 0 && w.Start >= 0 && w.End > w.Start
}
func (w SituationWindow) follows(previous SituationWindow) bool {
	return previous.validScope() && previous.Generation == w.Generation && previous.End == w.Start
}
