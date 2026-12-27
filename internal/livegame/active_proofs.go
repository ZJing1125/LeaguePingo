package livegame

// Guard a bounded interval backing a visible judgment. Raw
// identities never enter the guard. A correction may withdraw, never promote.
type activeProofs struct {
	start, end         float64
	kills              map[int]killRecord
	pushes, objectives map[int]conversionEvent
}

func (c *contributionWindows) activeEvidence() bool {
	return c.rotation.visible != 0 || c.ledger.hasEvidence() || c.exposure.champion != 0 || c.objectives.paired != 0
}

func (c *contributionWindows) guardProofs(raw Raw, end float64) {
	// A continued candidate also depends on the oldest interval in
	// the prior pair. Keep that interval separately until the next seal.
	c.rotation.prior = activeProofs{}
	if c.rotation.window.Continuing != "" {
		old := c.guard
		old.end = c.previousStart
		old.objectives = nil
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
	if c.objectives.paired != 0 {
		g.objectives = g.capture(raw.objectives)
	}
	if c.rotation.visible != 0 || c.latest.objectivePushes != 0 {
		g.pushes = g.capture(raw.pushes)
	}
}

func (g *activeProofs) capture(events []conversionEvent) map[int]conversionEvent {
	out := make(map[int]conversionEvent)
	for _, e := range events {
		if e.at > g.start && e.at <= g.end {
			out[e.id] = e
		}
	}
	return out
}

// A changed final hitter invalidates both sides of the edit. Unrelated
// finishers remain valid. A missing or edited fight invalidates every route.
func (g *activeProofs) changedFinishers(events []conversionEvent) uint16 {
	if g.objectives == nil {
		return 0
	}
	var changed uint16
	seen := make(map[int]bool, len(g.objectives))
	for _, e := range events {
		if e.at <= g.start || e.at > g.end {
			continue
		}
		old := g.objectives[e.id]
		if old != e || seen[e.id] {
			changed |= old.participants | e.participants
		}
		seen[e.id] = true
	}
	for id, e := range g.objectives {
		if !seen[id] {
			changed |= e.participants
		}
	}
	return changed
}

func (c *contributionWindows) withdrawFinishers(mask uint16) {
	mask &= c.objectives.paired
	if mask == 0 {
		return
	}
	for i := range c.objectives.proofs {
		if mask&(1<<i) == 0 {
			continue
		}
		c.objectives.proofs[i] = conversionProof{}
		c.linked.resources.proofs[i] = conversionProof{}
		c.latest.objectiveFinishers[i] = objectiveFinisher{}
	}
	c.latest.objectivePushes &^= mask
	c.objectives.paired &^= mask
	if c.objectives.paired == 0 {
		c.guard.objectives = nil
	}
}

func (c *contributionWindows) checkProofs(raw Raw, review *liveReviewMemory) {
	c.progress.recheck(raw)
	var index evidenceIndex
	if c.ledger.hasEvidence() || review != nil && len(review.episodes) > 0 {
		index = indexEvidence(raw)
	}
	if review != nil {
		review.revalidate(index)
	}
	if c.ledger.revalidate(index) {
		c.refreshVisible()
		c.sealedVisible &= c.ledger.core
		c.rotation.window.Continuing = ""
		c.rotation.prior = activeProofs{}
	}
	if c.guard.kills == nil {
		return
	}
	killsOK, pushesOK := c.guard.matches(raw)
	if !killsOK {
		c.withdrawFinishers(c.objectives.paired)
		c.withdrawRotation()
		c.refreshVisible()
		c.exposure.champion = 0
		c.guard = activeProofs{}
		return
	}
	c.withdrawFinishers(c.guard.changedFinishers(raw.objectives))
	if !pushesOK {
		c.latest.objectivePushes = 0
		c.withdrawRotation()
		c.refreshVisible()
		c.guard.pushes = nil
	}
	if !c.activeEvidence() {
		c.guard = activeProofs{}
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
