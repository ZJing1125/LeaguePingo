package livegame

import "math"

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
		if e.ID < 0 || seen[e.ID] || e.Time < 0 {
			return false
		}
		seen[e.ID] = true
		if e.Name == "GameStart" {
			hasStart = true
		}
	}
	return now < 60 || hasStart
}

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
