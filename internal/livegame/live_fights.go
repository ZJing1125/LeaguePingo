package livegame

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
