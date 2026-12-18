package livegame

import (
	"slices"
	"testing"
	"time"
)

// Use the real ring and sealing logic. Only attribution and scores are
// synthetic; the live feed has no verified fight group or end marker.
func episodeFixture(t *testing.T) (*episodeTracker, []ClosedContribution, []carryWindow) {
	t.Helper()
	r, d, g := bindingFixture(t)
	p, _ := trialCarry()
	h := r.bindOpening(d, g, true, p, 10, 8)
	if h == nil {
		t.Fatal("missing roster")
	}
	r.history = timeline{}
	r.emit = func(string, any) {}
	raw := readTen(t, tenRows(false))
	live := normalize(raw, g.QueueID, nil)
	now := time.Now()
	var frames []ClosedContribution
	var cursor uint64
	for i := 0; i <= 361; i++ {
		live.GameTime = i
		if i == 115 || i == 130 || i == 220 || i == 310 {
			raw.roster[0].scores.Kills++
		}
		r.recordLocked(raw, live, now)
		if c, ok := r.ContributionAfter(g, cursor); ok {
			frames = append(frames, c)
			cursor = c.Revision
		}
	}
	if len(frames) != 3 {
		t.Fatal("wrong frame count")
	}
	var players []carryWindow
	for _, seat := range frames[0].Summary.Recent.Allies.Gear[:2] {
		a := replayCarry(seat.ChampionID, 0, 90)
		a.generation = h.generation
		players = append(players, a)
	}
	return &episodeTracker{team: h}, frames, players
}

func annotate(c ClosedContribution, a carryWindow, id uint64, start, end int) episodeClaim {
	return episodeClaim{generation: c.Generation, segment: c.Segment, group: id, start: start, end: end, complete: true, allied: a.allied, champion: a.champion, path: teamfight}
}

func atFrame(c ClosedContribution, players []carryWindow) []carryWindow {
	out := slices.Clone(players)
	for i := range out {
		out[i].start, out[i].end = c.Summary.Recent.Start, c.Summary.Recent.End
		// Deliberately different per window: cannot bypass the episode check.
		out[i].proofs[teamfight].group = c.Revision
	}
	return out
}

func TestFightAcrossBoundaryOnlySupportsItsClosingWindow(t *testing.T) {
	r, f, a := episodeFixture(t)
	fight := annotate(f[0], a[0], 7, 115, 130)
	id := a[0].champion
	for i, c := range f {
		claims := []episodeClaim{fight, fight}
		if i == 2 {
			claims = append(claims, annotate(c, a[0], 8, 300, 310))
		}
		if !r.apply(c, atFrame(c, a), claims) || r.apply(c, atFrame(c, a), claims) {
			t.Fatal("revision", i)
		}
		s := r.team.seats[id]
		if s.current != (i == 2) || s.previous.proofs[teamfight].group != []uint64{0, 7, 8}[i] {
			t.Fatal(i, s)
		}
	}
}

func TestEpisodeSharedAcrossPlayersAndIndependentSuccessor(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		r, f, a := episodeFixture(t)
		var claims []episodeClaim
		for _, player := range a {
			claims = append(claims, annotate(f[0], player, 1, 115, 120), annotate(f[0], player, 2, 205, 220))
		}
		if reverse {
			slices.Reverse(claims)
		}
		for i, c := range f[:2] {
			if i == 1 {
				// Retimed duplicate must not displace the legitimate new episode.
				for j := range claims {
					if claims[j].group == 1 {
						claims[j].end = 130
					}
				}
			}
			if !r.apply(c, atFrame(c, a), claims) {
				t.Fatal(i)
			}
		}
		if len(r.consumed) != 2 {
			t.Fatal("duplicate team credit")
		}
		for _, player := range a {
			s := r.team.seats[player.champion]
			if !s.current || s.previous.proofs[teamfight].group != 2 {
				t.Fatal(s)
			}
		}
	}
}

func TestEpisodeUncertainOrForeign(t *testing.T) {
	r, f, a := episodeFixture(t)
	v := annotate(f[0], a[0], 1, 90, 115)
	bad := v
	bad.end++
	pending := v
	pending.group = 2
	pending.complete = false
	enemy := v
	enemy.group = 3
	enemy.allied = false
	stale := v
	stale.generation++
	stale.group = 4
	if !r.apply(f[0], atFrame(f[0], a), []episodeClaim{bad, v, pending, enemy, stale}) {
		t.Fatal("missing frame")
	}
	if r.team.seats[v.champion].previous.proofs[teamfight].group != 0 {
		t.Fatal("unsupported credit")
	}
	f[1].Segment++
	if r.apply(f[1], atFrame(f[1], a), nil) {
		t.Fatal("crossed discontinuity")
	}
}
