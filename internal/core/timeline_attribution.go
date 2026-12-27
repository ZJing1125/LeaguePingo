package core

import (
	"encoding/json"
	"slices"
)

// TimelineAttribution is a backend-only observation. It is never serialized
// with the public timeline. An explicitly empty list can describe a solo kill.
type TimelineAttribution struct {
	Position, Owner, Assists string
	AssistIDs                [4]int
	TowerLane                string
}

func (e TimelineEvent) Attribution() TimelineAttribution {
	if e.attribution == nil {
		return TimelineAttribution{}
	}
	return *e.attribution
}

// Usable means eligible for spatial comparison, not proof of a teamfight.
func (a TimelineAttribution) Usable() bool {
	return a.Owner == "valid" && a.Position == "valid" && (a.Assists == "empty" || a.Assists == "valid")
}

// A lane is an event property, not the player's assigned position.
// Keep missing, malformed and unsupported labels out of the wire model.
func towerLane(raw json.RawMessage) string {
	var lane string
	if len(raw) <= 32 && json.Unmarshal(raw, &lane) == nil {
		switch lane {
		case "TOP_LANE", "MID_LANE", "BOT_LANE":
			return lane
		}
	}
	return ""
}

func rankedTimelineScope(game int64, d MatchDetail) bool {
	if game != d.GameID || d.Partial || len(d.Players) != 10 || d.MapID == nil || *d.MapID != 11 {
		return false
	}
	q := d.Players[0].Summary.QueueID
	if q != 420 && q != 440 {
		return false
	}
	var blue, red, targets int
	for _, p := range d.Players {
		if p.Target {
			targets++
		}
		if p.Summary.QueueID != q || p.Summary.GameID != game || IsRemake(p.Summary) {
			return false
		}
		switch p.TeamID {
		case 100:
			blue++
		case 200:
			red++
		}
	}
	return blue == 5 && red == 5 && targets == 1
}

func eventPosition(raw json.RawMessage) (*TimelinePosition, string) {
	if raw == nil {
		return nil, "missing"
	}
	if string(raw) == "null" {
		return nil, "null"
	}
	var p struct{ X, Y *int }
	if json.Unmarshal(raw, &p) != nil || p.X == nil || p.Y == nil {
		return nil, "invalid"
	}
	x, y := *p.X, *p.Y
	if x < -1000 || x > 30000 || y < -1000 || y > 30000 {
		return nil, "range"
	}
	if x == 0 && y == 0 {
		return nil, "placeholder"
	}
	return &TimelinePosition{X: x, Y: y}, "valid"
}

func eventAttribution(e TimelineEvent, teams map[int]int, scoped bool, position string, team, killerTeam int, raw json.RawMessage) *TimelineAttribution {
	side := teams[e.KillerID]
	a := &TimelineAttribution{Owner: "valid", Position: position}
	switch {
	case !scoped:
		a.Owner = "unverified"
	case e.KillerID == 0 || e.Type == "CHAMPION_KILL" && e.VictimID == 0:
		a.Owner = "unowned"
	case killerTeam != 0 && killerTeam != side:
		a.Owner = "conflict"
	case e.Type == "CHAMPION_KILL" && teams[e.VictimID] == side:
		a.Owner = "conflict"
	// teamId is the destroyed building's team, not the attacker's.
	case e.Type == "BUILDING_KILL" && team == side:
		a.Owner = "conflict"
	}
	a.Assists, a.AssistIDs = eventAssistIDs(raw, e, teams)
	if a.Owner != "valid" {
		a.AssistIDs = [4]int{}
	}
	return a
}

func eventAssistIDs(raw json.RawMessage, e TimelineEvent, teams map[int]int) (string, [4]int) {
	var ids [4]int
	if raw == nil {
		return "missing", ids
	}
	if string(raw) == "null" {
		return "null", ids
	}
	var list []int
	if len(raw) > 256 || json.Unmarshal(raw, &list) != nil || len(list) > len(ids) {
		return "invalid", ids
	}
	if len(list) == 0 {
		return "empty", ids
	}
	slices.Sort(list)
	for i, id := range list {
		side, ok := teams[id]
		if !ok {
			return "unknown_id", ids
		}
		if i > 0 && id == list[i-1] {
			return "duplicate", ids
		}
		if id == e.KillerID || id == e.VictimID || e.KillerID != 0 && side != teams[e.KillerID] {
			return "conflict", ids
		}
	}
	copy(ids[:], list)
	return "valid", ids
}
