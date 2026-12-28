package livegame

import (
	"encoding/json"
	"time"

	"leaguepingo/internal/core"
)

// Runner.mu owns both sources. The pending projection contains no account
// identifiers and is not usable until the anonymous live roster agrees.
type openingSession struct {
	pending, active *openingPair
	interrupted     bool
	recoveredRole   string // verified independently of opening-history continuity
}

func (r *Runner) observeOpeningLocked(s core.Snapshot) {
	if !liveAnalysisQueue(s.QueueID) || s.Phase != "InProgress" {
		r.opening.invalidate()
		return
	}
	// Candidate V5 grouping from plan 18. No lane or nickname fallback.
	pair := projectOpening(core.Snapshot{}, s, r.generation, carryPolicy{}, 10, 8)
	if pair == nil {
		r.opening.invalidate()
		return
	}
	// A new LCU roster revision can reveal previously hidden players.
	// Do not let the replacement inherit an old player's evidence.
	if old := r.opening.active; old != nil && old.allies.binding.revision != s.Generation {
		if old.allies.end != 0 || old.enemies.end != 0 {
			r.opening.invalidate()
			return
		}
		r.opening.active = nil
	}
	r.opening.pending = pair
	n := len(r.history.frames)
	if n == 0 {
		return
	}
	if !r.history.fresh(time.Now()) {
		r.opening.invalidate()
		return
	}
	r.opening.reconcile(&r.history.frames[(r.history.next+n-1)%n].seats)
}

func (o *openingSession) invalidate() {
	if o.active != nil {
		o.interrupted = true
	}
	o.active, o.pending = nil, nil
	o.recoveredRole = ""
}

func (o *openingSession) reconcile(live *roster) {
	if live == nil || o.active != nil && !o.active.matches(live) {
		o.invalidate()
		return
	}
	next := o.pending
	if next == nil {
		return
	}
	o.pending = nil
	if !next.matches(live) {
		o.invalidate()
		return
	}
	// A fresh roster match can restore the role after a gap. Opening
	// expectations and surprise comparisons must stay retired.
	if o.active == nil {
		if o.interrupted {
			o.recoveredRole = next.role
			return
		}
		o.active = next
		return
	}
	if o.active.allies.binding.revision != next.allies.binding.revision ||
		!o.active.allies.mergeOpening(next.allies) || !o.active.enemies.mergeOpening(next.enemies) {
		o.invalidate()
		return
	}
	o.active.role = next.role
}

func (o *openingSession) verifiedRole() string {
	if o.active != nil {
		return o.active.role
	}
	return o.recoveredRole
}

// Bind the final gameflow roster to one anonymous live roster. The caller
// must rebuild this projection after a roster or connection change.
// All account identifiers stay local to this projection.
func (r *Runner) bindOpening(draft, game core.Snapshot, allied bool, policy carryPolicy, gap, span float64) *handoff {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := len(r.history.frames)
	if !r.activeLocked(game) || n == 0 || !r.history.fresh(time.Now()) || r.history.mode != "rift" || r.latest.Status != "active" || r.latest.Mode != "rift" {
		return nil
	}
	last := &r.history.frames[(r.history.next+n-1)%n]
	if last.at != r.latest.GameTime {
		return nil
	}
	pair := projectOpening(draft, game, r.generation, policy, gap, span)
	if pair == nil || !pair.matches(&last.seats) {
		return nil
	}
	if allied {
		return pair.allies
	}
	return pair.enemies
}

type openingPair struct {
	role            string
	allies, enemies *handoff
	self            int
}

func (pair *openingPair) matches(live *roster) bool {
	var side optionalTeam
	for _, v := range live {
		if v.self {
			if v.champion != pair.self || side != 0 || v.team == 0 {
				return false
			}
			side = v.team
		}
	}
	if side == 0 {
		return false
	}
	for _, v := range live {
		h := pair.enemies
		if v.team == side {
			h = pair.allies
		}
		if _, ok := h.seats[v.champion]; !ok {
			return false
		}
	}
	return true
}

func projectOpening(draft, game core.Snapshot, generation uint64, policy carryPolicy, gap, span float64) *openingPair {
	if !game.Connected || game.Phase != "InProgress" || game.ConnectionID == 0 || game.GameID <= 0 ||
		game.RosterError != "" || !core.IsKnownPUUID(game.SelfKey) || len(game.Participants) != 10 ||
		mode(game.MapID, game.GameMode, game.QueueID) != "rift" || patch(game.GameVersion) == "" {
		return nil
	}
	history := draftHistory(draft, game)
	seen := map[string]bool{}
	var allies, enemies []core.Participant
	var self int
	var role string
	for _, p := range game.Participants {
		if p.Team != "ally" && p.Team != "enemy" || p.ChampionState != "selected" || p.ChampionID <= 0 ||
			p.ConnectionID != 0 && p.ConnectionID != game.ConnectionID {
			return nil
		}
		known := p.IdentityState == core.IdentityKnown && core.IsKnownPUUID(p.PUUID) && p.Key == p.PUUID
		if p.IdentityState == core.IdentityKnown && !known {
			return nil
		}
		if known {
			if seen[p.PUUID] {
				return nil
			}
			seen[p.PUUID] = true
		}
		isSelf := known && p.PUUID == game.SelfKey
		if isSelf && p.Team != "ally" {
			return nil
		}
		if isSelf {
			self = p.ChampionID
			if !p.Stale {
				switch p.Position {
				case "top", "jungle", "mid", "adc", "support":
					role = p.Position
				}
			}
		}
		// No fallback for a hidden identity, stale report or a current
		// negative result. Neither cell nor nickname participates in the join.
		if !known || p.Stale {
			p.Scout = nil
		} else if p.Scout == nil {
			if old, ok := history[p.PUUID]; ok && old.Team == p.Team {
				p.Scout = old.Scout
			}
		}
		if p.Team == "ally" {
			allies = append(allies, p)
		} else {
			enemies = append(enemies, p)
		}
	}
	if self == 0 {
		return nil
	}
	pair := &openingPair{role: role, self: self, allies: opening(allies, game.QueueID, generation, true, policy, gap, span), enemies: opening(enemies, game.QueueID, generation, false, policy, gap, span)}
	if pair.allies == nil || pair.enemies == nil {
		return nil
	}
	pair.allies.binding = openingBinding{connection: game.ConnectionID, game: game.GameID, queue: game.QueueID, revision: game.Generation, updated: game.UpdatedAt, gap: gap, span: span}
	pair.enemies.binding = pair.allies.binding
	return pair
}

func draftHistory(draft, game core.Snapshot) map[string]core.Participant {
	if !draft.Connected || draft.Phase != "ChampSelect" || draft.RosterError != "" ||
		owner(draft) != owner(game) || draft.Region != game.Region || draft.QueueID != game.QueueID ||
		draft.Generation >= game.Generation || draft.Generation == 0 ||
		draft.GameVersion != "" && patch(draft.GameVersion) != patch(game.GameVersion) {
		return nil
	}
	rows := make(map[string]core.Participant)
	for _, p := range draft.Participants {
		if p.IdentityState != core.IdentityKnown || !core.IsKnownPUUID(p.PUUID) {
			continue
		}
		if _, dup := rows[p.PUUID]; dup || p.Key != p.PUUID || p.ConnectionID != 0 && p.ConnectionID != draft.ConnectionID {
			return nil
		}
		if p.Stale {
			p.Scout = nil
		}
		rows[p.PUUID] = p
	}
	return rows
}

type openingBinding struct {
	connection, revision uint64
	game                 int64
	queue                int
	updated              time.Time
	gap, span            float64
}

// refresh consumes a complete snapshot on the same replay lane as advance.
// Never replace the handoff: interval evidence belongs to live play alone.
func (h *handoff) refresh(r *Runner, draft, game core.Snapshot) bool {
	b := h.binding
	if b.connection == 0 || game.ConnectionID != b.connection || game.GameID != b.game || game.QueueID != b.queue ||
		game.Generation != b.revision || !game.UpdatedAt.After(b.updated) {
		return false
	}
	next := r.bindOpening(draft, game, h.allied, h.policy, b.gap, b.span)
	if next == nil || next.generation != h.generation {
		return false
	}
	return h.mergeOpening(next)
}

func (h *handoff) mergeOpening(next *handoff) bool {
	for id := range h.seats {
		if _, ok := next.seats[id]; !ok {
			return false
		}
	}
	h.binding.updated = next.binding.updated
	if !h.settled {
		h.hasOpening = next.hasOpening
	}
	h.coverage = 0
	for id, s := range h.seats {
		fresh := next.seats[id]
		if !h.settled {
			s.history, s.expected, s.seeded = fresh.history, fresh.expected, fresh.seeded
		} else if !fresh.history {
			// A withdrawn history may revoke a comparison but can never demote
			// a live core. Do not recreate a baseline retrospectively.
			s.history = false
			if s.seeded {
				h.hasOpening = false
			}
		}
		if s.history {
			h.coverage++
		}
		h.seats[id] = s
	}
	if h.coverage < 3 {
		h.hasOpening = false
	}
	return true
}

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
