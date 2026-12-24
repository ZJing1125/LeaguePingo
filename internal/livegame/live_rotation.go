package livegame

import (
	"strconv"
	"strings"
)

// PushWindow describes the two sealed intervals behind the visible candidates.
// Continuing contains public champion IDs also present at the preceding seal.
type PushWindow struct {
	Start      int    `json:"start"`
	End        int    `json:"end"`
	Continuing string `json:"continuing,omitempty"`
}

// Keep live observations independent of mutable LCU history. Opening labels
// are joined only when projecting the current roster, including withdrawals.
type liveRotation struct {
	sides   [2]episodeTracker
	visible uint16
	changes pushChanges
	window  PushWindow
	prior   activeProofs
}

func (c *contributionWindows) withdrawRotation() {
	c.pressure = pressureState{}
	c.linked = linkedProofs{}
	c.rotation.visible = 0
	c.rotation.changes = pushChanges{}
	c.rotation.window = PushWindow{}
	c.rotation.prior = activeProofs{}
	// Retire both ends of the comparison, but never recycle a consumed fight.
	for _, lane := range c.rotation.sides {
		if lane.team != nil {
			for id := range lane.team.seats {
				lane.team.seats[id] = coreSeat{}
			}
		}
	}
}

// Called only on a sealed 420/440 interval. The raw pair check revalidates
// the preceding event stream; admission additionally requires independent
// groups on the same route and side in the handoff state machine.
func (c *contributionWindows) advanceRotation(p *Period) {
	paired := c.pressure.paired
	c.rotation.visible = 0
	c.rotation.changes = pushChanges{}
	c.rotation.window = PushWindow{}
	var continuing []string
	for side := range c.rotation.sides {
		lane := &c.rotation.sides[side]
		if lane.team == nil {
			lane.team = &handoff{pushOnly: true, allied: side == 0, generation: c.latest.Generation, seats: make(map[int]coreSeat, 5)}
			for _, v := range p.Seats {
				if v.Allied == lane.team.allied {
					lane.team.seats[v.ChampionID] = coreSeat{}
				}
			}
		}
		h := lane.team
		batch := make([]carryWindow, 0, 5)
		claims := make([]episodeClaim, 0, 5)
		var retained, current uint16
		for i, v := range p.Seats {
			if v.Allied != h.allied {
				continue
			}
			s := h.seats[v.ChampionID]
			if s.current {
				current |= 1 << i
			}
			if s.reasons[teamfight] {
				retained |= 1 << i
			}
			proof := c.pressure.proofs[i]
			w := carryWindow{mode: "rift", generation: c.latest.Generation, allied: v.Allied, champion: v.ChampionID, start: p.Start, end: p.End}
			if c.latest.recentKills.killsVerified() && c.latest.recentKills.uncertainAssists&(1<<i) == 0 && v.KDAKnown && v.Takedowns < 2 {
				w.proofs[teamfight].ruledOut = true
			} else if len(proof.kills) > 0 {
				if paired&(1<<i) == 0 {
					// An edited prior group cannot be the first half of a promotion.
					s.previous = carryWindow{}
					h.seats[v.ChampionID] = s
				}
				claims = append(claims, c.pushClaim(proof, v))
			}
			batch = append(batch, w)
		}
		if len(batch) != 5 || len(h.seats) != 5 || !lane.apply(c.latest, batch, claims) {
			c.withdrawRotation()
			return
		}
		for i, v := range p.Seats {
			if v.Allied != h.allied {
				continue
			}
			s := h.seats[v.ChampionID]
			bit := uint16(1 << i)
			if current&bit != 0 && !s.current && s.weak {
				c.rotation.changes.lost |= bit
			}
			if !s.current || !s.reasons[teamfight] || paired&bit == 0 {
				if retained&bit != 0 && s.current {
					c.rotation.changes.unconfirmed |= bit
				}
				continue
			}
			c.rotation.visible |= 1 << i
			if retained&(1<<i) != 0 {
				c.rotation.changes.continued |= bit
				continuing = append(continuing, strconv.Itoa(v.ChampionID))
			} else {
				c.rotation.changes.entered |= bit
			}
		}
	}
	if c.rotation.visible != 0 {
		c.rotation.window = PushWindow{Start: c.latest.Summary.Previous.Start, End: p.End, Continuing: strings.Join(continuing, ",")}
	}
}

// A fight belongs to all its participants, even if credited on different
// towers. Offset the first event ID because zero is legal in the live feed.
// Fractional event times were already checked against sampled endpoints.
func (c *contributionWindows) pushClaim(p conversionProof, v SeatChanges) episodeClaim {
	first, last := p.kills[0], p.kills[len(p.kills)-1]
	w := c.latest.Summary.Recent
	return episodeClaim{generation: c.latest.Generation, segment: c.latest.Segment, group: uint64(first.id) + 1,
		start: int(first.at), end: max(w.Start+1, int(last.at)), complete: true, allied: v.Allied, champion: v.ChampionID, path: teamfight}
}
