package livegame

import "slices"

// Offline only. A later matching total does not locate the assist in time.
// Do not change the sealed interval, its usable count or live judgments.
type CounterAudit struct {
	AssistOnly, OffsetPairs               int
	PushProofs, ResourceProofs, PushPairs int
}

type pendingAssist struct {
	segment    uint64
	start, end float64
	kills      []killRecord
	delta      [10]int
}

func intervalKills(events []killRecord, start, end float64) []killRecord {
	var out []killRecord
	for _, e := range events {
		if e.at > start && e.at <= end {
			out = append(out, e)
		}
	}
	return out
}

// Compare all ten seats independently. Equal team totals can hide a
// reassignment, so only accept exact opposite deltas for each seat.
func assistDelta(p Period, events []killRecord) ([10]int, bool) {
	var delta [10]int
	for i, s := range p.Seats {
		k, d, a := s.Kills, s.Deaths, s.Assists
		for _, e := range events {
			bit := uint16(1 << i)
			switch {
			case e.killer == bit:
				k--
			case e.victim == bit:
				d--
			case e.participants&bit != 0:
				a--
			}
		}
		if !s.KDAKnown || k != 0 || d != 0 {
			return [10]int{}, false
		}
		delta[i] = a
	}
	return delta, delta != [10]int{}
}

func (a *ParticipationAudit) inspectCounters(result AuditResult, events []killRecord, end float64) {
	prev := a.pending
	a.pending = pendingAssist{}
	c := &a.windows
	for i, p := range c.pressure.proofs {
		if len(p.kills) > 0 {
			a.counters.PushProofs++
		}
		if len(c.objectives.proofs[i].kills) > 0 {
			a.counters.ResourceProofs++
		}
		if c.pressure.paired&(1<<i) != 0 {
			a.counters.PushPairs++
		}
	}
	if result.Outcome != "mismatch" {
		return
	}
	start := c.previousStart
	kills := intervalKills(events, start, end)
	delta, ok := assistDelta(c.previous, kills)
	if !ok {
		return
	}
	a.counters.AssistOnly++
	if prev.segment == c.segment && prev.end == start && slices.Equal(prev.kills, intervalKills(events, prev.start, start)) {
		opposite := true
		for i, v := range delta {
			if prev.delta[i]+v != 0 {
				opposite = false
				break
			}
		}
		if opposite {
			a.counters.OffsetPairs++
			return
		}
	}
	a.pending = pendingAssist{segment: c.segment, start: start, end: end, kills: kills, delta: delta}
}

func (a *ParticipationAudit) Counters() CounterAudit { return a.counters }
