package livegame

import (
	"time"

	"leaguepingo/internal/core"
)

// Runner.mu owns both sources. The pending projection contains no account
// identifiers and is not usable until the anonymous live roster agrees.
type openingSession struct {
	pending, active *openingPair
	interrupted     bool
}

func (r *Runner) observeOpeningLocked(s core.Snapshot) {
	if s.QueueID != 420 && s.QueueID != 440 || s.Phase != "InProgress" {
		r.opening.invalidate()
		return
	}
	// Candidate V5 grouping from plan 18. No lane or nickname fallback.
	pair := projectOpening(core.Snapshot{}, s, r.generation, carryPolicy{}, 10, 8)
	if pair == nil {
		r.opening.invalidate()
		return
	}
	// A new LCU roster revision can reveal previously hidden players.
	// Do not let the replacement inherit an old player's evidence.
	if old := r.opening.active; old != nil && old.allies.binding.revision != s.Generation {
		if old.allies.end != 0 || old.enemies.end != 0 {
			r.opening.invalidate()
			return
		}
		r.opening.active = nil
	}
	r.opening.pending = pair
	n := len(r.history.frames)
	if n == 0 {
		return
	}
	if !r.history.fresh(time.Now()) {
		r.opening.invalidate()
		return
	}
	r.opening.reconcile(&r.history.frames[(r.history.next+n-1)%n].seats)
}

func (o *openingSession) invalidate() {
	if o.active != nil {
		o.interrupted = true
	}
	o.active, o.pending = nil, nil
}

func (o *openingSession) reconcile(live *roster) {
	if live == nil || o.active != nil && !o.active.matches(live) {
		o.invalidate()
		return
	}
	next := o.pending
	if next == nil {
		return
	}
	o.pending = nil
	if !next.matches(live) {
		o.invalidate()
		return
	}
	if o.active == nil {
		if o.interrupted {
			return
		}
		o.active = next
		return
	}
	if o.active.allies.binding.revision != next.allies.binding.revision ||
		!o.active.allies.mergeOpening(next.allies) || !o.active.enemies.mergeOpening(next.enemies) {
		o.invalidate()
		return
	}
	o.active.role = next.role
}
