package livegame

import (
	"slices"
	"time"

	"leaguepingo/internal/core"
)

type objectiveFinisher struct {
	champion int
	allied   bool
}

// ClosedContribution uses (Start, End]. Each interval shares only its baseline
// with the previous one. A fight may still span both: route proofs must retain
// their independent episode check. No renderer or scoring contract.
type ClosedContribution struct {
	Generation, Segment, Revision uint64
	Summary                       Summary
	recentKills, previousKills    killGroups
	objectiveFinishers            [10]objectiveFinisher
	objectivePushes               uint16 // subset of objectiveFinishers, indexed by anonymous roster seat
}

type contributionWindows struct {
	lastSample    moment
	sealedVisible uint16
	guard         activeProofs
	sealedEvents  map[int]struct{}
	exposureIDs   map[int]struct{}
	ledger        coreLedger
	rotation      liveRotation
	exposure      exposure
	pressure      pressureState
	linked        linkedProofs
	progress      mapProgress
	objectives    pressureState // independent diagnostics only, never promoted by advanceRotation
	anchor        int
	segment       uint64
	previous      Period
	previousStart float64
	priorKills    killGroups
	latest        ClosedContribution
}

// Called only on changed observations under Runner.mu. The newest game
// second can still be corrected; seal its predecessor on clock advance.
func (c *contributionWindows) observe(h *timeline, generation, revision uint64, raw Raw) {
	n := len(h.frames)
	if n == 0 {
		c.interrupt()
		return
	}
	if h.mode != "rift" {
		*c = contributionWindows{}
		return
	}
	current := h.frames[(h.next+n-1)%n]
	if n == 1 || c.segment == 0 {
		if !c.canResume(current) {
			*c = contributionWindows{}
		}
		c.interrupt()
		c.anchor, c.segment, c.lastSample = current.at, revision, current
		return
	}
	c.lastSample = current
	end := h.frames[(h.next+n-2)%n].at
	c.advanceLive(h, raw)
	if end-c.anchor < previewSeconds {
		return
	}
	w, ok := h.endingAt(end-c.anchor, 2)
	if !ok || w.start.at != c.anchor {
		// Preserve ledger and sealed event IDs across a disconnect inside the same game.
		c.interrupt()
		c.anchor, c.segment = end, revision
		return
	}
	m := Measurements{Recent: w.measure(), Previous: c.previous, HasPrevious: c.previous.Samples > 0}
	c.latest = ClosedContribution{Generation: generation, Segment: c.segment, Revision: revision, Summary: m.summary(h.mode)}
	c.latest.recentKills = checkedGroups(raw.kills, &m.Recent, w.start.sampled, w.end.sampled)
	// Recheck the preceding window against this same event feed, including corrections.
	if m.HasPrevious {
		c.latest.previousKills = checkedGroups(raw.kills, &m.Previous, c.previousStart, w.start.sampled)
	}
	c.observeExposure(raw.kills, m.Recent, w.start.sampled, w.end.sampled)
	c.observeMapProgress(raw, w.start.sampled, w.end.sampled)
	c.updatePressure(raw, w.start.sampled, w.end.sampled)
	for i, seat := range m.Recent.Seats {
		if c.objectives.paired&(1<<i) != 0 {
			c.latest.objectiveFinishers[i] = objectiveFinisher{champion: seat.ChampionID, allied: seat.Allied}
		}
	}
	c.advanceRotation(&m.Recent)
	c.guardProofs(raw, w.end.sampled)
	c.previousStart = w.start.sampled
	c.previous = m.Recent
	c.priorKills = c.latest.previousKills
	c.anchor = end
}

// ContributionAfter returns the latest closed pair at most once per caller
// cursor. A newer revision with the same bounds is a correction, never a new interval.
// Consumers must check segment and adjacency if they missed updates.
func (r *Runner) ContributionAfter(current core.Snapshot, after uint64) (ClosedContribution, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.activeLocked(current) || !r.history.fresh(time.Now()) || r.contributions.latest.Revision <= after {
		return ClosedContribution{}, false
	}
	return r.contributions.latest, true
}

// HasObjectiveFollowup reports only a repeated fight-to-resource sequence
// as of this revision. False includes missing evidence. It does not establish
// objective control, causation, or a second fight if a tower also fell.
func (c *ClosedContribution) HasObjectiveFollowup(allied bool, champion int) bool {
	return champion > 0 && slices.Contains(c.objectiveFinishers[:], objectiveFinisher{champion: champion, allied: allied})
}

// HasObjectivePush reports a strict subset of HasObjectiveFollowup. The
// same participant was credited on a later structure in both episodes.
// Never count this as a separate fight or infer that the buff caused it.
func (c *ClosedContribution) HasObjectivePush(allied bool, champion int) bool {
	if champion <= 0 {
		return false
	}
	i := slices.Index(c.objectiveFinishers[:], objectiveFinisher{champion: champion, allied: allied})
	return i >= 0 && c.objectivePushes&(1<<i) != 0
}

// A gap ends the measured segment. Only confirmed game-local evidence survives.
// The first resumed sample must still pass the clock, roster and score checks.
func (c *contributionWindows) interrupt() {
	// A gap could hide participation. Preserve wins but never concatenate
	// partial absence streaks across a period we could not observe.
	for i := range c.ledger.misses {
		c.ledger.clearMisses(i)
	}
	*c = contributionWindows{lastSample: c.lastSample, ledger: c.ledger, sealedEvents: c.sealedEvents, exposureIDs: c.exposureIDs}
	c.refreshVisible()
}

func (c *contributionWindows) canResume(current moment) bool {
	return current.at >= c.lastSample.at && continuous(&c.lastSample.seats, &current.seats)
}
