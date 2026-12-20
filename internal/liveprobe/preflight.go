package liveprobe

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"time"
)

// CheckArchive runs before opening the network client. The synthetic stream
// is memory-only and is never concatenated with a player's recording.
func CheckArchive() error {
	invalid := errors.New("local synthetic replay self-check failed")
	var buf bytes.Buffer
	r, err := startMatch(&buf, "1.1", 440)
	if err != nil {
		return invalid
	}
	for sec := 0; sec <= 121; sec++ {
		var l links
		o, err := decode(preflightFrame(sec), &l)
		if err != nil {
			return invalid
		}
		reason, err := r.accept(time.Duration(sec)*time.Second, 0, o, l, nil)
		if err != nil || reason != "" {
			return invalid
		}
	}
	if r.finish(122*time.Second, "cancelled") != nil {
		return invalid
	}
	m, err := ReplayMatch(&buf)
	if err != nil || m.ChangedWindows != 0 || m.Successes != 122 || m.GameOnly != 5 {
		return invalid
	}
	p := m.Participation
	if p.Outcomes["consistent"] != 1 || p.Matched != 1 || p.LastHits == nil ||
		p.LastHits.MatchedStructures != 1 || p.LastHits.MatchedResources != 1 {
		return invalid
	}
	return nil
}

func preflightFrame(sec int) []byte {
	var seats []string
	for i, hero := range []string{"Ahri", "Ashe", "Lux", "Garen", "Jinx", "Ziggs", "Ekko", "Jax", "Sona", "Leona"} {
		team := "ORDER"
		if i >= 5 {
			team = "CHAOS"
		}
		kills, deaths, assists := 0, 0, 0
		if sec >= 120 {
			switch i {
			case 0:
				kills++
			case 1:
				assists++
			case 5:
				deaths++
			}
		}
		seats = append(seats, fmt.Sprintf(`{"riotId":"demo%d#A","riotIdGameName":"demo%d","rawChampionName":"game_character_displayname_%s","team":"%s","scores":{"kills":%d,"deaths":%d,"assists":%d}}`, i, i, hero, team, kills, deaths, assists))
	}
	events := ""
	if sec >= 120 {
		events = `{"EventID":1,"EventName":"ChampionKill","EventTime":120,"KillerName":"demo0","VictimName":"demo5","Assisters":["demo1"]},
  {"EventID":2,"EventName":"DragonKill","EventTime":120,"KillerName":"demo0","DragonType":"Air"},
  {"EventID":3,"EventName":"TurretKilled","EventTime":120,"KillerName":"demo1","Assisters":[]}`
	}
	return []byte(fmt.Sprintf(`{"activePlayer":{"riotId":"demo0#A"},"gameData":{"gameMode":"CLASSIC","gameTime":%d,"mapNumber":11},"allPlayers":[%s],"events":{"Events":[%s]}}`, sec, strings.Join(seats, ","), events))
}
