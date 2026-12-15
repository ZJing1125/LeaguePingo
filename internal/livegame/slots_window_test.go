package livegame

import (
	"testing"
	"time"
)

func windowFixture(t *testing.T) (*slotScheduler, slotBatch) {
	t.Helper()
	s := new(slotScheduler)
	b := slotFixture()
	b.position = "BOTTOM"
	b.candidates[1].reasons.personal = b.expires
	b.candidates[2].reasons.phase = b.expires
	checkSlots(t, s.update(slotStart, b), 2, 3)
	b.revision++
	b.candidates[0].reasons.personal = b.expires
	b.window = slotWindow{
		incoming: 1, start: slotStart, end: slotStart.Add(2 * time.Second), minGap: 3 * time.Second,
		quick: slotQuickEntry{b.generation, b.revision, slotBuild, 3, b.expires},
	}
	return s, b
}

func TestSlotWindowRequiresAllEvidence(t *testing.T) {
	for name, change := range map[string]func(*slotBatch){
		"unsafe":           func(b *slotBatch) { b.confirmedQuiet = false },
		"pinned":           func(b *slotBatch) { b.pins[1] = slotBuild },
		"no start":         func(b *slotBatch) { b.window.start = time.Time{} },
		"future":           func(b *slotBatch) { b.window.start = slotStart.Add(time.Second) },
		"ended":            func(b *slotBatch) { b.window.end = slotStart },
		"no gap":           func(b *slotBatch) { b.window.minGap = 0 },
		"no quick":         func(b *slotBatch) { b.window.quick = slotQuickEntry{} },
		"old match":        func(b *slotBatch) { b.window.quick.generation++ },
		"old revision":     func(b *slotBatch) { b.window.quick.revision-- },
		"wrong module":     func(b *slotBatch) { b.window.quick.module = slotCore },
		"wrong fact":       func(b *slotBatch) { b.window.quick.fact = 99 },
		"short coverage":   func(b *slotBatch) { b.window.quick.expires = b.expires.Add(-time.Second) },
		"team only":        func(b *slotBatch) { b.candidates[0].reasons = slotReasons{duty: b.expires, personal: slotStart} },
		"expired":          func(b *slotBatch) { b.candidates[0].expires = slotStart },
		"wrong mode":       func(b *slotBatch) { b.candidates[0].module = slotAugment },
		"duplicate fact":   func(b *slotBatch) { b.window.incoming = 2 },
		"duplicate module": func(b *slotBatch) { b.candidates[0].module = slotThreat },
	} {
		t.Run(name, func(t *testing.T) {
			s, b := windowFixture(t)
			change(&b)
			checkSlots(t, s.update(slotStart, b), 2, 3)
			if !s.nextSwap.IsZero() {
				t.Fatal("blocked request consumed cooldown")
			}
		})
	}
}

func TestSlotWindowOnlyOneSwapUntilBothLimitsPass(t *testing.T) {
	for _, gap := range []time.Duration{time.Second, 3 * time.Second} {
		s, b := windowFixture(t)
		b.pins[0] = slotThreat
		b.window.minGap = gap
		quick := b.window.quick
		checkSlots(t, s.update(slotStart, b), 2, 1)
		if quick != b.window.quick {
			t.Fatal("mutated quick view")
		}
		until := slotStart.Add(max(gap, 2*time.Second))
		b.candidates[2].reasons.personal = b.expires
		b.window.incoming = 3
		b.window.end = b.expires
		b.window.quick.module = slotBaron
		b.window.quick.fact = 1
		b.revision++
		b.window.quick.revision = b.revision
		checkSlots(t, s.update(until.Add(-time.Nanosecond), b), 2, 1)
		b.revision++
		b.window.quick.revision = b.revision
		checkSlots(t, s.update(until, b), 2, 3)
	}
}

func TestSlotWindowNoDeferredSwapOrCrossGameCooldown(t *testing.T) {
	s, b := windowFixture(t)
	b.confirmedQuiet = false
	checkSlots(t, s.update(slotStart, b), 2, 3)
	b.confirmedQuiet = true
	b.revision++
	b.window.quick.revision = b.revision
	checkSlots(t, s.update(b.window.end, b), 2, 3)
	b.revision++
	b.window.end = b.expires
	b.window.quick.revision = b.revision
	checkSlots(t, s.update(slotStart.Add(3*time.Second), b), 2, 1)
	b.generation++
	b.revision = 1
	b.candidates[0].reasons = slotReasons{}
	checkSlots(t, s.update(slotStart.Add(4*time.Second), b), 2, 3)
	b.revision++
	b.window.quick.generation = b.generation
	b.candidates[0].reasons.personal = b.expires
	b.window.quick.revision = b.revision
	checkSlots(t, s.update(slotStart.Add(5*time.Second), b), 2, 1)
}

func TestSlotWindowPreservesSecondSlotAndExpiry(t *testing.T) {
	s, b := windowFixture(t)
	b.window.quick.module = slotThreat
	b.window.quick.fact = 2
	b.expires = slotStart.Add(time.Second)
	checkSlots(t, s.update(slotStart, b), 1, 3)
	checkSlots(t, s.visible(b.expires), 0, 0)
}

func TestSlotWindowCannotChainOrdinaryReplacement(t *testing.T) {
	s, b := windowFixture(t)
	b.candidates[1] = slotCandidate{module: slotCore, fact: 4, expires: b.expires,
		reasons: slotReasons{personal: b.expires}}
	b.candidates[0], b.candidates[1] = b.candidates[1], b.candidates[0]
	checkSlots(t, s.update(slotStart, b), 4, 3)
	if !s.nextSwap.IsZero() {
		t.Fatal("ordinary replacement consumed cooldown")
	}
}
