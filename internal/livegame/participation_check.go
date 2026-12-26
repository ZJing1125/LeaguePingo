package livegame

func (w *WindowSummary) sampleBounds() (float64, float64) {
	if w.sampleEnd > w.sampleStart {
		return w.sampleStart, w.sampleEnd
	}
	return float64(w.Start), float64(w.End)
}

// Keep measured counts independent of event attribution. A scoreboard catch-up
// is not evidence of a new assist. Check the exact (start, end] sample times,
// including fractional seconds at either edge of the rolling comparison.
func assistConflicts(w *WindowSummary, raw Raw) (team, self bool) {
	if raw.roster == nil || raw.kills == nil || w.Samples < 2 {
		return false, false
	}
	start, end := w.sampleBounds()
	var assists [10]int
	for _, e := range raw.kills {
		if e.at <= start || e.at > end || e.executed {
			continue
		}
		if e.killer == 0 {
			return true, true
		}
		for i := range assists {
			if e.participants&^e.killer&(1<<i) != 0 {
				assists[i]++
			}
		}
	}
	var ours optionalTeam
	for _, s := range raw.roster {
		if s.self {
			ours = s.team
		}
	}
	for i, s := range raw.roster {
		side := &w.Opponents
		if s.team == ours {
			side = &w.Allies
		}
		m := side.members[i%5]
		if m.known && m.takedowns-m.kills != assists[i] {
			team = true
			if s.self {
				self = true
			}
		}
	}
	return team, self
}
