package livegame

import (
	"testing"
	"time"
)

// These are counterexamples for interpreting measurements, not scoring rules.
func assessmentPeriods(t *testing.T, mutate func(int, *roster)) Measurements {
	t.Helper()
	h := measuredHistory(t, mutate)
	m, ok := h.measure(120, time.Now())
	if !ok || !m.HasPrevious {
		t.Fatal("expected adjacent two-minute windows")
	}
	return m
}

func TestLevelGainDoesNotIdentifyCurrentLevel(t *testing.T) {
	for _, level := range []counter{8, 11} {
		m := assessmentPeriods(t, func(i int, r *roster) {
			r[0].level = level + 1 // encoded zero is unavailable
			if i >= 350 {
				r[0].level++
			}
		})
		s := m.Recent.Seats[0]
		prev := m.Previous.Seats[0]
		if !prev.EndLevelKnown || prev.EndLevel != int(level) || !s.EndLevelKnown || s.EndLevel != int(level)+1 || !s.LevelsKnown || s.Levels != 1 {
			t.Fatalf("starting level %d: %+v", level, s)
		}
	}
}

func TestFasterParticipationCanHaveLowerShare(t *testing.T) {
	m := assessmentPeriods(t, func(i int, r *roster) {
		switch i {
		case 200, 320, 370:
			r[1].scores.Kills++
			r[0].scores.Assists++
			r[5].scores.Deaths++
		case 330, 380:
			r[2].scores.Kills++
			r[6].scores.Deaths++
		}
	})
	a, b := m.Previous.Seats[0], m.Recent.Seats[0]
	change, ok := m.Change(0)
	if !ok || change.TakedownsPerMinute != .5 || !a.ParticipationKnown || !b.ParticipationKnown ||
		a.Participation != 1 || b.Participation != .5 || a.Takedowns != 1 || b.Takedowns != 2 {
		t.Fatal(a, b, change)
	}
}

func TestSameParticipationCanHideDifferentPairs(t *testing.T) {
	// Both allies assist twice. Either they assist the same two kills or
	// each assists a different pair. Period aggregates cannot tell which.
	for _, together := range []bool{true, false} {
		m := assessmentPeriods(t, func(i int, r *roster) {
			if i < 300 || i > 390 || i%30 != 0 {
				return
			}
			r[0].scores.Kills++
			r[5+(i-300)/30].scores.Deaths++
			if i < 360 {
				r[1].scores.Assists++
			}
			if (i < 360) == together {
				r[2].scores.Assists++
			}
		})
		for _, s := range m.Recent.Seats[1:3] {
			if !s.ParticipationKnown || s.Participation != .5 || s.Assists != 2 {
				t.Fatal(together, s)
			}
		}
	}
}

func TestEndpointLevelIsIndependentOfInterval(t *testing.T) {
	m := assessmentPeriods(t, func(i int, r *roster) {
		switch i {
		case 280:
			r[0].level = 0 // shared boundary
		case 281:
			r[0].level = 12
		case 330:
			r[1].level = 0
		case 331:
			r[1].level = 13
		case 400:
			r[2].level = 0
			r[3].level = 10 // regression, still an observation
		}
	})
	if m.Previous.End != 280 || m.Recent.End != 400 || m.Previous.Seats[0].EndLevelKnown {
		t.Fatal("missing boundary inherited a level")
	}
	for i, want := range []int{11, 12, 0, 9, 10} {
		s := m.Recent.Seats[i]
		if s.EndLevelKnown != (want != 0) || s.EndLevel != want || s.LevelsKnown != (i == 4) {
			t.Fatalf("seat %d: %+v", i, s)
		}
	}
}
