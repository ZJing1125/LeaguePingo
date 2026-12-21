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
	for sec := 0; sec <= 241; sec++ {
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
	if r.finish(242*time.Second, "cancelled") != nil {
		return invalid
	}
	m, err := ReplayMatch(&buf)
	if err != nil || m.ChangedWindows != 0 || m.Successes != 242 || m.GameOnly != 18 {
		return invalid
	}
	p := m.Participation
	if p.Outcomes["consistent"] != 2 || p.Matched != 4 || p.LastHits == nil ||
		p.LastHits.MatchedStructures != 2 || p.LastHits.MatchedResources != 2 ||
		m.Rotation.Entered != 1 || m.Rotation.ObjectivePush != 1 || m.Rotation != r.audit.Rotation() {
		return invalid
	}
	return nil
}

func preflightFrame(second int) []byte {
	n := min(3, (second+80)/120)
	var rows, events []string
	for i, champ := range []string{"Ahri", "Jinx", "Lux", "Garen", "Ashe", "Ahri", "Ekko", "Jax", "Ziggs", "Leona"} {
		team := "ORDER"
		if i >= 5 {
			team = "CHAOS"
		}
		k, d, a := 0, 0, 0
		switch i {
		case 0, 1:
			k, a = n, n
		case 2:
			a = n
		case 5, 6:
			d = n
		}
		rows = append(rows, fmt.Sprintf(`{"riotId":"P%d#X","riotIdGameName":"P%d","team":"%s","rawChampionName":"game_character_displayname_%s","scores":{"kills":%d,"deaths":%d,"assists":%d}}`, i, i, team, champ, k, d, a))
	}
	for j := 0; j < n; j++ {
		base := j * 120
		events = append(events, fmt.Sprintf(`{"EventID":%d,"EventName":"ChampionKill","EventTime":%d,"KillerName":"P0","VictimName":"P5","Assisters":["P1","P2"]},
   {"EventID":%d,"EventName":"ChampionKill","EventTime":%d,"KillerName":"P1","VictimName":"P6","Assisters":["P0"]},
   {"EventID":%d,"EventName":"DragonKill","EventTime":%d,"KillerName":"P0"},
   {"EventID":%d,"EventName":"TurretKilled","EventTime":%d,"KillerName":"P0","Assisters":[]}`, base+1, base+15, base+2, base+20, base+3, base+28, base+4, base+38))
	}
	body := fmt.Sprintf(`{"activePlayer":{"riotId":"P0#X"},"allPlayers":[%s],"gameData":{"gameTime":%d.5,"mapNumber":11,"gameMode":"CLASSIC"},"events":{"Events":[%s]}}`, strings.Join(rows, ","), second, strings.Join(events, ","))
	return []byte(body)
}
