package livegame

import "testing"

func TestActivityCoverageAndDenominators(t *testing.T) {
	// Unequal windows: more takedowns, same frequency, lower share.
	window := func(start, end, kills, takedowns int) WindowSummary {
		return WindowSummary{Start: start, End: end,
			Allies: TeamSummary{Kills: TeamTotal{Coverage: 5, sum: kills}},
			Self:   SeatChanges{Self: true, KDAKnown: true, Takedowns: takedowns, ParticipationKnown: true}}
	}
	s := Summary{HasPrevious: true, Previous: window(0, 60, 2, 1), Recent: window(60, 180, 5, 2)}
	flat, up, down := RateDirection{true, 0}, RateDirection{true, 1}, RateDirection{true, -1}
	check := func(want ActivityChange) {
		t.Helper()
		if got := s.Activity(); got != want {
			t.Fatalf("got %+v want %+v", got, want)
		}
	}
	check(ActivityChange{flat, flat, up, down})
	s.Previous.Allies.Kills.Coverage = 4
	check(ActivityChange{TakedownRate: flat, DeathRate: flat})
	s.Previous = window(0, 60, 0, 0)
	check(ActivityChange{TakedownRate: up, DeathRate: flat, TeamKillRate: up})
	s.Previous.Self.KDAKnown = false
	check(ActivityChange{TeamKillRate: up})
	s.Recent.Start++
	check(ActivityChange{})
	s.Recent.Start--
	s.HasPrevious = false
	check(ActivityChange{})
}

func TestActivityConstantRatio(t *testing.T) {
	for n := 1; n < 150; n++ {
		if got := rateDirection(n, 3*n, 2*n, 6*n); got != (RateDirection{true, 0}) {
			t.Fatal(n, got)
		}
	}
}

func TestActivityFollowsSelfAcrossSortedRoster(t *testing.T) {
	m := assessmentPeriods(t, func(i int, r *roster) {
		switch i {
		case 200, 320, 370:
			for j := range r {
				if r[j].self {
					r[j].scores.Kills++
				}
			}
			r[5].scores.Deaths++
		case 330, 380:
			for j := 0; j < 5; j++ {
				if !r[j].self {
					r[j].scores.Kills++
					break
				}
			}
			r[6].scores.Deaths++
		}
	})
	s := m.summary("rift")
	up, flat, down := RateDirection{true, 1}, RateDirection{true, 0}, RateDirection{true, -1}
	if got := s.Activity(); got != (ActivityChange{up, flat, up, down}) {
		t.Fatalf("rising participation frequency, falling share: %+v", got)
	}
}
