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
var mayhem = func() (m struct {
	Augments  map[int][]string
	Champions map[int]struct {
		Resource string
		Traits   []string
	}
	Patterns  [][]string
	Equipment map[string][]int
}) {
	if err := json.Unmarshal(mayhemJSON, &m); err != nil {
		panic(err)
	}
	return m
}()

func KnownAugment(id int) bool { return len(mayhem.Augments[id]) > 0 }

func Mechanisms(id int) []string           { return mayhem.Augments[id] }
func MayhemHero(id int) (string, []string) { h := mayhem.Champions[id]; return h.Resource, h.Traits }
func MayhemPatterns() [][]string           { return mayhem.Patterns }
func MayhemEquipment(key string) []int     { return mayhem.Equipment[key] }
