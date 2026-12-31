package core

import (
	"slices"
	"sync/atomic"
)

// LiveReviewStore hands off one immutable anonymous summary without nesting
// the engine and live runner locks. Only the live runner publishes.
type LiveReviewStore struct {
	latest atomic.Pointer[liveReviewEntry]
}

type liveReviewEntry struct {
	connection uint64
	game       int64
	summary    LiveReviewSummary
}

func cloneJudgments(s LiveReviewSummary) LiveReviewSummary {
	s.Nodes = slices.Clone(s.Nodes)
	s.AllyPushChampions = slices.Clone(s.AllyPushChampions)
	s.EnemyPushChampions = slices.Clone(s.EnemyPushChampions)
	s.AllySurpriseChampions = slices.Clone(s.AllySurpriseChampions)
	return s
}

func (s *LiveReviewStore) Publish(connection uint64, game int64, summary *LiveReviewSummary) {
	if summary == nil || connection == 0 || game <= 0 {
		s.latest.Store(nil)
		return
	}
	s.latest.Store(&liveReviewEntry{connection, game, cloneJudgments(*summary)})
}

func (s *LiveReviewStore) Load(connection uint64, game int64) *LiveReviewSummary {
	if s == nil {
		return nil
	}
	entry := s.latest.Load()
	if entry == nil || entry.connection != connection || entry.game != game {
		return nil
	}
	out := cloneJudgments(entry.summary)
	return &out
}
