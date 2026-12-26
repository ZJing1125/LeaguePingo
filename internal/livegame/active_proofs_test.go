package livegame

import (
	"slices"
	"testing"
)

func TestActiveEvidenceCorrections(t *testing.T) {
	raw := killSample(t, tenRows(false), conversionEvents(0)+","+conversionEvents(120))
	for _, tc := range []string{"reorder", "future", "kill", "building", "missing", "assist", "duplicate", "duplicateTower"} {
		var c contributionWindows
		c.rotation.visible = 3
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
			next.pushes[0].kind = "InhibKilled"
		case "missing":
			next = Raw{}
		case "duplicate":
			next.kills[1] = next.kills[0]
		case "duplicateTower":
			next.pushes[1] = next.pushes[0]
		case "assist":
			next.kills[1].participants ^= 4
		}
		c.checkProofs(next, nil)
		c.checkProofs(raw, nil)
		if (c.rotation.visible != 0) != (tc == "reorder" || tc == "future") || (c.exposure.champion != 0) != (tc == "reorder" || tc == "future" || tc == "building" || tc == "duplicateTower") {
			t.Fatal(tc)
		}
	}
}

func TestActiveConversionsWithdrawIndependently(t *testing.T) {
	raw := killSample(t, tenRows(false), conversionEvents(0)+","+conversionEvents(120))
	raw.objectives = []conversionEvent{{kind: "DragonKill", id: 10, at: 52, participants: 1}, {kind: "HeraldKill", id: 130, at: 175, participants: 1}}
	for _, tc := range []string{"objective", "building", "fight", "future", "reorder", "missing"} {
		var c contributionWindows
		c.rotation.visible = 3
		c.exposure.champion = 103
		c.objectives.paired = 1
		c.guardProofs(raw, 240)
		next := Raw{kills: slices.Clone(raw.kills), pushes: slices.Clone(raw.pushes), objectives: slices.Clone(raw.objectives)}
		switch tc {
		case "objective":
			next.objectives[1].at++
		case "building":
			next.pushes = nil
		case "fight":
			next.kills[1].at++
		case "future":
			next.objectives = append(next.objectives, conversionEvent{kind: "BaronKill", id: 250, at: 250, participants: 1})
		case "reorder":
			slices.Reverse(next.objectives)
		case "missing":
			next.objectives = nil
		}
		c.checkProofs(next, nil)
		c.checkProofs(raw, nil)
		if (c.rotation.visible != 0) != (tc != "building" && tc != "fight") ||
			(c.objectives.paired != 0) != (tc != "objective" && tc != "missing" && tc != "fight") ||
			(c.exposure.champion != 0) != (tc != "fight") {
			t.Fatal(tc)
		}
	}
}
