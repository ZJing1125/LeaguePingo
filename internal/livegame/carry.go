package livegame

// Replay inputs only. The caller supplies independently verified evidence,
// never inferred from a slot, rating, kill count or inventory alone.
type carryFactors[T any] struct {
	development, conversion, champion, matchup, finish T
}

func (f carryFactors[T]) values() [5]T {
	return [5]T{f.development, f.conversion, f.champion, f.matchup, f.finish}
}

type carryScore struct {
	value int
	known bool
}

type carryPolicy struct {
	weights carryFactors[int]
	cutoff  int
}

type route uint8

const (
	teamfight route = iota
	splitPush
	objectiveControl
	setupOpportunity
	protection
	routeCount
)

// A nonzero group describes an independently attributed episode, not a
// raw event ID. Multiple records from the same fight share a group.
type routeProof struct {
	group    uint64
	ruledOut bool
}

// Scored replays carry factors. Live windows carry only route proofs.
type carryWindow struct {
	steady               bool // Independent replay annotation, never inferred from missing scores.
	mode                 string
	generation           uint64
	allied               bool
	champion, start, end int
	factors              carryFactors[carryScore]
	proofs               [routeCount]routeProof
}

type admission uint8

const (
	undetermined admission = iota
	belowCutoff
	noRoute
	reviewEvidence
	eligible
)

type carryAssessment struct {
	state admission
	// Weighted numerators in hundredths of a point.
	low, high int
}

// Bounds retain the full possible contribution of missing dimensions.
func (p carryPolicy) assess(w carryWindow) carryAssessment {
	if w.mode != "rift" || w.generation == 0 || w.champion <= 0 || w.start < 0 || w.end <= w.start ||
		p.cutoff <= 0 || p.cutoff > 100 {
		return carryAssessment{}
	}
	var a carryAssessment
	total := 0
	weights := p.weights.values()
	for i, v := range w.factors.values() {
		weight := weights[i]
		if weight < 0 || weight > 100 || v.known && (v.value < 0 || v.value > 100) {
			return carryAssessment{}
		}
		total += weight
		if !v.known {
			a.high += 100 * weight
			continue
		}
		a.low += weight * v.value
		a.high += weight * v.value
	}
	if total != 100 {
		return carryAssessment{}
	}
	var supported, unknown bool
	for _, proof := range w.proofs {
		if proof.ruledOut && proof.group != 0 {
			a.state = reviewEvidence
			return a
		}
		supported = supported || proof.group != 0
		unknown = unknown || !proof.ruledOut && proof.group == 0
	}
	switch {
	case a.high < p.cutoff*100:
		a.state = belowCutoff
	case a.low < p.cutoff*100 || !w.factors.finish.known:
		a.state = undetermined
	case w.factors.finish.value == 0:
		a.state = reviewEvidence
	case supported:
		a.state = eligible
	case !unknown:
		a.state = noRoute
	}
	return a
}

// Only retain continuing explanations. A new route needs its own independent
// support even when the same champion already qualified for another reason.
// An empty result does not revoke an existing core or label a weak player.
func (p carryPolicy) sustained(prev, cur carryWindow) [routeCount]bool {
	var out [routeCount]bool
	if prev.generation != cur.generation || prev.allied != cur.allied || prev.champion != cur.champion ||
		prev.end != cur.start || p.assess(prev).state != eligible || p.assess(cur).state != eligible {
		return out
	}
	return continuingRoutes(prev, cur)
}

func continuingRoutes(prev, cur carryWindow) [routeCount]bool {
	var out [routeCount]bool
	for i, proof := range cur.proofs {
		if proof.group == 0 || prev.proofs[i].group == 0 {
			continue
		}
		out[i] = true
		for _, old := range prev.proofs {
			if proof.group == old.group {
				out[i] = false
				break
			}
		}
	}
	return out
}
