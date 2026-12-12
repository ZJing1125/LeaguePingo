package livegame

import (
	"encoding/json"
	"strings"
)

type inventory struct {
	champion string
	items    []int
}

type wireItem struct {
	ID    *int `json:"itemID"`
	Slot  *int `json:"slot"`
	Count *int `json:"count"`
}

type wirePlayer struct {
	Team   optionalTeam `json:"team"`
	Level  counter      `json:"level"`
	Scores scoreFields  `json:"scores"`

	RiotID   string      `json:"riotId"`
	Name     string      `json:"summonerName"`
	Champion string      `json:"rawChampionName"`
	Items    *[]wireItem `json:"items"`
}

func (r *Raw) UnmarshalJSON(data []byte) error {
	var wire struct {
		Active struct {
			Gold   *float64 `json:"currentGold"`
			RiotID string   `json:"riotId"`
			Name   string   `json:"summonerName"`
		} `json:"activePlayer"`
		Players []wirePlayer `json:"allPlayers"`
		Events  rawEvents    `json:"events"`
		Game    rawGame      `json:"gameData"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	*r = Raw{Active: rawActive{Gold: wire.Active.Gold}, Events: wire.Events, Game: wire.Game}
	var self *wirePlayer
	for i := range wire.Players {
		p := &wire.Players[i]
		match := wire.Active.RiotID != "" && wire.Active.RiotID == p.RiotID
		if wire.Active.RiotID == "" {
			match = wire.Active.Name != "" && wire.Active.Name == p.Name
		}
		if !match {
			continue
		}
		if self != nil { // Ambiguous names never select the first player.
			return nil
		}
		self = p
	}
	if self != nil {
		r.inventory = parseInventory(*self)
		r.roster = projectRoster(wire.Players, self)
	}
	return nil
}

func parseInventory(p wirePlayer) *inventory {
	const prefix = "game_character_displayname_"
	if p.Items == nil || len(*p.Items) > 7 || !strings.HasPrefix(p.Champion, prefix) {
		return nil
	}
	inv := &inventory{champion: strings.TrimPrefix(p.Champion, prefix), items: []int{}}
	seen := map[int]bool{}
	for _, i := range *p.Items {
		if i.ID == nil || i.Slot == nil || i.Count == nil || *i.ID <= 0 || *i.Slot < 0 || *i.Slot > 6 || *i.Count < 1 || *i.Count > 100 || seen[*i.Slot] {
			return nil
		}
		seen[*i.Slot] = true
		// Recipe components are non-stacking; consumable stack counts must not
		// multiply component credits. One reservation per physical slot.
		inv.items = append(inv.items, *i.ID)
	}
	return inv
}
