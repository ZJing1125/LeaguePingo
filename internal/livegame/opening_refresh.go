package livegame

import (
	"time"

	"leaguepingo/internal/core"
)

type openingBinding struct {
	connection, revision uint64
	game                 int64
	queue                int
	updated              time.Time
	gap, span            float64
}

// refresh consumes a complete snapshot on the same replay lane as advance.
// Never replace the handoff: interval evidence belongs to live play alone.
func (h *handoff) refresh(r *Runner, draft, game core.Snapshot) bool {
	b := h.binding
	if b.connection == 0 || game.ConnectionID != b.connection || game.GameID != b.game || game.QueueID != b.queue ||
		game.Generation != b.revision || !game.UpdatedAt.After(b.updated) {
		return false
	}
	next := r.bindOpening(draft, game, h.allied, h.policy, b.gap, b.span)
	if next == nil || next.generation != h.generation {
		return false
	}
	return h.mergeOpening(next)
}

func (h *handoff) mergeOpening(next *handoff) bool {
	for id := range h.seats {
		if _, ok := next.seats[id]; !ok {
			return false
		}
	}
	h.binding.updated = next.binding.updated
	if !h.settled {
		h.hasOpening = next.hasOpening
	}
	h.coverage = 0
	for id, s := range h.seats {
		fresh := next.seats[id]
		if !h.settled {
			s.history, s.expected, s.seeded = fresh.history, fresh.expected, fresh.seeded
		} else if !fresh.history {
			// A withdrawn history may revoke a comparison but can never demote
			// a live core. Do not recreate a baseline retrospectively.
			s.history = false
			if s.seeded {
				h.hasOpening = false
			}
		}
		if s.history {
			h.coverage++
		}
		h.seats[id] = s
	}
	if h.coverage < 3 {
		h.hasOpening = false
	}
	return true
}
