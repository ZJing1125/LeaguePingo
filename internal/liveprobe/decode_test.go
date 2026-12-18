package liveprobe

import (
	"encoding/json"
	"strings"
	"testing"
)

const fixture = `{"activePlayer":{"riotId":"PRIVATE-A#CN","summonerName":"PRIVATE-NAME","currentGold":0,"fullRunes":{"displayName":"PRIVATE-RUNE"}},"allPlayers":[{"riotId":"PRIVATE-A#CN","summonerName":"PRIVATE-NAME","team":"ORDER","level":12,"scores":{"creepScore":120},"items":[]},{"riotId":"PRIVATE-B#CN","team":"CHAOS","level":null,"scores":{"creepScore":null},"items":null},{"riotId":"PRIVATE-C#CN","team":"PRIVATE-TEAM","scores":{"creepScore":"PRIVATE-CS"}}],"events":{"Events":[{"EventID":1,"EventName":"DragonKill","EventTime":600,"KillerName":"PRIVATE-KILLER","DragonType":"PRIVATE-TYPE"},{"EventID":2,"EventName":"PRIVATE-EVENT","EventTime":601}]},"gameData":{"gameTime":601,"mapNumber":11,"gameMode":"CLASSIC"},"extra":"PRIVATE-EXTRA"}`

func TestProjectionRedactsAllNonWhitelistedFields(t *testing.T) {
	o, err := Decode([]byte(fixture))
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(o)
	if err != nil || strings.Contains(string(data), "PRIVATE") {
		t.Fatalf("projection leaked unknown string fields")
	}
	if o.Gold.Value == nil || *o.Gold.Value != 0 || len(o.Players) != 3 || o.Players[0].Relation != "self" || o.Players[1].Relation != "enemy" || o.Players[2].Relation != "unknown" {
		t.Fatal("lost zero or anonymous relation")
	}
	if len(o.Events) != 1 || o.Events[0].Name != "DragonKill" || o.UnknownEvents != 1 {
		t.Fatal("event whitelist")
	}
	if o.Players[0].ItemsStatus != Present || o.Players[1].ItemsStatus != Null || o.Players[2].ItemsStatus != Missing || o.Players[2].CreepScore.Status != Invalid {
		t.Fatal("coverage conflated missing, null, invalid or empty")
	}
}

func TestMalformedAndOversizeInputsAreFixedErrors(t *testing.T) {
	for _, body := range []string{fixture + `{}`, `{"gameData":{"gameTime":null}}`, `{"gameData":{"gameTime":-1,"mapNumber":11}}`, `{"gameData":{"gameTime":1e999,"mapNumber":11}}`, strings.Repeat("x", maxBody+1), `{"activePlayer":"PRIVATE-BAD"}`} {
		if _, err := Decode([]byte(body)); err != errInvalid {
			t.Fatal("invalid response did not give fixed failure")
		}
	}
}

func TestAnonymousRelationsRequireUniqueExactIdentity(t *testing.T) {
	for _, replacement := range []struct{ old, new string }{
		{`"riotId":"PRIVATE-A#CN","summonerName":"PRIVATE-NAME","currentGold"`, `"riotId":"unknown","summonerName":"PRIVATE-NAME","currentGold"`},
		{`"riotId":"PRIVATE-B#CN"`, `"riotId":"PRIVATE-A#CN"`},
	} {
		o, err := Decode([]byte(strings.Replace(fixture, replacement.old, replacement.new, 1)))
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range o.Players {
			if p.Relation != "unknown" {
				t.Fatal("ambiguous or wrong riotId used name fallback")
			}
		}
	}
	o, err := Decode([]byte(strings.Replace(fixture, `"riotId":"PRIVATE-A#CN",`, "", 1)))
	if err != nil || o.Players[0].Relation != "self" {
		t.Fatal("unique legacy fallback")
	}
}

func TestInvalidCollectionsAndInventory(t *testing.T) {
	for _, value := range []string{`[null]`, `{}`, `[` + strings.Repeat(`{},`, 32) + `{}]`} {
		out, err := Decode([]byte(strings.Replace(fixture, `"items":[]`, `"items":`+value, 1)))
		if err != nil || out.Players[0].ItemsStatus != Invalid {
			t.Fatal("invalid inventory accepted")
		}
	}
	for _, value := range []string{
		`[{"itemID":1036,"slot":0,"count":1},{"itemID":1036,"slot":0,"count":1}]`,
		`[{"itemID":1036,"slot":7,"count":1}]`, `[{"itemID":1036,"slot":0}]`,
	} {
		_, state := inventory(json.RawMessage(value))
		if state != Invalid {
			t.Fatal("invalid slot/count")
		}
	}
	items, state := inventory(json.RawMessage(`[{"itemID":1036,"slot":0,"count":1}]`))
	if state != Present || len(items) != 1 || *items[0].ID.Value != 1036 {
		t.Fatal("valid numeric item lost")
	}
	o, err := Decode([]byte(strings.Replace(fixture, `"gameMode":"CLASSIC"`, `"gameMode":"PRIVATE-MODE"`, 1)))
	if err != nil || o.Mode != "unknown" {
		t.Fatal("unknown mode escaped")
	}
}

func TestAnonymousKDACoverage(t *testing.T) {
	body := strings.Replace(fixture, `"creepScore":120`, `"creepScore":120,"kills":0,"deaths":null,"assists":"PRIVATE"`, 1)
	o, err := Decode([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	p := o.Players[0]
	if p.Kills.Value == nil || *p.Kills.Value != 0 || p.Deaths.Status != Null || p.Assists.Status != Invalid || o.Players[1].Kills.Status != Missing {
		t.Fatal("score states")
	}
	r := newRecorder(nil)
	r.cover(o)
	if r.summary.Seats != 3 || r.summary.CompleteKDA != 0 || r.summary.Coverage["self.kills"][Present] != 1 || r.summary.Coverage["player.kills"][Missing] != 2 {
		t.Fatal("score denominators")
	}
}

func TestSwiftplayObservedWithoutTreatingAsRanked(t *testing.T) {
	o, err := Decode([]byte(strings.Replace(fixture, "CLASSIC", "SWIFTPLAY", 1)))
	if err != nil || o.Mode != "SWIFTPLAY" {
		t.Fatal("lost swiftplay mode")
	}
}
