package livegame

import "math"

func timers(now int, events []Event, rules []ObjectiveRule) []ObjectiveCard {
	if now < 0 {
		return []ObjectiveCard{}
	}
	cards := make([]ObjectiveCard, 0, len(rules))
	for _, rule := range rules {
		if rule.FirstSpawnSec <= 0 || rule.RespawnSec <= 0 {
			continue
		}
		due := rule.FirstSpawnSec
		seen := map[int]bool{}
		last := -1.0
		matched := 0
		for _, event := range events {
			if event.ID < 0 || seen[event.ID] || event.Time < 0 || event.Time > float64(now) {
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
