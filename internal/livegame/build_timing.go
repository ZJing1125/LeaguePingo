package livegame

import "slices"

// Compare the same enemy's observed change against their current inventory.
// Component purchases, a removed item or an opening prediction alone do not qualify.
func (r *Runner) recentCoreItems() []int {
	w := &r.prepared.Recent
	if w.Start != r.quick.Recent.Start || w.End != r.quick.Recent.End || w.End-w.Start < previewSeconds {
		return nil
	}
	cores := parseLiveCoreIDs(r.quick.Focus[1])
	var ids []int
	for _, g := range w.Opponents.Gear {
		if !g.Known || !slices.Contains(cores, g.ChampionID) {
			continue
		}
		for _, id := range g.Added {
			it := bundledItems.Items[int(id)]
			if it.Purchasable && len(it.From) != 0 && len(it.Into) == 0 && it.SpecialRecipe == 0 &&
				slices.Contains(it.Maps, 11) && !slices.Contains(g.Removed[:], id) {
				ids = append(ids, g.ChampionID)
				break
			}
		}
	}
	return ids
}

func (q *QuickBuild) setAlternative(a BuildAlternative, reason string) {
	q.AltItemID, q.AltName = a.ID, a.Name
	q.AltRemaining, q.AltDeltaGold = a.Remaining, a.DeltaGold
	q.AltOwnedCredit = a.OwnedCredit
	q.AltLostCredit = max(0, q.OwnedCredit-a.OwnedCredit)
	q.AltReason = reason
}

// A timing choice is not a claim about damage. Keep the original route
// and compare only finished mainstream alternatives using the same parts.
func (q *QuickBuild) compareCompletion(alts []BuildAlternative) {
	if !q.GoldKnown || q.Remaining <= q.Gold {
		return
	}
	var best BuildAlternative
	for _, a := range alts {
		it := bundledItems.Items[a.ID]
		if a.Defensive || !a.ReusesHeldComponent || a.OwnedCredit < q.OwnedCredit ||
			a.Remaining > q.Gold || a.Remaining < 0 || a.Games <= best.Games ||
			!it.Purchasable || len(it.From) == 0 || len(it.Into) != 0 || it.SpecialRecipe != 0 ||
			!slices.Contains(it.Maps, 11) {
			continue
		}
		best = a
	}
	if best.ID > 0 {
		q.setAlternative(best, "completeNow")
	}
}
