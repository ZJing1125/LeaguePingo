package livegame

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

// Fixture weights/cutoffs from the offline sensitivity study, never defaults.
func trialWindow(start int, values ...int) SituationWindow {
	v := func(i int) Contrast { return Contrast{Known: true, Value: values[i]} }
	return SituationWindow{
		Mode: "rift", Generation: 1, Start: start, End: start + 120,
		Evidence: Dimensions[Contrast]{v(0), v(1), v(2), v(3), v(4)},
		Weights:  Dimensions[int]{30, 20, 25, 15, 10},
	}
}

func TestSituationSameMatch(t *testing.T) {
	scale := RiftScale{30, 100}
	a := trialWindow(0, 1, -1, 2, 0, 0)
	b := trialWindow(120, 1, -1, -2, 0, 0)
	a.Weights = Dimensions[int]{35, 30, 15, 10, 10}
	// Early reference: +35 to -25 (even). Mid: +60 to -40 (behind).
	// Both say weakening but only one supports a reversal.
	want := RiftComparison{Current: Assessment{ExactBand, -1}, Trend: -1, TrendKnown: true}
	if got := scale.Compare(a, b); got != want {
		t.Fatal(got)
	}
	a = trialWindow(0, 2, 2, 0, 0, 0)
	b = trialWindow(120, -2, -2, 0, 0, 0)
	want.Current.Band = -2
	want.ReversalCandidate = true
	if got := scale.Compare(a, b); got != want {
		t.Fatal(got)
	}
	b.Generation++
	if got := scale.Compare(a, b); got.TrendKnown || got.ReversalCandidate || got.Current != want.Current {
		t.Fatal(got)
	}
	b.Generation--
	b.Start++
	if got := scale.Compare(a, b); got.TrendKnown || got.ReversalCandidate {
		t.Fatal(got)
	}
}

func TestPhaseDoesNotInventTrend(t *testing.T) {
	scale := RiftScale{30, 100}
	a := trialWindow(0, 2, 2, 0, -2, -2)
	b := trialWindow(120, 2, 2, 0, -2, -2)
	a.Weights = Dimensions[int]{35, 30, 15, 10, 10}
	b.Weights = Dimensions[int]{20, 15, 15, 25, 25}
	got := scale.Compare(a, b)
	if got.Current != (Assessment{ExactBand, -1}) || !got.TrendKnown || got.Trend != 0 || got.ReversalCandidate {
		t.Fatal(got)
	}
	b.Evidence.Development.Value--
	b.Evidence.Structure.Value++
	if got = scale.Compare(a, b); got.TrendKnown || got.ReversalCandidate {
		t.Fatal(got)
	}
}

func TestSituationPartialEvidence(t *testing.T) {
	scale := RiftScale{30, 100}
	a := trialWindow(0, 2, 2, 0, 0, 0)
	b := trialWindow(120, 2, 2, 0, 0, 0)
	check := func(want Assessment) {
		t.Helper()
		if got := scale.Compare(a, b); got != (RiftComparison{Current: want}) {
			t.Fatalf("%+v want %+v", got, want)
		}
	}
	b.Evidence.Objectives = Contrast{}
	check(Assessment{DirectionOnly, 1})
	b.Evidence.Development = Contrast{}
	check(Assessment{Kind: Insufficient})
	b.Evidence.Objectives.Conflict = true
	check(Assessment{Kind: Conflicting})
	b = trialWindow(120, 0, 0, 0, 0, 0)
	b.Evidence.Structure = Contrast{}
	check(Assessment{ExactBand, 0})
	b.Weights.Combat++
	check(Assessment{})
	b.Weights.Combat--
	b.Evidence.Combat.Value = 3
	check(Assessment{})
}

func TestSituationAllContrastsAndMirror(t *testing.T) {
	scale := RiftScale{30, 100}
	for code := 0; code < 3125; code++ {
		n := code
		var row [5]int
		for i := range row {
			row[i] = n%5 - 2
			n /= 5
		}
		a := trialWindow(0, row[:]...)
		for i := range row {
			row[i] = -row[i]
		}
		b := trialWindow(120, row[:]...)
		x := scale.Compare(a, b)
		a.Evidence, b.Evidence = b.Evidence, a.Evidence
		y := scale.Compare(a, b)
		if !x.TrendKnown || !y.TrendKnown || x.Trend != -y.Trend || x.Current.Kind != ExactBand ||
			y.Current.Kind != ExactBand || x.Current.Band != -y.Current.Band || x.ReversalCandidate != y.ReversalCandidate ||
			x.ReversalCandidate != (x.Current.Band != 0) {
			t.Fatal(code, x, y)
		}
	}
}

func TestSituationSameBandAndModeBoundary(t *testing.T) {
	scale := RiftScale{30, 100}
	for _, side := range []int{-1, 1} {
		a := trialWindow(0, 2*side, side, 0, 0, 0)
		b := trialWindow(120, side, side, 0, 0, 0)
		want := RiftComparison{Current: Assessment{ExactBand, side}, Trend: -side, TrendKnown: true}
		if got := scale.Compare(a, b); got != want {
			t.Fatal(got)
		}
		a.Mode = "hextech_aram"
		if got := scale.Compare(a, b); got != (RiftComparison{Current: want.Current}) {
			t.Fatal(got)
		}
		b.Mode = "hextech_aram"
		if got := scale.Compare(a, b); got != (RiftComparison{}) {
			t.Fatal(got)
		}
	}
}

func TestSituationUnknownsRespectAllCompletions(t *testing.T) {
	// Exhaust all six choices per dimension (five contrasts plus unknown).
	// For every partial input, compare the result with all legal completions.
	scale := RiftScale{30, 100}
	weights := Dimensions[int]{30, 20, 25, 15, 10}
	for code := 0; code < 7776; code++ {
		var row [5]Contrast
		n := code
		for i := range row {
			if digit := n % 6; digit != 5 {
				row[i] = Contrast{Known: true, Value: digit - 2}
			}
			n /= 6
		}
		got, _, _ := scale.evaluate(Dimensions[Contrast]{row[0], row[1], row[2], row[3], row[4]}, weights)
		low, high := completionRange(row[:], []int{30, 20, 25, 15, 10}, 0)
		want := Assessment{}
		switch {
		case low == high:
			want = Assessment{ExactBand, low}
		case low > 0:
			want = Assessment{DirectionOnly, 1}
		case high < 0:
			want = Assessment{DirectionOnly, -1}
		}
		if got != want {
			t.Fatalf("case %d bounds %d..%d, got %+v", code, low, high, got)
		}
	}
}

func completionRange(row []Contrast, weights []int, score int) (int, int) {
	if len(row) == 0 {
		band := (RiftScale{30, 100}).band(score)
		return band, band
	}
	low, high := 2, -2
	for x := -2; x <= 2; x++ {
		if row[0].Known && row[0].Value != x {
			continue
		}
		a, b := completionRange(row[1:], weights[1:], score+x*weights[0])
		low, high = min(low, a), max(high, b)
	}
	return low, high
}

func TestExplainIndependentDeficitsAndCorrections(t *testing.T) {
	scale := RiftScale{30, 100}
	a, b := trialWindow(0, 2, -2, 2, 0, 0), trialWindow(120, 1, -1, -2, 0, 0)
	result, axes := scale.Explain(a, b)
	if result.Trend != -1 || !result.TrendKnown || axes.Development.Current.Value != 1 || axes.Development.Trend != -1 ||
		axes.Combat.Current.Value != -1 || axes.Combat.Trend != 1 || axes.Objectives.Trend != -1 {
		t.Fatal(result, axes)
	}
	b.Evidence.Objectives = Contrast{Known: true, Value: -2, Conflict: true}
	result, axes = scale.Explain(a, b)
	if result.Current.Kind != Conflicting || result.TrendKnown || axes.Objectives.Current.Known || axes.Objectives.TrendKnown || !axes.Combat.TrendKnown {
		t.Fatal(result, axes)
	}
	b.Evidence.Objectives = Contrast{}
	b.Generation++
	result, axes = scale.Explain(a, b)
	if result.TrendKnown || axes.Objectives.Current.Known || !axes.Development.Current.Known {
		t.Fatal(result, axes)
	}
	for _, x := range axes.axes() {
		if x.TrendKnown {
			t.Fatal("crossed discontinuity")
		}
	}
	b.Mode = "hextech_aram"
	if _, axes = scale.Explain(a, b); axes != (Dimensions[AxisEvidence]{}) {
		t.Fatal("rift assessment outside rift")
	}
}

func TestRiftPriorCoverage(t *testing.T) {
	var catalog struct{ Champions map[int]json.RawMessage }
	b, err := os.ReadFile("../../frontend/src/assets/game/catalog.json")
	if err != nil || json.Unmarshal(b, &catalog) != nil || len(catalog.Champions) != 173 || len(riftPriors.Champions) != 173 || priorPatch != "16.24" || riftPriors.Source == "" || riftPriors.Qualitative == "" {
		t.Fatal("missing versioned roster", err)
	}
	var raw struct{ Champions map[int]map[string]any }
	if err := json.Unmarshal(priorJSON, &raw); err != nil {
		t.Fatal(err)
	}
	for id := range catalog.Champions {
		v := riftPriors.Champions[id]
		if !slices.Contains([]string{"top", "mid", "jungle", "adc", "support"}, v.Lane) || v.Prior < -2 || v.Prior > 2 {
			t.Fatal(id, v)
		}
		for _, field := range []string{"early", "mid", "late", "prior"} {
			val, ok := raw.Champions[id][field].(float64)
			if !ok || field != "prior" && (val < -1 || val > 1) {
				t.Fatal(id, field)
			}
		}
	}
}

func TestRiftPriorWindows(t *testing.T) {
	var r roster
	for i, id := range []int{106, 64, 80, 236, 429, 114, 141, 38, 895, 350} {
		r[i] = seat{champion: id, team: optionalTeam(i/5 + 1), self: i == 0}
	}
	for second, want := range map[int]int{480: 1, 1080: 0, 1680: -1} {
		got, _, ok := lineupPower(&r, second)
		if !ok || got != want {
			t.Fatal(second, got)
		}
	}
	r[0].champion = 99999
	r[1].champion = 99998
	if _, _, ok := lineupPower(&r, 480); ok {
		t.Fatal("unknown picks counted")
	}
}
