package livegame

import "slices"

// A zero respawn denotes a single spawn.
type ObjectiveRule struct {
	Key            string
	Label          string
	KillEventNames []string
	FirstSpawnSec  int
	RespawnSec     int
	RetireAtSec    int
	// StopAfterKills halts timer generation once matched kills reach this cap
	// (e.g., post-Soul Dragon -> Elder transition where respawn rules change).
	StopAfterKills int
}

// Exact overrides and season defaults both include the queue and game mode.
type RuleScope struct {
	QueueID   int
	Patch     string
	MapNumber int
	Mode      string
}

type RuleSet struct {
	Scope RuleScope
	Rules []ObjectiveRule
}

type RuleRegistry struct {
	sets map[RuleScope][]ObjectiveRule
}

func NewRuleRegistry(sets ...RuleSet) RuleRegistry {
	m := DefaultRuleRegistry().sets
	for _, set := range sets {
		scope := set.Scope
		scope.Patch = patch(scope.Patch)
		if scope.Patch == "" || mode(scope.MapNumber, scope.Mode, scope.QueueID) != "rift" {
			continue
		}
		if _, duplicate := m[scope]; duplicate || !validRules(set.Rules) {
			m[scope] = nil
			continue
		}
		m[scope] = cloneRules(set.Rules)
	}
	return RuleRegistry{sets: m}
}

// Season defaults are limited to the listed CLASSIC queues. A scoped
// override may replace all clocks for a particular patch.
func DefaultRuleRegistry() RuleRegistry {
	rules := []ObjectiveRule{
		{Key: "dragon", Label: "小龙", KillEventNames: []string{"DragonKill"}, FirstSpawnSec: 300, RespawnSec: 300, StopAfterKills: 4},
		{Key: "baron", Label: "大龙", KillEventNames: []string{"BaronKill"}, FirstSpawnSec: 1200, RespawnSec: 360},
		{Key: "herald", Label: "峡谷先锋", KillEventNames: []string{"HeraldKill"}, FirstSpawnSec: 900, RetireAtSec: 1185, StopAfterKills: 1},
		{Key: "grubs", Label: "虚空巢虫", KillEventNames: []string{"HordeKill", "VoidGrubKill"}, FirstSpawnSec: 480, RetireAtSec: 885, StopAfterKills: 1},
	}
	reg := RuleRegistry{sets: make(map[RuleScope][]ObjectiveRule)}
	for _, queue := range []int{420, 440, 400, 430, 480} {
		reg.sets[RuleScope{QueueID: queue, MapNumber: 11, Mode: "CLASSIC"}] = rules
	}
	return reg
}

func validRules(rules []ObjectiveRule) bool {
	keys := make(map[string]bool)
	events := make(map[string]bool)
	for _, rule := range rules {
		if rule.Key == "" || keys[rule.Key] || rule.Label == "" || len(rule.KillEventNames) == 0 ||
			rule.FirstSpawnSec <= 0 || rule.RespawnSec < 0 || rule.RespawnSec == 0 && rule.StopAfterKills != 1 || rule.StopAfterKills < 0 ||
			rule.RetireAtSec != 0 && rule.RetireAtSec <= rule.FirstSpawnSec {
			return false
		}
		keys[rule.Key] = true
		for _, name := range rule.KillEventNames {
			if name == "" || events[name] {
				return false
			}
			events[name] = true
		}
	}
	return len(rules) > 0
}

func cloneRules(rules []ObjectiveRule) []ObjectiveRule {
	out := slices.Clone(rules)
	for i := range out {
		out[i].KillEventNames = slices.Clone(out[i].KillEventNames)
	}
	return out
}

func (r RuleRegistry) Lookup(gamePatch string, mapNumber int, gameMode string, queue int) []ObjectiveRule {
	if len(r.sets) == 0 || mapNumber <= 0 || gameMode == "" {
		return nil
	}
	p := patch(gamePatch)
	if p == "" {
		return nil
	}
	scope := RuleScope{QueueID: queue, Patch: p, MapNumber: mapNumber, Mode: gameMode}
	rules, exact := r.sets[scope]
	if !exact {
		scope.Patch = ""
		rules = r.sets[scope]
	}
	return cloneRules(rules)
}

type ObjectiveCard struct {
	Key          string `json:"key"`
	Label        string `json:"label"`
	State        string `json:"state"`
	RemainingSec int    `json:"remainingSec"`
	Urgent       bool   `json:"urgent"`
}
