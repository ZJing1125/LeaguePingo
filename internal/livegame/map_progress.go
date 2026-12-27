package livegame

import (
	"slices"
	"strconv"
	"strings"
)

// Two non-overlapping observation windows, one attribution per seat per
// window. This is evidence of repeated map play, never bonus fight credit.
type mapStep struct {
	resource, building conversionEvent
}

type mapProgress struct {
	prior, current [10]mapStep
}

// Exclude every possible overlap with a kill-to-objective or kill-to-tower
// conversion. Require a complete observed lookback even after reconnect.
func (s mapStep) separate(kills []killRecord) bool {
	for _, k := range kills {
		if k.at >= s.resource.at-objectiveConversionSeconds && k.at <= s.building.at {
			return false
		}
	}
	return true
}

func (c *contributionWindows) observeMapProgress(raw Raw, start, end float64) {
	p := &c.progress
	p.prior, p.current = p.current, [10]mapStep{}
	if !c.latest.recentKills.killsVerified() || len(c.sealedEvents) >= sealedEventLimit {
		return
	}
	anchor := start
	if !c.latest.previousKills.killsVerified() {
		p.prior = [10]mapStep{}
	} else {
		start = c.previousStart
	}
	// The events have already been sorted by the anonymous projection.
	var recent [10]conversionEvent
	first := max(anchor, start+objectiveConversionSeconds)
	k, j, last := 0, 0, -1.0
	for _, b := range raw.pushes {
		if b.at <= first || b.at > end || b.id < 0 || mapCategory(b.kind) != "structure" {
			continue
		}
		if _, seen := c.sealedEvents[b.id]; seen {
			continue
		}
		for ; k < len(raw.kills) && raw.kills[k].at <= b.at; k++ {
			last = raw.kills[k].at
		}
		for ; j < len(raw.objectives) && raw.objectives[j].at < b.at; j++ {
			r := raw.objectives[j]
			if _, seen := c.sealedEvents[r.id]; seen || r.at <= first || r.id < 0 || !isCoreObjective(r.kind) {
				continue
			}
			for i := range recent {
				if r.participants&(1<<i) != 0 {
					recent[i] = r
				}
			}
		}
		for i, r := range recent {
			if b.participants&(1<<i) != 0 && r.kind != "" && r.id != b.id &&
				r.at > last+objectiveConversionSeconds && b.at-r.at <= quietSeconds {
				p.current[i] = mapStep{r, b}
			}
		}
	}
	p.recheck(raw)
}

func (s mapStep) valid(raw Raw) bool {
	if s.resource.kind == "" {
		return false
	}
	// Reject ID reuse across categories, even if one record still matches.
	var resource, building bool
	for _, list := range [][]conversionEvent{raw.objectives, raw.pushes} {
		for _, e := range list {
			if e.id == s.resource.id || e.id == s.building.id {
				switch {
				case e == s.resource && !resource:
					resource = true
				case e == s.building && !building:
					building = true
				default:
					return false
				}
			}
		}
	}
	for _, k := range raw.kills {
		if k.id == s.resource.id || k.id == s.building.id {
			return false
		}
	}
	return resource && building && s.separate(raw.kills)
}

// Retractions are sticky within the closed window, including same-second
// corrections. A missing link cannot be replaced while showing this pair.
func (p *mapProgress) recheck(raw Raw) {
	for _, steps := range []*[10]mapStep{&p.prior, &p.current} {
		for i, s := range steps {
			if s.resource.kind != "" && !s.valid(raw) {
				steps[i] = mapStep{}
			}
		}
	}
}

type progressSummary struct {
	Start     int    `json:"start"`
	End       int    `json:"end"`
	Allies    string `json:"allies,omitempty"`
	Opponents string `json:"opponents,omitempty"`
}

func (c *contributionWindows) mapSummary(now int) progressSummary {
	s := &c.latest.Summary
	if !s.HasPrevious || s.Previous.End != s.Recent.Start || now <= s.Recent.End || now-s.Recent.End > previewSeconds {
		return progressSummary{}
	}
	var allies, opponents []string
	var seen [10]int
	for i, current := range c.progress.current {
		previous := c.progress.prior[i]
		if previous.resource.kind == "" || current.resource.kind == "" ||
			current.resource.at-previous.building.at <= objectiveConversionSeconds {
			continue
		}
		player := c.previous.Seats[i]
		if player.ChampionID <= 0 || player.ChampionID > 9999 || slices.Contains(seen[:i], player.ChampionID) {
			return progressSummary{}
		}
		seen[i] = player.ChampionID
		if player.Allied {
			allies = append(allies, strconv.Itoa(player.ChampionID))
		} else {
			opponents = append(opponents, strconv.Itoa(player.ChampionID))
		}
	}
	if len(allies)+len(opponents) == 0 {
		return progressSummary{}
	}
	return progressSummary{s.Previous.Start, s.Recent.End, strings.Join(allies, ","), strings.Join(opponents, ",")}
}
