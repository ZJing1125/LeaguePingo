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

//go:embed mayhem-mechanics.json
var mayhemJSON []byte

// The renderer resolves catalogued effects locally. A new ID still needs
// the public description for keyword lookup in a frozen quick frame.
var mayhem = func() (m struct{ Augments map[int][]string }) {
	if err := json.Unmarshal(mayhemJSON, &m); err != nil {
		panic(err)
	}
	return m
}()

func KnownAugment(id int) bool { return len(mayhem.Augments[id]) > 0 }
