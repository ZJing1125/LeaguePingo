package livegame

import (
	"encoding/json"
	"strings"
)

type inventory struct {
	champion     string
	items        []int
	regularSlots int
	slotsKnown   bool
}

type wireItem struct {
	ID    *int `json:"itemID"`
	Slot  *int `json:"slot"`
	Count *int `json:"count"`
}

type wirePlayer struct {
	Position json.RawMessage `json:"position"`
	Team     optionalTeam `json:"team"`
	Level    counter      `json:"level"`
	Scores   scoreFields  `json:"scores"`

	RiotID   string          `json:"riotId"`
	Name     string          `json:"summonerName"`
	GameName json.RawMessage `json:"riotIdGameName"`
	Champion string          `json:"rawChampionName"`
	Items    *[]wireItem     `json:"items"`
}

type wireFrame struct {
	Active struct {
		Gold   *float64 `json:"currentGold"`
		RiotID string   `json:"riotId"`
		Name   string   `json:"summonerName"`
	} `json:"activePlayer"`
	Players []wirePlayer `json:"allPlayers"`
	Game    rawGame      `json:"gameData"`
}

func (r *Raw) UnmarshalJSON(data []byte) error {
	var wire struct {
		wireFrame
		Events rawEvents `json:"events"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	r.join(&wire.wireFrame)
	r.Events = wire.Events
	return nil
}

func (r *Raw) decodeContribution(data []byte) error {
	var wire struct {
		wireFrame
		Events struct {
			Events []wireEvent `json:"Events"`
		} `json:"events"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	r.join(&wire.wireFrame)
	events := wire.Events.Events
	aliases := r.mapAliases(wire.Players, len(events))
	if events != nil && len(events) == 0 && r.roster != nil {
		// An explicit empty feed can withdraw prior evidence. Missing data
		// (including a failed request) is not an empty event history.
		r.kills = []killRecord{}
	}
	if aliases != nil {
		r.kills = projectKillList(events, aliases)
		if len(r.kills) > 0 {
			r.pushes = projectPushes(events, aliases)
			r.objectives = projectObjectives(events, aliases)
		}
	}
	for _, e := range events {
		r.projectMapEvent(wireMapEvent{ID: e.ID, Name: e.Name, Time: e.Time, Killer: e.Killer}, aliases)
	}
	return nil
}

func (r *Raw) join(wire *wireFrame) {
	*r = Raw{Active: rawActive{Gold: wire.Active.Gold}, Game: wire.Game}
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
			return
		}
		self = p
	}
	if self != nil {
		r.inventory = parseInventory(*self)
		r.roster = projectRoster(wire.Players, self)
		if r.roster != nil {
			r.selfRole = livePosition(self.Position)
		}
	}
}

func parseInventory(p wirePlayer) *inventory {
	const prefix = "game_character_displayname_"
	if p.Items == nil || len(*p.Items) > 7 || !strings.HasPrefix(p.Champion, prefix) {
		return nil
	}
	inv := &inventory{champion: strings.TrimPrefix(p.Champion, prefix), items: []int{}, slotsKnown: true}
	seen := map[int]bool{}
	for _, i := range *p.Items {
		if i.ID == nil || i.Slot == nil || i.Count == nil || *i.ID <= 0 || *i.Slot < 0 || *i.Slot > 6 || *i.Count < 1 || *i.Count > 100 || seen[*i.Slot] {
			return nil
		}
		seen[*i.Slot] = true
		if *i.Slot <= 5 {
			inv.regularSlots++
		}
		// Recipe components are non-stacking; consumable stack counts must not
		// multiply component credits. One reservation per physical slot.
		inv.items = append(inv.items, *i.ID)
	}
	return inv
}
