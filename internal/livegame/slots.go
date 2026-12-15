package livegame

import "time"

// Internal replay policy only. Candidates must already have evidence for this
// mode and patch. No module here starts a sampler or authorizes HUD display.
type slotModule uint8

const (
	slotAuto slotModule = iota
	slotBaron
	slotThreat
	slotBuild
	slotCore
	slotSideLane
	slotAugment
	slotSynergy
)

func (m slotModule) allowed(mode string) bool {
	switch mode {
	case "rift":
		return m >= slotBaron && m <= slotSideLane
	case "hextech_aram":
		return m == slotAugment || m == slotSynergy
	default:
		return false
	}
}

type slotCandidate struct {
	module slotModule
	// Same fact across modules has the same nonzero key. Changing the
	// subject or conclusion requires a new key, updating a number does not.
	fact    uint64
	expires time.Time // earliest deadline of all evidence required for the fact
	reasons slotReasons
}

// Optional relevance signals never extend the fact. Each is independently
// sufficient for the same priority tier; multiple reasons do not add weight.
type slotReasons struct {
	phase, personal, duty time.Time
}

func (r slotReasons) active(now time.Time) slotReasons {
	if !now.Before(r.phase) {
		r.phase = time.Time{}
	}
	if !now.Before(r.personal) {
		r.personal = time.Time{}
	}
	if !now.Before(r.duty) {
		r.duty = time.Time{}
	}
	return r
}

func (c slotCandidate) contextual() bool {
	return c.reasons != (slotReasons{})
}

// A replay request identifies one proposed substitution, not a general
// ranking. The outgoing fact must already be readable in the complete quick
// view for this exact batch. No request or no configured gap means no swap.
type slotWindow struct {
	incoming   uint64
	start, end time.Time
	minGap     time.Duration
	quick      slotQuickEntry
}

type slotQuickEntry struct {
	generation, revision uint64
	module               slotModule
	fact                 uint64
	expires              time.Time
}

type slotBatch struct {
	window               slotWindow
	generation, revision uint64
	mode, position       string
	expires              time.Time
	confirmedQuiet       bool
	pins                 [2]slotModule
	candidates           []slotCandidate // complete snapshot, stable order for ties
}

// Single owner. Advance generation on disconnect, identity or match change.
// An empty newer generation also acts as a tombstone for late work.
type slotScheduler struct {
	nextSwap             time.Time
	generation, revision uint64
	mode                 string
	shown                [2]slotCandidate
}

func (s *slotScheduler) visible(now time.Time) [2]slotCandidate {
	for i, old := range s.shown {
		if !now.Before(old.expires) {
			s.shown[i] = slotCandidate{}
		} else {
			s.shown[i].reasons = old.reasons.active(now)
		}
	}
	return s.shown
}

func (s *slotScheduler) update(now time.Time, b slotBatch) [2]slotCandidate {
	old := s.visible(now)
	if b.generation == 0 || b.generation < s.generation {
		return old
	}
	if b.generation > s.generation {
		*s = slotScheduler{generation: b.generation, mode: b.mode}
		old = s.shown
	}
	if b.revision <= s.revision {
		return old
	}
	s.revision = b.revision
	s.shown = [2]slotCandidate{}
	if b.mode != s.mode || !now.Before(b.expires) {
		return s.shown
	}

	// A frozen slot may only refresh the same fact in place. Missing,
	// corrected or stale facts leave holes until a confirmed quiet frame.
	if !b.confirmedQuiet {
		for i, prior := range old {
			if prior.fact != 0 {
				s.shown[i] = b.pick(now, i, old, s.shown, true)
			}
		}
		return s.shown
	}
	for _, pinned := range []bool{true, false} {
		for i, pin := range b.pins {
			if (pin != slotAuto) == pinned {
				s.shown[i] = b.pick(now, i, old, s.shown, false)
			}
		}
	}
	// Preserve the location of either surviving fact, including a lone
	// second slot. Never move a manual reservation.
	if b.pins == [2]slotModule{} && (s.shown[0].same(old[1]) || s.shown[1].same(old[0])) {
		s.shown[0], s.shown[1] = s.shown[1], s.shown[0]
	}
	s.tryWindow(now, b, old)
	return s.shown
}

func (c slotCandidate) same(other slotCandidate) bool {
	return c.fact != 0 && c.fact == other.fact && c.module == other.module
}

func (b slotBatch) pick(now time.Time, i int, old [2]slotCandidate, shown [2]slotCandidate, frozen bool) slotCandidate {
	var best slotCandidate
	other := shown[1-i]
	for _, c := range b.candidates {
		if !c.module.allowed(b.mode) || c.fact == 0 || !now.Before(c.expires) ||
			c.module == other.module || c.fact == other.fact {
			continue
		}
		if pin := b.pins[i]; pin != slotAuto && c.module != pin {
			continue
		}
		if frozen && !c.same(old[i]) {
			continue
		}
		c.reasons = c.reasons.active(now)
		if best.fact == 0 || b.prefer(c, best, old) {
			best = c
		}
	}
	if best.fact != 0 && b.expires.Before(best.expires) {
		best.expires = b.expires
	}
	return best
}

func (b slotBatch) prefer(c, best slotCandidate, old [2]slotCandidate) bool {
	if c.contextual() != best.contextual() {
		return c.contextual()
	}
	if !c.contextual() && b.position == "BOTTOM" && (c.module == slotBaron) != (best.module == slotBaron) {
		return best.module == slotBaron
	}
	return (c.same(old[0]) || c.same(old[1])) && !best.same(old[0]) && !best.same(old[1])
}

// Only break an existing tie after ordinary selection has settled. The
// caller has already rejected combat, unknown safety and stale revisions.
func (s *slotScheduler) tryWindow(now time.Time, b slotBatch, old [2]slotCandidate) {
	w := b.window
	if w.incoming == 0 || w.start.IsZero() || now.Before(w.start) || !now.Before(w.end) ||
		w.minGap <= 0 || now.Before(s.nextSwap) {
		return
	}
	q := w.quick
	if q.generation != b.generation || q.revision != b.revision ||
		!old[0].same(s.shown[0]) || !old[1].same(s.shown[1]) {
		return
	}
	i := 0
	if s.shown[1].fact == q.fact {
		i = 1
	}
	target := s.shown[i]
	if b.pins[i] != slotAuto || q.fact != target.fact || q.module != target.module ||
		q.expires.Before(target.expires) || !target.contextual() {
		return
	}
	for _, c := range b.candidates {
		if c.fact != w.incoming || !c.module.allowed(b.mode) || !now.Before(c.expires) ||
			!now.Before(c.reasons.personal) || c.fact == target.fact ||
			c.fact == s.shown[1-i].fact || c.module == s.shown[1-i].module {
			continue
		}
		c.reasons = c.reasons.active(now)
		if b.expires.Before(c.expires) {
			c.expires = b.expires
		}
		s.shown[i] = c
		s.nextSwap = now.Add(w.minGap)
		if s.nextSwap.Before(w.end) {
			s.nextSwap = w.end
		}
		return
	}
}
