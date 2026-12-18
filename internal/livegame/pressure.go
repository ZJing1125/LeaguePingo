package livegame

import (
	"cmp"
	"encoding/json"
	"math/bits"
	"slices"
)

// Candidate evidence only. A structure must have an explicitly resolved
// champion credited by the feed. Never attribute minion kills to nearby players.
type pushEvent struct {
	inhibitor    bool
	id           int
	at           float64
	participants uint16
}

func projectPushes(events []wireEvent, aliases map[string]uint16) []pushEvent {
	var out []pushEvent
	for _, e := range events {
		if e.Name != "TurretKilled" && e.Name != "InhibKilled" {
			continue
		}
		var actor string
		var assists []string
		if e.ID == nil || e.Time <= 0 || json.Unmarshal(e.Killer, &actor) != nil ||
			len(e.Assists) > 4096 || json.Unmarshal(e.Assists, &assists) != nil || assists == nil || len(assists) > 4 {
			continue
		}
		mask := aliases[actor]
		if bits.OnesCount16(mask) != 1 {
			continue
		}
		for _, name := range assists {
			a := aliases[name]
			if bits.OnesCount16(a) != 1 || mask&a != 0 || (mask < 32) != (a < 32) {
				mask = 0
				break
			}
			mask |= a
		}
		if mask != 0 {
			out = append(out, pushEvent{id: *e.ID, at: e.Time, participants: mask, inhibitor: e.Name == "InhibKilled"})
		}
	}
	slices.SortFunc(out, func(a, b pushEvent) int { return cmp.Or(cmp.Compare(a.at, b.at), cmp.Compare(a.id, b.id)) })
	return out
}

// A quiet gap is a conservative separation heuristic, never a verified
// combat flag. Merge chains across both windows before assigning any credit.
const quietSeconds = 30

type pushProof struct {
	structure pushEvent
	kills     []killRecord
}

type pressureState struct {
	proofs [10]pushProof
	paired uint16 // provisional only, subject to episode deduplication
}

func (c *contributionWindows) updatePressure(raw Raw, start, end float64) {
	old := c.pressure
	c.pressure = pressureState{}
	if !c.latest.recentKills.known || len(raw.pushes) == 0 {
		return
	}
	kills := slices.Clone(raw.kills)
	slices.SortFunc(kills, func(a, b killRecord) int { return cmp.Or(cmp.Compare(a.at, b.at), cmp.Compare(a.id, b.id)) })
	var prior [10]pushProof
	for len(kills) > 0 {
		n := 1
		for n < len(kills) && kills[n].at-kills[n-1].at <= quietSeconds {
			n++
		}
		group := kills[:n]
		kills = kills[n:]
		first, last := group[0], group[n-1]
		if n < 2 || last.at+quietSeconds > end {
			continue
		}
		dst := &c.pressure.proofs
		limit := end
		if first.at <= start {
			if !c.latest.previousKills.known || first.at <= c.previousStart || last.at+quietSeconds > start {
				continue
			}
			dst = &prior
			limit = start
		}
		creditPush(group, raw.pushes, limit, dst)
	}
	for i, p := range c.pressure.proofs {
		prev := prior[i]
		// Identical KDA totals do not guarantee identical participants or timing.
		if len(p.kills) == 0 || len(prev.kills) == 0 || prev.structure.id == p.structure.id || prev.kills[len(prev.kills)-1].id == p.kills[0].id {
			continue
		}
		if prev.structure == old.proofs[i].structure && slices.Equal(prev.kills, old.proofs[i].kills) {
			c.pressure.paired |= 1 << i
		}
	}
}

// Two distinct victims, three contributing teammates and personal involvement
// in at least two takedowns followed by a credited structure. The same group
// contributes at most one proof per seat, even if several towers fall.
func creditPush(group []killRecord, pushes []pushEvent, end float64, dst *[10]pushProof) {
	last := group[len(group)-1]
	// Time proximity alone cannot tie an unrelated solo kill to a duo.
	// Merge overlapping teammate sets, including a later connecting assist.
	var components [10]struct{ players, victims uint16 }
	var once, twice uint16
	for _, e := range group {
		if e.killer == 0 || e.killer&e.participants == 0 || e.participants >= 1<<10 {
			return
		}
		players, victims := e.participants, e.victim
		twice |= once & players
		once |= players
		for i := range components {
			part := &components[i]
			if part.players&players != 0 {
				players |= part.players
				victims |= part.victims
				part.players, part.victims = 0, 0
			}
		}
		part := &components[bits.TrailingZeros16(players)]
		part.players, part.victims = players, victims
	}
	var eligible uint16
	for _, part := range components {
		if bits.OnesCount16(part.players) >= 3 && bits.OnesCount16(part.victims) >= 2 {
			eligible |= part.players & twice
		}
	}
	if eligible == 0 {
		return
	}
	var evidence []killRecord
	for _, p := range pushes {
		if p.at <= last.at || p.at > min(end, last.at+quietSeconds) {
			continue
		}
		for i := range dst {
			if eligible&p.participants&(1<<i) != 0 {
				if evidence == nil {
					// Share one bounded, anonymous copy without retaining the entire feed.
					evidence = slices.Clone(group)
				}
				dst[i] = pushProof{structure: p, kills: evidence}
			}
		}
	}
}
