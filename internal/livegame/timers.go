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
	return timersAt(float64(now), events, rules)
}

// Retain subsecond time so a 443.7 sample includes a kill at 443.4.
func timersAt(sample float64, events []Event, rules []ObjectiveRule) []ObjectiveCard {
	now := int(sample)
	if now < 0 {
		return []ObjectiveCard{}
	}
	cards := make([]ObjectiveCard, 0, len(rules))
	for _, rule := range rules {
		if rule.FirstSpawnSec <= 0 || rule.RespawnSec < 0 {
			continue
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
		cards = append(cards, ObjectiveCard{rule.Key, rule.Label, state, remaining, remaining > 0 && remaining <= 45})
	}
	return cards
}

// Public last hits only. A structure within 60s is a sequence, not a
// causal claim. A second epic starts a new opportunity; a push counts once.
func resourceHistory(raw Raw) string {
	type record struct {
		dragon, baron, herald, grubs, push int
		at                                 float64
	}
	var sides [2]record
	var last float64
	for _, e := range raw.Events.Events {
		if e.Time < last {
			return ""
		}
		last = e.Time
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
			side.dragon++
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
	for i, side := range sides {
		var parts []string
		for j, n := range []int{side.dragon, side.baron, side.herald, side.grubs} {
			if n > 0 {
				parts = append(parts, fmt.Sprintf("%s×%d", [...]string{"小龙", "大龙", "先锋", "巢虫"}[j], n))
			}
		}
		if side.push > 0 {
			parts = append(parts, fmt.Sprintf("控龙或先锋后60秒内推进%d次", side.push))
		}
		if len(parts) > 0 {
			lines = append(lines, [2]string{"我方", "敌方"}[i]+strings.Join(parts, "、"))
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return "已确认资源 · " + strings.Join(lines, " / ")
}

func (d *Decision) resourceWindow(s Snapshot, role string) {
	if s.Status != "active" || s.Mode != "rift" || s.RulesStatus != "configured" {
		return
	}
	d.Resources = s.resources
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
