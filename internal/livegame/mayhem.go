package livegame

import (
	"encoding/json"
	"slices"
	"strings"
	"time"

	"leaguepingo/frontend/src/assets/game"
	"leaguepingo/internal/guides"
)

type mayhemChoice struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Rarity      int    `json:"rarity,omitempty"`
	Linked      bool   `json:"linked,omitempty"`
	Description string `json:"description,omitempty"`
}

type mayhemGuide struct {
	top             [9]mayhemChoice
	picked          [4]int
	risks           [2]mayhemChoice
	expires         time.Time
	region, version string
	hero            int
}

func (r *Runner) publicAugments(s guides.State) mayhemGuide {
	g := s.Base
	if r.queue != 2400 || s.Query.Mode != "aram-mayhem" || s.Status == "disabled" ||
		s.Status == "idle" || s.Status == "unsupported" || r.champion == "" ||
		!strings.EqualFold(bundledItems.Champions[s.Query.Champion], r.champion) {
		return mayhemGuide{}
	}
	// Picks belong to the session. Only public rankings and warnings expire.
	out := mayhemGuide{hero: s.Query.Champion}
	copy(out.picked[:], s.Picked)
	if g == nil || s.Stale || s.Status == "failed" || g.Query.Champion != s.Query.Champion || g.Query.Mode != s.Query.Mode ||
		(g.Version != "" && !sameSeason(g.Version, r.gamePatch)) ||
		(g.AugmentsStatus != nil && g.AugmentsStatus.State != "ready") {
		return out
	}
	at := g.FetchedAt
	if g.AugmentsFetchedAt != nil {
		at = *g.AugmentsFetchedAt
	}
	if time.Since(at) < 0 || time.Since(at) >= 6*time.Hour {
		return out
	}
	out.expires, out.version, out.region = at.Add(6*time.Hour), patch(g.Version), guides.RegionUnknown
	if g.Ledger != nil {
		out.region = guides.NormalizeRegion(g.Ledger.ActualRegion)
	}
	// Preserve the publisher's order within a tier. No win rates or personal data.
	list := slices.Clone(g.Augments)
	slices.SortStableFunc(list, func(a, b guides.Augment) int { return a.Tier - b.Tier })
	out.rank(list)
	return out
}

type mayhemBrief struct {
	Flow    string         `json:"flow,omitempty"`
	Region  string         `json:"region,omitempty"`
	Version string         `json:"version,omitempty"`
	Hero    int            `json:"hero,omitempty"`
	Picked  []int          `json:"picked,omitempty"`
	Risks   []mayhemChoice `json:"risks,omitempty"`
	Items   []int          `json:"items,omitempty"`
	Top     []mayhemChoice `json:"top,omitempty"`
	Self    *int           `json:"takedowns,omitempty"`
	Kills   *[2]int        `json:"kills,omitempty"`
	Enemy   int            `json:"enemy,omitempty"`
	Streak  int            `json:"streak,omitempty"`
	Item    int            `json:"item,omitempty"`
}

func (r *Runner) mayhemProjection(s Snapshot, now time.Time, inv *inventory) string {
	if r.queue != 2400 || s.Status != "active" || s.Mode != "hextech_aram" {
		return ""
	}
	var b mayhemBrief
	b.Flow = s.MayhemStyle
	for _, id := range r.augments.picked {
		if id > 0 {
			b.Picked = append(b.Picked, id)
			b.Hero = r.augments.hero
		}
	}
	if now.Before(r.augments.expires) {
		for _, c := range r.augments.risks {
			if c.ID > 0 {
				b.Risks = append(b.Risks, c)
			}
		}
		if len(b.Risks) > 0 {
			b.Region, b.Version, b.Hero = r.augments.region, r.augments.version, r.augments.hero
		}
		for _, a := range r.augments.top {
			if a.ID > 0 {
				b.Region, b.Version, b.Hero = r.augments.region, r.augments.version, r.augments.hero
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
	if inv != nil && strings.EqualFold(inv.champion, r.champion) && b.Hero > 0 {
		b.Items = inv.items
	}
	if b.Top == nil && len(b.Picked)+len(b.Risks) == 0 && b.Self == nil && b.Kills == nil && b.Enemy == 0 && s.Builds.Status != "ready" {
		return ""
	}
	data, _ := json.Marshal(b)
	return string(data)
}

// Each mechanism in a pattern must come from a distinct card.
func matchTags(keys []string, ids []int, used int) bool {
	if len(keys) == 0 {
		return true
	}
	for i, id := range ids {
		if used&(1<<i) == 0 && slices.Contains(game.Mechanisms(id), keys[0]) && matchTags(keys[1:], ids, used|1<<i) {
			return true
		}
	}
	return false
}

func (g mayhemGuide) risky(id int) bool {
	keys := game.Mechanisms(id)
	resource, traits := game.MayhemHero(g.hero)
	if resource != "" && resource != "mana" && slices.Contains(keys, "mana") || slices.Contains(keys, "basic") && slices.Contains(traits, "ultimate") {
		return true
	}
	if slices.Contains(keys, "caster") && slices.Contains(traits, "attack") || slices.Contains(keys, "fragile") && game.Champion(g.hero).Frontline == "tank" || resource == "mana" && slices.Contains(keys, "manaCost") {
		return true
	}
	for _, p := range g.picked {
		if p == id {
			continue
		}
		tags := game.Mechanisms(p)
		if slices.Contains(tags, "basic") && slices.Contains(keys, "ultimate") || slices.Contains(tags, "ultimate") && slices.Contains(keys, "basic") {
			return true
		}
	}
	return false
}

// Resolve complete patterns in catalog priority order, independent of pick order.
func (g mayhemGuide) style() string {
	if g.picked[1] == 0 {
		return ""
	}
	var valid []int
	for _, id := range g.picked {
		if id > 0 && !g.risky(id) {
			valid = append(valid, id)
		}
	}
	for _, pattern := range game.MayhemPatterns() {
		if matchTags(pattern[1:], valid, 0) {
			return pattern[0]
		}
	}
	return ""
}

// Prefer a completed three-card pattern, then a pair, then a shared mechanism.
func (g mayhemGuide) linkStrength(id int) int {
	if g.picked[0] == 0 {
		return 0
	}
	picked := g.picked
	for i, p := range picked {
		if p > 0 && g.risky(p) {
			picked[i] = 0
		}
	}
	best := 0
	for _, key := range game.Mechanisms(id) {
		if best == 0 && matchTags([]string{key}, picked[:], 0) {
			best = 1
		}
		for _, pattern := range game.MayhemPatterns() {
			tags := pattern[1:]
			i := slices.Index(tags, key)
			if i < 0 || len(tags) <= best {
				continue
			}
			if matchTags(slices.Delete(slices.Clone(tags), i, i+1), picked[:], 0) {
				best = len(tags)
			}
		}
	}
	return best
}

func (g *mayhemGuide) rank(list []guides.Augment) {
	var choices []mayhemChoice
	best := map[int]int{}
	winner := map[int]int{}
	seen := map[int]bool{}
	risk := 0
	for _, a := range list {
		if a.ID <= 0 || a.Name == "" || a.Tier < 0 || seen[a.ID] || slices.Contains(g.picked[:], a.ID) {
			continue
		}
		seen[a.ID] = true
		c := mayhemChoice{ID: a.ID, Name: a.Name, Rarity: a.Rarity}
		if !game.KnownAugment(a.ID) {
			c.Description = a.Description
		}
		if g.risky(a.ID) {
			if risk < len(g.risks) {
				g.risks[risk] = c
				risk++
			}
			continue
		}
		// Ties keep the publisher's order. Only one highlight per quality.
		if a.Tier <= 2 && a.Rarity > 0 {
			if score := g.linkStrength(a.ID); score > best[a.Rarity] {
				best[a.Rarity], winner[a.Rarity] = score, a.ID
			}
		}
		choices = append(choices, c)
	}
	for i, c := range choices {
		choices[i].Linked = winner[c.Rarity] == c.ID
	}
	slices.SortStableFunc(choices, func(a, b mayhemChoice) int {
		if a.Linked == b.Linked {
			return 0
		}
		if a.Linked {
			return -1
		}
		return 1
	})
	counts := map[int]int{}
	n := 0
	for _, c := range choices {
		if counts[c.Rarity] >= 3 {
			continue
		}
		counts[c.Rarity]++
		g.top[n] = c
		n++
		if n == len(g.top) {
			break
		}
	}
}

func (r *Runner) projectMayhem(s *Snapshot, inv *inventory, now time.Time) {
	s.MayhemStyle = ""
	if r.queue == 2400 && s.Mode == "hextech_aram" && s.Status == "active" {
		s.MayhemStyle = r.augments.style()
	}
	s.Mayhem = r.mayhemProjection(*s, now, inv)
	r.quick.Mayhem = s.Mayhem
}
