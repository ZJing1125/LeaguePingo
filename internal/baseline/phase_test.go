package baseline

import "testing"

// Synthetic signed contrasts only. No live score, thresholds or default weights.
// The intentionally extreme weights expose a reversal caused solely by the clock.
type contrast struct {
	development, combat, objectives, scaling, structure int
}

func (x contrast) weighted(w contrast) int {
	return x.development*w.development + x.combat*w.combat +
		x.objectives*w.objectives + x.scaling*w.scaling + x.structure*w.structure
}

func TestPhaseChangeCanReverseAnUnchangedMatch(t *testing.T) {
	early := contrast{4, 3, 2, 1, 1}
	late := contrast{1, 1, 2, 3, 4}
	before := contrast{1, 1, 0, -1, -1}
	for _, tc := range []struct {
		name         string
		now          contrast
		wantObserved int
	}{
		{"unchanged", before, 0},
		{"development improves", contrast{2, 1, 0, -1, -1}, 1},
		{"development deteriorates", contrast{0, 1, 0, -1, -1}, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			old := before.weighted(early)
			current := tc.now.weighted(late)
			// Replay the previous observations using the same weights as today.
			reference := before.weighted(late)
			observed := current - reference
			reweighting := reference - old
			if old <= 0 || current >= 0 || observed != tc.wantObserved || current-old != observed+reweighting {
				t.Fatalf("old=%d current=%d observed=%d reweighting=%d", old, current, observed, reweighting)
			}
		})
	}
}
