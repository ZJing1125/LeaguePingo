package livegame

import (
	"time"

	"leaguepingo/internal/core"
)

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
