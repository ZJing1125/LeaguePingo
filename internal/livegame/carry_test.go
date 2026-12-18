package livegame

import "testing"

func trialCarry() (carryPolicy, carryWindow) {
	p := carryPolicy{carryFactors[int]{30, 25, 20, 15, 10}, 70}
	v := carryScore{90, true}
	return p, carryWindow{
		mode: "rift", generation: 1, champion: 103, start: 120, end: 240,
		factors: carryFactors[carryScore]{v, v, v, v, v},
	}
}

func TestCarryCannotSubstituteForFinish(t *testing.T) {
	p, w := trialCarry()
	full := carryScore{100, true}
	w.factors = carryFactors[carryScore]{conversion: full}
	if got := p.assess(w); got != (carryAssessment{undetermined, 2500, 10000}) {
		t.Fatal(got)
	}
	w.proofs[teamfight].group = 1
	w.factors = carryFactors[carryScore]{full, full, full, full, carryScore{}}
	if got := p.assess(w); got != (carryAssessment{undetermined, 9000, 10000}) {
		t.Fatal(got)
	}
	w.factors.finish = carryScore{0, true}
	if got := p.assess(w); got != (carryAssessment{reviewEvidence, 9000, 9000}) {
		t.Fatal(got)
	}
	v := carryScore{80, true}
	w.factors = carryFactors[carryScore]{v, v, v, carryScore{}, carryScore{60, true}}
	if got := p.assess(w); got != (carryAssessment{undetermined, 6600, 8100}) {
		t.Fatal(got)
	}
}

func TestCarryRoutesNeverAddPoints(t *testing.T) {
	p, w := trialCarry()
	for code := 0; code < 243; code++ {
		n := code
		want := noRoute
		for i := range w.proofs {
			switch n % 3 {
			case 0:
				w.proofs[i] = routeProof{}
				if want != eligible {
					want = undetermined
				}
			case 1:
				w.proofs[i] = routeProof{ruledOut: true}
			case 2:
				w.proofs[i] = routeProof{group: 1}
				want = eligible
			}
			n /= 3
		}
		if got := p.assess(w); got != (carryAssessment{want, 9000, 9000}) {
			t.Fatal(code, got)
		}
	}
	w.proofs[teamfight].ruledOut = true
	if p.assess(w).state != reviewEvidence {
		t.Fatal("contradictory attribution")
	}
}

func TestCarryThresholdAndMissingFactors(t *testing.T) {
	p, w := trialCarry()
	w.proofs[setupOpportunity].group = 1
	for code := 0; code < 1024; code++ {
		n := code
		var scores [5]carryScore
		for i := range scores {
			if digit := n % 4; digit != 3 {
				scores[i] = carryScore{50 * digit, true}
			}
			n /= 4
		}
		w.factors = carryFactors[carryScore]{scores[0], scores[1], scores[2], scores[3], scores[4]}
		got := p.assess(w)
		for _, fill := range []int{0, 100} {
			values := scores
			for i := range values {
				if !values[i].known {
					values[i] = carryScore{fill, true}
				}
			}
			w.factors = carryFactors[carryScore]{values[0], values[1], values[2], values[3], values[4]}
			bound := p.assess(w)
			if bound.low != bound.high || fill == 0 && got.low != bound.low || fill == 100 && got.high != bound.high {
				t.Fatal(code, got, bound)
			}
		}
	}
	for _, v := range []int{69, 70} {
		score := carryScore{v, true}
		w.factors = carryFactors[carryScore]{score, score, score, score, score}
		if (p.assess(w).state == eligible) != (v == 70) {
			t.Fatal(v)
		}
	}
}

func TestSustainedCarryBindsTeamChampionAndRoute(t *testing.T) {
	p, a := trialCarry()
	b := a
	b.start, b.end = 240, 360
	a.proofs[teamfight].group = 1
	a.proofs[objectiveControl].group = 2
	b.proofs[teamfight].group = 3
	b.proofs[splitPush].group = 4
	b.proofs[objectiveControl].group = 1
	if got := p.sustained(a, b); got != ([routeCount]bool{teamfight: true}) {
		t.Fatal(got)
	}
	for _, mutate := range []func(*carryWindow){
		func(x *carryWindow) { x.mode = "hextech_aram" },
		func(x *carryWindow) { x.generation++ },
		func(x *carryWindow) { x.champion++ },
		func(x *carryWindow) { x.allied = !x.allied },
		func(x *carryWindow) { x.start-- },
		func(x *carryWindow) { x.start++ },
		func(x *carryWindow) { x.proofs[teamfight].group = 1 },
		func(x *carryWindow) { x.factors.finish = carryScore{} },
	} {
		changed := b
		mutate(&changed)
		if got := p.sustained(a, changed); got != ([routeCount]bool{}) {
			t.Fatal(changed, got)
		}
	}
}
