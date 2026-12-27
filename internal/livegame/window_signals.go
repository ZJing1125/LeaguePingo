package livegame

import "slices"

// A measured change in finished builds is not a champion scaling curve.
// Keep the existing situation score independent of these observations.
type windowSignals struct {
	GearKnown   bool `json:"gearKnown"`
	AllyDelta   int  `json:"allyDelta"`
	EnemyDelta  int  `json:"enemyDelta"`
	AllyRisk    int  `json:"allyRisk"`
	EnemyRisk   int  `json:"enemyRisk"`
}

func (c itemCatalog) completedDelta(t *TeamSummary) (int, bool) {
	delta := 0
	for _, g := range t.Gear {
		if !g.Known || g.ChampionID <= 0 {
			return 0, false
		}
		for sign, ids := range [2][7]int32{g.Added, g.Removed} {
			for _, id := range ids {
				if id == 0 {
					continue
				}
				it, ok := c.Items[int(id)]
				if !ok || !slices.Contains(it.Maps, 11) {
					return 0, false
				}
				if it.Purchasable && len(it.From) > 0 && len(it.Into) == 0 && it.SpecialRecipe == 0 {
					delta += 1 - 2*sign
				}
			}
		}
	}
	return delta, true
}

// One specific observation, never a "weakest player" score. Ties or
// incomplete data cannot single someone out. An active participant may
// have sacrificed for the team and is not a candidate here.
func isolatedRisk(t *TeamSummary) int {
	id, peak := 0, 1
	for i, p := range t.members {
		if !p.known || t.Gear[i].ChampionID <= 0 {
			return 0
		}
		if p.deaths > peak {
			peak, id = p.deaths, t.Gear[i].ChampionID
			if p.takedowns > 0 {
				id = 0
			}
		} else if p.deaths == peak {
			id = 0
		}
	}
	return id
}

func (r *Runner) windowSignals(e RankedEvidence) windowSignals {
	w := &r.prepared.Recent
	if w.End-w.Start < previewSeconds || w.End != r.quick.Recent.End || w.Start != r.quick.Recent.Start ||
		w.Samples < 2 || r.queue != 420 && r.queue != 440 {
		return windowSignals{}
	}
	var out windowSignals
	if !e.selfAssistConflict && e.Spread.Known {
		out.AllyRisk = isolatedRisk(&w.Allies)
		out.EnemyRisk = isolatedRisk(&w.Opponents)
	}
	if r.gamePatch != "" && patch(bundledItems.Version) == r.gamePatch {
		a, ok := bundledItems.completedDelta(&w.Allies)
		b, valid := bundledItems.completedDelta(&w.Opponents)
		if ok && valid && (a != 0 || b != 0) {
			out.GearKnown, out.AllyDelta, out.EnemyDelta = true, a, b
		}
	}
	return out
}
