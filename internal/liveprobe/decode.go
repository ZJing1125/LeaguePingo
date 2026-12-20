package liveprobe

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"

	"leaguepingo/internal/livegame"
)

const maxBody = 2 << 20

var errInvalid = errors.New("invalid live response")

func status(raw json.RawMessage) Status {
	if len(raw) == 0 {
		return Missing
	}
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return Null
	}
	return Present
}

func number(raw json.RawMessage, max float64, integer bool) Number {
	s := status(raw)
	if s != Present {
		return Number{Status: s}
	}
	var n float64
	if json.Unmarshal(raw, &n) != nil || math.IsNaN(n) || math.IsInf(n, 0) || n < 0 || n > max || (integer && math.Trunc(n) != n) {
		return Number{Status: Invalid}
	}
	return Number{Status: Present, Value: &n}
}

func array[T any](raw json.RawMessage, limit int) ([]T, Status) {
	s := status(raw)
	if s != Present {
		return nil, s
	}
	var out []T
	if json.Unmarshal(raw, &out) != nil || len(out) > limit {
		return nil, Invalid
	}
	return out, Present
}

// Decode whitelists output fields. JSON errors and unrecognized strings never
// escape: even a server returning identities in unexpected fields is redacted.
func Decode(data []byte) (Observation, error) {
	return decode(data, nil)
}

func decode(data []byte, replay *links) (Observation, error) {
	var wire struct {
		Active struct {
			Gold json.RawMessage `json:"currentGold"`
			ID   string          `json:"riotId"`
			Game json.RawMessage `json:"riotIdGameName"`
			Name string          `json:"summonerName"`
		} `json:"activePlayer"`
		Game struct {
			Time json.RawMessage `json:"gameTime"`
			Map  json.RawMessage `json:"mapNumber"`
			Mode string          `json:"gameMode"`
		} `json:"gameData"`
		Players json.RawMessage `json:"allPlayers"`
		Events  struct {
			Events json.RawMessage `json:"Events"`
		} `json:"events"`
	}
	if len(data) > maxBody || json.Unmarshal(data, &wire) != nil {
		return Observation{}, errInvalid
	}
	o := Observation{GameTime: number(wire.Game.Time, 7*24*60*60, false), MapNumber: number(wire.Game.Map, 1000, true), Gold: number(wire.Active.Gold, 1e7, false), Mode: "unknown"}
	if o.GameTime.Status != Present || o.MapNumber.Value == nil || *o.MapNumber.Value == 0 {
		return Observation{}, errInvalid
	}
	switch wire.Game.Mode {
	case "CLASSIC", "SWIFTPLAY", "ARAM", "CHERRY", "TUTORIAL", "PRACTICETOOL", "URF", "ONEFORALL", "NEXUSBLITZ", "ULTBOOK", "KINGPORO":
		o.Mode = wire.Game.Mode
	}
	var seats []livegame.AuditSeat
	var self int
	var feed []livegame.AuditEvent
	var details []objectiveInfo
	o.Players, o.PlayersStatus, seats, self = players(wire.Players, wire.Active.ID, wire.Active.Name, replay)
	o.Events, o.EventsStatus, o.UnknownEvents, feed = events(wire.Events.Events, &details)
	if o.Mode == "CLASSIC" && *o.MapNumber.Value == 11 {
		o.audit = livegame.ProjectAudit(seats, self, feed)
		if replay != nil {
			var game string
			_ = json.Unmarshal(wire.Active.Game, &game)
			replay.project(seats, feed, details, [3]string{wire.Active.ID, wire.Active.Name, game})
		}
	}
	return o, nil
}
