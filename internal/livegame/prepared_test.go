package livegame

import (
	"context"
	"testing"
	"time"

	"leaguepingo/internal/core"
)

func assertNoPair(t *testing.T, r *Runner, s core.Snapshot) {
	t.Helper()
	got, ok := r.PreparedFor(s)
	if ok || got.Quick != (QuickFacts{}) || got.Summary != (Summary{}) || got.Live.Status != "" || got.SummaryRevision != 0 || !got.ExpiresAt.IsZero() {
		t.Fatal("unavailable pair retained content")
	}
}

// Preload the same ring as the reader uses, then deliver the final observation
// through the actual worker, including the guide and existing emission path.
func TestPreparedWorker(t *testing.T) {
	feed := &feedReader{make(chan Raw)}
	updates := make(chan Snapshot, 8)
	r := NewRunner(context.Background(), feed, func(_ string, v any) { updates <- v.(Snapshot) })
	defer r.Close()
	s, guide := guideFixture()
	r.Observe(s)
	r.SetGuide(guide)
	assertNoPair(t, r, s)
	if (<-updates).Status != "loading" {
		t.Fatal("loading")
	}
	h := measuredHistory(t, func(int, *roster) {})
	r.mu.Lock()
	r.history = h
	r.mu.Unlock()
	raw := readTen(t, tenRows(true))
	*raw.Game.Time = 401
	raw.roster[1].level++
	gold := 125.0
	raw.Active.Gold = &gold
	select {
	case feed.reads <- raw:
	case <-time.After(2 * time.Second):
		t.Fatal("no worker")
	}
	select {
	case live := <-updates:
		p, ok := r.PreparedFor(s)
		if !ok || p.Live.Seq != live.Seq || p.Live.GameTime != 401 || p.Summary.Recent.End != 401 ||
			!p.Summary.HasPrevious || p.Live.Builds.Status != "ready" || p.SummaryRevision == 0 {
			t.Fatal("wrong sample")
		}
		if g := p.Summary.RiftGaps; g.Levels != (TeamGap{0, 1, true, GapOpened}) || g.Kills != (TeamGap{-25, -25, true, GapUnchanged}) {
			t.Fatalf("gaps from wrong observation: %+v", g)
		}
		if q := p.Quick.Build; q.ItemID != live.Builds.Suggestions[0].ID || !q.GoldKnown || q.Gold != 125 || q.ExpiresAt != p.ExpiresAt {
			t.Fatalf("missing first-frame quote: %+v", q)
		}
		checkTotal(t, p.Summary.Recent.Allies.LevelsGained, 5, 1)
		*p.Live.Gold = 0
		p.Live.Builds.Suggestions[0].ID = 0
		p.Summary.Recent.Self.ChampionID = 0
		copy, ok := r.PreparedFor(s)
		if !ok || *copy.Live.Gold != 125 || copy.Live.Builds.Suggestions[0].ID == 0 || copy.Summary.Recent.Self.ChampionID != 103 {
			t.Fatal("mutable shared state")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no frame")
	}
	old := s
	s.GameID++
	assertNoPair(t, r, s)
	r.Observe(s)
	assertNoPair(t, r, s)
	assertNoPair(t, r, old)
	s.Phase = "Lobby"
	r.Observe(s)
	assertNoPair(t, r, s)
}

func preparedFixture(t testing.TB) (*Runner, core.Snapshot, Raw, Snapshot) {
	h := measuredHistory(t, func(int, *roster) {})
	r, s := summaryFixture(t, h)
	r.connection, r.game = s.ConnectionID, s.GameID
	r.generation = 1
	r.emit = func(string, any) {}
	raw := readTen(t, tenRows(false))
	*raw.Game.Time = 401
	live := normalize(raw, s.QueueID, nil)
	r.recordLocked(raw, live, time.Now())
	return r, s, raw, live
}

func TestPreparedDuplicateAndCorrection(t *testing.T) {
	r, s, raw, live := preparedFixture(t)
	original, ok := r.PreparedFor(s)
	if !ok {
		t.Fatal("no frame")
	}
	first := r.history.last
	count := 0
	r.emit = func(string, any) { count++ }
	r.recordLocked(raw, live, first.Add(time.Second))
	if r.summaryRevision != original.SummaryRevision || r.history.last != first || count != 0 {
		t.Fatal("duplicate")
	}
	raw.roster[1].level++
	r.recordLocked(raw, live, first.Add(2*time.Second))
	corrected, ok := r.PreparedFor(s)
	if !ok || corrected.SummaryRevision != original.SummaryRevision+1 || count != 1 ||
		corrected.Live.Seq != original.Live.Seq+1 || corrected.Live.Focus.Evidence.Levels.End != original.Live.Focus.Evidence.Levels.End+1 || corrected.Summary.Recent.Samples != original.Summary.Recent.Samples ||
		corrected.ExpiresAt != original.ExpiresAt || corrected.ExpiresAt != first.Add(4*time.Second) ||
		r.history.last != first {
		t.Fatal("same-second correction must publish changed evidence without extending age")
	}
	checkTotal(t, corrected.Summary.Recent.Allies.LevelsGained, 5, 1)
	fresh, ok := r.SummaryFor(s, previewSeconds)
	if !ok || fresh != corrected.Summary {
		t.Fatal("prepared result diverged")
	}
	raw.roster[1].scores.Kills = 0
	gold := 140
	live.Gold = &gold
	r.recordLocked(raw, live, first.Add(3*time.Second))
	changed, ok := r.PreparedFor(s)
	if !ok || changed.Live.Seq != corrected.Live.Seq+1 || count != 2 || *changed.Live.Gold != 140 {
		t.Fatal("wire change")
	}
	checkTotal(t, changed.Summary.Recent.Allies.Kills, 4, 0)
	r.recordLocked(raw, live, first.Add(4*time.Second))
	assertNoPair(t, r, s)
}

func TestPreparedInvalidation(t *testing.T) {
	for _, cause := range []string{"expired", "failed", "noRoster", "clockReset", "mode", "closed", "cancelled"} {
		t.Run(cause, func(t *testing.T) {
			r, s, raw, live := preparedFixture(t)
			if _, ok := r.PreparedFor(s); !ok {
				t.Fatal("setup")
			}
			switch cause {
			case "expired":
				r.history.last = time.Now().Add(-4 * time.Second)
			case "failed":
				r.recordLocked(Raw{}, Snapshot{Status: "unavailable"}, time.Now())
			case "noRoster":
				raw.roster = nil
				r.recordLocked(raw, live, time.Now())
			case "clockReset":
				live.GameTime = 5
				r.recordLocked(raw, live, time.Now())
			case "mode":
				live.Mode = "other"
				r.recordLocked(raw, live, time.Now())
			case "closed":
				r.Close()
			case "cancelled":
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				r.parent = ctx
			}
			assertNoPair(t, r, s)
		})
	}
}

func TestPreparedWarmup(t *testing.T) {
	for _, queue := range []int{420, 2400} {
		r, s := summaryFixture(t, timeline{})
		r.connection, r.game, r.queue, s.QueueID = s.ConnectionID, s.GameID, queue, queue
		r.emit = func(string, any) {}
		raw := readTen(t, tenRows(false))
		if queue == 2400 {
			raw.Game.Mode, raw.Game.MapNumber = "ARAM", 12
		}
		now := time.Now()
		for sec := 0; sec <= 2*previewSeconds; sec++ {
			*raw.Game.Time = float64(sec)
			live := normalize(raw, queue, nil)
			// Move the synthetic clock forward through both window boundaries.
			r.recordLocked(raw, live, now.Add(time.Duration(sec-2*previewSeconds)*time.Second))
			if (r.prepared.Recent.Samples > 0) != (sec >= previewSeconds) ||
				r.prepared.HasPrevious != (sec >= 2*previewSeconds) {
				t.Fatalf("window at %d", sec)
			}
		}
		pair, ok := r.PreparedFor(s)
		if !ok || pair.Live.Mode != pair.Summary.Mode || !pair.Summary.SelfChangeKnown || !pair.Quick.SelfChangeKnown {
			t.Fatal("pair")
		}
	}
}

func BenchmarkPreparedFor(b *testing.B) {
	r, s, _, _ := preparedFixture(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if i%1024 == 0 {
			r.history.last = time.Now()
		}
		if _, ok := r.PreparedFor(s); !ok {
			b.Fatal("missing pair")
		}
	}
}

func TestPreparedCorrectionAcrossMissingCounter(t *testing.T) {
	r, s, raw, live := preparedFixture(t)
	// A partially observed last second cannot hide a rollback against the
	// preceding second when the missing value is supplied later.
	raw.roster[1].scores.Assists = 0
	r.recordLocked(raw, live, time.Now())
	raw.roster[1].scores.Assists = 1
	r.recordLocked(raw, live, time.Now())
	assertNoPair(t, r, s)
}

func TestPreparedConcurrentReads(t *testing.T) {
	r, s, raw, live := preparedFixture(t)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 100; i++ {
			live.GameTime++
			raw.roster[1].level++
			r.mu.Lock()
			r.recordLocked(raw, live, time.Now())
			r.mu.Unlock()
		}
	}()
	defer func() { <-done }()
	for i := 0; i < 100; i++ {
		p, ok := r.PreparedFor(s)
		if !ok || p.Live.GameTime != p.Summary.Recent.End || p.Quick.Recent.End != p.Live.GameTime || p.Live.Seq != p.SummaryRevision {
			t.Fatal("torn prepared read")
		}
	}
}
