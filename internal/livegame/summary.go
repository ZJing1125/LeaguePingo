package livegame

import "leaguepingo/internal/core"

// Summary is a point-in-time, anonymous Go result. It is not a HUD payload.
// A caller must read again after a session change, failure or expiry.
type Summary struct {
	Mode             string
	Recent, Previous WindowSummary
	HasPrevious      bool
	SelfChange       RateChange
	SelfChangeKnown  bool
}

type WindowSummary struct {
	Start, End, Samples int
	Self                SeatChanges
	Allies, Opponents   TeamSummary
}

// TeamTotal exposes coverage even when a full total is unavailable.
type TeamTotal struct {
	Coverage int
	sum      int
}

func (t TeamTotal) Value() (int, bool) {
	if t.Coverage != 5 {
		return 0, false
	}
	return t.sum, true
}

func (t *TeamTotal) add(value int, known bool) {
	if known {
		t.Coverage++
		t.sum += value
	}
}

type TeamSummary struct {
	Kills, LevelsGained, EndLevels TeamTotal
	// Match by side and champion within this game only. No lane order implied.
	Gear [5]GearObservation
}

type GearObservation struct {
	ChampionID     int
	Known          bool
	Added, Removed [7]int32
}

// SummaryFor reads both sides, both windows and mode from the same generation.
// No new sampling, callbacks, or state retained between reads.
func (r *Runner) SummaryFor(current core.Snapshot, seconds int) (Summary, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	m, ok := r.measurementsLocked(current, seconds)
	if !ok {
		return Summary{}, false
	}
	return m.summary(r.history.mode), true
}

func (m *Measurements) summary(mode string) Summary {
	out := Summary{Mode: mode, HasPrevious: m.HasPrevious}
	var self int
	out.Recent, self = m.Recent.summary()
	if m.HasPrevious {
		out.Previous, _ = m.Previous.summary()
		out.SelfChange, out.SelfChangeKnown = m.Change(self)
	}
	return out
}

// projectRoster guarantees five seats per side and a unique self. The timeline
// discards both intervals if the roster or self association changes.
func (p *Period) summary() (WindowSummary, int) {
	out := WindowSummary{Start: p.Start, End: p.End, Samples: p.Samples}
	self := -1
	var allies, opponents int
	for i := range p.Seats {
		v := &p.Seats[i]
		if v.Self {
			self, out.Self = i, *v
		}
		if v.Allied {
			out.Allies.observe(allies, v)
			allies++
		} else {
			out.Opponents.observe(opponents, v)
			opponents++
		}
	}
	return out, self
}

func (t *TeamSummary) observe(index int, v *SeatChanges) {
	t.Kills.add(v.Kills, v.KillsKnown)
	t.LevelsGained.add(v.Levels, v.LevelsKnown)
	t.EndLevels.add(v.EndLevel, v.EndLevelKnown)
	t.Gear[index] = GearObservation{ChampionID: v.ChampionID, Known: v.EquipmentKnown, Added: v.Added, Removed: v.Removed}
}
