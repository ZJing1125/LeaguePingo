package liveprobe

import "encoding/json"

// These are public API vocabulary, not verified current-season spawn rules.
// Unknown names are counted, never exported (an arbitrary string may be a name).
func knownEvent(name string) bool {
	switch name {
	case "GameStart", "GameEnd", "MinionsSpawning", "Ace", "FirstBlood", "ChampionKill", "Multikill", "TurretKilled", "FirstBrick", "InhibKilled", "InhibRespawningSoon", "InhibRespawned", "DragonKill", "HeraldKill", "BaronKill", "HordeKill", "VoidGrubKill", "AtakhanKill":
		return true
	}
	return false
}

func events(raw json.RawMessage) ([]Event, Status, int) {
	rows, s := array[struct {
		ID   json.RawMessage `json:"EventID"`
		Name string          `json:"EventName"`
		Time json.RawMessage `json:"EventTime"`
	}](raw, 4096)
	var out []Event
	unknown := 0
	for _, r := range rows {
		if !knownEvent(r.Name) {
			unknown++
			continue
		}
		id, tm := number(r.ID, 1e7, true), number(r.Time, 7*24*60*60, false)
		if id.Value == nil || tm.Value == nil {
			return nil, Invalid, unknown
		}
		out = append(out, Event{int(*id.Value), r.Name, *tm.Value})
	}
	return out, s, unknown
}
