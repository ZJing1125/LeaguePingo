package main

import (
	"encoding/json"
	"fmt"
	"os"

	"leaguepingo/internal/core"
)

type reviewStats struct {
	Win                         bool `json:"win"`
	Kills                       int  `json:"kills"`
	Deaths                      int  `json:"deaths"`
	Assists                     int  `json:"assists"`
	GoldEarned                  int  `json:"goldEarned"`
	TotalDamageDealtToChampions int  `json:"totalDamageDealtToChampions"`
	Item0                       int  `json:"item0"`
	Item1                       int  `json:"item1"`
}

type reviewParticipant struct {
	ParticipantID int         `json:"participantId"`
	TeamID        int         `json:"teamId"`
	ChampionID    int         `json:"championId"`
	PUUID         string      `json:"puuid"`
	Stats         reviewStats `json:"stats"`
}

type reviewIdentity struct {
	ParticipantID int `json:"participantId"`
	Player        struct {
		PUUID    string `json:"puuid"`
		GameName string `json:"gameName"`
		TagLine  string `json:"tagLine"`
	} `json:"player"`
}

type reviewTeam struct {
	TeamID          int `json:"teamId"`
	TowerKills      int `json:"towerKills"`
	DragonKills     int `json:"dragonKills"`
	BaronKills      int `json:"baronKills"`
	InhibitorKills  int `json:"inhibitorKills"`
	RiftHeraldKills int `json:"riftHeraldKills"`
	HordeKills      int `json:"hordeKills"`
}

func main() {
	const selfPUUID = "puuid-self-review-contract"
	payload := struct {
		GameID                int64               `json:"gameId"`
		GameDuration          int                 `json:"gameDuration"`
		QueueID               int                 `json:"queueId"`
		MapID                 int                 `json:"mapId"`
		Participants          []reviewParticipant `json:"participants"`
		ParticipantIdentities []reviewIdentity    `json:"participantIdentities"`
		Teams                 []reviewTeam        `json:"teams"`
	}{
		GameID: 42, GameDuration: 1938, QueueID: 420, MapID: 11,
		Teams: []reviewTeam{
			{TeamID: 100, DragonKills: 2, BaronKills: 1, TowerKills: 7, InhibitorKills: 1, RiftHeraldKills: 1, HordeKills: 3},
			{TeamID: 200, DragonKills: 1, BaronKills: 0, TowerKills: 3, InhibitorKills: 0, RiftHeraldKills: 0, HordeKills: 2},
		},
	}
	// Team 100: kills = 24 (self KA = 19 -> 79.17%), damage = 100000 (self = 31000 -> 31.0%).
	for id := 1; id <= 10; id++ {
		teamID, champID := 100, 23
		if id > 5 {
			teamID = 200
		}
		if id == 3 {
			champID = 103
		} else if id == 8 {
			champID = 81
		}
		kills, deaths, assists, dmg, gold := 4, 5, 4, 17250, 11000
		puuid, name := fmt.Sprintf("puuid-peer-%d", id), fmt.Sprintf("模拟成员 %d", id)
		if id == 3 {
			kills, deaths, assists, dmg, gold, puuid, name = 8, 4, 11, 31000, 14500, selfPUUID, "模拟玩家 2"
		}
		payload.Participants = append(payload.Participants, reviewParticipant{
			ParticipantID: id, TeamID: teamID, ChampionID: champID, PUUID: puuid,
			Stats: reviewStats{Win: teamID == 100, Kills: kills, Deaths: deaths, Assists: assists, GoldEarned: gold, TotalDamageDealtToChampions: dmg, Item0: 6655, Item1: 3157},
		})
		var ident reviewIdentity
		ident.ParticipantID = id
		ident.Player.PUUID, ident.Player.GameName, ident.Player.TagLine = puuid, name, "1000"
		payload.ParticipantIdentities = append(payload.ParticipantIdentities, ident)
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		panic(err)
	}
	detail, err := core.ParseMatchDetail(raw, 42, selfPUUID)
	if err != nil {
		panic(err)
	}
	detail.ConnectionID = 3
	if err := json.NewEncoder(os.Stdout).Encode(detail); err != nil {
		panic(err)
	}
}
