package livegame

import "testing"

func TestCoverageDoesNotCountAssistsAsExtraKills(t *testing.T) {
	for _, together := range []bool{true, false} {
		m := assessmentPeriods(t, func(i int, r *roster) {
			if i < 300 || i > 390 || i%30 != 0 {
				return
			}
			r[0].scores.Kills++
			r[5].scores.Deaths++
			if i < 360 {
				r[1].scores.Assists++
			}
			if (i < 360) == together {
				r[2].scores.Assists++
			}
		})
		s := m.summary("rift")
		side := &s.Recent.Allies
		k, a, b := side.Gear[0].ChampionID, side.Gear[1].ChampionID, side.Gear[2].ChampionID
		if got := side.Coverage(a, b); got != (KillCoverage{4, 2, 4, true, false}) {
			t.Fatal(together, got)
		}
		if got := side.Coverage(a, b, k); got != (KillCoverage{4, 4, 4, true, false}) {
			t.Fatal(together, got)
		}
		if got := side.Coverage(a); got != (KillCoverage{4, 2, 2, true, false}) {
			t.Fatal(together, got)
		}
		if side.Coverage(a, a).Known || side.Coverage(0).Known || side.Coverage().Known {
			t.Fatal("invalid group")
		}
	}
}

func TestCoverageAllPairHistories(t *testing.T) {
	// Enumerate four kills. Each belongs to A, B or another teammate, with
	// every legal assist combination. Collapse to the counts the API retains.
	type counts struct{ ka, kb, ta, tb int }
	type limits struct{ lo, hi int }
	possible := map[counts]limits{}
	for code := 0; code < 4096; code++ {
		var c counts
		covered := 0
		for n, i := code, 0; i < 4; n, i = n/8, i+1 {
			switch n % 8 {
			case 0:
				continue
			case 1:
				c.ta++
			case 2:
				c.tb++
			case 3:
				c.ta++
				c.tb++
			case 4:
				c.ka++
				c.ta++
			case 5:
				c.ka++
				c.ta++
				c.tb++
			case 6:
				c.kb++
				c.tb++
			case 7:
				c.kb++
				c.tb++
				c.ta++
			}
			covered++
		}
		v, ok := possible[c]
		if !ok {
			v.lo = covered
		}
		possible[c] = limits{min(v.lo, covered), max(v.hi, covered)}
	}
	for c, v := range possible {
		s := TeamSummary{Kills: TeamTotal{5, 4}}
		s.Gear[0].ChampionID, s.Gear[1].ChampionID = 1, 2
		s.members[0] = member{kills: c.ka, takedowns: c.ta, known: true}
		s.members[1] = member{kills: c.kb, takedowns: c.tb, known: true}
		if got := s.Coverage(1, 2); got != (KillCoverage{4, v.lo, v.hi, true, false}) {
			t.Fatal(c, v, got)
		}
	}
}

func TestCoverageMissingAndInconsistent(t *testing.T) {
	m := assessmentPeriods(t, func(i int, r *roster) {
		switch i {
		case 320:
			r[0].scores.Kills++
			r[1].scores.Assists += 2
		case 380:
			r[2].scores.Assists = 0
		}
	})
	s := m.summary("rift")
	team := &s.Recent.Allies
	k, a, b := team.Gear[0].ChampionID, team.Gear[1].ChampionID, team.Gear[2].ChampionID
	if got := team.Coverage(a); !got.Conflict || got.Known {
		t.Fatal(got)
	}
	if got := team.Coverage(b); got != (KillCoverage{}) {
		t.Fatal(got)
	}
	if got := team.Coverage(k); got != (KillCoverage{1, 1, 1, true, false}) {
		t.Fatal(got)
	}
	team.Kills.Coverage = 4
	if team.Coverage(k).Known {
		t.Fatal("denominator shrank")
	}
}

func TestRiftActivityUsesTeamAndChampion(t *testing.T) {
	m := assessmentPeriods(t, func(i int, r *roster) {
		if i != 200 && i != 320 {
			return
		}
		for j := range r {
			if r[j].champion == 103 {
				if (r[j].self && i == 320) || (!r[j].self && i == 200) {
					r[j].scores.Kills++
				}
			}
		}
	})
	s := m.summary("rift")
	if got := s.RiftActivity(true, 103); got != s.Activity() || got.TakedownRate != (RateDirection{true, 1}) {
		t.Fatal(got)
	}
	if got := s.RiftActivity(false, 103); got.TakedownRate != (RateDirection{true, -1}) {
		t.Fatal(got)
	}
	if s.RiftActivity(false, 99999) != (ActivityChange{}) {
		t.Fatal("unknown champion")
	}
	for _, mode := range []string{"aram", "hextech_aram", "other"} {
		s.Mode = mode
		if s.RiftActivity(true, 103) != (ActivityChange{}) {
			t.Fatal(mode)
		}
	}
}
