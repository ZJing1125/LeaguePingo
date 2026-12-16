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
	if !s.HasPrevious {
		return ActivityChange{}
	}
	return compareActivity(a, b, &a.Allies, &b.Allies, participation(&a.Self), participation(&b.Self))
}

func participation(v *SeatChanges) member {
	return member{kills: v.Kills, takedowns: v.Takedowns, deaths: v.Deaths, known: v.KDAKnown, shareKnown: v.ParticipationKnown}
}

func compareActivity(a, b *WindowSummary, left, right *TeamSummary, prev, cur member) ActivityChange {
	da, db := a.End-a.Start, b.End-b.Start
	if a.End != b.Start || da <= 0 || db <= 0 {
		return ActivityChange{}
	}
	var out ActivityChange
	if prev.known && cur.known {
		out.TakedownRate = rateDirection(prev.takedowns, da, cur.takedowns, db)
		out.DeathRate = rateDirection(prev.deaths, da, cur.deaths, db)
	}
	x, okA := left.Kills.Value()
	y, okB := right.Kills.Value()
	if okA && okB {
		out.TeamKillRate = rateDirection(x, da, y, db)
		if out.TakedownRate.Known && prev.shareKnown && cur.shareKnown {
			out.ParticipationShare = rateDirection(prev.takedowns, x, cur.takedowns, y)
		}
	}
	return out
}
