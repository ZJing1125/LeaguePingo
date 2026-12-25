package livegame

import (
	"math"
	"math/bits"
)

const coreMissLimit = 3

type coreEvidence struct {
	fight    int
	target   conversionEvent
	kills    []killRecord
	sealedAt int
}

// coreLedger accumulates independent verified conversion episodes per seat
// across 120s windows. Quiet farming windows never revoke a core; only
// coreMissLimit consecutive >=3-ally teamfights with zero kills/assists exit.
type coreLedger struct {
	wins           [10][]coreEvidence
	misses         [10]uint8
	core           uint16
	expected       uint16
	expectedSeeded [2]bool
	seenFights     map[int]bool
}

func (l *coreLedger) seedExpected(live *roster, team optionalTeam, allied bool, h *handoff) {
	side := 0
	if !allied {
		side = 1
	}
	if l.expectedSeeded[side] || h == nil || !h.hasOpening {
		return
	}
	l.expectedSeeded[side] = true
	for i, v := range live {
		if (v.team == team) != allied {
			continue
		}
		if h.seats[v.champion].expected && l.core&(1<<i) == 0 {
			l.expected |= 1 << i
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
	for _, old := range l.wins[seat] {
		if old.fight == e.fight || old.target.id == e.target.id {
			return
		}
	}
	l.wins[seat] = append(l.wins[seat], e)
	l.misses[seat] = 0
	if len(l.wins[seat]) >= 2 {
		l.core |= 1 << seat
		l.expected &^= 1 << seat
	}
}

func (l *coreLedger) observeFight(group []killRecord, uncertainAssists uint16) {
	if len(group) == 0 {
		return
	}
	fightID := group[0].id
	if l.seenFights[fightID] || len(l.seenFights) >= sealedEventLimit {
		return
	}
	if l.seenFights == nil {
		l.seenFights = make(map[int]bool)
	}
	l.seenFights[fightID] = true
	var part, victims uint16
	for _, e := range group {
		victims |= e.victim
		if e.executed || e.killer == 0 {
			continue
		}
		part |= e.participants
	}
	if bits.OnesCount16(victims) < 2 {
		return
	}
	involved := part | victims
	for side := range 2 {
		if bits.OnesCount16(involved&(31<<(side*5))) < 3 {
			continue
		}
		for j := range 5 {
			seat := side*5 + j
			bit := uint16(1 << seat)
			if part&bit != 0 {
				l.misses[seat] = 0
				continue
			}
			if uncertainAssists&bit != 0 {
				continue
			}
			if len(l.wins[seat]) == 0 && (l.core|l.expected)&bit == 0 {
				continue
			}
			l.misses[seat]++
			if l.misses[seat] >= coreMissLimit {
				l.core &^= bit
				l.expected &^= bit
				l.wins[seat] = nil
				l.misses[seat] = 0
			}
		}
	}
}

func (l *coreLedger) revalidate(raw Raw) bool {
	if !l.hasEvidence() || raw.kills == nil && raw.pushes == nil && raw.objectives == nil {
		return false
	}
	kills := make(map[int]killRecord, len(raw.kills))
	for _, k := range raw.kills {
		kills[k.id] = k
	}
	targets := make(map[int]conversionEvent, len(raw.pushes)+len(raw.objectives))
	for _, p := range raw.pushes {
		targets[p.id] = p
	}
	for _, o := range raw.objectives {
		targets[o.id] = o
	}
	changed := false
	for seat := range l.wins {
		if len(l.wins[seat]) == 0 {
			continue
		}
		kept := l.wins[seat][:0]
		for _, e := range l.wins[seat] {
			if evidenceMatches(e, kills, targets) {
				kept = append(kept, e)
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
		}
	}
	return changed
}

func evidenceMatches(e coreEvidence, kills map[int]killRecord, targets map[int]conversionEvent) bool {
	if t, ok := targets[e.target.id]; !ok || t != e.target {
		return false
	}
	for _, k := range e.kills {
		if cur, ok := kills[k.id]; !ok || cur != k {
			return false
		}
	}
	return true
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
