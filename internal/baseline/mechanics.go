package baseline

import (
	"io"
	"strconv"
)

// KayleLevels reads CommunityDragon's spell parameters, not observed activations.
func KayleLevels(r io.Reader) ([4]int, error) {
	var spells struct {
		Passive struct {
			Spell struct {
				DataValues []struct {
					Name   string
					Values []float64
				}
			} `json:"mSpell"`
		} `json:"Characters/Kayle/Spells/KaylePassiveAbility/KaylePassive"`
	}
	var levels [4]int
	if decode(r, &spells) != nil {
		return levels, errInvalidInput
	}
	for i := range levels {
		for _, v := range spells.Passive.Spell.DataValues {
			if v.Name != "LevelForPassiveRank"+strconv.Itoa(i) {
				continue
			}
			if levels[i] != 0 || len(v.Values) == 0 {
				return [4]int{}, errInvalidInput
			}
			for _, n := range v.Values {
				if n < 1 || n > 18 || float64(int(n)) != n || n != v.Values[0] {
					return [4]int{}, errInvalidInput
				}
			}
			levels[i] = int(v.Values[0])
		}
		if levels[i] == 0 || i > 0 && levels[i] <= levels[i-1] {
			return [4]int{}, errInvalidInput
		}
	}
	return levels, nil
}
