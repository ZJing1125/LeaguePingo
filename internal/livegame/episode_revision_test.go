package livegame

import "testing"

func TestEpisodeRevisionRebuildsPersistentCore(t *testing.T) {
	r, f, a := episodeFixture(t)
	batches := [][]carryWindow{atFrame(f[0], a), atFrame(f[1], a), atFrame(f[2], a)}
	review := newEpisodeReview(r.team, f, batches)
	gen, seg := f[0].Generation, f[0].Segment
	first, second := a[0].champion, a[1].champion
	claims := []episodeClaim{
		annotate(f[0], a[0], 1, 100, 120), annotate(f[0], a[1], 1, 100, 120),
		annotate(f[1], a[0], 2, 200, 220), annotate(f[1], a[1], 2, 200, 220),
	}
	f[0].Segment++
	batches[0][1].champion = 0
	check := func(version uint64, set []episodeClaim, one, two bool) {
		t.Helper()
		if !review.replace(gen, seg, version, set) || review.result.seats[first].current != one || review.result.seats[second].current != two {
			t.Fatalf("wrong core after revision %d", version)
		}
	}
	check(1, claims, true, true)
	prior := review.result
	check(2, claims[1:], false, true)
	if !prior.seats[first].current || r.team.end != 0 || review.result.reviewSurprise(first) {
		t.Fatal("mutated prior snapshot or retained surprise")
	}
	check(3, claims, true, true)
	claims[0].end, claims[1].end = 130, 130
	check(4, claims, false, false)
	check(5, claims[2:], false, false)
	check(6, []episodeClaim{}, false, false)
}

func TestEpisodeRevisionRejectsStaleOrMixedInput(t *testing.T) {
	r, f, a := episodeFixture(t)
	review := newEpisodeReview(r.team, f[:2], [][]carryWindow{atFrame(f[0], a), atFrame(f[1], a)})
	gen, seg := f[0].Generation, f[0].Segment
	claims := []episodeClaim{annotate(f[0], a[0], 1, 90, 115), annotate(f[1], a[0], 2, 180, 210)}
	if !review.replace(gen, seg, 2, claims) {
		t.Fatal("initial revision")
	}
	before := review.result
	claims[1].generation++
	empty := []episodeClaim{}
	if review.replace(gen, seg, 1, empty) || review.replace(gen, seg, 2, empty) || review.replace(gen+1, seg, 3, empty) ||
		review.replace(gen, seg+1, 3, empty) || review.replace(gen, seg, 3, nil) || review.replace(gen, seg, 3, claims) ||
		review.result != before || review.version != 2 || !before.seats[a[0].champion].current {
		t.Fatal("invalid revision changed published result")
	}
	if !review.replace(gen, seg, 3, empty) || review.result.seats[a[0].champion].current {
		t.Fatal("explicit withdrawal failed")
	}
}

func TestEpisodeRevisionRejectsBrokenClip(t *testing.T) {
	r, f, a := episodeFixture(t)
	f[1].Segment++
	review := newEpisodeReview(r.team, f[:2], [][]carryWindow{atFrame(f[0], a), atFrame(f[1], a)})
	if review.replace(f[0].Generation, f[0].Segment, 1, []episodeClaim{}) || review.version != 0 || review.result != nil {
		t.Fatal("published a partial replay across a discontinuity")
	}
}

func TestEveryRouteRequiresIndependentAttributionAndSupportsWithdrawal(t *testing.T) {
	for path := route(0); path < routeCount; path++ {
		r, f, a := episodeFixture(t)
		review := newEpisodeReview(r.team, f[:2], [][]carryWindow{atFrame(f[0], a), atFrame(f[1], a)})
		claims := []episodeClaim{annotate(f[0], a[0], 1, 80, 109), annotate(f[1], a[0], 2, 170, 201)}
		claims[0].path, claims[1].path = path, path
		check := func(version uint64, set []episodeClaim, want bool) {
			t.Helper()
			if !review.replace(f[0].Generation, f[0].Segment, version, set) || review.result.seats[a[0].champion].current != want {
				t.Fatalf("path %d revision %d", path, version)
			}
		}
		check(1, claims, true)
		check(2, claims[:1], false)
		claims[1].path = (path + 1) % routeCount
		check(3, claims, false)
		claims[1].path = path
		claims[1].complete = false
		check(4, claims, false)
		check(5, []episodeClaim{}, false)
	}
}
