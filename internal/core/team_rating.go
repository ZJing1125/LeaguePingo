package core

import (
	"math"
	"sort"
)

// TeamRating describes a player's standing among the rated members of this
// roster. The underlying analysis can be reused for a different roster.
type TeamRating struct {
	Tags    []string `json:"tags,omitempty"`
	QueueID int      `json:"queueId"`
	Place   int      `json:"place"`
	Rated   int      `json:"rated"`
	Label   string   `json:"label"`
	Reason  string   `json:"reason"`
}

var teamRatingLabels = [...]string{"大腿", "主力", "中坚", "待起势", "需支援"}

func participantScoutQueue(p Participant, queue int) *ScoutQueue {
	if p.IdentityState != IdentityKnown || p.Scout == nil {
		return nil
	}
	for i := range p.Scout.Queues {
		if p.Scout.Queues[i].QueueID == queue {
			return &p.Scout.Queues[i]
		}
	}
	return nil
}

func ApplyTeamRatings(players []Participant, queue int) {
	for i := range players {
		players[i].TeamRating = nil
	}
	mode, ok := ScoutModeFor(queue)
	if !ok || mode.Arena {
		return
	}
	rateTeam(players, queue, "ally")
	rateTeam(players, queue, "enemy")
}

func rateTeam(players []Participant, queue int, team string) {
	for _, p := range players {
		if q := participantScoutQueue(p, queue); p.Team == team && q != nil && q.Analysis != nil && q.Analysis.Version >= 5 {
			rateHorseTeam(players, queue, team, 5)
			return
		}
	}
	for _, p := range players {
		if q := participantScoutQueue(p, queue); p.Team == team && q != nil && q.Analysis != nil && q.Analysis.Version == 4 {
			rateHorseTeam(players, queue, team, 4)
			return
		}
	}
	for _, p := range players {
		if q := participantScoutQueue(p, queue); p.Team == team && q != nil && q.Analysis != nil && q.Analysis.Version == 3 {
			rateHorseTeam(players, queue, team, 3)
			return
		}
	}
	type row struct {
		index    int
		score    float64
		analysis *PlayerAnalysis
	}
	var rows []row
	count := 0
	for i, player := range players {
		if player.Team != team {
			continue
		}
		count++
		if count > len(teamRatingLabels) {
			return
		}
		q := participantScoutQueue(player, queue)
		if q == nil || q.Analysis == nil || q.Analysis.Score == nil {
			continue
		}
		score := *q.Analysis.Score
		if math.IsNaN(score) || math.IsInf(score, 0) || score < 0 || score > ratingScale(q.Analysis) {
			continue
		}
		if q.Analysis.Version >= 2 && q.Analysis.ScoredGames < 5 {
			players[i].TeamRating = &TeamRating{QueueID: queue, Label: "样本少", Tags: horsePlayerTags(player, queue, players)}
			continue
		}
		rows = append(rows, row{i, score, q.Analysis})
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].score > rows[j].score })
	place := 0
	for i, row := range rows {
		if i == 0 || row.score < rows[i-1].score {
			place = i + 1
		}
		label := teamRatingLabels[place-1]
		tags := []string{}
		if row.analysis.Version >= 2 {
			label = HorseTier(row.score)
			tags = horsePlayerTags(players[row.index], queue, players)
		}
		reason := AnalysisReason(row.analysis)
		if len(tags) > 0 {
			reason = tags[0]
		}
		players[row.index].TeamRating = &TeamRating{QueueID: queue, Place: place, Rated: len(rows), Label: label, Reason: reason, Tags: tags}
	}
}

func ratingScale(a *PlayerAnalysis) float64 {
	if a.Version >= 2 {
		return 100
	}
	return 10
}
