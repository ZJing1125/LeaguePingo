package liveprobe

import (
	"encoding/json"
	"strconv"

	"leaguepingo/internal/livegame"
)

// Frame-local equivalence classes only. No persistent or derived player ID.
// Each positive code is allocated by encounter order within THIS response.
// Names not equal to a field on the roster cannot be linked to each other.
const (
	absent       = 0
	nullField    = -1
	invalidField = -2
	emptyField   = -3
	notOnRoster  = -4
)

type links struct {
	Active    [3]int       `json:"active"`
	Positions []string     `json:"positions"`
	Roster    []linkSeat   `json:"roster"`
	Feed      *[]linkEvent `json:"feed,omitempty"` // omitted = reuse unless Invalid
	Invalid   bool         `json:"invalid,omitempty"`
}
type linkSeat struct {
	Champion int `json:"champion"`
	ID       int `json:"id"`
	Name     int `json:"name"`
	Game     int `json:"game"`
}
type linkEvent struct {
	Event
	Objective objectiveInfo `json:"objective,omitzero"`
	Killer    int           `json:"killer"`
	Victim    int           `json:"victim"`
	Assists   []int         `json:"assists"`
}

type classes map[string]int

func (c classes) add(s string) int {
	if s == "" {
		return absent
	}
	if c[s] == 0 {
		c[s] = len(c) + 1
	}
	return c[s]
}
func (c classes) field(raw json.RawMessage, add bool) int {
	if len(raw) == 0 {
		return absent
	}
	if string(raw) == "null" {
		return nullField
	}
	var s string
	if json.Unmarshal(raw, &s) != nil || add && len(raw) > 512 {
		return invalidField
	}
	if s == "" {
		return emptyField
	}
	if add {
		return c.add(s)
	}
	if code := c[s]; code != 0 {
		return code
	}
	return notOnRoster
}
func (c classes) list(raw json.RawMessage) []int {
	if len(raw) == 0 {
		return nil
	}
	if string(raw) == "null" {
		return []int{nullField}
	}
	var names []string
	if len(raw) > 4096 || json.Unmarshal(raw, &names) != nil || len(names) > 4 {
		return []int{invalidField}
	}
	out := make([]int, len(names))
	for i, name := range names {
		out[i] = c[name]
		if name == "" {
			out[i] = emptyField
		} else if out[i] == 0 {
			out[i] = notOnRoster
		}
	}
	return out
}
func (l *links) project(seats []livegame.AuditSeat, events []livegame.AuditEvent, details []objectiveInfo, active [3]string) {
	c := classes{}
	for _, s := range seats {
		l.Roster = append(l.Roster, linkSeat{livegame.AuditChampionID(s.Champion), c.add(s.RiotID), c.add(s.Name), c.field(s.GameName, true)})
	}
	for i, name := range active {
		if name != "" {
			l.Active[i] = c[name]
			if l.Active[i] == 0 {
				l.Active[i] = notOnRoster
			}
		}
	}
	if events == nil {
		l.Invalid = true
		return
	}
	feed := make([]linkEvent, 0, len(events))
	for i, e := range events {
		name := e.Name
		if !knownEvent(name) {
			name = "other"
		}
		if e.ID == nil {
			l.Invalid = true
			return
		}
		feed = append(feed, linkEvent{Event{*e.ID, name, e.Time}, details[i], c.field(e.Killer, false), c.field(e.Victim, false), c.list(e.Assists)})
	}
	l.Feed = &feed
}

// Rehydrate equality only. The production matcher still performs the
// uniqueness, team, victim, participant and interval checks.
func alias(code int) string {
	if code <= 0 {
		return ""
	}
	return "s" + strconv.Itoa(code)
}
func encoded(code int) json.RawMessage {
	switch code {
	case absent:
		return nil
	case nullField:
		return json.RawMessage("null")
	case invalidField:
		return json.RawMessage("{}")
	}
	b, _ := json.Marshal(alias(code))
	return b
}
func encodedList(list []int) json.RawMessage {
	if list == nil {
		return nil
	}
	if len(list) == 1 && (list[0] == invalidField || list[0] == nullField) {
		return encoded(list[0])
	}
	names := make([]string, len(list))
	for i, k := range list {
		names[i] = alias(k)
	}
	b, _ := json.Marshal(names)
	return b
}
func countJSON(n Number) json.RawMessage {
	if n.Value == nil || n.Status != Present {
		return nil
	}
	return json.RawMessage(strconv.FormatFloat(*n.Value, 'f', -1, 64))
}
func (l links) rebuild(players []Slot) livegame.AuditSample {
	if len(l.Roster) != 10 || len(players) != 10 {
		return livegame.AuditSample{}
	}
	seats := make([]livegame.AuditSeat, 10)
	self := -1
	for i, s := range l.Roster {
		p := players[i]
		if p.Relation == "self" {
			if self != -1 {
				return livegame.AuditSample{}
			}
			self = i
		}
		seats[i] = livegame.AuditSeat{RiotID: alias(s.ID), Name: alias(s.Name), GameName: encoded(s.Game), Team: p.Team, Champion: livegame.AuditChampionName(s.Champion),
			Kills: countJSON(p.Kills), Deaths: countJSON(p.Deaths), Assists: countJSON(p.Assists)}
	}
	var feed []livegame.AuditEvent
	if !l.Invalid && l.Feed != nil {
		feed = make([]livegame.AuditEvent, len(*l.Feed))
		for i, e := range *l.Feed {
			feed[i] = livegame.AuditEvent{ID: &e.ID, Time: e.Time, Name: e.Name, Killer: encoded(e.Killer), Victim: encoded(e.Victim), Assists: encodedList(e.Assists)}
		}
	}
	return livegame.ProjectAudit(seats, self, feed)
}
