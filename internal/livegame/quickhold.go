package livegame

import (
	"time"

	"leaguepingo/internal/core"
)

// HeldQuick is a value snapshot. The first deadline never moves forward.
type HeldQuick struct {
	Generation, LiveSeq uint64
	Facts               QuickFacts
	ExpiresAt           time.Time
}

type quickHold struct {
	down  bool
	frame HeldQuick
}

// QuickWhileHeld accepts the current key state. A repeated down is a read,
// never another press, even if the initial press had no usable data.
func (r *Runner) QuickWhileHeld(current core.Snapshot, down bool) (HeldQuick, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !down {
		r.hold = quickHold{}
		return HeldQuick{}, false
	}
	now := time.Now()
	if !r.hold.down {
		r.hold.down = true
		if quick, expires, ok := r.quickLocked(current, now); ok {
			r.hold.frame = r.captureQuick(quick, expires)
		}
	}
	if !r.activeLocked(current) || r.hold.frame.Generation != r.generation {
		r.hold.frame = HeldQuick{}
	}
	r.hold.withdraw(now, r.quick)
	return r.hold.frame, !r.hold.frame.ExpiresAt.IsZero()
}

// Read the press-time facts unchanged. Only clock rollback or the original
// deadline can invalidate the whole frame within the same game.
func (h *quickHold) withdraw(now time.Time, next QuickFacts) {
	end := next.Recent.End
	if !now.Before(h.frame.ExpiresAt) || end > 0 && end < h.frame.Facts.Recent.End {
		h.frame = HeldQuick{}
	}
}

// Freeze the exact source version. A later withdrawal may trim rows but
// cannot make a held packet appear to originate from a newer snapshot.
func (r *Runner) captureQuick(q QuickFacts, expires time.Time) HeldQuick {
	return HeldQuick{Generation: r.generation, LiveSeq: r.latest.Seq, Facts: q, ExpiresAt: expires}
}
