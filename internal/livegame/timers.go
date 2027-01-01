package livegame

import (
	"fmt"
	"math"
	"strings"
)

// eventsComplete verifies that the Live Client event log is intact before
// trusting respawn math. A truncated feed after reconnect (missing GameStart
// once now >= 60s) or malformed/duplicate IDs must fail closed to unverified.
func eventsComplete(now int, events []Event) bool {
	if now < 0 || len(events) > 2048 {
		return false
	}
	seen := make(map[int]bool, len(events))
	hasStart := false
	for _, e := range events {
		if e.ID < 0 || seen[e.ID] || e.Time < 0 || math.IsNaN(e.Time) || e.Time >= float64(now)+1 {
			return false
		}
		seen[e.ID] = true
		if e.Name == "GameStart" {
			if hasStart || e.Time >= 60 {
				return false
			}
			hasStart = true
		}
	}
	return now < 60 || hasStart
}

func timers(now int, events []Event, rules []ObjectiveRule) []ObjectiveCard {
	return timersAt(float64(now), Raw{Events: rawEvents{events}}, rules)
}

// Retain subsecond time so a 443.7 sample includes a kill at 443.4.
func timersAt(sample float64, raw Raw, rules []ObjectiveRule) []ObjectiveCard {
	events := raw.Events.Events
	now := int(sample)
	if now < 0 {
		return []ObjectiveCard{}
	}
	cards := make([]ObjectiveCard, 0, len(rules))
	for _, rule := range rules {
		if rule.FirstSpawnSec <= 0 || rule.RespawnSec < 0 {
			continue
		}
		if rule.Key == "dragon" && rule.StopAfterKills == 0 {
			switch raw.dragonPhase() {
			case "unknown":
				continue
			case "elder":
				rule.Key, rule.Label, rule.RespawnSec = "elder", "远古巨龙", 360
			case "ally":
				rule.Label = "小龙（我方魂点）"
			case "enemy":
				rule.Label = "小龙（敌方魂点）"
			case "both":
				rule.Label = "小龙（双方魂点）"
			}
		}
		due := rule.FirstSpawnSec
		seen := map[int]bool{}
		last := -1.0
		matched := 0
		for _, event := range events {
			if event.ID < 0 || seen[event.ID] || event.Time < 0 || event.Time > sample || math.IsNaN(event.Time) {
				continue
			}
			seen[event.ID] = true
			for _, alias := range rule.KillEventNames {
				if event.Name == alias {
					matched++
					if event.Time > last {
						last = event.Time
					}
					break
				}
			}
		}
		if rule.StopAfterKills > 0 && matched >= rule.StopAfterKills {
			continue
		}
		state := "upcoming"
		if last >= 0 {
			due = int(math.Ceil(last)) + rule.RespawnSec
			state = "respawning"
		}
		remaining := due - now
		if remaining <= 0 {
			state = "alive"
			remaining = 0
		}
		if rule.RetireAtSec > 0 && now >= rule.RetireAtSec {
			state = "retired"
			remaining = 0
		}
		cards = append(cards, ObjectiveCard{rule.Key, rule.Label, state, remaining, remaining > 0 && (remaining <= 45 || remaining <= 60 && (rule.Key == "elder" || strings.Contains(rule.Label, "魂点")))})
	}
	return cards
}

// Public last hits only. A structure within 60s is a sequence, not a
// causal claim. A second epic starts a new opportunity; a push counts once.
func resourceHistory(raw Raw) (string, string) {
	type record struct {
		dragon, baron, herald, grubs, push, elder int
		at                                        float64
	}
	var sides [2]record
	var last float64
	elder := false
	for _, e := range raw.Events.Events {
		if e.Time < last {
			return "", ""
		}
		last = e.Time
		if e.Name == "DragonKill" && strings.EqualFold(raw.dragonTypes[e.ID], "Elder") {
			elder = true
		}
		var side *record
		switch raw.mapSides[e.ID] {
		case "self", "allies":
			side = &sides[0]
		case "opponents":
			side = &sides[1]
		default:
			continue
		}
		switch e.Name {
		case "DragonKill":
			if elder || sides[0].dragon == 4 || sides[1].dragon == 4 {
				side.elder++
			} else {
				side.dragon++
			}
		case "BaronKill":
			side.baron++
		case "HeraldKill":
			side.herald++
		case "HordeKill", "VoidGrubKill":
			side.grubs++
			continue
		case "TurretKilled", "InhibKilled":
			if side.at > 0 && e.Time > side.at && e.Time-side.at <= 60 {
				side.push++
				side.at = 0
			}
			continue
		default:
			continue
		}
		side.at = e.Time
	}
	var lines []string
	var brief string
	labels := [...]string{"小龙", "大龙", "先锋", "巢虫", "远古巨龙"}
	var counts [2][5]int
	for i, side := range sides {
		counts[i] = [5]int{side.dragon, side.baron, side.herald, side.grubs, side.elder}
	}
	for _, i := range []int{4, 0, 1, 2, 3} {
		if counts[0][i]+counts[1][i] > 0 {
			brief = fmt.Sprintf("已确认%s %d : %d", labels[i], counts[0][i], counts[1][i])
			break
		}
	}
	for i, side := range sides {
		var parts []string
		for j, n := range counts[i] {
			if n > 0 {
				parts = append(parts, fmt.Sprintf("%s×%d", labels[j], n))
			}
		}
		if side.push > 0 {
			parts = append(parts, fmt.Sprintf("控龙或先锋后60秒内推进%d次", side.push))
		}
		if len(parts) > 0 {
			lines = append(lines, [2]string{"我方", "敌方"}[i]+strings.Join(parts, "、"))
		}
	}
	if point := map[string]string{"ally": "我方龙魂听牌", "enemy": "敌方龙魂听牌", "both": "双方龙魂听牌"}[raw.dragonPhase()]; point != "" {
		lines = append(lines, point)
		brief = point
	}
	if len(lines) == 0 {
		return "", ""
	}
	return "已确认资源 · " + strings.Join(lines, " / "), brief
}

func (d *Decision) resourceWindow(s Snapshot, role string) {
	if s.Status != "active" || s.Mode != "rift" || s.RulesStatus != "configured" {
		return
	}
	d.Resources = s.resources
	d.resourceLabel, d.resourceSeconds = s.resourceBrief, 0
	var next ObjectiveCard
	for _, card := range s.Timers {
		if card.State != "upcoming" && card.State != "respawning" || card.RemainingSec <= 0 || card.RemainingSec > 60 {
			continue
		}
		if next.RemainingSec == 0 || card.RemainingSec < next.RemainingSec {
			next = card
		}
	}
	if next.RemainingSec == 0 {
		return
	}
	d.resourceLabel, d.resourceSeconds = next.Label, next.RemainingSec
	lead := "准备"
	if next.Urgent {
		lead = "临近"
	}
	note := fmt.Sprintf("%s%d秒 · %s", next.Label, next.RemainingSec, lead)
	if role == "jungle" || role == "support" || role == "mid" {
		if d.Priority != "threat" {
			d.Headline = note
		}
		d.Priority = "resource"
	}
	if d.Headline != note {
		if d.Resources != "" {
			note += " · " + d.Resources
		}
		d.Resources = note
	}
}

// Missing attribution can leave multiple legal scores. Never label a soul
// point or switch the interval unless the available record establishes it.
func (raw Raw) dragonPhase() string {
	a, b, total := 0, 0, 0
	elder := false
	last := -1.0
	for _, e := range raw.Events.Events {
		if e.Name != "DragonKill" {
			continue
		}
		if e.Time <= last {
			return "unknown"
		}
		last = e.Time
		kind := raw.dragonTypes[e.ID]
		if strings.EqualFold(kind, "Elder") {
			elder = true
			continue
		}
		if elder {
			if kind != "" {
				return "unknown"
			}
			continue
		}
		total++
		switch raw.mapSides[e.ID] {
		case "self", "allies":
			a++
		case "opponents":
			b++
		}
		elder = a == 4 || b == 4
	}
	if elder {
		return "elder"
	}
	if total != a+b && total >= 4 {
		return "unknown"
	}
	if a == 3 && b == 3 {
		return "both"
	}
	if a == 3 {
		return "ally"
	}
	if b == 3 {
		return "enemy"
	}
	return "elemental"
}
