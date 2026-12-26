package livegame

import "testing"

func missedGroup(id int) []killRecord {
	return []killRecord{
		{id: id, at: float64(id * 10), killer: 2, participants: 14, victim: 32},
		{id: id + 1, at: float64(id*10 + 1), killer: 4, participants: 14, victim: 64},
	}
}

func TestMissStreakNeedsThreeIndependentVerifiedFights(t *testing.T) {
	for _, tc := range []string{"valid", "uncertain seat", "assister revised", "removed", "late merge", "clock gap", "new first kill", "same group reordered", "uncertain other seat"} {
		t.Run(tc, func(t *testing.T) {
			c := contributionWindows{}
			l := &c.ledger
			l.expected = 1
			g1, g2, g3 := missedGroup(10), missedGroup(20), missedGroup(30)
			l.observeFight(g1, 0)
			l.observeFight(g2, 0)
			raw := Raw{kills: append(g1, g2...)}
			switch tc {
			case "uncertain seat":
				ambiguous := missedGroup(25)
				ambiguous[0].participants |= 1
				l.observeFight(ambiguous, 1)
				l.observeFight(ambiguous, 0)
			case "assister revised":
				raw.kills[0].participants |= 1
				c.checkProofs(raw, nil)
			case "removed":
				raw.kills = raw.kills[2:]
				c.checkProofs(raw, nil)
			case "late merge":
				for _, i := range []int{12, 14, 16, 18} {
					raw.kills = append(raw.kills, missedGroup(i)...)
				}
				c.checkProofs(raw, nil)
			case "clock gap":
				c.interrupt()
			case "new first kill":
				g3 = append([]killRecord{{id: 19, at: 199, killer: 2, participants: 14, victim: 128}}, g2...)
			case "same group reordered":
				g3 = []killRecord{g2[1], g2[0]}
			case "uncertain other seat":
				l.observeFight(missedGroup(25), 16)
			}
			l.observeFight(g3, 0)
			exit := tc == "valid" || tc == "uncertain other seat"
			if (l.expected == 0) != exit {
				t.Fatalf("unexpected retirement: expected=%d misses=%d", l.expected, l.misses[0])
			}
		})
	}
}
