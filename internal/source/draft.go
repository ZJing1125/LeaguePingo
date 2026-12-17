package source

import "encoding/json"

// Only the observed stage and confirmed bans leave the selection reader.
// The timer is sampled with the roster, never extrapolated from wall time.
func readDraft(raw []byte) (string, [10]int) {
	var s struct {
		Local *int `json:"localPlayerCellId"`
		Timer struct {
			Phase string
			Left  int64 `json:"adjustedTimeLeftInPhase"`
		}
		Actions [][]struct {
			Type                    string
			ActorCellID             *int
			ChampionID              int
			Completed, IsInProgress bool
		}
		Bans struct{ MyTeamBans, TheirTeamBans []int }
	}
	var bans [10]int
	if json.Unmarshal(raw, &s) != nil {
		return "", bans
	}
	n := 0
	add := func(id int) {
		if id <= 0 || n == len(bans) {
			return
		}
		for _, v := range bans[:n] {
			if v == id {
				return
			}
		}
		bans[n] = id
		n++
	}
	for _, id := range s.Bans.MyTeamBans {
		add(id)
	}
	for _, id := range s.Bans.TheirTeamBans {
		add(id)
	}
	var banning, picking, locked bool
	for _, group := range s.Actions {
		for _, a := range group {
			switch a.Type {
			case "ban":
				if a.Completed {
					add(a.ChampionID)
				} else if a.IsInProgress {
					banning = true
				}
			case "pick":
				if a.Completed && a.ChampionID > 0 && s.Local != nil && a.ActorCellID != nil && *s.Local == *a.ActorCellID {
					locked = true
				}
				picking = picking || a.IsInProgress && !a.Completed
			}
		}
	}
	switch {
	case s.Timer.Phase == "FINALIZATION" && s.Timer.Left > 0 && s.Timer.Left <= 10000:
		return "last10", bans
	case locked || s.Timer.Phase == "FINALIZATION":
		return "lock", bans
	case banning:
		return "ban", bans
	case picking:
		return "pick", bans
	case s.Timer.Phase == "PLANNING":
		return "hover", bans
	default:
		return "", bans
	}
}
