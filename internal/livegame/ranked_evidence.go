package livegame

// RankedEvidence contains observations only. Missing resources have no
// inferred owner. Levels do not estimate gold or composition scaling.
type RankedEvidence struct {
	Levels      GapFact `json:"levels"`
	Kills       GapFact `json:"kills"`
	Resource    string  `json:"resource,omitempty"`
	ResourceAt  int     `json:"resourceAt,omitempty"`
	Structure   string  `json:"structure,omitempty"`
	StructureAt int     `json:"structureAt,omitempty"`
}

type GapFact struct {
	End        int  `json:"end"`
	Start      int  `json:"start"`
	Known      bool `json:"known"`
	Comparable bool `json:"comparable"`
}

func gapFact(g TeamGap) GapFact {
	if !g.EndKnown {
		return GapFact{}
	}
	f := GapFact{End: g.End, Known: true}
	if g.Movement != GapUnknown {
		f.Start = g.Start
		f.Comparable = true
	}
	return f
}

func rankedEvidence(s Summary, events []Event) RankedEvidence {
	if s.Mode != "rift" || s.Recent.End-s.Recent.Start < previewSeconds {
		return RankedEvidence{}
	}
	base := RankedEvidence{Kills: gapFact(s.RiftGaps.Kills), Levels: gapFact(s.RiftGaps.Levels)}
	if len(events) > 2048 {
		return base
	}
	out := base
	seen := make(map[int]bool, len(events))
	var resource, structure float64
	for _, e := range events {
		if e.ID < 0 || seen[e.ID] {
			return base
		}
		seen[e.ID] = true
		if e.Time <= float64(s.Recent.Start) || e.Time > float64(s.Recent.End) {
			continue
		}
		switch e.Name {
		case "DragonKill", "BaronKill", "HeraldKill", "HordeKill", "VoidGrubKill":
			if e.Time > resource {
				resource = e.Time
				out.Resource = e.Name
				out.ResourceAt = int(e.Time)
			}
		case "TurretKilled", "InhibKilled":
			if e.Time > structure {
				structure = e.Time
				out.Structure = e.Name
				out.StructureAt = int(e.Time)
			}
		}
	}
	return out
}
