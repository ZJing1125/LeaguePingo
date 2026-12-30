package core

import (
	"fmt"
	"strconv"
)

func ChampionName(id int) string {
	return championNames[strconv.Itoa(id)]
}

func horseChampionTags(p Participant, _ int, a *PlayerAnalysis) ([]string, []string) {
	tags := []string{}
	extra := []string{}
	if p.ChampionID <= 0 {
		return tags, extra
	}
	games, wins, known, totalHeroGames, totalRead, masteryPoints := heroAllModeStats(p, a)
	name := ChampionName(p.ChampionID)
	if name == "" {
		name = "本英雄"
	}
	if games >= 8 && known == games {
		winRate := float64(wins) / float64(games)
		tag := fmt.Sprintf("%s%d场%d胜", name, games, wins)
		if a.Version >= 3 && winRate >= .62 {
			tag = fmt.Sprintf("🏆绝活%s(%d场%.0f%%胜)", name, games, winRate*100)
		} else if a.Version >= 3 && games >= 10 && winRate <= .42 {
			tag = fmt.Sprintf("⚠️%s(%d场%.0f%%胜)", name, games, winRate*100)
		}
		tags = append(tags, tag)
	}
	if totalHeroGames == 0 && totalRead >= 5 && masteryPoints != nil && *masteryPoints < 5000 {
		tags = append(tags, fmt.Sprintf("⚠️%s0场·成就%d", name, *masteryPoints))
	} else {
		if totalHeroGames == 0 && totalRead >= horseRules.MaximumGames {
			tags = append(tags, fmt.Sprintf("近%d场未见本英雄", horseRules.MaximumGames))
		}
		if masteryPoints != nil {
			extra = append(extra, fmt.Sprintf("英雄成就%d点", *masteryPoints))
		}
	}
	return tags, extra
}

func heroAllModeStats(p Participant, a *PlayerAnalysis) (games, wins, known, totalHero, totalRead int, mastery *int) {
	type counts struct{ g, w, k int }
	byQueue := map[int]counts{}
	totalRead = len(a.Recent)
	if p.Scout != nil && p.Scout.Read > totalRead {
		totalRead = p.Scout.Read
	}
	if p.Scout != nil {
		for _, sq := range p.Scout.Queues {
			if IsArenaQueue(sq.QueueID) || sq.Analysis == nil {
				continue
			}
			var c counts
			for _, m := range sq.Analysis.Recent {
				if m.ChampionID == p.ChampionID {
					c.g++
					if m.Win != nil {
						c.k++
						if *m.Win {
							c.w++
						}
					}
				}
			}
			if c.g > 0 {
				byQueue[sq.QueueID] = c
			}
		}
		for _, champ := range p.Scout.Champions {
			if champ.ChampionID != p.ChampionID {
				continue
			}
			if champ.Mastery != nil {
				pts := champ.Mastery.Points
				mastery = &pts
			}
			if champ.Games != nil && *champ.Games > totalHero {
				totalHero = *champ.Games
			}
			for _, hq := range champ.Queues {
				if IsArenaQueue(hq.QueueID) {
					continue
				}
				if hq.Stats.Games > byQueue[hq.QueueID].g {
					byQueue[hq.QueueID] = counts{hq.Stats.Games, hq.Stats.Wins, hq.Stats.OutcomeGames}
				}
			}
			break
		}
	}
	if len(byQueue) == 0 {
		for _, m := range a.Recent {
			if m.ChampionID == p.ChampionID {
				games++
				if m.Win != nil {
					known++
					if *m.Win {
						wins++
					}
				}
			}
		}
	} else {
		for _, c := range byQueue {
			games += c.g
			wins += c.w
			known += c.k
		}
	}
	if games > totalHero {
		totalHero = games
	}
	return games, wins, known, totalHero, totalRead, mastery
}
