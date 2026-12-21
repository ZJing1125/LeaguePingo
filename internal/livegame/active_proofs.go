package livegame

// Guard a bounded interval backing a visible judgment. Raw
// identities never enter the guard. A correction may withdraw, never promote.
type activeProofs struct {
	start, end float64
	kills      map[int]killRecord
	pushes     map[int]conversionEvent
}

func (c *contributionWindows) activeEvidence() bool {
	return c.rotation.visible != 0 || c.exposure.champion != 0
}

func (c *contributionWindows) guardProofs(raw Raw, end float64) {
	// A continued candidate also depends on the oldest interval in
	// the prior pair. Keep that interval separately until the next seal.
	c.rotation.prior = activeProofs{}
	if c.rotation.window.Continuing != "" {
		old := c.guard
		old.end = c.previousStart
		for id, e := range old.kills {
			if e.at > old.end {
				delete(old.kills, id)
			}
		}
		for id, e := range old.pushes {
			if e.at > old.end {
				delete(old.pushes, id)
			}
		}
		c.rotation.prior = old
	}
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
	if c.rotation.visible == 0 {
		return
	}
	g.pushes = make(map[int]conversionEvent)
	for _, e := range raw.pushes {
		if e.at > g.start && e.at <= g.end {
			g.pushes[e.id] = e
		}
	}
}

func (c *contributionWindows) checkProofs(raw Raw) {
	if c.guard.kills == nil {
		return
	}
	killsOK, pushesOK := c.guard.matches(raw)
	if !killsOK {
		c.withdrawRotation()
		c.exposure.champion = 0
		c.guard = activeProofs{}
		return
	}
	if !pushesOK {
		c.withdrawRotation()
		c.guard.pushes = nil
		if !c.activeEvidence() {
			c.guard = activeProofs{}
		}
		return
	}
	if c.rotation.window.Continuing != "" {
		if k, p := c.rotation.prior.matches(raw); !k || !p {
			c.rotation.window.Continuing = ""
			c.rotation.prior = activeProofs{}
		}
	}
}

func (g *activeProofs) matches(raw Raw) (killsOK, pushesOK bool) {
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
		return false, false
	}
	if g.pushes == nil {
		return true, true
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
	return true, pushes == len(g.pushes)
}
