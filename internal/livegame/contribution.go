package livegame

// member contains only interval counts. Its index matches TeamSummary.Gear.
// It is scoped to a single side and never identifies an account.
type member struct {
	kills, takedowns, deaths int
	known, shareKnown        bool
}

// KillCoverage bounds the number of distinct team kills involving one or
// more selected champions. It says nothing about who initiated a fight.
type KillCoverage struct {
	TeamKills       int
	Min, Max        int
	Known, Conflict bool
}

func (t *TeamSummary) index(champion int) int {
	if champion > 0 {
		for i, g := range t.Gear {
			if g.ChampionID == champion {
				return i
			}
		}
	}
	return -1
}

// Coverage counts each team's kill once, even if every selected champion
// assisted. Different last hits are disjoint, but assists may overlap.
func (t *TeamSummary) Coverage(champions ...int) KillCoverage {
	total, ok := t.Kills.Value()
	if !ok || len(champions) == 0 || len(champions) > 5 {
		return KillCoverage{}
	}
	var seen [5]bool
	var kills, largest, participants int
	var missing bool
	for _, id := range champions {
		i := t.index(id)
		if i < 0 || seen[i] {
			return KillCoverage{}
		}
		seen[i] = true
		p := t.members[i]
		if !p.known {
			missing = true
			continue
		}
		n := p.takedowns
		kills += p.kills
		largest = max(largest, n)
		participants += n
	}
	if largest > total || kills > total {
		return KillCoverage{TeamKills: total, Conflict: true}
	}
	if missing {
		return KillCoverage{}
	}
	return KillCoverage{TeamKills: total, Min: max(kills, largest), Max: min(total, participants), Known: true}
}

// RiftActivity tracks a champion on one side across two adjacent windows.
// Missing observations do not demote a player or transfer credit to another.
func (s *Summary) RiftActivity(allied bool, champion int) ActivityChange {
	if s.Mode != "rift" || !s.HasPrevious {
		return ActivityChange{}
	}
	a, b := &s.Previous, &s.Recent
	left, right := &a.Opponents, &b.Opponents
	if allied {
		left, right = &a.Allies, &b.Allies
	}
	i, j := left.index(champion), right.index(champion)
	if i < 0 || j < 0 {
		return ActivityChange{}
	}
	return compareActivity(a, b, left, right, left.members[i], right.members[j])
}
