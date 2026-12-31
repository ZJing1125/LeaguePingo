package livegame

import (
	"cmp"
	"encoding/json"
	"math"
	"slices"
	"strconv"
	"strings"

	"leaguepingo/internal/core"
)

const coreMissLimit = 3

type coreEvidence struct {
	fight    int
	target   conversionEvent
	fallback conversionEvent
	kills    []killRecord
	sealedAt int
}

// coreLedger accumulates independent verified conversion episodes per seat
// across 120s windows. Quiet farming windows never revoke a core; only
// coreMissLimit consecutive >=3-ally teamfights with zero kills/assists exit.
type coreLedger struct {
	wins           [10][]coreEvidence
	misses         [10]uint8
	retireProof    [10][coreMissLimit][]killRecord
	missProofs     [10][coreMissLimit - 1][]killRecord
	core           uint16
	expected       uint16
	retiredOpening uint16
	seenFights     map[int]bool
	credited       map[int]uint16 // game-local event ID -> seats already credited, even after exit
}

func (l *coreLedger) seedExpected(live *roster, team optionalTeam, allied bool, h *handoff) {
	// The last verified pre-120s projection wins. A promoted or retired
	// expectation cannot be reseeded by another LCU poll.
	for i, v := range live {
		if (v.team == team) != allied {
			continue
		}
		bit := uint16(1 << i)
		if h != nil && h.hasOpening && h.seats[v.champion].expected && (l.core|l.retiredOpening)&bit == 0 {
			l.expected |= bit
		} else {
			l.expected &^= bit
			if l.core&bit == 0 && len(l.wins[i]) == 0 {
				l.clearMisses(i)
			}
		}
	}
}

func (l *coreLedger) hasEvidence() bool {
	if l.core != 0 || l.expected != 0 {
		return true
	}
	for i := range l.wins {
		if len(l.wins[i]) > 0 {
			return true
		}
	}
	return false
}

func (l *coreLedger) add(seat int, e coreEvidence) {
	if seat < 0 || seat >= 10 || e.fight < 0 || len(e.kills) == 0 {
		return
	}
	bit := uint16(1 << seat)
	if e.target.id < 0 || l.credited[e.target.id]&bit != 0 {
		return
	}
	if l.credited[e.fight]&bit != 0 {
		l.keepAlternate(seat, e)
		return
	}
	additional := 0
	if l.credited[e.target.id] == 0 {
		additional++
	}
	for _, k := range e.kills {
		if l.credited[k.id] == 0 {
			additional++
		}
	}
	if len(l.credited)+additional > sealedEventLimit {
		return
	}
	for _, k := range e.kills {
		if k.id < 0 || l.credited[k.id]&bit != 0 {
			return
		}
	}
	if l.credited == nil {
		l.credited = make(map[int]uint16)
	}
	l.credited[e.target.id] |= bit
	for _, k := range e.kills {
		l.credited[k.id] |= bit
	}
	l.wins[seat] = append(l.wins[seat], e)
	l.clearMisses(seat)
	if len(l.wins[seat]) >= 2 {
		l.core |= bit
		l.expected &^= bit
		l.retiredOpening |= bit
	}
}

func (l *coreLedger) clearMisses(seat int) {
	l.misses[seat] = 0
	l.missProofs[seat] = [coreMissLimit - 1][]killRecord{}
}

// The first kill can change when an older event is delivered late. Reusing
// any kill from a previously seen group cannot establish another absence.
func (l *coreLedger) newFight(group []killRecord) bool {
	if len(group) == 0 || len(l.seenFights)+len(group) > sealedEventLimit {
		return false
	}
	for _, e := range group {
		if e.id < 0 || l.seenFights[e.id] {
			return false
		}
	}
	if l.seenFights == nil {
		l.seenFights = make(map[int]bool)
	}
	for _, e := range group {
		l.seenFights[e.id] = true
	}
	return true
}

func (l *coreLedger) observeFight(group []killRecord, uncertainAssists uint16) {
	if !l.newFight(group) {
		return
	}
	var proof []killRecord
	part, sides := fightParticipation(group, uncertainAssists)
	for side := range 2 {
		if sides&(1<<side) == 0 {
			continue
		}
		for j := range 5 {
			seat := side*5 + j
			bit := uint16(1 << seat)
			// A missing assist cannot prove zero participation. Restart
			// this seat's streak without inventing a positive contribution.
			if (part|uncertainAssists)&bit != 0 {
				l.clearMisses(seat)
				continue
			}
			if len(l.wins[seat]) == 0 && (l.core|l.expected)&bit == 0 {
				continue
			}
			if l.misses[seat] < coreMissLimit-1 {
				if proof == nil {
					proof = slices.Clone(group)
				}
				l.missProofs[seat][l.misses[seat]] = proof
			}
			l.misses[seat]++
			if l.misses[seat] >= coreMissLimit {
				if l.expected&bit != 0 {
					copy(l.retireProof[seat][:], l.missProofs[seat][:])
					l.retireProof[seat][coreMissLimit-1] = slices.Clone(group)
				}
				l.core &^= bit
				l.expected &^= bit
				l.retiredOpening |= bit
				l.wins[seat] = nil
				l.clearMisses(seat)
			}
		}
	}
}

func (l *coreLedger) revalidate(index evidenceIndex) bool {
	if index.fights == nil {
		return false
	}
	changed := false
	for seat := range l.wins {
		for _, group := range l.missProofs[seat] {
			if len(group) > 0 && !slices.Equal(index.fights[group[0].id].group, group) {
				l.clearMisses(seat)
				break
			}
		}
		if len(l.wins[seat]) == 0 {
			continue
		}
		kept := l.wins[seat][:0]
		for _, e := range l.wins[seat] {
			if updated, ok := index.reconcile(e); ok {
				if updated.target != e.target || updated.fallback != e.fallback {
					changed = true
				}
				kept = append(kept, updated)
			} else {
				changed = true
			}
		}
		if len(kept) == 0 {
			l.wins[seat] = nil
		} else {
			l.wins[seat] = kept
		}
		bit := uint16(1 << seat)
		if len(l.wins[seat]) < 2 && l.expected&bit == 0 {
			if l.core&bit != 0 {
				changed = true
			}
			l.core &^= bit
			if len(kept) == 0 {
				l.clearMisses(seat)
			}
		}
	}
	return changed
}

// Match the entire independent fight, including its boundaries. A late
// kill can join two previously separate groups without editing any old ID.
type evidenceIndex struct {
	fights  map[int]conversionFight
	targets map[int]conversionEvent
}

func indexEvidence(raw Raw) evidenceIndex {
	if raw.kills == nil && raw.pushes == nil && raw.objectives == nil {
		return evidenceIndex{}
	}
	index := evidenceIndex{fights: make(map[int]conversionFight), targets: make(map[int]conversionEvent)}
	for group, nextAt := range fights(raw.kills) {
		index.fights[group[0].id] = conversionFight{group: group, nextAt: nextAt}
	}
	for _, events := range [][]conversionEvent{raw.pushes, raw.objectives} {
		for _, e := range events {
			index.targets[e.id] = e
		}
	}
	return index
}

func (i evidenceIndex) matches(e coreEvidence) bool {
	t, ok := i.targets[e.target.id]
	f := i.fights[e.fight]
	return ok && t == e.target && (f.nextAt == 0 || t.at < f.nextAt) && slices.Equal(f.group, e.kills)
}

func (l *coreLedger) span(limit int) (int, int) {
	start, end := -1, 0
	for seat := range l.wins {
		if l.core&(1<<seat) == 0 || len(l.wins[seat]) < 2 {
			continue
		}
		for _, e := range l.wins[seat] {
			s := int(e.kills[0].at)
			t := int(math.Ceil(e.target.at))
			if e.advancedAfterEpic(seat) {
				t = max(t, int(math.Ceil(e.fallback.at)))
			}
			if start < 0 || s < start {
				start = s
			}
			if t > end {
				end = t
			}
		}
	}
	if start < 0 {
		return 0, 0
	}
	if limit > 0 && end > limit {
		end = limit
	}
	if start >= end {
		if end > 0 {
			start = end - 1
		} else {
			return 0, 0
		}
	}
	return start, end
}

// PushWindow bounds the fights and conversions supporting currently visible cores.
// Continuing contains public champion IDs also present at the preceding seal.
type PushWindow struct {
	Start      int        `json:"start"`
	End        int        `json:"end"`
	Continuing string     `json:"continuing,omitempty"`
	Routes     CoreRoutes `json:"routes,omitzero"`
}

// Keep live observations independent of mutable LCU history. Opening labels
// are joined only when projecting the current roster, including withdrawals.
type liveRotation struct {
	visible uint16
	changes pushChanges
	window  PushWindow
	prior   activeProofs
}

func (c *contributionWindows) withdrawRotation() {
	c.pressure = pressureState{}
	c.linked = linkedProofs{}
	c.rotation.visible = 0
	c.rotation.changes = pushChanges{}
	c.rotation.window = PushWindow{}
	c.rotation.prior = activeProofs{}
}

// Called only on a sealed 420/440 interval. Visible cores come from coreLedger:
// two independent verified conversions promote a seat, quiet windows retain it,
// and coreMissLimit consecutive >=3-ally teamfights with zero contribution exit.
func (c *contributionWindows) advanceRotation(p *Period) {
	prevVisible := c.sealedVisible
	c.sealedVisible = c.ledger.core
	c.rotation.visible = c.ledger.core
	c.rotation.changes = pushChanges{}
	c.rotation.window = PushWindow{}
	var continuing []string
	for i, v := range p.Seats {
		bit := uint16(1 << i)
		wasVisible := prevVisible&bit != 0
		nowVisible := c.rotation.visible&bit != 0
		switch {
		case !wasVisible && nowVisible:
			c.rotation.changes.entered |= bit
		case wasVisible && nowVisible:
			c.rotation.changes.continued |= bit
			continuing = append(continuing, strconv.Itoa(v.ChampionID))
		case wasVisible && !nowVisible:
			c.rotation.changes.lost |= bit
		}
	}
	if c.rotation.visible != 0 {
		start, end := c.ledger.span(p.End)
		if end == 0 {
			start, end = p.Start, p.End
		}
		c.rotation.window = PushWindow{Start: start, End: end, Continuing: strings.Join(continuing, ",")}
	}
}

// Mid-interval updates never fabricate a continuation or advance the seal cursor.
func (c *contributionWindows) refreshVisible() {
	if c.rotation.visible != c.ledger.core {
		c.rotation.window.Continuing = ""
		c.rotation.prior = activeProofs{}
	}
	c.rotation.visible = c.ledger.core
	c.rotation.window.Start, c.rotation.window.End = c.ledger.span(c.lastSample.at - 1)
}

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

// One verified conversion per independent fight. Keep the snapshot comparable
// for same-second corrections, and never send blank seats or raw event IDs.
type CoreRoute struct {
	ChampionID int `json:"championId"`
	Structures int `json:"structures"`
	Objectives int `json:"objectives"`
	AfterEpic  int `json:"afterEpic,omitempty"` // subset of Structures, never an extra win
}

type CoreRoutes [10]CoreRoute

func (routes CoreRoutes) MarshalJSON() ([]byte, error) {
	n := 0
	for n < len(routes) && routes[n].ChampionID != 0 {
		n++
	}
	return json.Marshal(routes[:n])
}

// This records order and shared participation, not who caused the push.
// Both targets were independently admitted by creditFight. A correction to
// either leg removes this detail without discarding a surviving conversion.
func (e coreEvidence) advancedAfterEpic(seat int) bool {
	resource, building := e.fallback, e.target
	if isCoreObjective(building.kind) {
		resource, building = building, resource
	}
	return isCoreObjective(resource.kind) && mapCategory(building.kind) == "structure" &&
		resource.id != building.id && resource.at < building.at &&
		resource.participants&building.participants&(1<<seat) != 0
}

func (c *contributionWindows) routes() CoreRoutes {
	var routes CoreRoutes
	n := 0
	for seat, wins := range c.ledger.wins {
		if c.rotation.visible&(1<<seat) == 0 || len(wins) < 2 {
			continue
		}
		route := CoreRoute{ChampionID: c.lastSample.seats[seat].champion}
		for _, e := range wins {
			switch {
			case e.advancedAfterEpic(seat):
				route.Structures++
				route.AfterEpic++
			case mapCategory(e.target.kind) == "structure":
				route.Structures++
			case isCoreObjective(e.target.kind):
				route.Objectives++
			}
		}
		// An incomplete projection cannot explain all visible cores. Retain
		// the original time range alone until every route can be accounted for.
		if route.ChampionID <= 0 || route.Structures+route.Objectives != len(wins) {
			return CoreRoutes{}
		}
		// Opposing players can pick the same champion in Swiftplay.
		// The wire key has no team, so retain just the time window on a tie.
		for _, prev := range routes[:n] {
			if prev.ChampionID == route.ChampionID {
				return CoreRoutes{}
			}
		}
		routes[n] = route
		n++
	}
	return routes
}
