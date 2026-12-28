package livegame

import (
	"slices"
	"strconv"
)

// Independent of timer rules. A window with no objectives is evidence
// of no change only when the cumulative log covers it.
type mapBalance struct {
	complete, unattributed bool
	net, uncertain         int
}

type RankedEvidence struct {
	// Internal safeguards shared by the desktop and held projections.
	balance                                 mapBalance
	mixedResources, mixedStructures         bool
	selfAssistConflict, priorAssistConflict bool
	Levels                                  GapFact    `json:"levels"`
	Kills                                   GapFact    `json:"kills"`
	Spread                                  TeamSpread `json:"spread,omitzero"`
	Resource                                string     `json:"resource,omitempty"`
	ResourceAt                              int        `json:"resourceAt,omitempty"`
	ResourceSide                            string     `json:"resourceSide,omitempty"`
	Structure                               string     `json:"structure,omitempty"`
	StructureAt                             int        `json:"structureAt,omitempty"`
	StructureSide                           string     `json:"structureSide,omitempty"`
}

type GapFact struct {
	End        int    `json:"end"`
	Start      int    `json:"start"`
	Known      bool   `json:"known"`
	Comparable bool   `json:"comparable"`
	Movement   string `json:"movement,omitempty"`
}

// Count seats only once, not the number of fights or cores. Zero with a
// complete ten-seat observation is different from an unavailable count.
type TeamSpread struct {
	Known     bool `json:"known"`
	Allies    int  `json:"allies"`
	Opponents int  `json:"opponents"`
}

func participants(t *TeamSummary) (int, bool) {
	kills, ok := t.Kills.Value()
	if !ok {
		return 0, false
	}
	n := 0
	for _, m := range t.members {
		if !m.known || m.takedowns < m.kills || m.takedowns > kills {
			return 0, false
		}
		if m.takedowns > 0 {
			n++
		}
	}
	return n, true
}

func gapFact(g TeamGap) GapFact {
	if !g.EndKnown {
		return GapFact{}
	}
	f := GapFact{End: g.End, Known: true}
	if g.Movement == GapUnknown {
		return f
	}
	f.Start, f.Comparable = g.Start, true
	switch g.Movement {
	case GapUnchanged:
		f.Movement = "flat"
	case GapTied:
		if g.Start < 0 {
			f.Movement = "caughtUp"
		} else {
			f.Movement = "caught"
		}
	case GapOpened:
		if g.End > 0 {
			f.Movement = "ahead"
		} else {
			f.Movement = "behind"
		}
	case GapReversed:
		if g.End > 0 {
			f.Movement = "overtook"
		} else {
			f.Movement = "overtaken"
		}
	case GapWidened:
		if g.End > 0 {
			f.Movement = "leadGrew"
		} else {
			f.Movement = "deficitGrew"
		}
	case GapNarrowed:
		if g.End > 0 {
			f.Movement = "leadShrank"
		} else {
			f.Movement = "closing"
		}
	}
	return f
}

// Precompute the complete ranked comparison before a native key press.
func (f GapFact) quick() string {
	if !f.Known || !f.Comparable || f.Movement == "" {
		return ""
	}
	return "gap:" + f.Movement + ":" + strconv.Itoa(f.Start) + ":" + strconv.Itoa(f.End)
}

func rankedEvidence(s Summary, raw Raw) RankedEvidence {
	return rankedPair(s, raw, nil)
}

// Recheck both adjacent windows from the same cumulative feed. Do not
// count a correction in the new interval or mutate the old published frame.
func rankedPair(s Summary, raw Raw, prior *RankedEvidence) RankedEvidence {
	w := &s.Recent
	if s.Mode != "rift" || w.End-w.Start < previewSeconds {
		return RankedEvidence{}
	}
	base := RankedEvidence{Kills: gapFact(s.RiftGaps.Kills), Levels: gapFact(s.RiftGaps.Levels)}
	a, okA := participants(&w.Allies)
	b, okB := participants(&w.Opponents)
	conflict, self := assistConflicts(w, raw)
	base.selfAssistConflict = self
	if s.HasPrevious {
		_, base.priorAssistConflict = assistConflicts(&s.Previous, raw)
	}
	if okA && okB && !conflict {
		base.Spread = TeamSpread{Known: true, Allies: a, Opponents: b}
	}
	events := raw.Events.Events
	if len(events) > 2048 {
		return base
	}
	recent := eventWindow{facts: base}
	recent.facts.balance.complete = eventsComplete(w.End, events)
	recent.start, recent.end = w.sampleBounds()
	var previous eventWindow
	if prior != nil && s.HasPrevious {
		previous.start, previous.end = s.Previous.sampleBounds()
		previous.facts.balance.complete = recent.facts.balance.complete
	}
	seen := make(map[int]bool, len(events))
	for _, e := range events {
		if e.ID < 0 || seen[e.ID] {
			return base
		}
		seen[e.ID] = true
		if e.Time < 1 {
			continue
		}
		switch {
		case e.Time > recent.start && e.Time <= recent.end:
			recent.add(e, raw.mapSides[e.ID])
		case e.Time > previous.start && e.Time <= previous.end:
			previous.add(e, raw.mapSides[e.ID])
		}
	}
	if prior != nil {
		*prior = previous.facts
	}
	return recent.facts
}

type eventWindow struct {
	start, end, resource, structure float64
	resources, structures           uint8
	facts                           RankedEvidence
}

func (w *eventWindow) add(e Event, owner string) {
	var side uint8
	switch owner {
	case "opponents":
		side = 2
	case "allies", "self":
		side = 1
	}
	out := &w.facts
	kind := mapCategory(e.Name)
	if kind == "" {
		return
	}
	value := 1
	if e.Name == "BaronKill" || e.Name == "InhibKilled" {
		value = 2
	}
	switch side {
	case 1:
		out.balance.net += value
	case 2:
		out.balance.net -= value
	default:
		out.balance.unattributed = true
		out.balance.uncertain += value
	}
	switch kind {
	case "resource":
		w.resources |= side
		out.mixedResources = w.resources == 3
		if e.Time > w.resource {
			w.resource = e.Time
			out.Resource, out.ResourceAt, out.ResourceSide = e.Name, int(e.Time), owner
		} else if e.Time == w.resource {
			out.Resource, out.ResourceAt, out.ResourceSide = "", 0, ""
		}
	case "structure":
		w.structures |= side
		out.mixedStructures = w.structures == 3
		if e.Time > w.structure {
			w.structure = e.Time
			out.Structure, out.StructureAt, out.StructureSide = e.Name, int(e.Time), owner
		} else if e.Time == w.structure {
			out.Structure, out.StructureAt, out.StructureSide = "", 0, ""
		}
	}
}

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
					continue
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
	if sameSeason(r.gamePatch, bundledItems.Version) {
		a, ok := bundledItems.completedDelta(&w.Allies)
		b, valid := bundledItems.completedDelta(&w.Opponents)
		if ok && valid && (a != 0 || b != 0) {
			out.GearKnown, out.AllyDelta, out.EnemyDelta = true, a, b
		}
	}
	return out
}
