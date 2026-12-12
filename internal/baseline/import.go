// Package baseline builds offline research summaries. It never accesses a live client.
package baseline

import (
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"strconv"
)

var (
	errInvalidInput = errors.New("invalid_input")
	patchPattern    = regexp.MustCompile(`^([1-9][0-9]?\.[1-9][0-9]?)(\.[0-9]+){0,2}$`)
)

type metadata struct{ MatchID string }
type participant struct {
	ParticipantID, TeamID, ChampionID int
	TeamPosition                      string
	GameEndedInEarlySurrender         *bool
}
type match struct {
	Metadata metadata
	Info     struct {
		GameID                            int64
		PlatformID, GameVersion, GameMode string
		QueueID, MapID                    int
		Participants                      []participant
	}
}
type sample struct {
	ParticipantID                                            int
	Level, XP, TotalGold, MinionsKilled, JungleMinionsKilled *int
}
type event struct {
	Type                                     string
	Timestamp                                *int
	ParticipantID, ItemID, BeforeID, AfterID int
}
type frame struct {
	Timestamp         *int
	ParticipantFrames map[string]sample
	Events            []event
}
type timeline struct {
	Metadata metadata
	Info     struct {
		FrameInterval int
		Frames        []frame
	}
}

func decode(r io.Reader, dest any) error {
	const limit = 32 << 20
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil || len(data) > limit || json.Unmarshal(data, dest) != nil {
		return errInvalidInput
	}
	return nil
}

func (m match) validate() (string, error) {
	i := m.Info
	patch := patchPattern.FindStringSubmatch(i.GameVersion)
	if i.PlatformID != "KR" || i.GameID <= 0 || m.Metadata.MatchID != "KR_"+strconv.FormatInt(i.GameID, 10) ||
		i.GameMode != "CLASSIC" || i.MapID != 11 || (i.QueueID != 420 && i.QueueID != 440) || len(patch) == 0 || len(i.Participants) != 10 {
		return "", errInvalidInput
	}
	ids, champs := map[int]bool{}, map[int]bool{}
	roles := map[int]map[string]bool{100: {}, 200: {}}
	for _, p := range i.Participants {
		switch p.TeamPosition {
		case "TOP", "JUNGLE", "MIDDLE", "BOTTOM", "UTILITY":
		default:
			return "", errInvalidInput
		}
		team := roles[p.TeamID]
		if team == nil || team[p.TeamPosition] || p.ParticipantID < 1 || p.ParticipantID > 10 || ids[p.ParticipantID] ||
			p.ChampionID <= 0 || champs[p.ChampionID] || p.GameEndedInEarlySurrender == nil || *p.GameEndedInEarlySurrender {
			return "", errInvalidInput
		}
		team[p.TeamPosition], ids[p.ParticipantID], champs[p.ChampionID] = true, true, true
	}
	return patch[1], nil
}

// Audit transaction shapes only. Undo and component consumption preclude inferring inventory.
func (e event) valid(at int) bool {
	switch e.Type {
	case "ITEM_PURCHASED", "ITEM_SOLD", "ITEM_UNDO":
		if e.ParticipantID < 1 || e.ParticipantID > 10 || e.Timestamp == nil || *e.Timestamp < 0 || *e.Timestamp > at {
			return false
		}
		if e.Type == "ITEM_UNDO" {
			return e.BeforeID >= 0 && e.AfterID >= 0 && e.BeforeID != e.AfterID
		}
		return e.ItemID > 0
	default:
		return true
	}
}

func (t timeline) endTime() (int, error) {
	frames := t.Info.Frames
	if t.Info.FrameInterval != 60000 || len(frames) < 2 {
		return 0, errInvalidInput
	}
	prev, end := -1, 0
	for n, f := range frames {
		if f.Timestamp == nil || *f.Timestamp <= prev || (n == 0 && *f.Timestamp != 0) {
			return 0, errInvalidInput
		}
		for key, s := range f.ParticipantFrames {
			if s.ParticipantID < 1 || s.ParticipantID > 10 || key != strconv.Itoa(s.ParticipantID) {
				return 0, errInvalidInput
			}
		}
		for _, e := range f.Events {
			if !e.valid(*f.Timestamp) {
				return 0, errInvalidInput
			}
			if e.Type == "GAME_END" {
				if end != 0 || n != len(frames)-1 || e.Timestamp == nil || *e.Timestamp <= prev || *e.Timestamp > *f.Timestamp {
					return 0, errInvalidInput
				}
				end = *e.Timestamp
			}
		}
		prev = *f.Timestamp
	}
	if end == 0 {
		return 0, errInvalidInput
	}
	return end, nil
}
