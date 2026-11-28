package core

import (
	"math"
	"sort"
	"strings"
)

var horseTeamLabels = [...]string{"千里马", "上等马", "中等马", "下等马", "纯牛马"}

func rateHorseTeam(players []Participant, queue int, team string, version int) {
	rows := []int{}
	teamSize, visible := 0, 0
	complete := true
	limit := 15
	if version >= 5 {
		limit = horseRules.MaximumGames
	}
	for i, p := range players {
		if p.Team != team {
			continue
		}
		teamSize++
		if p.IdentityState != IdentityKnown {
			continue
		}
		visible++
		q := participantScoutQueue(p, queue)
		status := ScoutFetchStatus(p.Scout, q)
		if status == StatusPending && (q == nil || q.Analysis == nil || q.Analysis.Version < version || q.Analysis.ScoredGames < limit) {
			complete = false
		}
		if q == nil || q.Analysis == nil || q.Analysis.Version < version || q.Analysis.Score == nil {
			continue
		}
		a := q.Analysis
		if math.IsNaN(*a.Score) || math.IsInf(*a.Score, 0) || *a.Score < 0 || *a.Score > 100 {
			continue
		}
		r := &TeamRating{QueueID: queue, Label: "样本少", Tags: horsePlayerTags(p, queue, players)}
		players[i].TeamRating = r
		if a.State == "ready" && a.ScoredGames >= horseRules.MinimumGames {
			r.Label = "评分待齐"
			rows = append(rows, i)
		}
	}
	// Hidden identities and finished unrated peers take no rating slot; once all
	// visible reads finish, assign tiers to the valid scored players.
	sort.SliceStable(rows, func(i, j int) bool {
		left, right := players[rows[i]], players[rows[j]]
		a, b := participantScoutQueue(left, queue).Analysis, participantScoutQueue(right, queue).Analysis
		if *a.Score != *b.Score {
			return *a.Score > *b.Score
		}
		if a.ScoredGames != b.ScoredGames {
			return a.ScoredGames > b.ScoredGames
		}
		if leftCell, rightCell := horseSortCell(left), horseSortCell(right); leftCell != rightCell {
			return leftCell < rightCell
		}
		return left.Key < right.Key
	})
	nextSlot := 0
	for place, index := range rows {
		r := players[index].TeamRating
		r.Rated = len(rows)
		if teamSize == 5 && visible > 0 && complete {
			r.Place = place + 1
			slot := place
			if version >= 5 {
				a := participantScoutQueue(players[index], queue).Analysis
				slot = max(horseScoreIndex(*a.Score), nextSlot)
				if slot >= len(horseTeamLabels)-1 {
					slot = len(horseTeamLabels) - 1
					nextSlot = slot
				} else {
					nextSlot = slot + 1
				}
			}
			r.Label = horseTeamLabels[slot]
		}
		r.Tags = mergeTacticalTags(horseTacticalTags(players[index], queue, players, r), r.Tags)
		if len(r.Tags) > 0 {
			r.Reason = r.Tags[0]
		}
	}
}

func mergeTacticalTags(tactical, extra []string) []string {
	text := strings.Join(tactical, "|")
	for _, tag := range extra {
		if len(tactical) > 0 && (tag == "表现较均衡" || tag == "基础摘要评级" || strings.Contains(text, tag)) {
			continue
		}
		tactical = append(tactical, tag)
	}
	return uniqueTags(tactical)
}

func horseSortCell(player Participant) int {
	if player.CellID != nil && *player.CellID >= 0 && *player.CellID < 10 {
		return *player.CellID % 5
	}
	return 5
}
