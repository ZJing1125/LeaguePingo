package livegame

import "time"

// AssistDrift counts observed seat-level discrepancies, not network latency
// or recovered assists. No identities or raw events leave the replay.
type AssistDrift struct {
	Started, Rejoined, Crossed, Interrupted int
	Over30, Over60                          int
	MinSeconds, MaxSeconds                  float64
}

type assistGap struct {
	active, crossed bool
	start           float64
}

// AssistAudit is a replay-only check independent of the sealed KDA windows.
type AssistAudit struct {
	Stats    AssistDrift
	gaps     [10]assistGap
	prev     moment
	last     time.Time
	kills    map[int]killRecord
	balanced uint16
}

func (a *AssistAudit) Interrupt() {
	for _, g := range a.gaps {
		if g.active {
			a.Stats.Interrupted++
		}
	}
	*a = AssistAudit{Stats: a.Stats}
}

// Compare cumulative assists only from a known equal baseline. Retiming,
// rewriting or deleting any kill breaks continuity even if totals still match.
func (a *AssistAudit) Observe(s AuditSample, clock float64, now time.Time, sealed bool) {
	if !s.validFeed || s.seats == nil {
		a.Interrupt()
		return
	}
	if a.kills != nil && (clock < a.prev.sampled || int(clock)-a.prev.at >= 4 ||
		now.Before(a.last) || now.Sub(a.last) >= observationLifetime || !continuous(&a.prev.seats, s.seats)) {
		a.Interrupt()
	}
	current := make(map[int]killRecord, len(s.kills))
	var totals [10]int
	for _, e := range s.kills {
		if e.at > clock || e.killer == 0 && !e.executed {
			a.Interrupt()
			return
		}
		current[e.id] = e
		for i := range totals {
			if e.participants&^e.killer&(1<<i) != 0 {
				totals[i]++
			}
		}
	}
	for id, old := range a.kills {
		if current[id] != old {
			a.Interrupt()
			break
		}
	}
	var balanced uint16
	for i, seat := range s.seats {
		if !seat.complete() {
			a.Interrupt()
			return
		}
		if int(seat.scores.Assists)-1 == totals[i] {
			balanced |= 1 << i
		}
	}
	for i, seat := range s.seats {
		g := &a.gaps[i]
		if g.active && sealed {
			g.crossed = true
		}
		if balanced&(1<<i) != 0 && g.active {
			a.Stats.rejoin(clock-g.start, g.crossed)
			*g = assistGap{}
		} else if a.balanced&(1<<i) != 0 && int(seat.scores.Assists)-1 < totals[i] {
			a.Stats.Started++
			*g = assistGap{active: true, start: clock}
		} else if g.active && int(seat.scores.Assists)-1 > totals[i] {
			a.Stats.Interrupted++
			*g = assistGap{}
		}
	}
	a.prev = moment{at: int(clock), sampled: clock, seats: *s.seats}
	a.kills, a.last, a.balanced = current, now, balanced
}

func (s *AssistDrift) rejoin(seconds float64, crossed bool) {
	if s.Rejoined == 0 || seconds < s.MinSeconds {
		s.MinSeconds = seconds
	}
	s.MaxSeconds = max(s.MaxSeconds, seconds)
	s.Rejoined++
	if crossed {
		s.Crossed++
	}
	if seconds > 30 {
		s.Over30++
	}
	if seconds > 60 {
		s.Over60++
	}
}
