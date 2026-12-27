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

func TestSwiftLocalPreferenceMustAgree(t *testing.T) {
	const raw = `{"gameConfig":{"queueId":480,"mapId":11,"gameMode":"SWIFTPLAY"},
		"localMember":{"puuid":"self","playerSlots":[{"championId":22,"positionPreference":"BOTTOM"}]},
		"members":[{"puuid":"self","playerSlots":[{"championId":%d,"positionPreference":"BOTTOM"}]}]}`
	for _, id := range []int{22, 99} {
		got, err := ParseLobbyForSelf([]byte(fmt.Sprintf(raw, id)), "self")
		if err != nil || len(got) != 1 || (got[0].ChampionID == 22) != (id == 22) || got[0].ChampionID == 99 {
			t.Fatal("conflicting slot must not be guessed", id)
		}
	}
}
