package livegame

import (
	"math/bits"
	"strconv"
)

// Confirm the fight against its own pre-fight roster and a completed
// observation. A statistics boundary cannot split the fight or change which
// unrelated assists enter the comparison. Never bridge a gap in the ring.
func (c *contributionWindows) advanceLive(h *timeline, raw Raw) {
	if len(raw.kills) < 2 {
		return
	}
	n := len(h.frames)
	end := h.frames[(h.next+n-2)%n]
	for group, nextAt := range fights(raw.kills) {
		j := len(group)
		last := group[j-1].at
		if j < 2 || last+quietSeconds > end.sampled || last+objectiveConversionSeconds+observationSlack < end.sampled {
			continue
		}
		// A complete baseline must precede the first kill, even at an
		// integer timestamp. All ten kill/death counters must reconcile.
		w, ok := h.endingAt(end.at-int(group[0].at)+1, 2)
		if !ok || w.start.sampled >= group[0].at {
			continue
		}
		p := w.measure()
		verified := checkedGroups(raw.kills, &p, w.start.sampled, end.sampled)
		if !verified.killsVerified() {
			continue
		}
		c.ledger.observeFight(group, verified.uncertainAssists)
		c.ledger.creditFight(raw, group, verified.uncertainAssists, end.sampled, nextAt)
	}
	c.refreshVisible()
}

// Allow the next continuous sample to confirm a target exactly at +60s.
// The target timestamp itself is still bounded by conversionFight.credit.
const observationSlack = 3

func (l *coreLedger) creditFight(raw Raw, group []killRecord, uncertain uint16, end, nextAt float64) {
	fight := conversionFight{group: group, nextAt: nextAt, eligible: eligibleSeats(group, uncertain)}
	if fight.eligible == 0 {
		return
	}
	var objectives, structures [10]conversionProof
	for _, event := range raw.objectives {
		if isCoreObjective(event.kind) {
			fight.credit([]conversionEvent{event}, end, objectiveConversionSeconds, &objectives)
		}
	}
	fight.credit(raw.pushes, end, quietSeconds, &structures)
	// Preserve the original building preference when both are already
	// confirmed. A later objective can support, never duplicate, this win.
	for _, proofs := range []*[10]conversionProof{&structures, &objectives} {
		for seat, p := range proofs {
			if len(p.kills) > 0 {
				l.add(seat, coreEvidence{fight: group[0].id, target: p.target, kills: p.kills, sealedAt: int(end)})
			}
		}
	}
}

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

// A time bucket can contain two unrelated picks. Require both the victims
// and the three involved teammates in one connected set before penalising
// an absence. A participant can link kills across sides by dying, too.
// Participation elsewhere in the bucket still protects against a false exit.
func fightParticipation(group []killRecord, uncertain uint16) (participants, sides uint16) {
	var components [10]struct{ players, victims uint16 }
	for _, e := range group {
		if e.executed || e.killer == 0 {
			continue
		}
		part := e.killer | (e.participants &^ uncertain)
		members, victims := part|e.victim, e.victim
		if members >= 1<<10 {
			return 0, 0
		}
		participants |= part
		for i := range components {
			c := &components[i]
			if c.players&members != 0 {
				members |= c.players
				victims |= c.victims
				c.players, c.victims = 0, 0
			}
		}
		c := &components[bits.TrailingZeros16(members)]
		c.players, c.victims = members, victims
	}
	for _, c := range components {
		if bits.OnesCount16(c.victims) < 2 {
			continue
		}
		for side := range 2 {
			if bits.OnesCount16(c.players&(31<<(side*5))) >= 3 {
				sides |= 1 << side
			}
		}
	}
	return participants, sides
}

// Fight impact is visible before a structural conversion. It is scoped to
// the measured window and never promotes a player to a confirmed finisher.
func recentImpact(events []killRecord, p *Period, start, end float64) string {
	if len(events) < 4 {
		return ""
	}
	g := checkedGroups(events, p, start, end)
	if !g.killsVerified() {
		return ""
	}
	var counts [10]int
	for group := range fights(events) {
		if len(group) < 2 || group[0].at <= start || group[len(group)-1].at > end {
			continue
		}
		eligible := eligibleSeats(group, g.uncertainAssists)
		for i := range counts {
			if eligible&(1<<i) != 0 {
				counts[i]++
			}
		}
	}
	var leaders, high [2]int
	for i, n := range counts {
		if n < 2 {
			continue
		}
		side := 1
		if p.Seats[i].Allied {
			side = 0
		}
		switch {
		case n > high[side]:
			leaders[side], high[side] = p.Seats[i].ChampionID, n
		case n == high[side]:
			leaders[side] = 0
		}
	}
	if leaders == [2]int{} {
		return ""
	}
	return strconv.Itoa(leaders[0]) + "," + strconv.Itoa(leaders[1])
}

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
