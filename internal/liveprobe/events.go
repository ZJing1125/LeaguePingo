package liveprobe

import (
	"encoding/json"

	"leaguepingo/internal/livegame"
)

// These are public API vocabulary, not verified current-season spawn rules.
// Unknown names are counted, never exported (an arbitrary string may be a name).
func knownEvent(name string) bool {
	switch name {
	case "GameStart", "GameEnd", "MinionsSpawning", "Ace", "FirstBlood", "ChampionKill", "Multikill", "TurretKilled", "FirstBrick", "InhibKilled", "InhibRespawningSoon", "InhibRespawned", "DragonKill", "HeraldKill", "BaronKill", "HordeKill", "VoidGrubKill", "AtakhanKill":
		return true
	}
	return false
}

func events(raw json.RawMessage) ([]Event, Status, int, []livegame.AuditEvent) {
	rows, s := array[struct {
		Killer  json.RawMessage `json:"KillerName"`
		Victim  json.RawMessage `json:"VictimName"`
		Assists json.RawMessage `json:"Assisters"`
		ID      json.RawMessage `json:"EventID"`
		Name    string          `json:"EventName"`
		Time    json.RawMessage `json:"EventTime"`
	}](raw, 4096)
	var out []Event
	unknown := 0
	var feed []livegame.AuditEvent
	if s == Present && len(rows) <= 2048 {
		feed = make([]livegame.AuditEvent, 0, len(rows))
	}
	for _, r := range rows {
		id, tm := number(r.ID, 1e7, true), number(r.Time, 7*24*60*60, false)
		if id.Value == nil || tm.Value == nil {
			feed = nil
		}
		if feed != nil {
			n := int(*id.Value)
			feed = append(feed, livegame.AuditEvent{ID: &n, Time: *tm.Value, Name: r.Name, Killer: r.Killer, Victim: r.Victim, Assists: r.Assists})
		}
		if !knownEvent(r.Name) {
			unknown++
			continue
		}
		if id.Value == nil || tm.Value == nil {
			return nil, Invalid, unknown, nil
		}
		out = append(out, Event{int(*id.Value), r.Name, *tm.Value})
	}
	return out, s, unknown, feed
}
