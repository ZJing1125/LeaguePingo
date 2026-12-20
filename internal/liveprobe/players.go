package liveprobe

import (
	"encoding/json"

	"leaguepingo/internal/livegame"
)

type wirePlayer struct {
	Position json.RawMessage `json:"position"`
	Champion json.RawMessage `json:"rawChampionName"`
	ID       string          `json:"riotId"`
	Name     string          `json:"summonerName"`
	GameName json.RawMessage `json:"riotIdGameName"`
	Team     string          `json:"team"`
	Level    json.RawMessage `json:"level"`
	Scores   struct {
		Kills, Deaths, Assists json.RawMessage
		CS                     json.RawMessage `json:"creepScore"`
	} `json:"scores"`
	Items json.RawMessage `json:"items"`
}

func players(raw json.RawMessage, activeID, activeName string, replay *links) ([]Slot, Status, []livegame.AuditSeat, int) {
	var result []Slot
	rows, s := array[*wirePlayer](raw, 32)
	if s != Present {
		return nil, s, nil, -1
	}
	var seats []livegame.AuditSeat
	self := uniqueSelf(rows, activeID, activeName)
	for i, p := range rows {
		if p == nil {
			return nil, Invalid, nil, -1
		}
		if replay != nil {
			var role string
			_ = json.Unmarshal(p.Position, &role)
			switch role {
			case "TOP", "JUNGLE", "MIDDLE", "BOTTOM", "UTILITY", "SUPPORT", "MID", "ADC":
			default:
				role = ""
			}
			replay.Positions = append(replay.Positions, role)
		}
		var champion string
		if json.Unmarshal(p.Champion, &champion) != nil {
			champion = ""
		}
		seats = append(seats, livegame.AuditSeat{
			RiotID: p.ID, Name: p.Name, GameName: p.GameName, Team: p.Team, Champion: champion,
			Kills: p.Scores.Kills, Deaths: p.Scores.Deaths, Assists: p.Scores.Assists,
		})
		team := "unknown"
		if p.Team == "ORDER" || p.Team == "CHAOS" {
			team = p.Team
		}
		items, itemStatus := inventory(p.Items)
		relation := "unknown"
		if i == self {
			relation = "self"
		} else if self >= 0 && team != "unknown" {
			if rows[self].Team == team {
				relation = "ally"
			} else if rows[self].Team == "ORDER" || rows[self].Team == "CHAOS" {
				relation = "enemy"
			}
		}
		result = append(result, Slot{Index: i, Team: team, Relation: relation, Level: number(p.Level, 100, true),
			Kills: number(p.Scores.Kills, 1e6, true), Deaths: number(p.Scores.Deaths, 1e6, true), Assists: number(p.Scores.Assists, 1e6, true),
			CreepScore: number(p.Scores.CS, 1e6, true), ItemsStatus: itemStatus, Items: items})
	}
	return result, Present, seats, self
}

func uniqueSelf(rows []*wirePlayer, id, name string) int {
	self := -1
	for i, p := range rows {
		if p == nil {
			continue
		}
		match := id != "" && p.ID == id || id == "" && name != "" && p.Name == name
		if match {
			if self != -1 {
				return -1
			}
			self = i
		}
	}
	return self
}

func inventory(raw json.RawMessage) ([]Item, Status) {
	rows, s := array[struct {
		ID    json.RawMessage `json:"itemID"`
		Slot  json.RawMessage `json:"slot"`
		Count json.RawMessage `json:"count"`
	}](raw, 7)
	var out []Item
	seen := map[float64]bool{}
	for _, r := range rows {
		item := Item{number(r.ID, 1e7, true), number(r.Slot, 6, true), number(r.Count, 100, true)}
		if item.ID.Value == nil || *item.ID.Value == 0 || item.Slot.Value == nil || item.Count.Value == nil || *item.Count.Value == 0 || seen[*item.Slot.Value] {
			return nil, Invalid
		}
		seen[*item.Slot.Value] = true
		out = append(out, item)
	}
	return out, s
}
