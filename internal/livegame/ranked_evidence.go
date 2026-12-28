package livegame

import "strconv"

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
