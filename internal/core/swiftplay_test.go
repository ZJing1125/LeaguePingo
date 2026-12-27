package core

import (
	"fmt"
	"testing"
)

func TestSwiftLobbyFirstChoiceOnly(t *testing.T) {
	const lobby = `{"gameConfig":{"queueId":%d,"mapId":11,"gameMode":"CLASSIC"},"members":[
		{"puuid":"self","playerSlots":%s},
		{"puuid":"ally","playerSlots":[{"championId":55,"positionPreference":"MID"}]}]}`
	const first = `[{"championId":103,"positionPreference":"MIDDLE"},{"championId":22,"positionPreference":"BOTTOM"}]`
	for _, tc := range []struct {
		queue int
		slots string
		want  int
	}{
		{480, first, 103}, {420, first, 0}, {490, first, 0},
		{480, `[{},{"championId":55,"positionPreference":"MID"}]`, 0},
		{480, `[{"championId":22,"positionPreference":"FILL"}]`, 0},
		{480, `"malformed"`, 0},
	} {
		raw := []byte(fmt.Sprintf(lobby, tc.queue, tc.slots))
		got, err := ParseLobbyForSelf(raw, "self")
		if err != nil || len(got) != 2 || got[0].ChampionID != tc.want || got[1].ChampionID != 0 {
			t.Fatal("wrong party preference", tc)
		}
		if tc.want > 0 && (got[0].ChampionState != "intent" || got[0].Position != "mid") {
			t.Fatal("loadout treated as final assignment")
		}
	}
}
