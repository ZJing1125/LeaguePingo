package livegame

import "math/bits"

// A repeated direct killer is an observed personal exposure, never a core
// rating. Require independent deaths in adjacent verified windows and
// recheck the earlier event against the same corrected feed.
type exposure struct {
	previous             [10]killRecord
	champion, start, end int
}

func (c *contributionWindows) observeExposure(events []killRecord, p Period, start, end float64) {
	old := c.exposure.previous
	// A personal-risk observation cannot consume a kill for team conversion.
	for _, e := range old {
		if e.killer != 0 && len(c.exposureIDs) < sealedEventLimit {
			if c.exposureIDs == nil {
				c.exposureIDs = make(map[int]struct{})
			}
			c.exposureIDs[e.id] = struct{}{}
		}
	}
	c.exposure = exposure{}
	if !c.latest.recentKills.killsVerified() {
		return
	}
	var self uint16
	for i, s := range p.Seats {
		if s.Self {
			self = 1 << i
		}
	}
	if self == 0 {
		return
	}
	var confirmed [10]bool
	for _, e := range events {
		if e.victim != self || bits.OnesCount16(e.killer) != 1 {
			continue
		}
		i := bits.TrailingZeros16(e.killer)
		if i >= len(p.Seats) || p.Seats[i].Allied {
			continue
		}
		if e.at > c.previousStart && e.at <= start && e == old[i] {
			confirmed[i] = true
		}
		if _, reused := c.exposureIDs[e.id]; reused || len(c.exposureIDs) >= sealedEventLimit {
			continue
		}
		if e.at > start && e.at <= end && e.at > c.exposure.previous[i].at {
			c.exposure.previous[i] = e
		}
	}
	if !c.latest.previousKills.killsVerified() {
		return
	}
	for i, e := range c.exposure.previous {
		if !confirmed[i] || e.killer == 0 || e.id == old[i].id || !separateEncounters(events, old[i].at, e.at) {
			continue
		}
		if c.exposure.champion != 0 {
			c.exposure.champion = 0
			return
		}
		c.exposure.champion = p.Seats[i].ChampionID
	}
	if c.exposure.champion != 0 {
		c.exposure.start, c.exposure.end = c.previous.Start, p.End
	}
}

func (c *contributionWindows) exposureAt(second int) (int, int, int) {
	x := c.exposure
	if x.champion <= 0 || second <= x.end || second-x.end > previewSeconds {
		return 0, 0, 0
	}
	return x.champion, x.start, x.end
}

// Require at least one quiet gap in the complete kill feed, even when
// other players bridged the two deaths across the window boundary.
func separateEncounters(events []killRecord, from, to float64) bool {
	for from < to {
		next := from
		for _, e := range events {
			if e.at > next && e.at <= from+quietSeconds && e.at <= to {
				next = e.at
			}
		}
		if next == from {
			return true
		}
		from = next
	}
	return false
}
