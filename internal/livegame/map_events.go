package livegame

import (
	"encoding/json"
	"math/bits"
)

// Ranked polls do not need victim or assist lists to resolve map events.
func (r *Raw) decodeRanked(data []byte) error {
	var wire struct {
		wireFrame
		Events struct {
			Events []wireMapEvent `json:"Events"`
		} `json:"events"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	r.join(&wire.wireFrame)
	events := wire.Events.Events
	aliases := r.mapAliases(wire.Players, len(events))
	for _, e := range events {
		r.projectMapEvent(e, aliases)
	}
	return nil
}

func (r *Raw) mapAliases(players []wirePlayer, n int) map[string]uint16 {
	if n > 0 {
		r.Events.Events = make([]Event, 0, n)
	}
	if n == 0 || n > 2048 || r.roster == nil {
		return nil
	}
	return seatAliases(players, r.roster)
}

func mapCategory(name string) string {
	switch name {
	case "DragonKill", "BaronKill", "HeraldKill", "HordeKill", "VoidGrubKill":
		return "resource"
	case "TurretKilled", "InhibKilled":
		return "structure"
	}
	return ""
}

// Preserve the neutral timer projection. A single explicitly identified
// last hitter establishes a side, never an individual contribution score.
func (r *Raw) projectMapEvent(e wireMapEvent, aliases map[string]uint16) {
	id := -1
	if e.ID != nil {
		id = *e.ID
	}
	r.Events.Events = append(r.Events.Events, Event{ID: id, Name: e.Name, Time: e.Time})
	if aliases == nil || id < 0 || mapCategory(e.Name) == "" {
		return
	}
	if side := lastHitSide(e.Killer, aliases, r.roster); side != "" {
		if r.mapSides == nil {
			r.mapSides = make(map[int]string)
		}
		r.mapSides[id] = side
	}
}

// The probe counts exactly the associations eligible for the live projection.
func lastHitSide(killer json.RawMessage, aliases map[string]uint16, seats *roster) string {
	var actor string
	if len(killer) > 512 || json.Unmarshal(killer, &actor) != nil {
		return ""
	}
	mask := aliases[actor]
	if bits.OnesCount16(mask) != 1 {
		return ""
	}
	hitter := seats[bits.TrailingZeros16(mask)]
	for _, s := range seats {
		if !s.self {
			continue
		}
		if hitter.self {
			return "self"
		}
		if hitter.team == s.team {
			return "allies"
		}
		return "opponents"
	}
	return ""
}
