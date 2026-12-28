package livegame

import (
	"encoding/json"
	"strings"
)

// Optional participant fields are deliberately tolerant: malformed metadata
// must not break the clock, inventory or unrelated event timers.
type wireMapEvent struct {
	ID     *int            `json:"EventID"`
	Name   string          `json:"EventName"`
	Time   float64         `json:"EventTime"`
	Killer json.RawMessage `json:"KillerName"`
}

// Keep the fields directly addressable in AuditEvent literals in liveprobe.
type wireEvent struct {
	ID      *int            `json:"EventID"`
	Name    string          `json:"EventName"`
	Time    float64         `json:"EventTime"`
	Killer  json.RawMessage `json:"KillerName"`
	Victim  json.RawMessage `json:"VictimName"`
	Assists json.RawMessage `json:"Assisters"`
}

type killRecord struct {
	id                           int
	at                           float64
	killer, victim, participants uint16 // bits refer to the sorted ten-seat roster
	executed                     bool   // non-player execution (turret/minion/monster) with zero assisters
}

func isNonPlayerKiller(name string) bool {
	return strings.HasPrefix(name, "Turret_") ||
		strings.HasPrefix(name, "Minion_") ||
		strings.HasPrefix(name, "SRU_") ||
		strings.HasPrefix(name, "HA_")
}

func seatAliases(players []wirePlayer, seats *roster) map[string]uint16 {
	aliases := make(map[string]uint16, 30)
	for _, p := range players {
		name := strings.TrimPrefix(p.Champion, "game_character_displayname_")
		id := championIDs[name]
		for i, s := range seats {
			if p.Team == s.team && id == s.champion && (id != 0 || name == s.unlisted) {
				// Match only explicit values on this roster. A collision across
				// any fields or teams must stay ambiguous, even for a legacy alias.
				var gameName string
				if len(p.GameName) > 0 && len(p.GameName) <= 512 {
					_ = json.Unmarshal(p.GameName, &gameName)
				}
				for _, name := range []string{p.RiotID, p.Name, gameName} {
					if name != "" {
						aliases[name] |= 1 << i
					}
				}
			}
		}
	}
	return aliases
}

func projectKillList(events []wireEvent, aliases map[string]uint16) []killRecord {
	out := make([]killRecord, 0)
	seen := make(map[int]bool, len(events))
	for _, e := range events {
		if e.ID == nil || *e.ID < 0 || seen[*e.ID] {
			return nil
		}
		seen[*e.ID] = true
		if e.Name != "ChampionKill" {
			continue
		}
		if e.Time <= 0 {
			return nil
		}
		v := matchKill(e, aliases)
		v.id = *e.ID
		out = append(out, v)
	}
	return out
}

func matchKill(e wireEvent, aliases map[string]uint16) killRecord {
	invalid := killRecord{at: e.Time}
	var killer, victim string
	var assists []string
	if json.Unmarshal(e.Killer, &killer) != nil || json.Unmarshal(e.Victim, &victim) != nil ||
		len(e.Assists) > 4096 || json.Unmarshal(e.Assists, &assists) != nil || assists == nil || len(assists) > 4 {
		return invalid
	}
	unique := func(v uint16) bool { return v != 0 && v&(v-1) == 0 }
	k, v := aliases[killer], aliases[victim]
	if k == 0 && unique(v) && len(assists) == 0 && isNonPlayerKiller(killer) {
		return killRecord{at: e.Time, victim: v, executed: true}
	}
	const firstTeam = 31
	if !unique(k) || !unique(v) || (k <= firstTeam) == (v <= firstTeam) {
		return invalid
	}
	participants := k
	for _, name := range assists {
		a := aliases[name]
		if a == 0 && name == "-2" {
			continue
		}
		if !unique(a) || a&participants != 0 || (a <= firstTeam) != (k <= firstTeam) {
			return invalid
		}
		participants |= a
	}
	return killRecord{at: e.Time, killer: k, victim: v, participants: participants}
}
