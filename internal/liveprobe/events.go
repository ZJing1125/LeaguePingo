package liveprobe

import (
	"encoding/json"
	"regexp"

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

func events(raw json.RawMessage, details *[]objectiveInfo) ([]Event, Status, int, []livegame.AuditEvent) {
	rows, s := array[struct {
		Dragon    json.RawMessage `json:"DragonType"`
		Stolen    json.RawMessage `json:"Stolen"`
		Tower     json.RawMessage `json:"TurretKilled"`
		Inhibitor json.RawMessage `json:"InhibKilled"`
		Result    json.RawMessage `json:"Result"`
		Killer    json.RawMessage `json:"KillerName"`
		Victim    json.RawMessage `json:"VictimName"`
		Assists   json.RawMessage `json:"Assisters"`
		ID        json.RawMessage `json:"EventID"`
		Name      string          `json:"EventName"`
		Time      json.RawMessage `json:"EventTime"`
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
			*details = append(*details, objective(r.Name, r.Dragon, r.Stolen, r.Tower, r.Inhibitor, r.Result))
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

// Retain only public, fixed objective vocabulary. Do not pass arbitrary
// client strings through to an archive, even for normally numeric fields.
type objectiveInfo struct {
	Kind   string `json:"kind,omitempty"`
	Stolen *bool  `json:"stolen,omitempty"`
}

func objective(name string, dragon, stolen, tower, inhibitor, result json.RawMessage) objectiveInfo {
	var out objectiveInfo
	var value string
	switch name {
	case "GameEnd":
		_ = json.Unmarshal(result, &value)
		if value == "Win" || value == "Lose" {
			out.Kind = value
		}
	case "TurretKilled", "InhibKilled":
		if name == "TurretKilled" {
			_ = json.Unmarshal(tower, &value)
		} else {
			_ = json.Unmarshal(inhibitor, &value)
		}
		if buildingCode.MatchString(value) {
			out.Kind = value
		}
	case "DragonKill", "BaronKill", "HeraldKill", "HordeKill", "VoidGrubKill", "AtakhanKill":
		if name == "DragonKill" {
			_ = json.Unmarshal(dragon, &value)
			switch value {
			case "Air", "Earth", "Fire", "Water", "Elder", "Chemtech", "Hextech":
				out.Kind = value
			}
		}
		switch string(stolen) {
		case "true", `"True"`, `"true"`:
			v := true
			out.Stolen = &v
		case "false", `"False"`, `"false"`:
			v := false
			out.Stolen = &v
		}
	}
	return out
}

var buildingCode = regexp.MustCompile(`^(Turret_T[12]_[LCR]_[0-9]{2}_A|Barracks_T[12]_[LCR]1)$`)
