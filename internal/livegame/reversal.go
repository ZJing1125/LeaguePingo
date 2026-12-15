package livegame

import "cmp"

// reversalWatch consumes adjacent, rolling replay windows once per game
// second. It reports a retractable state, never an instruction to notify.
// Start a new watch when the scoring policy or window duration changes.
type reversalWatch struct {
	scale                RiftScale
	duration, required   int
	generation, revision uint64
	last, since, leader  int
}

func (w *reversalWatch) confirmed() int {
	if w.leader == 0 || w.last-w.since < w.required {
		return 0
	}
	return w.leader
}

// Revisions order corrections within a game second, not independent evidence.
// A missing second or a contradicted comparison breaks the entire streak.
func (w *reversalWatch) observe(before, now SituationWindow, revision uint64) int {
	if w.required <= 0 || w.duration <= 0 || now.Generation == 0 {
		w.leader = 0
		return 0
	}
	if now.Generation < w.generation {
		return w.confirmed()
	}
	if now.Generation != w.generation {
		w.generation, w.last, w.leader = now.Generation, -1, 0
	}
	if now.End < w.last || now.End == w.last && revision <= w.revision {
		return w.confirmed()
	}
	if now.End-w.last > 1 {
		w.leader = 0
	}
	w.last, w.revision = now.End, revision
	c := w.scale.Compare(before, now)
	if !c.ReversalCandidate || now.End-now.Start != w.duration || before.End-before.Start != w.duration {
		w.leader = 0
		return 0
	}
	if leader := cmp.Compare(c.Current.Band, 0); leader != w.leader {
		w.leader, w.since = leader, now.End
	}
	return w.confirmed()
}
