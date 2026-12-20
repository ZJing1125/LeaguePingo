package livegame

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// The event feed can use game names that equal neither of the old aliases.
func gameNameFrame(reverse bool) string {
	body := tenRows(reverse)
	for i := 0; i < 10; i++ {
		old := fmt.Sprintf(`"riotId":"private%d#X","team"`, i)
		row := fmt.Sprintf(`"riotId":"private%d#X","summonerName":"legacy%d","riotIdGameName":"匿名%d","team"`, i, i, i)
		body = strings.Replace(body, old, row, 1)
	}
	return strings.Replace(body, `"gameData":`, `"events":{"Events":[
 {"EventID":0,"EventName":"ChampionKill","EventTime":1,"KillerName":"匿名0","VictimName":"匿名5","Assisters":["匿名1"]},
 {"EventID":1,"EventName":"ChampionKill","EventTime":2,"KillerName":"匿名6","VictimName":"匿名2","Assisters":[]},
 {"EventID":2,"EventName":"DragonKill","EventTime":3,"KillerName":"匿名0"},
 {"EventID":3,"EventName":"TurretKilled","EventTime":4,"KillerName":"匿名1","Assisters":["匿名0"]}]},"gameData":`, 1)
}

func TestEventGameNameAttribution(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		body := gameNameFrame(reverse)
		var raw Raw
		if err := raw.decodeContribution([]byte(body)); err != nil {
			t.Fatal(err)
		}
		if len(raw.kills) != 2 || raw.kills[0].killer == 0 || raw.kills[0].victim == 0 || raw.kills[1].killer == 0 || len(raw.pushes) != 1 ||
			raw.kills[0].participants != raw.pushes[0].participants || raw.kills[0].participants == raw.kills[0].killer {
			t.Fatal("unmatched kill, victim, assist or push")
		}
		var ranked Raw
		if err := ranked.decodeRanked([]byte(body)); err != nil {
			t.Fatal(err)
		}
		for _, v := range []Raw{raw, ranked} {
			if v.mapSides[2] != "self" || v.mapSides[3] != "allies" {
				t.Fatal("incorrect last hit")
			}
			data, err := json.Marshal(v)
			if err != nil || strings.Contains(string(data), "匿名") {
				t.Fatal("identity escaped")
			}
		}
	}
}

func TestAmbiguousGameNameCannotAssignCredit(t *testing.T) {
	body := gameNameFrame(false)
	for _, tc := range []struct{ from, to string }{
		{`"匿名9"`, `"匿名0"`},
		{`"legacy9"`, `"匿名0"`},
		{`"private9#X"`, `"匿名0"`},
		{`"riotIdGameName":"匿名0"`, `"riotIdGameName":{}`},
		{`"riotIdGameName":"匿名0"`, `"riotIdGameName":null`},
		{`"riotIdGameName":"匿名0"`, `"riotIdGameName":""`},
		{`"riotIdGameName":"匿名0"`, `"riotIdGameName":" 匿名0"`},
		{`"riotIdGameName":"匿名0"`, `"riotIdGameName":"匿名0#Y"`},
	} {
		var raw Raw
		if err := raw.decodeContribution([]byte(strings.Replace(body, tc.from, tc.to, 1))); err != nil {
			t.Fatal(err)
		}
		if raw.roster == nil || len(raw.kills) != 2 || raw.kills[0].killer != 0 || raw.kills[1].killer == 0 || len(raw.pushes) != 0 || raw.mapSides[2] != "" || raw.mapSides[3] != "allies" {
			t.Fatal("bad actor assigned or unrelated evidence lost", tc.from)
		}
	}
}
