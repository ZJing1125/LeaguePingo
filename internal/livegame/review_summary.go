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
	store      *core.LiveReviewStore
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
		*m = liveReviewMemory{store: &r.reviewStore, connection: r.connection, game: r.game, episodes: make(map[reviewEpisode]reviewProof)}
	}
	changed := false
	for i, v := range live {
		wins := r.contributions.ledger.wins[i]
		if len(wins) < 2 || r.contributions.rotation.visible&(1<<i) == 0 {
			continue
		}
		key := reviewEpisode{v.champion, wins[0].fight, v.team == team}
		entry, known := m.episodes[key]
		oldSurprise := entry.surprise
		// A second verified route can arrive without another fight.
		if !slices.EqualFunc(entry.wins, wins, func(a, b coreEvidence) bool {
			return a.fight == b.fight && a.target == b.target && a.fallback == b.fallback
		}) {
			entry.wins = slices.Clone(wins)
		}
		entry.surprise = key.allied && pair != nil && pair.allies.isSurprise(v.champion)
		m.episodes[key] = entry
		if !known || oldSurprise != entry.surprise {
			changed = true
		}
	}
	if changed {
		m.publish()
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

	changed := false
	for k, v := range m.episodes {
		kept := v.wins[:0]
		for _, e := range v.wins {
			if updated, ok := index.reconcile(e); ok {
				kept = append(kept, updated)
			}
		}
		if len(kept) == len(v.wins) {
			continue
		}
		changed = true
		delete(m.episodes, k)
		if len(kept) >= 2 {
			v.wins = kept
			k.firstFight = kept[0].fight
			m.episodes[k] = v
		}
	}
	if changed {
		m.publish()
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

func (r *Runner) ReviewStore() *core.LiveReviewStore { return &r.reviewStore }

func (r *Runner) resetReviewLocked() {
	r.reviewMem = liveReviewMemory{}
	r.reviewStore.Publish(0, 0, nil)
}

// A later withdrawal also applies to a previously retired core. It can
// invalidate an opening comparison without undoing verified live wins.
func (m *liveReviewMemory) retractSurprises(h *handoff) {
	changed := false
	for key, v := range m.episodes {
		if v.surprise && !h.isSurprise(key.champion) {
			v.surprise = false
			m.episodes[key] = v
			changed = true
		}
	}
	if changed {
		m.publish()
	}
}

func (m *liveReviewMemory) publish() {
	ally, enemy, surprise := map[int]bool{}, map[int]bool{}, map[int]bool{}
	for k, v := range m.episodes {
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
		out = nil
	}
	m.store.Publish(m.connection, m.game, out)
}
