package livegame

import "strconv"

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
