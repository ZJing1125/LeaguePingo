package livegame

import "slices"

// Keep at most one independent second kind of target per seat and fight.
// Only creditFight has established the time limits and participation. Never
// search the current feed for replacements when processing a withdrawal.
func (l *coreLedger) keepAlternate(seat int, e coreEvidence) {
	bit := uint16(1 << seat)
	if len(l.credited) >= sealedEventLimit || e.target.participants&bit == 0 {
		return
	}
	for i := len(l.wins[seat]) - 1; i >= 0; i-- {
		win := &l.wins[seat][i]
		if win.fight != e.fight {
			continue
		}
		if win.fallback.kind != "" || !slices.Equal(win.kills, e.kills) {
			return
		}
		first, second := win.target.kind, e.target.kind
		if mapCategory(first) == "structure" && isCoreObjective(second) ||
			isCoreObjective(first) && mapCategory(second) == "structure" {
			win.fallback = e.target
			l.credited[e.target.id] |= bit
		}
		return
	}
}

// Corrections can only remove evidence. Even an unchanged second target
// cannot survive a revised fight or a newly discovered intervening fight.
func (i evidenceIndex) reconcile(e coreEvidence) (coreEvidence, bool) {
	primary := i.matches(e)
	if e.fallback.kind == "" {
		return e, primary
	}
	other := e
	other.target, other.fallback = e.fallback, conversionEvent{}
	if !i.matches(other) {
		e.fallback = conversionEvent{}
		return e, primary
	}
	if !primary {
		return other, true
	}
	return e, true
}
