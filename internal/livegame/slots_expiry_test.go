package livegame

import (
	"testing"
	"time"
)

func TestSlotReasonDeadlines(t *testing.T) {
	// Each reason can be absent, exactly expired, or still valid.
	now := slotStart.Add(time.Second)
	future := now.Add(time.Second)
	values := []time.Time{{}, now, future}
	for _, phase := range values {
		for _, personal := range values {
			for _, duty := range values {
				var s slotScheduler
				b := slotFixture()
				b.position = "BOTTOM"
				input := slotReasons{phase, personal, duty}
				b.candidates[0].reasons = input
				got := s.update(now, b)
				if phase == future || personal == future || duty == future {
					checkSlots(t, got, 1, 2)
				} else {
					checkSlots(t, got, 2, 3)
				}
				if b.candidates[0].reasons != input {
					t.Fatal("mutated input batch")
				}
			}
		}
	}
}

func TestSlotPartialExpiryAndQuietReevaluation(t *testing.T) {
	var s slotScheduler
	b := slotFixture()
	b.position = "BOTTOM"
	t1 := slotStart.Add(time.Second)
	t2 := t1.Add(time.Second)
	b.candidates[0].reasons = slotReasons{phase: t1, duty: t2}
	checkSlots(t, s.update(slotStart, b), 1, 2)

	// No new batch. Expire only the phase signal.
	partial := s.visible(t1)
	checkSlots(t, partial, 1, 2)
	if partial[0].reasons != (slotReasons{duty: t2}) {
		t.Fatalf("partial expiry: %+v", partial[0])
	}
	b.revision++
	checkSlots(t, s.update(t1, b), 1, 2)

	// Last signal drops in combat. The timer itself is still valid.
	b.revision++
	b.confirmedQuiet = false
	frozen := s.update(t2, b)
	checkSlots(t, frozen, 1, 2)
	if frozen[0].contextual() {
		t.Fatal("expired reason retained")
	}
	b.revision++
	b.confirmedQuiet = true
	checkSlots(t, s.update(t2, b), 3, 2)
}

func TestSlotRequiredEvidenceBeatsPinAndReasons(t *testing.T) {
	var s slotScheduler
	b := slotFixture()
	b.position = "BOTTOM"
	b.pins[0] = slotBaron
	end := slotStart.Add(time.Second)
	b.candidates[0].expires = end
	b.candidates[0].reasons = slotReasons{personal: b.expires, duty: b.expires}
	checkSlots(t, s.update(slotStart, b), 1, 2)
	checkSlots(t, s.visible(end), 0, 2)
	b.revision++
	checkSlots(t, s.update(end, b), 0, 2)
	b.revision++
	b.confirmedQuiet = false
	b.candidates[0].expires = b.expires
	checkSlots(t, s.update(end, b), 0, 2)
	b.revision++
	b.confirmedQuiet = true
	b.candidates[0].reasons = slotReasons{}
	checkSlots(t, s.update(end, b), 1, 2)
}

func TestSlotCorrectedReasonsDoNotAccumulate(t *testing.T) {
	var s slotScheduler
	b := slotFixture()
	b.position = "BOTTOM"
	b.candidates[0].reasons = slotReasons{duty: b.expires}
	checkSlots(t, s.update(slotStart, b), 1, 2)
	b.revision++
	b.candidates[0].reasons = slotReasons{}
	checkSlots(t, s.update(slotStart, b), 3, 2)
	b.revision--
	b.candidates[0].reasons = slotReasons{duty: b.expires}
	checkSlots(t, s.update(slotStart, b), 3, 2)
}
