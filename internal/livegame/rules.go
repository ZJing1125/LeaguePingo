package livegame

import "slices"

// Rules must be selected for a verified patch, queue and map by the owner.
// No current-season defaults are inferred from old API examples.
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

// Rules never cross queues, even when map and gameMode match (480 may
// report CLASSIC). Register each independently verified queue explicitly.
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
	m := make(map[RuleScope][]ObjectiveRule, len(sets))
	for _, set := range sets {
		scope := RuleScope{Patch: patch(set.Scope.Patch), MapNumber: set.Scope.MapNumber, Mode: set.Scope.Mode}
		if scope.Patch == "" || mode(scope.MapNumber, scope.Mode, scope.QueueID) != "rift" || len(set.Rules) == 0 {
			continue
		}
		if _, duplicate := m[scope]; duplicate {
			m[scope] = nil
			continue
		}
		m[scope] = cloneRules(set.Rules)
	}
	return RuleRegistry{sets: m}
}

// DefaultRuleRegistry stays empty until R3.04 completes real-client verification
// across all major epic timers (Dragon/Soul/Elder, Herald-to-Baron, Baron respawn).
func DefaultRuleRegistry() RuleRegistry {
	return RuleRegistry{}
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
	rules := r.sets[RuleScope{QueueID: queue, Patch: p, MapNumber: mapNumber, Mode: gameMode}]
	if len(rules) == 0 {
		return nil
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
