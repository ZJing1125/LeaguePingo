package livegame

import (
	"leaguepingo/frontend/src/assets/game"
	"leaguepingo/internal/core"
	"slices"
	"strings"
)

// The two sides are rebuilt from the same frame. Opening expectations
// never become confirmed finishers merely because time passed.
type Decision struct {
	Resources       string `json:"resources,omitempty"`
	Personal        string `json:"personal,omitempty"`
	Priority        string `json:"priority,omitempty"`
	Allies          string `json:"allies,omitempty"`
	Enemies         string `json:"enemies,omitempty"`
	Headline        string `json:"headline,omitempty"`
	damage          string
	resourceLabel   string
	resourceSeconds int
}

type formation struct {
	physical, magic, front, known, late, early int
	cores                                      []int
	structures, objectives                     int
}

func (f formation) concentrated() string {
	if f.physical >= 4 && f.magic == 0 {
		return "physical"
	}
	if f.magic >= 4 && f.physical == 0 {
		return "magic"
	}
	return ""
}

func readSide(live *roster, side optionalTeam, focus string, routes CoreRoutes) formation {
	var f formation
	ids := ConfirmedCoreIDs(focus)
	for _, p := range live {
		if p.team != side {
			continue
		}
		profile := game.Champion(p.champion)
		if profile.Damage == "" {
			continue
		}
		f.known++
		if profile.Frontline != "none" {
			f.front++
		}
		damage := bundledItems.inferDamageProfile(p.gear, p.gearKnown)
		if damage == "unknown" {
			damage = profile.Damage
		}
		switch damage {
		case "physical":
			f.physical++
		case "magic":
			f.magic++
		}
		curve := riftPriors.Champions[p.champion]
		if curve.Late > curve.Early {
			f.late++
		}
		if curve.Early > curve.Late {
			f.early++
		}
		if !slices.Contains(ids, p.champion) {
			continue
		}
		f.cores = append(f.cores, p.champion)
		for _, route := range routes {
			if route.ChampionID == p.champion {
				f.structures += route.Structures
				f.objectives += route.Objectives
			}
		}
	}
	return f
}

func (f formation) describe(ally bool, phase string) string {
	if f.known < 4 {
		return ""
	}
	var parts []string
	switch f.concentrated() {
	case "physical":
		parts = append(parts, "物理集中")
	case "magic":
		parts = append(parts, "魔法集中")
	}
	if f.front == 0 && f.known == 5 {
		parts = append(parts, "缺前排，正面接团容错低")
	}
	if f.front >= 2 && len(f.cores) >= 2 {
		parts = append(parts, "前排充足，可围绕多点输出接团")
	}
	if f.late-f.early >= 2 && phase != "late" {
		parts = append(parts, "后段发力")
	}
	if f.early-f.late >= 2 && phase == "early" {
		parts = append(parts, "前期强势")
	}
	var names []string
	for _, id := range f.cores {
		if name := core.ChampionName(id); name != "" {
			names = append(names, name)
		}
	}
	if len(names) > 0 && len(names) == len(f.cores) {
		label := []string{"", "单核", "双核", "多核"}[min(3, len(names))]
		if ally {
			label += " · 保护"
		} else {
			label += " · 注意"
		}
		parts = append(parts, label+strings.Join(names, "、"))
	}
	if f.structures >= 2 && f.structures > f.objectives {
		parts = append(parts, "核心多次转推塔")
	}
	if f.objectives >= 2 && f.objectives > f.structures {
		parts = append(parts, "核心多次转控资源")
	}
	return strings.Join(parts, " · ")
}

func teamDecision(live *roster, team optionalTeam, q QuickFacts, routes CoreRoutes, phase, role string) Decision {
	if team != 1 && team != 2 || phase == "" {
		return Decision{}
	}
	a := readSide(live, team, q.Focus[0], routes)
	b := readSide(live, 3-team, q.Focus[1], routes)
	d := Decision{Allies: a.describe(true, phase), Enemies: b.describe(false, phase), damage: b.concentrated()}
	if a.known < 4 || b.known < 4 || q.Growth != "" || q.Situation == "" {
		return d
	}
	switch role {
	case "support":
		if len(a.cores) == 1 {
			d.Headline = "我方单核，留好保护技能"
		}
	case "adc":
		if a.known == 5 && a.front == 0 {
			d.Headline = "我方缺前排，留出输出距离"
		}
	case "top":
		if phase != "early" && a.structures >= 2 && a.structures > a.objectives {
			d.Headline = "推进有成效，留意边线兵线"
		}
	case "mid", "jungle":
		if len(b.cores) >= 2 && phase != "early" {
			d.Headline = "敌方多核，留意多点威胁"
		} else if a.objectives >= 2 {
			d.Headline = "控资源有效，关注下一轮"
		}
	}
	return d
}

func enemyConcentration(live *roster) string {
	if live != nil {
		for _, s := range live {
			if s.self && (s.team == 1 || s.team == 2) {
				return readSide(live, 3-s.team, "", CoreRoutes{}).concentrated()
			}
		}
	}
	return ""
}
