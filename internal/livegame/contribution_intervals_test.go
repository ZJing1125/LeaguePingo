package livegame

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestContributionSealsCorrectedBoundaryOnce(t *testing.T) {
	// Match time advances via the replay. CPU load must not expire the snapshot.
	synctest.Test(t, replayContributionSealsCorrectedBoundaryOnce)
}

func replayContributionSealsCorrectedBoundaryOnce(t *testing.T) {
	r, s := summaryFixture(t, timeline{})
	r.emit = func(string, any) {}
	raw := readTen(t, tenRows(true))
	live := normalize(raw, s.QueueID, nil)
	now := time.Now()
	var cursor, segment uint64
	for sec := 0; sec <= 481; sec++ {
		live.GameTime = sec
		r.recordLocked(raw, live, now)
		if sec == 120 {
			raw.roster[0].scores.Kills++
			r.recordLocked(raw, live, now)
			r.recordLocked(raw, live, now)
		}
		got, ok := r.ContributionAfter(s, cursor)
		if ok != (sec > 1 && sec%120 == 1) {
			t.Fatal("unexpected publication", sec)
		}
		if !ok {
			continue
		}
		if segment == 0 {
			segment = got.Segment
		}
		if segment != got.Segment || got.Revision <= cursor {
			t.Fatal("cursor or segment changed incorrectly")
		}
		cursor = got.Revision
		w := got.Summary.Recent
		if w.Start != sec-121 || w.End != sec-1 || got.Summary.HasPrevious != (sec > 121) {
			t.Fatal(sec, w.Start, w.End)
		}
		want := 0
		if sec == 121 {
			want = 1
		}
		checkTotal(t, w.Allies.Kills, 5, want)
		if sec == 241 {
			checkTotal(t, got.Summary.Previous.Allies.Kills, 5, 1)
		}
		if _, again := r.ContributionAfter(s, cursor); again {
			t.Fatal("same interval returned again")
		}
	}
	other := s
	other.GameID++
	if _, ok := r.ContributionAfter(other, 0); ok {
		t.Fatal("cross-game observation")
	}
	r.history.last = now.Add(-observationLifetime)
	if _, ok := r.ContributionAfter(s, 0); ok {
		t.Fatal("expired observation")
	}
	r.recordLocked(raw, live, now)
	if _, ok := r.ContributionAfter(s, 0); ok {
		t.Fatal("clock paused across reset")
	}
}

func TestContributionSamplingGaps(t *testing.T) {
	r, s := summaryFixture(t, timeline{})
	r.emit = func(string, any) {}
	raw := readTen(t, tenRows(false))
	live := normalize(raw, s.QueueID, nil)
	now := time.Now()
	feed := func(start, end int) {
		for i := start; i <= end; i++ {
			if i == start+120 {
				continue
			}
			live.GameTime = i
			r.recordLocked(raw, live, now)
		}
	}
	feed(10, 132)
	a, ok := r.ContributionAfter(s, 0)
	if !ok || a.Summary.Recent.Start != 10 || a.Summary.Recent.End != 131 {
		t.Fatal("rounded across missing endpoint")
	}
	feed(133, 252)
	b, ok := r.ContributionAfter(s, a.Revision)
	if !ok || b.Summary.Previous != a.Summary.Recent || b.Summary.Recent.Start != 131 {
		t.Fatal("nonadjacent pair")
	}
	feed(260, 382)
	c, ok := r.ContributionAfter(s, b.Revision)
	if !ok || c.Segment == b.Segment || c.Summary.HasPrevious || c.Summary.Recent.Start != 260 {
		t.Fatal("bridged outage")
	}
	r.recordLocked(Raw{}, Snapshot{Status: "unavailable"}, now)
	if _, ok := r.ContributionAfter(s, 0); ok {
		t.Fatal("retained unavailable data")
	}
	s.QueueID, r.queue = 2400, 2400
	live.Mode = "hextech_aram"
	feed(400, 650)
	if _, ok := r.ContributionAfter(s, 0); ok {
		t.Fatal("ranked evidence in ARAM")
	}
}
