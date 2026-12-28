package livegame

import "strings"

// SituationSummary is the live, anonymous projection of RiftScale.Explain.
// Keep the source patch distinct from the observed state.
// Strengths and Shortfalls are comma-separated axis keys so FocusSnapshot stays comparable.
type SituationSummary struct {
	Phase      string `json:"phase,omitempty"`
	PriorPatch string `json:"priorPatch,omitempty"`
	PatchPairs int    `json:"patchPairs,omitempty"`
	Meta       string `json:"meta,omitempty"`
	State      string `json:"state,omitempty"`
	Trend      string `json:"trend,omitempty"`
	Reversal   bool   `json:"reversal,omitempty"`
	Strengths  string `json:"strengths,omitempty"`
	Shortfalls string `json:"shortfalls,omitempty"`
}

var liveRiftScale = RiftScale{Slight: 30, Strong: 80}

func riftPhase(second int) (string, Dimensions[int]) {
	switch {
	case second < 900:
		return "early", Dimensions[int]{Development: 40, Combat: 30, Objectives: 30}
	case second < 1500:
		return "mid", Dimensions[int]{Development: 25, Combat: 35, Objectives: 40}
	default:
		return "late", Dimensions[int]{Development: 15, Combat: 35, Objectives: 50}
	}
}

func gapContrast(g GapFact, slight, strong int) Contrast {
	if !g.Known {
		return Contrast{}
	}
	switch {
	case g.End >= strong:
		return Contrast{Value: 2, Known: true}
	case g.End >= slight:
		return Contrast{Value: 1, Known: true}
	case g.End <= -strong:
		return Contrast{Value: -2, Known: true}
	case g.End <= -slight:
		return Contrast{Value: -1, Known: true}
	default:
		return Contrast{Value: 0, Known: true}
	}
}

func eventContrast(name, side string, mixed bool, major ...string) Contrast {
	if mixed {
		return Contrast{Conflict: true}
	}
	if name == "" {
		return Contrast{}
	}
	mag := 1
	for _, m := range major {
		if name == m {
			mag = 2
			break
		}
	}
	switch side {
	case "self", "allies":
		return Contrast{Value: mag, Known: true}
	case "enemy", "opponents":
		return Contrast{Value: -mag, Known: true}
	default:
		return Contrast{}
	}
}

func buildSituationWindow(generation uint64, start, end int, ev RankedEvidence) (SituationWindow, string) {
	phase, weights := riftPhase(end)
	observed := mapContrast(ev)
	return SituationWindow{
		Mode:       "rift",
		Generation: generation,
		Start:      start,
		End:        end,
		Weights:    weights,
		partialMap: observed.Known && (ev.balance.unattributed || !ev.balance.complete && (ev.Resource == "" || ev.Structure == "")),
		Evidence: Dimensions[Contrast]{
			Development: gapContrast(ev.Levels, 2, 4),
			Combat:      gapContrast(ev.Kills, 3, 6),
			Objectives:  observed,
		},
	}, phase
}

func summarizeSituation(prev, cur SituationWindow, phase string) SituationSummary {
	if !cur.validScope() {
		return SituationSummary{}
	}
	comp, axes := liveRiftScale.Explain(prev, cur)
	// The first confirmation of a second team's core adds context to
	// today's assessment. Compare changes on common axes so that a new
	// input cannot either create a reversal or mask a genuine map swing.
	if cur.follows(prev) && comp.Current.Kind == ExactBand && !comp.TrendKnown {
		a, b := prev, cur
		changed := a.Evidence.Structure.Known != b.Evidence.Structure.Known
		metaChanged := a.Evidence.Scaling.Known != b.Evidence.Scaling.Known || a.patchPairs != b.patchPairs
		if changed || metaChanged {
			for _, w := range []*SituationWindow{&a, &b} {
				if changed {
					w.Weights.Objectives += w.Weights.Structure
					w.Weights.Structure = 0
				}
				if metaChanged {
					w.Weights.Objectives += w.Weights.Scaling
					w.Weights.Scaling = 0
				}
			}
			common := liveRiftScale.Compare(a, b)
			if common.TrendKnown && common.Trend != 0 {
				comp.TrendKnown, comp.Trend = true, common.Trend
			}
		}
	}
	// A newly covered category cannot by itself establish a change.
	if cur.partialMap || prev.partialMap {
		comp.ReversalCandidate = false
		if cur.partialMap != prev.partialMap {
			comp.TrendKnown = false
		}
	}
	// Limits on a missing or conflicted objective log must not erase
	// matching, independently observed leads. Never infer a reversal here.
	if comp.Current.Kind == Insufficient || comp.Current.Kind == Conflicting {
		a, b := cur.Evidence.Development, cur.Evidence.Combat
		if a.Known && b.Known && a.Value*b.Value > 0 && !cur.Evidence.Objectives.Known {
			comp.Current = Assessment{Kind: DirectionOnly, Band: signOf(a.Value)}
		}
	}
	out := SituationSummary{
		Phase:    phase,
		State:    assessmentState(comp.Current),
		Reversal: comp.ReversalCandidate,
	}
	if c := cur.Evidence.Scaling; c.Known {
		out.PatchPairs = cur.patchPairs
		if cur.patchPairs > 0 {
			out.PriorPatch = priorPatch
		}
		out.Meta = [3]string{"opponents", "even", "allies"}[1+signOf(c.Value)]
	}
	if comp.TrendKnown {
		switch {
		case comp.Trend > 0:
			out.Trend = "improving"
		case comp.Trend < 0:
			out.Trend = "worsening"
		default:
			out.Trend = "flat"
		}
	}
	var strengths, shortfalls []string
	names := [5]string{"development", "combat", "objectives", "scaling", "structure"}
	for i, ax := range axes.axes() {
		if !ax.Current.Known || ax.Current.Conflict {
			continue
		}
		if ax.Current.Value > 0 {
			strengths = append(strengths, names[i])
		} else if ax.Current.Value < 0 {
			shortfalls = append(shortfalls, names[i])
		}
	}
	out.Strengths = strings.Join(strengths, ",")
	out.Shortfalls = strings.Join(shortfalls, ",")
	if out.State == "unknown" && out.Strengths == "" && out.Shortfalls == "" {
		return SituationSummary{}
	}
	return out
}

func assessmentState(a Assessment) string {
	switch a.Kind {
	case Conflicting:
		return "conflicting"
	case DirectionOnly:
		if a.Band > 0 {
			return "ahead"
		}
		return "behind"
	case ExactBand:
		switch a.Band {
		case 2:
			return "strongLead"
		case 1:
			return "lead"
		case 0:
			return "even"
		case -1:
			return "deficit"
		case -2:
			return "strongDeficit"
		}
	}
	return "unknown"
}

// The rolling window advances roughly once per second. Keep the exact
// predecessor ending at the sampled start, including across a skipped second.
// Never compare two overlapping windows or bridge a break in continuity.
type situationHistory struct {
	byEnd [capacityFrames]SituationWindow
}

// Counters are observations at a specific time. Only map events can
// be corrected retrospectively by the current cumulative event feed.
func (h *situationHistory) evidenceFor(generation uint64, s Summary, raw Raw) RankedEvidence {
	if !s.HasPrevious || s.Recent.Start < previewSeconds {
		return rankedEvidence(s, raw)
	}
	slot := &h.byEnd[s.Recent.Start%capacityFrames]
	if !slot.validScope() || slot.Generation != generation || slot.End != s.Recent.Start {
		return rankedEvidence(s, raw)
	}
	if s.Previous.Start != slot.Start || s.Previous.End != slot.End {
		*slot = SituationWindow{}
		return rankedEvidence(s, raw)
	}
	var prior RankedEvidence
	current := rankedPair(s, raw, &prior)
	updated, _ := buildSituationWindow(generation, slot.Start, slot.End, prior)
	slot.Evidence.Objectives = updated.Evidence.Objectives
	slot.partialMap = updated.partialMap
	return current
}

func (h *situationHistory) observe(cur SituationWindow, phase string) SituationSummary {
	if !cur.validScope() {
		return SituationSummary{}
	}
	prev := h.byEnd[cur.Start%capacityFrames]
	h.byEnd[cur.End%capacityFrames] = cur
	return summarizeSituation(prev, cur, phase)
}

// The held header presents the same current assessment as the desktop.
// Incomplete evidence may still support a direction. Never announce a
// candidate reversal as confirmed, or promote a single axis to a team lead.
func (s SituationSummary) quickStatus() string {
	switch s.State {
	case "strongLead", "lead", "even", "deficit", "strongDeficit", "ahead", "behind":
		if s.Trend != "" {
			return s.State + ":" + s.Trend
		}
		return s.State
	}
	return ""
}
