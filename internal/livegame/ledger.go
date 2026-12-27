package livegame

import (
	"math"
	"slices"
)

const coreMissLimit = 3

type coreEvidence struct {
	fight    int
	target   conversionEvent
	fallback conversionEvent
	kills    []killRecord
	sealedAt int
}

// coreLedger accumulates independent verified conversion episodes per seat
// across 120s windows. Quiet farming windows never revoke a core; only
// coreMissLimit consecutive >=3-ally teamfights with zero kills/assists exit.
type coreLedger struct {
	wins           [10][]coreEvidence
	misses         [10]uint8
	missProofs     [10][coreMissLimit - 1][]killRecord
	core           uint16
	expected       uint16
	retiredOpening uint16
	seenFights     map[int]bool
	credited       map[int]uint16 // game-local event ID -> seats already credited, even after exit
}

func (l *coreLedger) seedExpected(live *roster, team optionalTeam, allied bool, h *handoff) {
	// The last verified pre-120s projection wins. A promoted or retired
	// expectation cannot be reseeded by another LCU poll.
	for i, v := range live {
		if (v.team == team) != allied {
			continue
		}
		bit := uint16(1 << i)
		if h != nil && h.hasOpening && h.seats[v.champion].expected && (l.core|l.retiredOpening)&bit == 0 {
			l.expected |= bit
		} else {
			l.expected &^= bit
			if l.core&bit == 0 && len(l.wins[i]) == 0 {
				l.clearMisses(i)
			}
		}
	}
}

func (l *coreLedger) hasEvidence() bool {
	if l.core != 0 || l.expected != 0 {
		return true
	}
	for i := range l.wins {
		if len(l.wins[i]) > 0 {
			return true
		}
	}
	return false
}

func (l *coreLedger) add(seat int, e coreEvidence) {
	if seat < 0 || seat >= 10 || e.fight < 0 || len(e.kills) == 0 {
		return
	}
	bit := uint16(1 << seat)
	if e.target.id < 0 || l.credited[e.target.id]&bit != 0 {
		return
	}
	if l.credited[e.fight]&bit != 0 {
		l.keepAlternate(seat, e)
		return
	}
	additional := 0
	if l.credited[e.target.id] == 0 {
		additional++
	}
	for _, k := range e.kills {
		if l.credited[k.id] == 0 {
			additional++
		}
	}
	if len(l.credited)+additional > sealedEventLimit {
		return
	}
	for _, k := range e.kills {
		if k.id < 0 || l.credited[k.id]&bit != 0 {
			return
		}
	}
	if l.credited == nil {
		l.credited = make(map[int]uint16)
	}
	l.credited[e.target.id] |= bit
	for _, k := range e.kills {
		l.credited[k.id] |= bit
	}
	l.wins[seat] = append(l.wins[seat], e)
	l.clearMisses(seat)
	if len(l.wins[seat]) >= 2 {
		l.core |= bit
		l.expected &^= bit
		l.retiredOpening |= bit
	}
}

func (l *coreLedger) clearMisses(seat int) {
	l.misses[seat] = 0
	l.missProofs[seat] = [coreMissLimit - 1][]killRecord{}
}

// The first kill can change when an older event is delivered late. Reusing
// any kill from a previously seen group cannot establish another absence.
func (l *coreLedger) newFight(group []killRecord) bool {
	if len(group) == 0 || len(l.seenFights)+len(group) > sealedEventLimit {
		return false
	}
	for _, e := range group {
		if e.id < 0 || l.seenFights[e.id] {
			return false
		}
	}
	if l.seenFights == nil {
		l.seenFights = make(map[int]bool)
	}
	for _, e := range group {
		l.seenFights[e.id] = true
	}
	return true
}

func (l *coreLedger) observeFight(group []killRecord, uncertainAssists uint16) {
	if !l.newFight(group) {
		return
	}
	var proof []killRecord
	part, sides := fightParticipation(group, uncertainAssists)
	for side := range 2 {
		if sides&(1<<side) == 0 {
			continue
		}
		for j := range 5 {
			seat := side*5 + j
			bit := uint16(1 << seat)
			// A missing assist cannot prove zero participation. Restart
			// this seat's streak without inventing a positive contribution.
			if (part|uncertainAssists)&bit != 0 {
				l.clearMisses(seat)
				continue
			}
			if len(l.wins[seat]) == 0 && (l.core|l.expected)&bit == 0 {
				continue
			}
			if l.misses[seat] < coreMissLimit-1 {
				if proof == nil {
					proof = slices.Clone(group)
				}
				l.missProofs[seat][l.misses[seat]] = proof
			}
			l.misses[seat]++
			if l.misses[seat] >= coreMissLimit {
				l.core &^= bit
				l.expected &^= bit
				l.retiredOpening |= bit
				l.wins[seat] = nil
				l.clearMisses(seat)
			}
		}
	}
}

func (l *coreLedger) revalidate(index evidenceIndex) bool {
	if index.fights == nil {
		return false
	}
	changed := false
	for seat := range l.wins {
		for _, group := range l.missProofs[seat] {
			if len(group) > 0 && !slices.Equal(index.fights[group[0].id].group, group) {
				l.clearMisses(seat)
				break
			}
		}
		if len(l.wins[seat]) == 0 {
			continue
		}
		kept := l.wins[seat][:0]
		for _, e := range l.wins[seat] {
			if updated, ok := index.reconcile(e); ok {
				if updated.target != e.target || updated.fallback != e.fallback {
					changed = true
				}
				kept = append(kept, updated)
			} else {
				changed = true
			}
		}
		if len(kept) == 0 {
			l.wins[seat] = nil
		} else {
			l.wins[seat] = kept
		}
		bit := uint16(1 << seat)
		if len(l.wins[seat]) < 2 && l.expected&bit == 0 {
			if l.core&bit != 0 {
				changed = true
			}
			l.core &^= bit
			if len(kept) == 0 {
				l.clearMisses(seat)
			}
		}
	}
	return changed
}

// Match the entire independent fight, including its boundaries. A late
// kill can join two previously separate groups without editing any old ID.
type evidenceIndex struct {
	fights  map[int]conversionFight
	targets map[int]conversionEvent
}

func indexEvidence(raw Raw) evidenceIndex {
	if raw.kills == nil && raw.pushes == nil && raw.objectives == nil {
		return evidenceIndex{}
	}
	index := evidenceIndex{fights: make(map[int]conversionFight), targets: make(map[int]conversionEvent)}
	for group, nextAt := range fights(raw.kills) {
		index.fights[group[0].id] = conversionFight{group: group, nextAt: nextAt}
	}
	for _, events := range [][]conversionEvent{raw.pushes, raw.objectives} {
		for _, e := range events {
			index.targets[e.id] = e
		}
	}
	return index
}

func (i evidenceIndex) matches(e coreEvidence) bool {
	t, ok := i.targets[e.target.id]
	f := i.fights[e.fight]
	return ok && t == e.target && (f.nextAt == 0 || t.at < f.nextAt) && slices.Equal(f.group, e.kills)
}

func (l *coreLedger) span(limit int) (int, int) {
	start, end := -1, 0
	for seat := range l.wins {
		if l.core&(1<<seat) == 0 || len(l.wins[seat]) < 2 {
			continue
		}
		for _, e := range l.wins[seat] {
			s := int(e.kills[0].at)
			t := int(math.Ceil(e.target.at))
			if e.advancedAfterEpic(seat) {
				t = max(t, int(math.Ceil(e.fallback.at)))
			}
			if start < 0 || s < start {
				start = s
			}
			if t > end {
				end = t
			}
		}
	}
	if start < 0 {
		return 0, 0
	}
	if limit > 0 && end > limit {
		end = limit
	}
	if start >= end {
		if end > 0 {
			start = end - 1
		} else {
			return 0, 0
		}
	}
	return start, end
}
