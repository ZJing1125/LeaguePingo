package livegame

import (
	"encoding/json"
	"time"

	"leaguepingo/internal/core"
)

// RoleCoverage is a per-game backend diagnostic. It never selects the role
// used by opening history, advice, feedback or the held frame.
type RoleCoverage struct {
	Agree, Conflict, LCUOnly, LiveOnly, Neither, Breaks int
}

type roleComparison struct {
	counts, before RoleCoverage
	last           int
	observing      bool
}

func livePosition(raw json.RawMessage) string {
	var role string
	if len(raw) > 32 || len(raw) == 0 || json.Unmarshal(raw, &role) != nil {
		return ""
	}
	switch role {
	case "TOP":
		return "top"
	case "JUNGLE":
		return "jungle"
	case "MID", "MIDDLE":
		return "mid"
	case "ADC", "BOTTOM":
		return "adc"
	case "UTILITY", "SUPPORT":
		return "support"
	}
	return ""
}

// A repeated 2999 game second replaces that observation. A separate LCU
// refresh alone cannot extend the lifetime or add an observation.
func (r *Runner) compareRoles(live string, second int, reset bool) {
	if r.queue != 420 && r.queue != 440 {
		return
	}
	m := &r.roles
	usable := len(r.history.frames) > 0 && r.history.mode == "rift"
	if reset || !usable {
		if m.observing {
			m.counts.Breaks++
		}
		m.observing = false
	}
	if !usable {
		return
	}
	if m.observing && m.last == second {
		m.counts = m.before
	}
	m.last, m.observing, m.before = second, true, m.counts
	lcu := r.opening.verifiedRole()
	switch {
	case lcu == "" && live == "":
		m.counts.Neither++
	case lcu == "":
		m.counts.LiveOnly++
	case live == "":
		m.counts.LCUOnly++
	case live == lcu:
		m.counts.Agree++
	default:
		m.counts.Conflict++
	}
}

func (r *Runner) RoleCoverageFor(current core.Snapshot) (RoleCoverage, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.activeLocked(current) || current.Phase != "InProgress" || !r.roles.observing || !r.history.fresh(time.Now()) || current.RosterError != "" {
		return RoleCoverage{}, false
	}
	for _, p := range current.Participants {
		if p.Key == current.SelfKey && p.PUUID == current.SelfKey && p.IdentityState == core.IdentityKnown && !p.Stale && p.Team == "ally" && p.ChampionState == "selected" {
			return r.roles.counts, true
		}
	}
	return RoleCoverage{}, false
}
