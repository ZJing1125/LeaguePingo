package livegame

import (
	"math/bits"
	"slices"
	"strings"

	"leaguepingo/internal/core"
)

type teamPlays struct{ anchors, towers, inhibitors uint16 }

// Count two distinct net-winning fights with multiple verified assists each.
// A conversion must include the same seat. No role, CS or damage threshold.
func anchorSeats(raw Raw, p *Period) uint16 {
	checks := checkedGroups(raw.kills, p, p.sampleStart, p.sampleEnd)
	if !checks.killsVerified() {
		return 0
	}
	var first, repeated, converted uint16
	for group, next := range fights(raw.kills) {
		last := group[len(group)-1].at
		if group[0].at <= p.sampleStart || last+quietSeconds > p.sampleEnd {
			continue
		}
		eligible := eligibleSeats(group, checks.uncertainAssists)
		var assisted, twice uint16
		for _, k := range group {
			a := k.participants &^ k.killer
			twice |= assisted & a
			assisted |= a
		}
		eligible &= twice
		if eligible == 0 {
			continue
		}
		repeated |= first & eligible
		first |= eligible
		for _, events := range [][]conversionEvent{raw.pushes, raw.objectives} {
			for _, e := range events {
				limit := quietSeconds
				if isCoreObjective(e.kind) {
					limit = objectiveConversionSeconds
				} else if mapCategory(e.kind) != "structure" {
					continue
				}
				if e.at > last && e.at <= last+float64(limit) && e.at <= p.sampleEnd && (next == 0 || e.at < next) {
					converted |= eligible & e.participants
				}
			}
		}
	}
	mask := repeated & converted
	for i, s := range p.Seats {
		if !s.ParticipationKnown || s.Participation < 0.6 || s.Assists <= s.Kills || s.Deaths > 1 {
			mask &^= 1 << i
		}
	}
	return mask
}

// Source decoder requires an explicit empty Assisters array for a singleton.
// Wait for the same quiet window on both sides, then retain the timestamp
// only while the full public event history still confirms it.
func (p *teamPlays) soloBuildings(m *liveReviewMemory, raw Raw, second int) {
	p.towers, p.inhibitors = 0, 0
	if raw.kills == nil || raw.roster == nil || (len(raw.Events.Events) != 0 && !eventsComplete(second, raw.Events.Events)) {
		return
	}
	var team optionalTeam
	for _, s := range raw.roster {
		if s.self {
			team = s.team
		}
	}
	if team == 0 {
		return
	}
	var nodes []core.JudgmentNode
	for _, e := range raw.pushes {
		if bits.OnesCount16(e.participants) != 1 || e.at < float64(m.firstSeen+quietSeconds) || e.at > float64(second-quietSeconds) {
			continue
		}
		idx := bits.TrailingZeros16(e.participants)
		if idx >= len(raw.roster) {
			continue
		}
		s := raw.roster[idx]
		if s.champion <= 0 || s.team == 0 || slices.ContainsFunc(raw.kills, func(k killRecord) bool {
			return k.at >= e.at-quietSeconds && k.at <= e.at+quietSeconds && (k.killer == 0 || bits.OnesCount16(k.participants) > 1)
		}) {
			continue
		}
		kind := "soloTower"
		if e.kind == "InhibKilled" {
			kind = "soloInhibitor"
		} else if e.kind != "TurretKilled" {
			continue
		}
		nodes = append(nodes, core.JudgmentNode{Second: int(e.at), Kind: kind, Team: reviewSide(s.team == team), ChampionID: s.champion})
		if e.at > float64(second-previewSeconds) {
			if kind == "soloTower" {
				p.towers |= e.participants
			} else {
				p.inhibitors |= e.participants
			}
		}
	}
	if !slices.Equal(m.solo, nodes) {
		m.solo = nodes
		m.publish()
	}
}

func (p teamPlays) project(q *QuickFacts, live *roster, role string) {
	if p == (teamPlays{}) {
		return
	}
	d := &q.Decision
	var team optionalTeam
	var me uint16
	for i, s := range live {
		if s.self {
			team, me = s.team, 1<<i
		}
	}
	if team == 0 {
		return
	}
	var allyAnchor, enemySolo bool
	for i, s := range live {
		bit := uint16(1 << i)
		name := core.ChampionName(s.champion)
		if s.champion <= 0 || name == "" {
			continue
		}
		text := &d.Allies
		if s.team != team {
			text = &d.Enemies
		}
		var tags []string
		if p.anchors&bit != 0 {
			tags = append(tags, "高参团支点（连续助攻并参与转化）")
			allyAnchor = allyAnchor || s.team == team
		}
		if p.towers&bit != 0 {
			tags = append(tags, "单人拆塔推进（无助攻）")
		}
		if p.inhibitors&bit != 0 {
			tags = append(tags, "单人摧毁水晶（无助攻）")
		}
		if (p.towers|p.inhibitors)&bit != 0 {
			enemySolo = enemySolo || s.team != team
		}
		if len(tags) > 0 {
			if *text != "" {
				*text += " · "
			}
			*text += name + " · " + strings.Join(tags, "、")
		}
	}
	if d.Priority != "" || q.Growth != "" {
		return
	}
	if d.Headline != "" && me&(p.anchors|(p.towers|p.inhibitors)) == 0 {
		return
	}
	switch {
	case (p.towers|p.inhibitors)&me != 0 && role == "top":
		d.Headline = "单人推进有效，留意参团窗口"
	case p.anchors&me != 0:
		d.Headline = "连续参战控图，节奏稳定"
	case role == "top" && enemySolo:
		d.Headline = "敌方近期单人推进，留意边线"
	case role == "jungle" && allyAnchor:
		d.Headline = "已有参战支点，关注资源衔接"
	case role == "mid" && enemySolo:
		d.Headline = "敌方近期单人推进，兼顾边线"
	case role == "adc" && allyAnchor:
		d.Headline = "我方持续参战控图，留好输出距离"
	case role == "support" && allyAnchor:
		d.Headline = "我方持续参战控图，留意核心保护"
	}
}
