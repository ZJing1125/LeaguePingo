package livegame

// KR Emerald+ ranked solo/duo. Derived lane coefficients, see docs/LIVEGAME.md.
const priorPatch = "16.24"

type metaCell struct {
	champion int
	role     string
}

func matchedLanes(live *roster) (optionalTeam, [2]map[string]int) {
	var self optionalTeam
	var lanes [2]map[string]int
	lanes[0], lanes[1] = map[string]int{}, map[string]int{}
	for _, p := range live {
		if p.team != 1 && p.team != 2 {
			return 0, lanes
		}
		if p.self {
			self = p.team
		}
		side := lanes[p.team-1]
		if _, duplicate := side[p.lane]; duplicate {
			side[p.lane] = 0
		} else {
			side[p.lane] = p.champion
		}
	}
	return self, lanes
}

var soloPrior = func() map[metaCell]int {
	bands := make(map[metaCell]int)
	add := func(role string, value int, ids ...int) {
		for _, id := range ids {
			bands[metaCell{id, role}] = value
		}
	}
	add("top", -2, 126, 897)
	add("top", -1, 24, 67, 68, 83, 266, 777, 799)
	add("top", 0, 17, 23, 36, 48, 58, 74, 75, 79, 82, 92, 106, 114, 122, 133, 150, 875, 887)
	add("top", 1, 2, 6, 10, 14, 27, 39, 41, 85, 86, 98, 164, 240, 420, 516, 904)
	add("top", 2, 54)
	add("jungle", -2, 104, 246)
	add("jungle", -1, 11, 56, 107, 233, 234)
	add("jungle", 0, 5, 9, 20, 30, 31, 33, 35, 59, 64, 72, 77, 91, 102, 120, 121, 141, 200, 203, 245, 254, 950)
	add("jungle", 1, 28, 60, 62, 76, 113, 154, 163, 421, 427, 876)
	add("jungle", 2, 19, 143)
	add("mid", -2, 61, 268, 517)
	add("mid", -1, 13, 38, 69, 90, 112, 134, 157, 805)
	add("mid", 0, 7, 34, 84, 238, 800)
	add("mid", 1, 3, 4, 8, 45, 103, 105, 127, 131, 136, 166, 893, 910)
	add("mid", 2, 1, 55, 142, 711)
	add("adc", -2, 81)
	add("adc", -1, 51, 145)
	add("adc", 0, 15, 18, 22, 115, 236, 360, 429, 523, 804)
	add("adc", 1, 21, 29, 42, 96, 110, 119, 202, 221, 222, 498)
	add("adc", 2, 901)
	add("support", -2, 43, 80, 101, 350)
	add("support", -1, 16, 25, 50, 63, 99, 117, 902)
	add("support", 0, 37, 40, 111, 147, 223, 267, 432, 555, 888)
	add("support", 1, 12, 26, 32, 44, 53, 57, 89, 161, 412, 497, 518)
	add("support", 2, 78, 201, 235, 526)
	return bands
}()

// Compare only the same lane on both sides. A single outlier can contribute
// at most two steps, even at the opposite ends of the coefficient scale.
func patchPrior(version string, queue int, live *roster) (Contrast, int) {
	if live == nil || !sameSeason(version, priorPatch) || (queue != 420 && queue != 440) {
		return Contrast{}, 0
	}
	self, lanes := matchedLanes(live)
	if self == 0 {
		return Contrast{}, 0
	}
	var sum, pairs int
	for lane, champion := range lanes[self-1] {
		a, okA := soloPrior[metaCell{champion, lane}]
		b, okB := soloPrior[metaCell{lanes[2-self][lane], lane}]
		if okA && okB {
			sum += max(-2, min(2, a-b))
			pairs++
		}
	}
	if sum > -2 && sum < 2 {
		sum = 0
	}
	return Contrast{Known: pairs > 0, Value: signOf(sum)}, pairs
}
