package livegame

import (
	"testing"
	"time"
)

var slotStart = time.Unix(100, 0)

func slotFixture() slotBatch {
	end := slotStart.Add(time.Minute)
	return slotBatch{
		generation: 1, revision: 1, mode: "rift", confirmedQuiet: true, expires: end,
		candidates: []slotCandidate{
			{slotBaron, 1, end, slotReasons{}}, {slotThreat, 2, end, slotReasons{}}, {slotBuild, 3, end, slotReasons{}},
		},
	}
}

func checkSlots(t *testing.T, got [2]slotCandidate, first, second uint64) {
	t.Helper()
	if got[0].fact != first || got[1].fact != second {
		t.Fatalf("facts = [%d %d], want [%d %d]", got[0].fact, got[1].fact, first, second)
	}
}

func TestSlotPositionAndContext(t *testing.T) {
	for _, role := range []string{"JUNGLE", "MIDDLE", "UTILITY", "BOTTOM"} {
		t.Run(role, func(t *testing.T) {
			var s slotScheduler
			b := slotFixture()
			b.position = role
			got := s.update(slotStart, b)
			if role == "BOTTOM" {
				checkSlots(t, got, 2, 3)
				b.revision++
				b.candidates[0].reasons.duty = b.expires
				b.confirmedQuiet = false
				checkSlots(t, s.update(slotStart, b), 2, 3)
				b.revision++
				b.confirmedQuiet = true
				checkSlots(t, s.update(slotStart, b), 2, 1)
			} else {
				checkSlots(t, got, 1, 2)
			}
		})
	}
	b := slotFixture()
	b.position = "BOTTOM"
	b.candidates = b.candidates[:1]
	var s slotScheduler
	checkSlots(t, s.update(slotStart, b), 1, 0)
}

func TestSlotLocksAndDuplicates(t *testing.T) {
	var s slotScheduler
	b := slotFixture()
	b.position = "BOTTOM"
	b.pins[1] = slotBaron
	b.candidates[1].fact = 1 // also reported as a threat
	checkSlots(t, s.update(slotStart, b), 3, 1)
	b.revision++
	b.pins[0] = slotCore
	checkSlots(t, s.update(slotStart, b), 0, 1)
	b.revision++
	b.pins[0] = slotBaron
	checkSlots(t, s.update(slotStart, b), 1, 0)
	b.revision++
	b.pins = [2]slotModule{}
	b.candidates[1] = slotCandidate{slotBaron, 4, b.expires, slotReasons{}}
	checkSlots(t, s.update(slotStart, b), 1, 3)
}

func TestSlotFreezeAndCorrections(t *testing.T) {
	var s slotScheduler
	b := slotFixture()
	b.confirmedQuiet = false
	checkSlots(t, s.update(slotStart, b), 0, 0)
	b.revision++
	b.confirmedQuiet = true
	checkSlots(t, s.update(slotStart, b), 1, 2)
	b.revision++
	b.confirmedQuiet = false
	b.candidates[2].reasons.phase = b.expires
	b.candidates[0].fact = 4
	b.candidates[1].expires = slotStart.Add(time.Second)
	checkSlots(t, s.update(slotStart, b), 0, 2)
	checkSlots(t, s.visible(slotStart.Add(time.Second)), 0, 0)
	b.revision++
	b.candidates[1].expires = b.expires
	checkSlots(t, s.update(slotStart.Add(2*time.Second), b), 0, 0)
	b.revision++
	b.confirmedQuiet = true
	checkSlots(t, s.update(slotStart.Add(3*time.Second), b), 3, 4)
	b.revision++
	b.candidates = nil
	checkSlots(t, s.update(slotStart.Add(4*time.Second), b), 0, 0)
}

func TestSlotStableAndBounded(t *testing.T) {
	var s slotScheduler
	b := slotFixture()
	b.expires = slotStart.Add(time.Second)
	checkSlots(t, s.update(slotStart, b), 1, 2)
	b.revision++
	b.candidates[0], b.candidates[2] = b.candidates[2], b.candidates[0]
	checkSlots(t, s.update(slotStart, b), 1, 2)
	b.revision++
	b.candidates = b.candidates[:2]
	checkSlots(t, s.update(slotStart, b), 3, 2)
	b.expires = slotStart.Add(time.Minute)
	checkSlots(t, s.update(slotStart.Add(time.Second), b), 0, 0) // duplicate cannot extend
	b.revision++
	b.expires = slotStart
	checkSlots(t, s.update(slotStart.Add(time.Second), b), 0, 0)
}

func TestSlotModeAndGeneration(t *testing.T) {
	var s slotScheduler
	b := slotFixture()
	checkSlots(t, s.update(slotStart, b), 1, 2)
	hex := slotFixture()
	hex.generation++
	hex.mode = "hextech_aram"
	hex.candidates = append(hex.candidates, slotCandidate{slotAugment, 5, b.expires, slotReasons{}}, slotCandidate{slotSynergy, 6, b.expires, slotReasons{}})
	hex.confirmedQuiet = false
	checkSlots(t, s.update(slotStart, hex), 0, 0)
	hex.confirmedQuiet = true
	hex.revision++
	checkSlots(t, s.update(slotStart, hex), 5, 6)
	b.revision = 99
	checkSlots(t, s.update(slotStart, b), 5, 6)
	for _, mode := range []string{"aram", "other", ""} {
		hex.generation++
		hex.mode = mode
		checkSlots(t, s.update(slotStart, hex), 0, 0)
	}
}

func TestSlotDutyChangesOnlyWhenQuiet(t *testing.T) {
	for _, tc := range []struct {
		position string
		module   slotModule
	}{
		{"TOP", slotSideLane}, {"UTILITY", slotCore},
	} {
		t.Run(tc.position, func(t *testing.T) {
			var s slotScheduler
			b := slotFixture()
			b.position = tc.position
			b.candidates[2].module = tc.module
			checkSlots(t, s.update(slotStart, b), 1, 2)
			b.candidates[2].reasons.duty = b.expires
			b.confirmedQuiet = false
			b.revision++
			checkSlots(t, s.update(slotStart, b), 1, 2)
			b.confirmedQuiet = true
			b.revision++
			checkSlots(t, s.update(slotStart, b), 1, 3)
			b.revision++
			b.candidates = b.candidates[2:]
			checkSlots(t, s.update(slotStart, b), 0, 3)
		})
	}
}

func TestSlotNoResurrection(t *testing.T) {
	var s slotScheduler
	b := slotFixture()
	b.candidates[0].expires = slotStart.Add(time.Second)
	checkSlots(t, s.update(slotStart, b), 1, 2)
	b.candidates[0].expires = b.expires
	b.confirmedQuiet = false
	b.revision++
	later := slotStart.Add(2 * time.Second)
	checkSlots(t, s.update(later, b), 0, 2)
	b.confirmedQuiet = true
	b.revision--
	checkSlots(t, s.update(later, b), 0, 2)
	checkSlots(t, s.update(later, slotBatch{generation: 2}), 0, 0)
	checkSlots(t, s.update(later, b), 0, 0)
}
