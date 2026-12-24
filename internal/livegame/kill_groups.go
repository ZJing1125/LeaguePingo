package livegame

// Retain only a histogram per side, never an event stream or player names.
// killsKnown holds when all ten seats match kills and deaths; uncertainAssists
// marks only the specific seats whose assist counter drifted.
type killGroups struct {
	known            bool
	killsKnown       bool
	uncertainAssists uint16
	assistDelta      [10]int // scoreboard assists minus event assists per seat
	sides            [2][32]uint16
}

func (g killGroups) killsVerified() bool { return g.known || g.killsKnown }

// resolvedUncertainAssists unmasks a seat only when both adjacent windows have
// verified kills/deaths and a negative assist lag in prev (event seen before
// scoreboard update) cancels exactly with a positive delta in cur.
func resolvedUncertainAssists(prev, cur killGroups) uint16 {
	if !prev.killsVerified() || !cur.killsVerified() {
		return cur.uncertainAssists
	}
	var out uint16
	for i := range 10 {
		bit := uint16(1 << i)
		if cur.uncertainAssists&bit == 0 {
			continue
		}
		if prev.assistDelta[i] < 0 && prev.assistDelta[i]+cur.assistDelta[i] == 0 {
			continue
		}
		out |= bit
	}
	return out
}

func mergedUncertainAssists(prev, cur killGroups) uint16 {
	if !prev.killsVerified() || !cur.killsVerified() {
		return prev.uncertainAssists | cur.uncertainAssists
	}
	var out uint16
	for i := range 10 {
		bit := uint16(1 << i)
		if (prev.uncertainAssists|cur.uncertainAssists)&bit == 0 {
			continue
		}
		if prev.assistDelta[i] < 0 && prev.assistDelta[i]+cur.assistDelta[i] == 0 {
			continue
		}
		out |= bit
	}
	return out
}

func checkedGroups(events []killRecord, p *Period, start, end float64) killGroups {
	if len(events) == 0 || start >= end {
		return killGroups{}
	}
	var out killGroups
	var k, d, a [10]int
	for _, e := range events {
		if e.at <= start || e.at > end {
			continue
		}
		if e.executed {
			if e.victim == 0 {
				return killGroups{}
			}
			for i := range p.Seats {
				if e.victim == uint16(1<<i) {
					d[i]++
				}
			}
			continue
		}
		if e.killer == 0 {
			return killGroups{}
		}
		side := 0
		if e.killer >= 32 {
			side = 1
		}
		out.sides[side][e.participants>>(5*side)]++
		for i := range p.Seats {
			bit := uint16(1 << i)
			switch {
			case e.killer == bit:
				k[i]++
			case e.victim == bit:
				d[i]++
			case e.participants&bit != 0:
				a[i]++
			}
		}
	}
	for i, s := range p.Seats {
		if !s.KDAKnown || s.Kills != k[i] || s.Deaths != d[i] {
			return killGroups{}
		}
		if s.Assists != a[i] {
			out.uncertainAssists |= 1 << i
			out.assistDelta[i] = s.Assists - a[i]
		}
	}
	if p.Seats[5].Allied {
		out.sides[0], out.sides[1] = out.sides[1], out.sides[0]
	}
	out.killsKnown = true
	out.known = out.uncertainAssists == 0
	return out
}

// GroupCoverage narrows the existing bounds only when all ten anonymous
// counters agree. Multiple selected participants in one kill count once.
// Event agreement is not evidence of separate fights or carry potential.
func (c *ClosedContribution) GroupCoverage(previous, allied bool, champions ...int) (KillCoverage, bool) {
	w, g := &c.Summary.Recent, &c.recentKills
	if previous {
		if !c.Summary.HasPrevious {
			return KillCoverage{}, false
		}
		w, g = &c.Summary.Previous, &c.previousKills
	}
	t, hist := &w.Allies, &g.sides[0]
	if !allied {
		t, hist = &w.Opponents, &g.sides[1]
	}
	bounds := t.Coverage(champions...)
	if !bounds.Known || !g.known {
		return bounds, false
	}
	mask := 0
	for _, champion := range champions {
		mask |= 1 << t.index(champion)
	}
	n := 0
	for group, count := range hist {
		if group&mask != 0 {
			n += int(count)
		}
	}
	if n < bounds.Min || n > bounds.Max {
		return bounds, false
	}
	bounds.Min, bounds.Max = n, n
	return bounds, true
}
