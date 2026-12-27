package livegame

import (
	"cmp"
	"slices"

	"leaguepingo/internal/core"
)

// A handoff is bound to one side of a single continuous game in one supported queue.
// Only anonymous champion keys survive the opening projection.
type coreSeat struct {
	seeded                           bool
	history, expected, current, weak bool
	previous                         carryWindow
	reasons                          [routeCount]bool
}

type handoff struct {
	pushOnly      bool // Live push candidates never get synthetic carry scores.
	binding       openingBinding
	settled       bool
	observedEarly bool
	hasOpening    bool
	allied        bool
	generation    uint64
	coverage, end int
	seats         map[int]coreSeat
	policy        carryPolicy
}

func opening(players []core.Participant, queue int, generation uint64, allied bool, policy carryPolicy, gap, span float64) *handoff {
	team := "enemy"
	if allied {
		team = "ally"
	}
	if generation == 0 || !liveAnalysisQueue(queue) || len(players) != 5 || !(gap == 0 && span == 0 || gap > 0 && gap <= 100 && span >= 0 && span <= 100) {
		return nil
	}
	type row struct {
		id    int
		score float64
		upper bool
	}
	var ranked []row
	h := &handoff{generation: generation, allied: allied, policy: policy, seats: make(map[int]coreSeat)}
	for _, p := range players {
		id := p.ChampionID
		if _, dup := h.seats[id]; dup || id <= 0 || p.Team != team {
			return nil
		}
		score, upper, ok := core.OpeningScore(p, queue)
		h.seats[id] = coreSeat{history: ok}
		if ok {
			ranked = append(ranked, row{id, score, upper})
		}
	}
	h.coverage = len(ranked)
	// A zero policy only tracks history coverage; replay thresholds stay offline.
	if gap == 0 || len(ranked) < 3 {
		return h
	}
	slices.SortFunc(ranked, func(a, b row) int { return cmp.Compare(b.score, a.score) })
	for i, p := range ranked[:len(ranked)-1] {
		if !p.upper || ranked[0].score-p.score > span {
			break
		}
		if p.score-ranked[i+1].score >= gap {
			for _, lead := range ranked[:i+1] {
				s := h.seats[lead.id]
				h.hasOpening = true
				s.expected, s.seeded = true, true
				h.seats[lead.id] = s
			}
			break
		}
	}
	return h
}

// Each closed interval is consumed once. A nil batch marks lost continuity.
// Explicit weakening is distinct from unavailable or conflicting observations.
func (h *handoff) advance(generation uint64, start, end int, batch []carryWindow) {
	if generation != h.generation || end <= h.end || start < 0 || end <= start || start < h.end {
		return
	}
	seen := map[int]bool{}
	for _, w := range batch {
		if _, ok := h.seats[w.champion]; !ok || seen[w.champion] || w.allied != h.allied || w.mode != "rift" || w.generation != generation || w.start != start || w.end != end {
			return
		}
		seen[w.champion] = true
	}
	// The second accepted interval ends the opening for the whole team,
	// even for seats whose history never arrived. A break also closes it.
	if h.end != 0 || batch == nil {
		h.settled = true
	}
	if start != h.end && h.end != 0 || batch == nil {
		for id, s := range h.seats {
			h.seats[id] = coreSeat{seeded: s.seeded, history: s.history}
		}
	}
	for id, s := range h.seats {
		if !seen[id] {
			h.seats[id] = coreSeat{seeded: s.seeded, history: s.history, current: s.current}
		}
	}
	for _, w := range batch {
		s := h.seats[w.champion]
		weak := h.evaluate(&s, w)
		if s.reasons != ([routeCount]bool{}) {
			s.current = true
		} else if weak && s.weak {
			s.current = false
		}
		if h.settled {
			s.expected = false
		}
		s.previous, s.weak = w, weak
		h.seats[w.champion] = s
	}
	h.end = end
}

// A comparison can only be requested when a reliable opening group existed.
// Being outside that group is not itself proof of exceeding expectations.
func (h *handoff) reviewSurprise(id int) bool {
	s := h.seats[id]
	if !h.hasOpening {
		return false
	}
	return s.history && !s.seeded && s.current && s.reasons != ([routeCount]bool{})
}

func (p carryPolicy) holds(w carryWindow) bool {
	r := p.assess(w)
	return r.state == eligible || w.steady && r.state == belowCutoff && r.low == r.high && w.factors.finish.value > 0
}

// A verified conversion can support a push candidate only. A complete
// counter showing fewer than two takedowns excludes this route for the
// interval. Unattributed structures or missing counters prove nothing.
func (h *handoff) evaluate(s *coreSeat, w carryWindow) bool {
	if h.pushOnly {
		s.reasons = [routeCount]bool{}
		if s.previous.generation == w.generation && s.previous.end == w.start {
			s.reasons[teamfight] = continuingRoutes(s.previous, w)[teamfight]
		}
		return w.proofs[teamfight].ruledOut
	}
	result := h.policy.assess(w)
	s.reasons = h.policy.sustained(s.previous, w)
	weak := result.state == noRoute || result.state == belowCutoff && result.low == result.high
	// Stable contribution can retain a projected or existing core only.
	if s.current || s.expected {
		if s.previous.generation != 0 && h.policy.holds(s.previous) && h.policy.holds(w) {
			s.reasons = continuingRoutes(s.previous, w)
		}
	}
	return weak && !w.steady
}
