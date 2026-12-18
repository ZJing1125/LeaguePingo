package livegame

// Retain only the two sealed intervals backing a visible candidate. Raw
// identities never enter the guard. A correction may withdraw, never promote.
type activeProofs struct {
	start, end float64
	kills      map[int]killRecord
	pushes     map[int]pushEvent
}

func (c *contributionWindows) activeEvidence() bool {
	return c.pressure.candidates != 0 || c.exposure.champion != 0
}

func (c *contributionWindows) guardProofs(raw Raw, end float64) {
	c.guard = activeProofs{}
	if !c.activeEvidence() {
		return
	}
	g := &c.guard
	g.start, g.end = c.previousStart, end
	g.kills = make(map[int]killRecord)
	for _, e := range raw.kills {
		if e.at > g.start && e.at <= g.end {
			g.kills[e.id] = e
		}
	}
	if c.pressure.candidates == 0 {
		return
	}
	g.pushes = make(map[int]pushEvent)
	for _, e := range raw.pushes {
		if e.at > g.start && e.at <= g.end {
			g.pushes[e.id] = e
		}
	}
}

func (c *contributionWindows) checkProofs(raw Raw) {
	g := &c.guard
	if g.kills == nil {
		return
	}
	seen := make(map[int]bool, len(g.kills)+len(g.pushes))
	kills, pushes := 0, 0
	for _, e := range raw.kills {
		if e.at <= g.start || e.at > g.end {
			continue
		}
		if seen[e.id] || g.kills[e.id] != e {
			kills = -1
			break
		}
		seen[e.id] = true
		kills++
	}
	if kills != len(g.kills) {
		c.pressure.candidates = 0
		c.exposure.champion = 0
		c.guard = activeProofs{}
		return
	}
	if g.pushes == nil {
		return
	}
	for _, e := range raw.pushes {
		if e.at <= g.start || e.at > g.end {
			continue
		}
		if seen[e.id] || g.pushes[e.id] != e {
			pushes = -1
			break
		}
		seen[e.id] = true
		pushes++
	}
	if pushes != len(g.pushes) {
		c.pressure.candidates = 0
		g.pushes = nil
		if !c.activeEvidence() {
			c.guard = activeProofs{}
		}
	}
}
