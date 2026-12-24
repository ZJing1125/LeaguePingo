package livegame

import (
	"slices"
	"strconv"
	"strings"

	"leaguepingo/internal/core"
)

type liveReviewMemory struct {
	connection uint64
	game       int64
	allyPush   map[int]bool
	enemyPush  map[int]bool
	surprise   map[int]bool
}

func (r *Runner) recordReviewFocusLocked() {
	if r.connection == 0 || r.game <= 0 {
		return
	}
	if r.reviewMem.connection != r.connection || r.reviewMem.game != r.game {
		r.reviewMem = liveReviewMemory{connection: r.connection, game: r.game}
	}
	parsePushFocus(r.quick.Focus[0], &r.reviewMem.allyPush, &r.reviewMem.surprise)
	parsePushFocus(r.quick.Focus[1], &r.reviewMem.enemyPush, nil)
}

func parsePushFocus(raw string, pushDst, surpriseDst *map[int]bool) {
	if !strings.HasPrefix(raw, "push:") {
		return
	}
	for _, token := range strings.Split(strings.TrimPrefix(raw, "push:"), ",") {
		if strings.Contains(token, "e") {
			continue
		}
		surprise := strings.Contains(token, "b")
		digits := strings.TrimRight(token, "sb")
		id, err := strconv.Atoi(digits)
		if err != nil || id <= 0 {
			continue
		}
		if *pushDst == nil {
			*pushDst = map[int]bool{}
		}
		(*pushDst)[id] = true
		if surprise && surpriseDst != nil {
			if *surpriseDst == nil {
				*surpriseDst = map[int]bool{}
			}
			(*surpriseDst)[id] = true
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
	out := &core.LiveReviewSummary{
		AllyPushChampions:     sortedIDs(r.reviewMem.allyPush),
		EnemyPushChampions:    sortedIDs(r.reviewMem.enemyPush),
		AllySurpriseChampions: sortedIDs(r.reviewMem.surprise),
	}
	if len(out.AllyPushChampions) == 0 && len(out.EnemyPushChampions) == 0 && len(out.AllySurpriseChampions) == 0 {
		return nil
	}
	return out
}
