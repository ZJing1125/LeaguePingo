package livegame

import (
	"fmt"
	"strings"
	"testing"
)

func syntheticLiveJSON() string {
	var b strings.Builder
	b.WriteString(`{"activePlayer":{"riotId":"synthetic-0#test","currentGold":1300.5},"allPlayers":[`)
	for p := 0; p < 10; p++ {
		if p > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"riotId":"synthetic-%d#test","summonerName":"synthetic-%d","rawChampionName":"game_character_displayname_Ahri","team":"ORDER","scores":{"kills":2,"deaths":3,"assists":4,"creepScore":120},"items":[`, p, p)
		for slot := 0; slot < 7; slot++ {
			if slot > 0 {
				b.WriteByte(',')
			}
			fmt.Fprintf(&b, `{"itemID":1036,"slot":%d,"count":1,"displayName":"synthetic item","price":350}`, slot)
		}
		b.WriteString(`],"runes":{"keystone":{"id":8112,"displayName":"synthetic rune"}}}`)
	}
	b.WriteString(`],"events":{"Events":[{"EventID":1,"EventName":"GameStart","EventTime":0}]},"gameData":{"gameTime":600.5,"mapNumber":11,"gameMode":"CLASSIC"}}`)
	return b.String()
}

func TestDecodeKeepsClockGoldAndEventsTogetherWithPrivateJoin(t *testing.T) {
	raw, err := decode(strings.NewReader(syntheticLiveJSON()))
	if err != nil || raw.inventory == nil || len(raw.inventory.items) != 7 || raw.Active.Gold == nil || *raw.Active.Gold != 1300.5 || raw.Game.Time == nil || *raw.Game.Time != 600.5 || len(raw.Events.Events) != 1 || raw.Events.Events[0].Name != "GameStart" {
		t.Fatal("partial live projection lost fields")
	}
	for _, suffix := range []string{"{}", "garbage"} {
		if _, err := decode(strings.NewReader(syntheticLiveJSON() + suffix)); err == nil {
			t.Fatal("single-pass decoding accepted trailing data")
		}
	}
}

func BenchmarkLiveDecode(b *testing.B) {
	body := syntheticLiveJSON()
	b.ReportAllocs()
	b.SetBytes(int64(len(body)))
	for b.Loop() {
		raw, err := decode(strings.NewReader(body))
		if err != nil || raw.inventory == nil {
			b.Fatal("invalid synthetic input")
		}
	}
}
