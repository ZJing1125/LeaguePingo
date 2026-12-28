package livegame

import "cmp"

func signOf(n int) int { return cmp.Compare(n, 0) }

// Both sides can take objectives in one window. Net all of them instead
// of treating a trade as inconsistent input or rewarding only the last hit.
func mapContrast(ev RankedEvidence) Contrast {
	b := ev.balance
	if b.complete {
		// Keep only the gain that survives crediting every unknown
		// objective to the trailing side.
		if b.unattributed {
			if b.net <= b.uncertain && b.net >= -b.uncertain {
				return Contrast{}
			}
			b.net -= signOf(b.net) * b.uncertain
		}
		return Contrast{Known: true, Value: max(-2, min(2, b.net))}
	}
	// A partial feed can establish a specific gain, never a quiet window.
	a := eventContrast(ev.Resource, ev.ResourceSide, ev.mixedResources, "BaronKill")
	c := eventContrast(ev.Structure, ev.StructureSide, ev.mixedStructures, "InhibKilled")
	if a.Conflict || c.Conflict {
		return Contrast{Conflict: true}
	}
	if (!a.Known && !c.Known) || b.unattributed {
		return Contrast{}
	}
	return Contrast{Known: true, Value: max(-2, min(2, a.Value+c.Value))}
}

// A completed item swing and recent exchanges can temper accumulated
// leads by one step. Neither can create a gold or damage estimate.
func adjustAxis(c Contrast, change int) Contrast {
	if c.Known && !c.Conflict {
		c.Value = max(-2, min(2, c.Value+signOf(change)))
	}
	return c
}

func (r *Runner) contextualize(w *SituationWindow, ev RankedEvidence, live *roster) {
	signals := r.windowSignals(ev)
	d := &w.Evidence
	if signals.GearKnown {
		d.Development = adjustAxis(d.Development, signals.AllyDelta-signals.EnemyDelta)
	}
	if g := ev.Kills; g.Comparable && (g.End-g.Start >= 2 || g.Start-g.End >= 2) {
		d.Combat = adjustAxis(d.Combat, g.End-g.Start)
	}
	// Count independent finishers, not participants or expected cores.
	// Prefer breadth only when both teams have demonstrated a route.
	a, b := len(parseLiveCoreIDs(r.quick.Focus[0])), len(parseLiveCoreIDs(r.quick.Focus[1]))
	if a > 0 && b > 0 {
		d.Structure = Contrast{Known: true, Value: cmp.Compare(a, b)}
		w.Weights.Structure = 10
		w.Weights.Objectives -= w.Weights.Structure
	}
	if growth := rankedMeta.estimate(r.gamePatch, r.queue, live, w.End); growth.Known {
		d.Scaling = growth
		w.Weights.Scaling = 10
	} else {
		d.Scaling, w.patchPairs = patchPrior(r.gamePatch, r.queue, live)
		if d.Scaling.Value != 0 {
			w.Weights.Scaling = w.patchPairs
		}
	}
	w.Weights.Objectives -= w.Weights.Scaling
}
