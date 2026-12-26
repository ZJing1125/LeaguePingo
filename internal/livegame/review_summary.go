package livegame

import (
	"slices"

	"leaguepingo/internal/core"
)

type reviewEpisode struct {
	champion, firstFight int
	allied               bool
}

type reviewProof struct {
	wins     []coreEvidence
	surprise bool
}

type liveReviewMemory struct {
	connection uint64
	game       int64
	episodes   map[reviewEpisode]reviewProof
}

// Remember verified episodes, not strings formatted for a particular UI.
// A natural exit preserves the episode. A corrected event can still revoke it.
func (r *Runner) recordReviewFocusLocked(live *roster, team optionalTeam, pair *openingPair) {
	if r.connection == 0 || r.game <= 0 {
		return
	}
	m := &r.reviewMem
	if m.connection != r.connection || m.game != r.game {
		*m = liveReviewMemory{connection: r.connection, game: r.game, episodes: make(map[reviewEpisode]reviewProof)}
	}
	for i, v := range live {
		wins := r.contributions.ledger.wins[i]
		if len(wins) < 2 || r.contributions.rotation.visible&(1<<i) == 0 {
			continue
		}
		key := reviewEpisode{v.champion, wins[0].fight, v.team == team}
		entry := m.episodes[key]
		if len(entry.wins) != len(wins) {
			entry.wins = slices.Clone(wins)
		}
		entry.surprise = key.allied && pair != nil && pair.allies.isSurprise(v.champion)
		m.episodes[key] = entry
	}
}

func (h *handoff) isSurprise(id int) bool {
	if h == nil || !h.hasOpening {
		return false
	}
	s := h.seats[id]
	return s.history && !s.seeded
}

func (m *liveReviewMemory) revalidate(index evidenceIndex) {
	if len(m.episodes) == 0 || index.fights == nil {
		return
	}

	for k, v := range m.episodes {
		kept := slices.DeleteFunc(v.wins, func(e coreEvidence) bool { return !index.matches(e) })
		if len(kept) == len(v.wins) {
			continue
		}
		delete(m.episodes, k)
		if len(kept) >= 2 {
			v.wins = kept
			k.firstFight = kept[0].fight
			m.episodes[k] = v
		}
	}
}

func sortedIDs(m map[int]bool) []int {
	if len(m) == 0 {
		return nil
	}
	out := make([]int, 0, len(m))
	for id := range m {
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}

// ReviewSummary returns the verified in-game push/darkhorse champion IDs
// observed by Go livegame for the exact (connectionID, gameID) match.
func (r *Runner) ReviewSummary(connectionID uint64, gameID int64) *core.LiveReviewSummary {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed || connectionID == 0 || gameID <= 0 ||
		r.reviewMem.connection != connectionID || r.reviewMem.game != gameID {
		return nil
	}
	ally, enemy, surprise := map[int]bool{}, map[int]bool{}, map[int]bool{}
	for k, v := range r.reviewMem.episodes {
		if k.allied {
			ally[k.champion] = true
			if v.surprise {
				surprise[k.champion] = true
			}
		} else {
			enemy[k.champion] = true
		}
	}
	out := &core.LiveReviewSummary{AllyPushChampions: sortedIDs(ally), EnemyPushChampions: sortedIDs(enemy), AllySurpriseChampions: sortedIDs(surprise)}
	if len(out.AllyPushChampions) == 0 && len(out.EnemyPushChampions) == 0 && len(out.AllySurpriseChampions) == 0 {
		return nil
	}
	return out
}
