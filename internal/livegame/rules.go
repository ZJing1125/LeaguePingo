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

// RuleScope binds a verified objective rule set to an exact major.minor patch,
// map number and queue ID. Cross-patch or cross-queue fallback is forbidden.
type RuleScope struct {
	Patch     string
	MapNumber int
	QueueID   int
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
		scope := RuleScope{Patch: patch(set.Scope.Patch), MapNumber: set.Scope.MapNumber, QueueID: set.Scope.QueueID}
		if scope.Patch == "" || scope.MapNumber <= 0 || scope.QueueID <= 0 || len(set.Rules) == 0 {
			continue
		}
		m[scope] = slices.Clone(set.Rules)
	}
	return RuleRegistry{sets: m}
}

// DefaultRuleRegistry stays empty until R3.04 completes real-client verification
// across ranked queues (420/440) and late-game transitions (Baron/Herald/Elder).
func DefaultRuleRegistry() RuleRegistry {
	return RuleRegistry{}
}

func (r RuleRegistry) Lookup(gamePatch string, mapNumber, queueID int) []ObjectiveRule {
	if len(r.sets) == 0 || mapNumber <= 0 || queueID <= 0 {
		return nil
	}
	p := patch(gamePatch)
	if p == "" {
		return nil
	}
	rules := r.sets[RuleScope{Patch: p, MapNumber: mapNumber, QueueID: queueID}]
	if len(rules) == 0 {
		return nil
	}
	return slices.Clone(rules)
}

type ObjectiveCard struct {
	Key          string `json:"key"`
	Label        string `json:"label"`
	State        string `json:"state"`
	RemainingSec int    `json:"remainingSec"`
	Urgent       bool   `json:"urgent"`
}
