package livegame

import "testing"

// Three independent synthetic reasons: team duty (Baron), personal danger
// (threat), and phase (build breakpoint). The scheduler tracks the reasons
// independently but gives them the same priority.
func TestSlotConflictMatrix(t *testing.T) {
	orders := [][3]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}}
	for _, role := range []string{"TOP", "JUNGLE", "MIDDLE", "BOTTOM", "UTILITY"} {
		for mask := 0; mask < 8; mask++ {
			for _, order := range orders {
				b := slotFixture()
				b.position = role
				src := b.candidates
				b.candidates = nil
				for _, index := range order {
					c := src[index]
					if mask&(1<<index) != 0 {
						switch c.module {
						case slotBaron:
							c.reasons.duty = b.expires
						case slotThreat:
							c.reasons.personal = b.expires
						case slotBuild:
							c.reasons.phase = b.expires
						}
					}
					b.candidates = append(b.candidates, c)
				}
				checkSlotConflict(t, b, mask, order)
			}
		}
	}
}

func checkSlotConflict(t *testing.T, b slotBatch, mask int, order [3]int) {
	t.Helper()
	var cold, warm slotScheduler
	first := cold.update(slotStart, b)

	// Start with only threat and build available. Change all three signals
	// together while frozen, then replay exactly that batch when quiet.
	initial := slotFixture()
	initial.position = b.position
	initial.candidates = initial.candidates[1:]
	checkSlots(t, warm.update(slotStart, initial), 2, 3)
	b.revision++
	b.confirmedQuiet = false
	checkSlots(t, warm.update(slotStart, b), 2, 3)
	b.revision++
	b.confirmedQuiet = true
	resumed := warm.update(slotStart, b)

	if mask == 7 {
		// Characterize the tie, without choosing a product priority.
		checkSlots(t, first, b.candidates[0].fact, b.candidates[1].fact)
		checkSlots(t, resumed, 2, 3)
		return
	}
	for _, pair := range [][2]slotCandidate{first, resumed} {
		a, z := pair[0].fact, pair[1].fact
		if a == 0 || z == 0 || a == z {
			t.Fatalf("%s mask=%d order=%v invalid pair %d %d", b.position, mask, order, a, z)
		}
		for _, c := range b.candidates {
			if c.contextual() && c.fact != a && c.fact != z {
				t.Fatalf("%s mask=%d order=%v lost relevant fact %d", b.position, mask, order, c.fact)
			}
		}
		if b.position == "BOTTOM" && mask&1 == 0 && (a == 1 || z == 1) {
			t.Fatalf("BOTTOM mask=%d order=%v elevated default Baron", mask, order)
		}
	}
}
