package livegame

import (
	"maps"
	"slices"
)

// episodeClaim groups evidence from either offline annotations or the
// conservative live push detector. A group spans the entire fight. Only its
// closing window can use it. Group IDs are local to a continuous segment.
type episodeClaim struct {
	generation, segment, group uint64
	start, end                 int
	complete                   bool
	allied                     bool
	champion                   int
	path                       route
}

type episodeTracker struct {
	team              *handoff
	segment, revision uint64
	consumed          map[uint64]bool
}

type episodeBounds struct {
	start, end int
	conflict   bool
}

// Validate the whole set before attributing anything. Disagreement about
// the same group's boundaries invalidates it for every participant.
func closedGroups(c ClosedContribution, claims []episodeClaim) map[uint64]episodeBounds {
	groups := make(map[uint64]episodeBounds)
	for _, v := range claims {
		if v.generation != c.Generation || v.segment != c.Segment || v.group == 0 {
			continue
		}
		b := episodeBounds{start: v.start, end: v.end, conflict: !v.complete || v.start < 0 || v.end < v.start}
		if old, ok := groups[v.group]; ok && old != b {
			b.conflict = true
		}
		groups[v.group] = b
	}
	return groups
}

// The caller supplies player assessments without route IDs. Repeated
// polling, multiple participants and several routes share one episode.
// A second, independent episode in the same window still counts only once
// toward continuity for a given route.
func (r *episodeTracker) apply(c ClosedContribution, assessments []carryWindow, claims []episodeClaim) bool {
	h := r.team
	w := &c.Summary.Recent
	if h == nil || c.Generation != h.generation || c.Segment == 0 || c.Revision <= r.revision ||
		c.Summary.Mode != "rift" || w.Start < h.end || w.End <= w.Start || len(assessments) > 5 ||
		r.segment != 0 && c.Segment != r.segment {
		return false
	}
	side := &w.Opponents
	if h.allied {
		side = &w.Allies
	}
	batch := make([]carryWindow, len(assessments))
	copy(batch, assessments)
	byID := make(map[int]*carryWindow)
	for i := range batch {
		a := &batch[i]
		if _, ok := h.seats[a.champion]; !ok || side.index(a.champion) < 0 || byID[a.champion] != nil ||
			a.allied != h.allied || a.generation != c.Generation || a.mode != "rift" || a.start != w.Start || a.end != w.End {
			return false
		}
		for j := range a.proofs {
			a.proofs[j].group = 0
		}
		byID[a.champion] = a
	}
	groups := closedGroups(c, claims)
	for _, v := range claims {
		b, ok := groups[v.group]
		a := byID[v.champion]
		if !ok || b.conflict || b.end <= w.Start || b.end > w.End || r.consumed[v.group] ||
			v.generation != c.Generation || v.segment != c.Segment || v.allied != h.allied || v.path >= routeCount || a == nil {
			continue
		}
		proof := &a.proofs[v.path]
		if proof.group == 0 || v.group < proof.group {
			proof.group = v.group
		}
	}
	h.advance(c.Generation, w.Start, w.End, batch)
	if r.consumed == nil {
		r.consumed = make(map[uint64]bool)
	}
	for id, b := range groups {
		if b.end <= w.End && !b.conflict {
			r.consumed[id] = true
		}
	}
	r.segment, r.revision = c.Segment, c.Revision
	return true
}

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

// Guard a bounded interval backing a visible judgment. Raw
// identities never enter the guard. A correction may withdraw, never promote.
type activeProofs struct {
	start, end         float64
	kills              map[int]killRecord
	pushes, objectives map[int]conversionEvent
}

func (c *contributionWindows) activeEvidence() bool {
	return c.rotation.visible != 0 || c.ledger.hasEvidence() || c.exposure.champion != 0 || c.objectives.paired != 0
}

func (c *contributionWindows) guardProofs(raw Raw, end float64) {
	// A continued candidate also depends on the oldest interval in
	// the prior pair. Keep that interval separately until the next seal.
	c.rotation.prior = activeProofs{}
	if c.rotation.window.Continuing != "" {
		old := c.guard
		old.end = c.previousStart
		old.objectives = nil
		for id, e := range old.kills {
			if e.at > old.end {
				delete(old.kills, id)
			}
		}
		for id, e := range old.pushes {
			if e.at > old.end {
				delete(old.pushes, id)
			}
		}
		c.rotation.prior = old
	}
	c.guard = activeProofs{}
	if !c.activeEvidence() {
		return
	}
	g := &c.guard
	g.start, g.end = c.previousStart, end
	g.kills = make(map[int]killRecord)
	for _, e := range raw.kills {
		if e.at > g.start && e.at <= g.end {
			g.kills[e.id] = e
		}
	}
	if c.objectives.paired != 0 {
		g.objectives = g.capture(raw.objectives)
	}
	if c.rotation.visible != 0 || c.latest.objectivePushes != 0 {
		g.pushes = g.capture(raw.pushes)
	}
}

func (g *activeProofs) capture(events []conversionEvent) map[int]conversionEvent {
	out := make(map[int]conversionEvent)
	for _, e := range events {
		if e.at > g.start && e.at <= g.end {
			out[e.id] = e
		}
	}
	return out
}

// A changed final hitter invalidates both sides of the edit. Unrelated
// finishers remain valid. A missing or edited fight invalidates every route.
func (g *activeProofs) changedFinishers(events []conversionEvent) uint16 {
	if g.objectives == nil {
		return 0
	}
	var changed uint16
	seen := make(map[int]bool, len(g.objectives))
	for _, e := range events {
		if e.at <= g.start || e.at > g.end {
			continue
		}
		old := g.objectives[e.id]
		if old != e || seen[e.id] {
			changed |= old.participants | e.participants
		}
		seen[e.id] = true
	}
	for id, e := range g.objectives {
		if !seen[id] {
			changed |= e.participants
		}
	}
	return changed
}

func (c *contributionWindows) withdrawFinishers(mask uint16) {
	mask &= c.objectives.paired
	if mask == 0 {
		return
	}
	for i := range c.objectives.proofs {
		if mask&(1<<i) == 0 {
			continue
		}
		c.objectives.proofs[i] = conversionProof{}
		c.linked.resources.proofs[i] = conversionProof{}
		c.latest.objectiveFinishers[i] = objectiveFinisher{}
	}
	c.latest.objectivePushes &^= mask
	c.objectives.paired &^= mask
	if c.objectives.paired == 0 {
		c.guard.objectives = nil
	}
}

func (c *contributionWindows) checkProofs(raw Raw, review *liveReviewMemory) {
	c.progress.recheck(raw)
	var index evidenceIndex
	if c.ledger.hasEvidence() || review != nil && (len(review.episodes) > 0 || len(review.exits) > 0) {
		index = indexEvidence(raw)
	}
	if review != nil {
		review.revalidate(index)
	}
	if c.ledger.revalidate(index) {
		c.refreshVisible()
		c.sealedVisible &= c.ledger.core
		c.rotation.window.Continuing = ""
		c.rotation.prior = activeProofs{}
	}
	if c.guard.kills == nil {
		return
	}
	killsOK, pushesOK := c.guard.matches(raw)
	if !killsOK {
		c.withdrawFinishers(c.objectives.paired)
		c.withdrawRotation()
		c.refreshVisible()
		c.exposure.champion = 0
		c.guard = activeProofs{}
		return
	}
	c.withdrawFinishers(c.guard.changedFinishers(raw.objectives))
	if !pushesOK {
		c.latest.objectivePushes = 0
		c.withdrawRotation()
		c.refreshVisible()
		c.guard.pushes = nil
	}
	if !c.activeEvidence() {
		c.guard = activeProofs{}
		return
	}
	if c.rotation.window.Continuing != "" {
		if k, p := c.rotation.prior.matches(raw); !k || !p {
			c.rotation.window.Continuing = ""
			c.rotation.prior = activeProofs{}
		}
	}
}

func (g *activeProofs) matches(raw Raw) (killsOK, pushesOK bool) {
	seen := make(map[int]bool, len(g.kills)+len(g.pushes))
	kills, pushes := 0, 0
	for _, e := range raw.kills {
		if e.at <= g.start || e.at > g.end {
			continue
		}
		if seen[e.id] || g.kills[e.id] != e {
			kills = -1
			break
		}
		seen[e.id] = true
		kills++
	}
	if kills != len(g.kills) {
		return false, false
	}
	if g.pushes == nil {
		return true, true
	}
	for _, e := range raw.pushes {
		if e.at <= g.start || e.at > g.end {
			continue
		}
		if seen[e.id] || g.pushes[e.id] != e {
			pushes = -1
			break
		}
		seen[e.id] = true
		pushes++
	}
	return true, pushes == len(g.pushes)
}

// Keep at most one independent second kind of target per seat and fight.
// Only creditFight has established the time limits and participation. Never
// search the current feed for replacements when processing a withdrawal.
func (l *coreLedger) keepAlternate(seat int, e coreEvidence) {
	bit := uint16(1 << seat)
	if len(l.credited) >= sealedEventLimit || e.target.participants&bit == 0 {
		return
	}
	for i := len(l.wins[seat]) - 1; i >= 0; i-- {
		win := &l.wins[seat][i]
		if win.fight != e.fight {
			continue
		}
		if win.fallback.kind != "" || !slices.Equal(win.kills, e.kills) {
			return
		}
		first, second := win.target.kind, e.target.kind
		if mapCategory(first) == "structure" && isCoreObjective(second) ||
			isCoreObjective(first) && mapCategory(second) == "structure" {
			win.fallback = e.target
			l.credited[e.target.id] |= bit
		}
		return
	}
}

// Corrections can only remove evidence. Even an unchanged second target
// cannot survive a revised fight or a newly discovered intervening fight.
func (i evidenceIndex) reconcile(e coreEvidence) (coreEvidence, bool) {
	primary := i.matches(e)
	if e.fallback.kind == "" {
		return e, primary
	}
	other := e
	other.target, other.fallback = e.fallback, conversionEvent{}
	if !i.matches(other) {
		e.fallback = conversionEvent{}
		return e, primary
	}
	if !primary {
		return other, true
	}
	return e, true
}
