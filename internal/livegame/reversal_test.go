package livegame

import "testing"

func reversalTrial() reversalWatch {
	return reversalWatch{scale: RiftScale{30, 100}, duration: 120, required: 30}
}

func replayPair(second int) (SituationWindow, SituationWindow) {
	return trialWindow(second-240, 2, 2, 0, 0, 0), trialWindow(second-120, -2, -2, 0, 0, 0)
}

func TestEachInterveningSecondCanCancelReversal(t *testing.T) {
	for stop := 241; stop < 270; stop++ {
		for _, value := range []int{0, 2} {
			w := reversalTrial()
			for second := 240; second <= stop+31; second++ {
				a, b := replayPair(second)
				if second == stop {
					b.Evidence = trialWindow(0, value, value, 0, 0, 0).Evidence
				}
				got := w.observe(a, b, 1)
				if (got != 0 && second <= stop+30) || (second == stop+31 && got != -1) {
					t.Fatal(stop, value, second, got)
				}
			}
		}
	}
}

func TestReversalCorrectionAndLoss(t *testing.T) {
	w := reversalTrial()
	for s := 240; s <= 270; s++ {
		a, b := replayPair(s)
		w.observe(a, b, 1)
	}
	a, b := replayPair(270)
	if w.confirmed() != -1 {
		t.Fatal("continuous reversal missing")
	}
	b.Evidence.Combat.Conflict = true
	if w.observe(a, b, 2) != 0 {
		t.Fatal("correction did not withdraw")
	}
	b.Evidence.Combat.Conflict = false
	if w.observe(a, b, 1) != 0 || w.leader != 0 {
		t.Fatal("late revision rearmed")
	}
	for revision := uint64(3); revision < 80; revision++ {
		if w.observe(a, b, revision) != 0 {
			t.Fatal("paused clock counted")
		}
	}
	for s := 272; s <= 302; s++ {
		a, b = replayPair(s)
		got := w.observe(a, b, 1)
		if s < 302 && got != 0 {
			t.Fatal("crossed missing second")
		}
	}
	if w.confirmed() != -1 {
		t.Fatal("new streak did not qualify")
	}
	a.Generation, b.Generation = 2, 2
	if w.observe(a, b, 1) != 0 {
		t.Fatal("carried across generations")
	}
	a, b = replayPair(400)
	if w.observe(a, b, 1) != 0 || w.last != 302 {
		t.Fatal("accepted old generation")
	}
}
