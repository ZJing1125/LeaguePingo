package livegame

import (
	"encoding/json"
	"slices"
	"strings"
	"time"

	"leaguepingo/internal/guides"
)

type mayhemChoice struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type mayhemGuide struct {
	top     [3]mayhemChoice
	expires time.Time
}

func (r *Runner) publicAugments(s guides.State) mayhemGuide {
	g := s.Base
	if r.queue != 2400 || g == nil || s.Stale || s.Status == "disabled" || s.Query.Champion <= 0 || r.champion == "" ||
		!strings.EqualFold(bundledItems.Champions[s.Query.Champion], r.champion) || g.Query.Champion != s.Query.Champion ||
		s.Query.Mode != "aram-mayhem" || g.Query.Mode != s.Query.Mode || !sameSeason(g.Version, r.gamePatch) ||
		(g.AugmentsStatus != nil && g.AugmentsStatus.State != "ready") {
		return mayhemGuide{}
	}
	at := g.FetchedAt
	if g.AugmentsFetchedAt != nil {
		at = *g.AugmentsFetchedAt
	}
	if time.Since(at) < 0 || time.Since(at) >= 6*time.Hour {
		return mayhemGuide{}
	}
	out := mayhemGuide{expires: at.Add(6 * time.Hour)}
	// Preserve the publisher's order within a tier. No win rates or personal data.
	list := slices.Clone(g.Augments)
	slices.SortStableFunc(list, func(a, b guides.Augment) int { return a.Tier - b.Tier })
	n := 0
	for _, a := range list {
		if a.ID <= 0 || a.Name == "" || a.Tier < 0 || slices.ContainsFunc(out.top[:n], func(c mayhemChoice) bool { return c.ID == a.ID }) {
			continue
		}
		out.top[n] = mayhemChoice{a.ID, a.Name, a.Description}
		n++
		if n == len(out.top) {
			break
		}
	}
	return out
}

type mayhemBrief struct {
	Top    []mayhemChoice `json:"top,omitempty"`
	Self   *int           `json:"takedowns,omitempty"`
	Kills  *[2]int        `json:"kills,omitempty"`
	Enemy  int            `json:"enemy,omitempty"`
	Streak int            `json:"streak,omitempty"`
	Item   int            `json:"item,omitempty"`
}

func (r *Runner) mayhemProjection(s Snapshot, now time.Time) string {
	if r.queue != 2400 || s.Status != "active" || s.Mode != "hextech_aram" {
		return ""
	}
	var b mayhemBrief
	if now.Before(r.augments.expires) {
		for _, a := range r.augments.top {
			if a.ID > 0 {
				b.Top = append(b.Top, a)
			}
		}
	}
	w := &r.prepared.Recent
	if w.End-w.Start == previewSeconds && w.End == s.GameTime && w.Samples >= 2 {
		if w.Self.KDAKnown {
			b.Self = &w.Self.Takedowns
		}
		if v := quickWindow(w).TeamKills; v.Known {
			b.Kills = &[2]int{v.Allies, v.Opponents}
		}
		for i, g := range w.Opponents.Gear {
			if g.ChampionID <= 0 {
				continue
			}
			m := w.Opponents.members[i]
			streak, item := 0, 0
			if m.known && m.kills >= 2 && m.deaths == 0 {
				streak = m.kills
			}
			if g.Known {
				for _, id := range g.Added {
					it := bundledItems.Items[int(id)]
					if it.Purchasable && len(it.From) > 0 && len(it.Into) == 0 && it.SpecialRecipe == 0 && slices.Contains(it.Maps, 12) && !slices.Contains(g.Removed[:], id) && it.Total > bundledItems.Items[item].Total {
						item = int(id)
					}
				}
			}
			if streak > b.Streak || streak == b.Streak && item > 0 && b.Item == 0 {
				b.Enemy, b.Streak, b.Item = g.ChampionID, streak, item
			}
		}
	}
	if b.Top == nil && b.Self == nil && b.Kills == nil && b.Enemy == 0 && s.Builds.Status != "ready" {
		return ""
	}
	data, _ := json.Marshal(b)
	return string(data)
}
