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
	RiotID   string      `json:"riotId"`
	Name     string      `json:"summonerName"`
	Champion string      `json:"rawChampionName"`
	Items    *[]wireItem `json:"items"`
}

func (r *Raw) UnmarshalJSON(data []byte) error {
	type fields Raw
	var parsed fields
	if err := json.Unmarshal(data, &parsed); err != nil {
		return err
	}
	var wire struct {
		Active  wirePlayer   `json:"activePlayer"`
		Players []wirePlayer `json:"allPlayers"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	*r = Raw(parsed)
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
