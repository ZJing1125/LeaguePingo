// Package game shares the draft catalog with the in-game engine.
package game

import (
	_ "embed"
	"encoding/json"
)

//go:embed champion-profiles.json
var profilesJSON []byte

type Profile struct{ Damage, Frontline string }

var profiles = func() map[int]Profile {
	var m map[int]Profile
	if err := json.Unmarshal(profilesJSON, &m); err != nil {
		panic(err)
	}
	return m
}()

func Champion(id int) Profile { return profiles[id] }
