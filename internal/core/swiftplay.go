package core

import "encoding/json"

func SwiftLobby(queue int, phase string) bool {
	return queue == 480 && (phase == "Lobby" || phase == "Matchmaking" || phase == "ReadyCheck")
}

func swiftFirst(slots json.RawMessage) (int, string) {
	var list []json.RawMessage
	var first struct {
		Champion int    `json:"championId"`
		Position string `json:"positionPreference"`
	}
	if json.Unmarshal(slots, &list) != nil || len(list) == 0 || len(list) > 2 ||
		json.Unmarshal(list[0], &first) != nil || first.Champion <= 0 {
		return 0, ""
	}
	return first.Champion, rosterPosition(first.Position)
}

func applySwiftPreference(p *Participant, config, local, slots json.RawMessage) {
	var game struct {
		Custom bool   `json:"isCustom"`
		Queue  int    `json:"queueId"`
		Map    int    `json:"mapId"`
		Mode   string `json:"gameMode"`
	}
	spec, ok := ScoutModeFor(480)
	if json.Unmarshal(config, &game) != nil || game.Custom || !ok || game.Queue != 480 || !spec.Matches(game.Map, game.Mode) {
		return
	}
	var member struct {
		ID    string          `json:"puuid"`
		Slots json.RawMessage `json:"playerSlots"`
	}
	if len(local) > 0 {
		if json.Unmarshal(local, &member) != nil || member.ID != p.PUUID {
			return
		}
		if len(member.Slots) > 0 {
			if len(slots) > 0 {
				id, role := swiftFirst(slots)
				if other, pos := swiftFirst(member.Slots); other != id || pos != role {
					return
				}
			}
			slots = member.Slots
		}
	}
	if id, role := swiftFirst(slots); id > 0 && role != "" {
		p.ChampionID, p.Position, p.ChampionState = id, role, "intent"
	}
}
