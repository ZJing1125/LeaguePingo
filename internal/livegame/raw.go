package livegame

import (
	"encoding/json"
	"math/bits"
	"strings"
)

// Identity is used only during decoding to match inventory and event participants, then
// discarded. It is never retained in Raw or in a HUD snapshot.
type Raw struct {
	dragonTypes        map[int]string
	selfRole           string
	mapSides           map[int]string // Local-team perspective for ranked map events only.
	pushes, objectives []conversionEvent
	kills              []killRecord
	roster             *roster
	inventory          *inventory
	Active             rawActive `json:"activePlayer"`
	Events             rawEvents `json:"events"`
	Game               rawGame   `json:"gameData"`
}

type rawActive struct {
	Gold *float64 `json:"currentGold"`
}
type rawEvents struct {
	Events []Event `json:"Events"`
}
type rawGame struct {
	Time      *float64 `json:"gameTime"`
	Mode      string   `json:"gameMode"`
	MapNumber int      `json:"mapNumber"`
}

type Event struct {
	ID   int     `json:"EventID"`
	Name string  `json:"EventName"`
	Time float64 `json:"EventTime"`
}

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
	Team     optionalTeam    `json:"team"`
	Level    counter         `json:"level"`
	Scores   scoreFields     `json:"scores"`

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
		r.projectMapEvent(wireMapEvent{DragonType: e.DragonType, ID: e.ID, Name: e.Name, Time: e.Time, Killer: e.Killer}, aliases)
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

// Optional participant fields are deliberately tolerant: malformed metadata
// must not break the clock, inventory or unrelated event timers.
type wireMapEvent struct {
	DragonType string          `json:"DragonType"`
	ID         *int            `json:"EventID"`
	Name       string          `json:"EventName"`
	Time       float64         `json:"EventTime"`
	Killer     json.RawMessage `json:"KillerName"`
}

// Keep the fields directly addressable in AuditEvent literals in liveprobe.
type wireEvent struct {
	DragonType string          `json:"DragonType"`
	ID         *int            `json:"EventID"`
	Name       string          `json:"EventName"`
	Time       float64         `json:"EventTime"`
	Killer     json.RawMessage `json:"KillerName"`
	Victim     json.RawMessage `json:"VictimName"`
	Assists    json.RawMessage `json:"Assisters"`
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

// Ranked polls do not need victim or assist lists to resolve map events.
func (r *Raw) decodeRanked(data []byte) error {
	var wire struct {
		wireFrame
		Events struct {
			Events []wireMapEvent `json:"Events"`
		} `json:"events"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	r.join(&wire.wireFrame)
	events := wire.Events.Events
	aliases := r.mapAliases(wire.Players, len(events))
	for _, e := range events {
		r.projectMapEvent(e, aliases)
	}
	return nil
}

func (r *Raw) mapAliases(players []wirePlayer, n int) map[string]uint16 {
	if n > 0 {
		r.Events.Events = make([]Event, 0, n)
	}
	if n == 0 || n > 2048 || r.roster == nil {
		return nil
	}
	return seatAliases(players, r.roster)
}

func mapCategory(name string) string {
	switch name {
	case "DragonKill", "BaronKill", "HeraldKill", "HordeKill", "VoidGrubKill":
		return "resource"
	case "TurretKilled", "InhibKilled":
		return "structure"
	}
	return ""
}

// Preserve the neutral timer projection. A single explicitly identified
// last hitter establishes a side, never an individual contribution score.
func (r *Raw) projectMapEvent(e wireMapEvent, aliases map[string]uint16) {
	id := -1
	if e.ID != nil {
		id = *e.ID
	}
	r.Events.Events = append(r.Events.Events, Event{ID: id, Name: e.Name, Time: e.Time})
	if e.Name == "DragonKill" && e.DragonType != "" {
		if r.dragonTypes == nil {
			r.dragonTypes = map[int]string{}
		}
		r.dragonTypes[id] = e.DragonType
	}
	if aliases == nil || id < 0 || mapCategory(e.Name) == "" {
		return
	}
	if side := lastHitSide(e.Killer, aliases, r.roster); side != "" {
		if r.mapSides == nil {
			r.mapSides = make(map[int]string)
		}
		r.mapSides[id] = side
	}
}

// The probe counts exactly the associations eligible for the live projection.
func lastHitSide(killer json.RawMessage, aliases map[string]uint16, seats *roster) string {
	var actor string
	if len(killer) > 512 || json.Unmarshal(killer, &actor) != nil {
		return ""
	}
	mask := aliases[actor]
	if bits.OnesCount16(mask) != 1 {
		return ""
	}
	hitter := seats[bits.TrailingZeros16(mask)]
	for _, s := range seats {
		if !s.self {
			continue
		}
		if hitter.self {
			return "self"
		}
		if hitter.team == s.team {
			return "allies"
		}
		return "opponents"
	}
	return ""
}
