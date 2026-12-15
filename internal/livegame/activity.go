package livegame

import "cmp"

// ActivityChange separates participation frequency from share of team kills.
// No direction implies a player's performance improved or deteriorated.
type ActivityChange struct {
	TakedownRate, DeathRate, TeamKillRate, ParticipationShare RateDirection
}

type RateDirection struct {
	Known bool
	Sign  int // -1, 0, +1
}

// Counts and elapsed game seconds come from bounded timeline windows.
// Compare fractions without rounding percentages or assuming equal durations.
func rateDirection(oldCount, oldBase, newCount, newBase int) RateDirection {
	if oldBase <= 0 || newBase <= 0 {
		return RateDirection{}
	}
	return RateDirection{true, cmp.Compare(int64(newCount)*int64(oldBase), int64(oldCount)*int64(newBase))}
}

// Activity compares only adjacent windows of the same anonymous summary.
// A missing teammate can hide the team denominator without hiding self.
func (s *Summary) Activity() ActivityChange {
	a, b := &s.Previous, &s.Recent
	da, db := a.End-a.Start, b.End-b.Start
	if !s.HasPrevious || a.End != b.Start || da <= 0 || db <= 0 {
		return ActivityChange{}
	}
	var out ActivityChange
	if a.Self.KDAKnown && b.Self.KDAKnown {
		out.TakedownRate = rateDirection(a.Self.Takedowns, da, b.Self.Takedowns, db)
		out.DeathRate = rateDirection(a.Self.Deaths, da, b.Self.Deaths, db)
	}
	x, okA := a.Allies.Kills.Value()
	y, okB := b.Allies.Kills.Value()
	if okA && okB {
		out.TeamKillRate = rateDirection(x, da, y, db)
		if out.TakedownRate.Known && a.Self.ParticipationKnown && b.Self.ParticipationKnown {
			out.ParticipationShare = rateDirection(a.Self.Takedowns, x, b.Self.Takedowns, y)
		}
	}
	return out
}
