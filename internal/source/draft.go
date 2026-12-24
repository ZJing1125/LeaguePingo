package source

import "encoding/json"

type draftInfo struct {
	phase     string
	bans      [10]int
	allyBans  [5]int
	enemyBans [5]int
}

func appendUniqueBan(dst []int, count *int, id int) {
	if id <= 0 || *count == len(dst) {
		return
	}
	for _, v := range dst[:*count] {
		if v == id {
			return
		}
	}
	dst[*count] = id
	*count++
}

// Only the observed stage and confirmed bans leave the selection reader.
// The timer is sampled with the roster, never extrapolated from wall time.
func readDraft(raw []byte) draftInfo {
	var s struct {
		Local     *int `json:"localPlayerCellId"`
		MyTeam    []struct{ CellID *int }
		TheirTeam []struct{ CellID *int }
		Timer     struct {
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
	var out draftInfo
	if json.Unmarshal(raw, &s) != nil {
		return out
	}
	allyCells, enemyCells := map[int]bool{}, map[int]bool{}
	for _, m := range s.MyTeam {
		if m.CellID != nil {
			allyCells[*m.CellID] = true
		}
	}
	for _, m := range s.TheirTeam {
		if m.CellID != nil {
			enemyCells[*m.CellID] = true
		}
	}
	nAll, nAlly, nEnemy := 0, 0, 0
	for _, id := range s.Bans.MyTeamBans {
		appendUniqueBan(out.allyBans[:], &nAlly, id)
		appendUniqueBan(out.bans[:], &nAll, id)
	}
	for _, id := range s.Bans.TheirTeamBans {
		appendUniqueBan(out.enemyBans[:], &nEnemy, id)
		appendUniqueBan(out.bans[:], &nAll, id)
	}
	var banning, picking, locked bool
	for _, group := range s.Actions {
		for _, a := range group {
			switch a.Type {
			case "ban":
				if a.Completed {
					appendUniqueBan(out.bans[:], &nAll, a.ChampionID)
					if a.ActorCellID != nil {
						if allyCells[*a.ActorCellID] {
							appendUniqueBan(out.allyBans[:], &nAlly, a.ChampionID)
						} else if enemyCells[*a.ActorCellID] {
							appendUniqueBan(out.enemyBans[:], &nEnemy, a.ChampionID)
						}
					}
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
		out.phase = "last10"
	case locked || s.Timer.Phase == "FINALIZATION":
		out.phase = "lock"
	case banning:
		out.phase = "ban"
	case picking:
		out.phase = "pick"
	case s.Timer.Phase == "PLANNING":
		out.phase = "hover"
	}
	return out
}
