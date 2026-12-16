package livegame

// episodeClaim is a replay annotation, not a 2999 event. A group spans the
// entire fight, including records in earlier windows. Only a verified end
// can assign it to (Start, End]. Group IDs are local to a continuous segment.
type episodeClaim struct {
	generation, segment, group uint64
	start, end                 int
	complete                   bool
	allied                     bool
	champion                   int
	path                       route
}

type episodeReplay struct {
	team              *handoff
	segment, revision uint64
	consumed          map[uint64]bool
}

type episodeBounds struct {
	start, end int
	conflict   bool
}

// Validate the whole set before attributing anything. Disagreement about
// the same group's boundaries invalidates it for every participant.
func closedGroups(c ClosedContribution, claims []episodeClaim) map[uint64]episodeBounds {
	groups := make(map[uint64]episodeBounds)
	for _, v := range claims {
		if v.generation != c.Generation || v.segment != c.Segment || v.group == 0 {
			continue
		}
		b := episodeBounds{start: v.start, end: v.end, conflict: !v.complete || v.start < 0 || v.end < v.start}
		if old, ok := groups[v.group]; ok && old != b {
			b.conflict = true
		}
		groups[v.group] = b
	}
	return groups
}

// The caller supplies player assessments without route IDs. Repeated
// polling, multiple participants and several routes share one episode.
// A second, independent episode in the same window still counts only once
// toward continuity for a given route.
func (r *episodeReplay) apply(c ClosedContribution, assessments []carryWindow, claims []episodeClaim) bool {
	h := r.team
	w := &c.Summary.Recent
	if h == nil || c.Generation != h.generation || c.Segment == 0 || c.Revision <= r.revision ||
		c.Summary.Mode != "rift" || w.Start < h.end || w.End <= w.Start || len(assessments) > 5 ||
		r.segment != 0 && c.Segment != r.segment {
		return false
	}
	side := &w.Opponents
	if h.allied {
		side = &w.Allies
	}
	batch := make([]carryWindow, len(assessments))
	copy(batch, assessments)
	byID := make(map[int]*carryWindow)
	for i := range batch {
		a := &batch[i]
		if _, ok := h.seats[a.champion]; !ok || side.index(a.champion) < 0 || byID[a.champion] != nil ||
			a.allied != h.allied || a.generation != c.Generation || a.mode != "rift" || a.start != w.Start || a.end != w.End {
			return false
		}
		for j := range a.proofs {
			a.proofs[j].group = 0
		}
		byID[a.champion] = a
	}
	groups := closedGroups(c, claims)
	for _, v := range claims {
		b, ok := groups[v.group]
		a := byID[v.champion]
		if !ok || b.conflict || b.end <= w.Start || b.end > w.End || r.consumed[v.group] ||
			v.generation != c.Generation || v.segment != c.Segment || v.allied != h.allied || v.path >= routeCount || a == nil {
			continue
		}
		proof := &a.proofs[v.path]
		if proof.group == 0 || v.group < proof.group {
			proof.group = v.group
		}
	}
	h.advance(c.Generation, w.Start, w.End, batch)
	if r.consumed == nil {
		r.consumed = make(map[uint64]bool)
	}
	for id, b := range groups {
		if b.end <= w.End && !b.conflict {
			r.consumed[id] = true
		}
	}
	r.segment, r.revision = c.Segment, c.Revision
	return true
}
