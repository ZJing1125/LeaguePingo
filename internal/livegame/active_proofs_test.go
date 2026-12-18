package livegame

import (
	"slices"
	"testing"
)

func TestActiveEvidenceCorrections(t *testing.T) {
	raw := killSample(t, tenRows(false), conversionEvents(0)+","+conversionEvents(120))
	for _, tc := range []string{"reorder", "future", "kill", "building", "missing", "assist", "duplicate", "duplicateTower"} {
		var c contributionWindows
		c.pressure.candidates = 3
		c.exposure.champion = 103
		c.guardProofs(raw, 240)
		next := Raw{kills: slices.Clone(raw.kills), pushes: slices.Clone(raw.pushes)}
		switch tc {
		case "reorder":
			slices.Reverse(next.kills)
			slices.Reverse(next.pushes)
		case "future":
			next.kills = append(next.kills, killRecord{id: 500, at: 250})
		case "kill":
			next.kills[0].at++
		case "building":
			next.pushes[0].inhibitor = true
		case "missing":
			next = Raw{}
		case "duplicate":
			next.kills[1] = next.kills[0]
		case "duplicateTower":
			next.pushes[1] = next.pushes[0]
		case "assist":
			next.kills[1].participants ^= 4
		}
		c.checkProofs(next)
		c.checkProofs(raw)
		if (c.pressure.candidates != 0) != (tc == "reorder" || tc == "future") || (c.exposure.champion != 0) != (tc == "reorder" || tc == "future" || tc == "building" || tc == "duplicateTower") {
			t.Fatal(tc)
		}
	}
}
