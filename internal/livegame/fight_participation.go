package livegame

import "math/bits"

// A time bucket can contain two unrelated picks. Require both the victims
// and the three involved teammates in one connected set before penalising
// an absence. A participant can link kills across sides by dying, too.
// Participation elsewhere in the bucket still protects against a false exit.
func fightParticipation(group []killRecord, uncertain uint16) (participants, sides uint16) {
	var components [10]struct{ players, victims uint16 }
	for _, e := range group {
		if e.executed || e.killer == 0 {
			continue
		}
		part := e.killer | (e.participants &^ uncertain)
		members, victims := part|e.victim, e.victim
		if members >= 1<<10 {
			return 0, 0
		}
		participants |= part
		for i := range components {
			c := &components[i]
			if c.players&members != 0 {
				members |= c.players
				victims |= c.victims
				c.players, c.victims = 0, 0
			}
		}
		c := &components[bits.TrailingZeros16(members)]
		c.players, c.victims = members, victims
	}
	for _, c := range components {
		if bits.OnesCount16(c.victims) < 2 {
			continue
		}
		for side := range 2 {
			if bits.OnesCount16(c.players&(31<<(side*5))) >= 3 {
				sides |= 1 << side
			}
		}
	}
	return participants, sides
}
