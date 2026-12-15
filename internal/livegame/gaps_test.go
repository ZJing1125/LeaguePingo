package livegame

import (
	"testing"
	"time"
)

func TestRiftGapsContinuousChase(t *testing.T) {
	// Keep one timeline. The opponents win every interval in kills, but
	// they only take the cumulative lead in the third interval.
	raw := readTen(t, tenRows(true))
	for i := range raw.roster {
		raw.roster[i].scores.Kills = 1
	}
	raw.roster[0].scores.Kills += 3
	raw.roster[0].level += 2
	var h timeline
	now := time.Now()
	want := []TeamGap{
		{3, 1, true, GapNarrowed},
		{1, 0, true, GapTied},
		{0, -1, true, GapOpened},
		{-1, -2, true, GapWidened},
		{-2, -1, true, GapNarrowed},
		{-1, 1, true, GapReversed},
	}
	for i := 0; i <= 360; i++ {
		switch i {
		case 30, 60, 120, 180, 240:
			raw.roster[5].scores.Kills++
			raw.roster[0].scores.Deaths++
		case 300, 330, 360:
			raw.roster[0].scores.Kills++
			raw.roster[5].scores.Deaths++
		}
		at := now.Add(time.Duration(i) * time.Second)
		h.observe(raw, Snapshot{Status: "active", Mode: "rift", GameTime: i}, "Ahri", fixturePatch, at)
		if i == 0 || i%60 != 0 {
			continue
		}
		m, ok := h.measure(60, at)
		if !ok {
			t.Fatal(i)
		}
		g := m.summary("rift").RiftGaps
		if g.Kills != want[i/60-1] || g.Levels != (TeamGap{2, 2, true, GapUnchanged}) {
			t.Fatalf("second %d: %+v", i, g)
		}
	}
}

func TestRiftGapsLossOfEvidence(t *testing.T) {
	m := assessmentPeriods(t, func(i int, r *roster) {
		switch i {
		case 310:
			r[6].scores.Kills = 0
		case 311:
			r[6].scores.Kills = 12
		case 340:
			r[1].level++
		}
	})
	g := m.summary("rift").RiftGaps
	if !g.Kills.EndKnown || g.Kills.Movement != GapUnknown || g.Levels != (TeamGap{0, 1, true, GapOpened}) {
		t.Fatal(g)
	}
	for _, mode := range []string{"other", "aram", "hextech_aram", ""} {
		if m.summary(mode).RiftGaps != (RiftGaps{}) {
			t.Fatal(mode)
		}
	}
	m = assessmentPeriods(t, func(i int, r *roster) {
		if i == 400 {
			r[1].level = 0
		}
	})
	g = m.summary("rift").RiftGaps
	if g.Levels != (TeamGap{}) || g.Kills.Movement != GapUnchanged {
		t.Fatal(g)
	}
}
