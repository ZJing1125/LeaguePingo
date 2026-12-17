// Package liveprobe implements an explicit developer-only, anonymous G4 probe.
// It is not imported by the application or used to enable production rules.
package liveprobe

import "leaguepingo/internal/livegame"

type Status string

const (
	Missing Status = "missing"
	Null    Status = "null"
	Invalid Status = "invalid"
	Present Status = "present"
)

type Number struct {
	Status Status   `json:"status"`
	Value  *float64 `json:"value,omitempty"`
}

type Item struct {
	ID    Number `json:"id"`
	Slot  Number `json:"slot"`
	Count Number `json:"count"`
}

// Slot is an index in this response, not a stable player identifier. No names,
// account identifiers, champion strings or identity hashes leave the decoder.
type Slot struct {
	Index       int    `json:"index"`
	Team        string `json:"team"`
	Relation    string `json:"relation"`
	Level       Number `json:"level"`
	Kills       Number `json:"kills"`
	Deaths      Number `json:"deaths"`
	Assists     Number `json:"assists"`
	CreepScore  Number `json:"creepScore"`
	ItemsStatus Status `json:"itemsStatus"`
	Items       []Item `json:"items,omitempty"`
}

type Event struct {
	ID   int     `json:"id"`
	Name string  `json:"name"`
	Time float64 `json:"time"`
}

type Observation struct {
	audit         livegame.AuditSample
	GameTime      Number  `json:"gameTime"`
	MapNumber     Number  `json:"mapNumber"`
	Mode          string  `json:"mode"`
	Gold          Number  `json:"gold"`
	PlayersStatus Status  `json:"playersStatus"`
	Players       []Slot  `json:"players,omitempty"`
	EventsStatus  Status  `json:"eventsStatus"`
	Events        []Event `json:"events,omitempty"`
	UnknownEvents int     `json:"unknownEvents"`
}
