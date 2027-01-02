package guides

import (
	"context"
	"errors"

	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"leaguepingo/internal/core"
	"leaguepingo/internal/diagnostics"
)

type fakeProvider struct {
	mu    sync.Mutex
	calls int
	fail  bool
	block chan struct{}
}

func TestGuideCacheWriteFailureKeepsMemoryAndRemovesOwnTemporaryFile(t *testing.T) {
	q := Query{Mode: "aram-mayhem", Champion: 3}
	g := &Guide{Query: q, FetchedAt: time.Now(), SourceURL: "https://op.gg/zh-cn/lol/champions/galio/aram-mayhem"}
	key, dir := cacheKey(q), t.TempDir()
	s := &Service{dir: dir, cache: map[string]*Guide{key: g}}
	// A nonempty destination directory makes Rename fail on Windows and Unix.
	blocker := filepath.Join(dir, key+".json")
	if err := os.Mkdir(blocker, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(blocker, "preserve"), []byte("synthetic"), 0600); err != nil {
		t.Fatal(err)
	}
	before := diagnostics.Default.Snapshot()["guide-cache-write"].Failed
	s.save(key, g)
	if s.cached(q) != g {
		t.Fatal("optional disk failure discarded the available guide")
	}
	if _, err := os.Stat(filepath.Join(dir, key+".json.tmp")); !os.IsNotExist(err) {
		t.Fatal("failed write left its temporary file")
	}
	if _, err := os.Stat(filepath.Join(blocker, "preserve")); err != nil {
		t.Fatal("cache cleanup touched an existing unrelated entry")
	}
	if next := diagnostics.Default.Snapshot()["guide-cache-write"]; next.Failed != before+1 || next.LastStatus != 500 {
		t.Fatal("cache failure was not recorded safely")
	}
}

type timeoutProvider struct{}

func (timeoutProvider) Fetch(ctx context.Context, _ Query) (*Guide, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

func (f *fakeProvider) Fetch(ctx context.Context, q Query) (*Guide, error) {
	f.mu.Lock()
	f.calls++
	fail := f.fail
	f.mu.Unlock()
	if f.block != nil {
		<-f.block
	}
	if fail {
		return nil, errors.New("synthetic unavailable")
	}
	return &Guide{Query: q, Version: "16.21", FetchedAt: time.Now(), SourceURL: "https://op.gg/zh-cn/lol/champions/galio/build", Builds: []BuildSection{{Label: "核心装备", Options: []Build{{IDs: []int{3152}}}}}}, nil
}
func guideSnapshot() core.Snapshot {
	return core.Snapshot{ConnectionID: 1, SelfKey: "self", GameID: 42, QueueID: 420, Connected: true, Phase: "InProgress", GameVersion: "16.21.1", Participants: []core.Participant{{Key: "self", ChampionID: 3, ChampionState: "selected", Position: "mid", Team: "ally"}, {Key: "enemy", ChampionID: 103, Position: "mid", Team: "enemy"}}}
}
func waitGuide(t *testing.T, s *Service, status string) {
	t.Helper()
	end := time.Now().Add(3 * time.Second)
	for time.Now().Before(end) {
		if s.Snapshot().Status == status {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("expected %s got %+v", status, s.Snapshot())
}
func TestRuneGuideDuringHover(t *testing.T) {
	s := New(t.Context(), t.TempDir(), &fakeProvider{})
	snap := guideSnapshot()
	snap.Phase = "ChampSelect"
	snap.Participants[0].ChampionState = "intent"
	s.Observe(snap)
	waitGuide(t, s, "ready")
	snap.DraftBans = []int{3}
	s.Observe(snap)
	if g := s.Snapshot(); g.Base != nil || g.Matchup != nil {
		t.Fatal("banned hover retained guide")
	}
}

func TestGuidePreparationCachingModeAndFailure(t *testing.T) {
	ctx, c := context.WithCancel(context.Background())
	defer c()
	f := &fakeProvider{}
	dir := t.TempDir()
	s := New(ctx, dir, f)
	snap := guideSnapshot()
	s.Observe(snap)
	for range 20 {
		s.Observe(snap)
	}
	waitGuide(t, s, "ready")
	f.mu.Lock()
	calls := f.calls
	f.mu.Unlock()
	if calls != 2 {
		t.Fatal("duplicate snapshots caused requests", calls)
	}
	if s.Snapshot().Matchup == nil {
		t.Fatal("no explicit lane matchup")
	}
	other := New(ctx, dir, f)
	other.Observe(snap)
	waitGuide(t, other, "ready")
	f.mu.Lock()
	if f.calls != calls {
		t.Fatal("disk cache not used")
	}
	f.fail = true
	f.mu.Unlock()
	// A failed ranked refresh has nothing to persist. Simulate a slow
	// disk writer and require the in-memory fallback to finish independently.
	func() {
		s.cacheWriteMu.Lock()
		defer s.cacheWriteMu.Unlock()
		loading, err := s.Select("mid", 103, true)
		if err != nil || loading.Status != "loading" || loading.Base == nil || loading.Matchup == nil {
			t.Fatal("forced refresh lost cached data or did not start", err)
		}
		waitGuide(t, s, "partial")
	}()
	f.mu.Lock()
	refreshCalls := f.calls - calls
	f.mu.Unlock()
	if refreshCalls != 2 || s.Snapshot().Matchup == nil {
		t.Fatal("expected one failed refresh per cached query", refreshCalls)
	}
	if s.Snapshot().Base == nil {
		t.Fatal("failed refresh erased cached guide")
	}
	snap.QueueID = 99999
	s.Observe(snap)
	if s.Snapshot().Status != "unsupported" || s.Snapshot().Base != nil {
		t.Fatal("unknown mode reused ARAM/ranked guide")
	}
	snap.QueueID = 450
	s.Observe(snap)
	waitGuide(t, s, "failed")
	if s.Snapshot().Query.Opponent != 0 {
		t.Fatal("ARAM sent lane matchup")
	}
	files, _ := os.ReadDir(dir)
	for _, file := range files {
		b, _ := os.ReadFile(filepath.Join(dir, file.Name()))
		if len(b) > 256<<10 {
			t.Fatal("oversized cache")
		}
	}
}
func TestCancelledLateGuideAndUnknownPosition(t *testing.T) {
	ctx, c := context.WithCancel(context.Background())
	defer c()
	f := &fakeProvider{block: make(chan struct{})}
	s := New(ctx, t.TempDir(), f)
	snap := guideSnapshot()
	snap.Participants[0].Position = ""
	s.Observe(snap)
	if s.Snapshot().Status != "position" {
		t.Fatal("guessed lane")
	}
	if _, err := s.Select("mid", 999, false); err == nil {
		t.Fatal("arbitrary enemy accepted")
	}
	_, _ = s.Select("mid", 103, false)
	time.Sleep(850 * time.Millisecond)
	snap.ConnectionID = 2
	snap.Connected = false
	s.Observe(snap)
	close(f.block)
	time.Sleep(50 * time.Millisecond)
	if s.Snapshot().Status != "idle" || s.Snapshot().Base != nil {
		t.Fatal("late guide leaked across connection")
	}
}

func TestGuideToggleAndTotalTimeoutFallback(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := New(ctx, t.TempDir(), timeoutProvider{})
	s.fetchTimeout = 25 * time.Millisecond
	snap := guideSnapshot()
	snap.QueueID = 450
	snap.MapID = 12
	snap.GameMode = "ARAM"
	snap.Participants[0].Position = ""
	s.Observe(snap)
	waitGuide(t, s, "failed")
	state := s.Snapshot()
	if state.Message == "" || state.SourceURL != "https://op.gg/zh-cn/lol/modes/aram/galio/build" {
		t.Fatalf("timeout did not expose a bounded fallback: %+v", state)
	}
	state = s.SetEnabled(false)
	if state.Status != "disabled" || state.Base != nil || state.Matchup != nil {
		t.Fatalf("disabled guide retained an entry: %+v", state)
	}
	state = s.SetEnabled(true)
	if state.Status != "loading" {
		t.Fatalf("re-enabled guide did not resume: %+v", state)
	}
}

func TestModeClassificationDoesNotAliasVariants(t *testing.T) {
	for _, tc := range []struct {
		q, mapID       int
		game, expected string
		reference      bool
	}{{420, 11, "CLASSIC", "ranked", false}, {440, 11, "CLASSIC", "flex", false}, {450, 12, "ARAM", "aram", false}, {2400, 12, "ARAM", "aram-mayhem", false}, {2400, 11, "CLASSIC", "", false}, {2420, 12, "ARAM", "", false}, {420, 12, "ARAM", "", false}, {450, 12, "ARAM_MAYHEM", "", false}, {430, 11, "CLASSIC", "ranked", true}} {
		got, _, ref := mode(core.Snapshot{QueueID: tc.q, MapID: tc.mapID, GameMode: tc.game})
		if got != tc.expected || ref != tc.reference {
			t.Fatalf("wrong mode %+v -> %s %t", tc, got, ref)
		}
	}
}

func TestMemoryGuideRetentionAndMayhemCandidates(t *testing.T) {
	ctx, c := context.WithCancel(context.Background())
	defer c()
	s := New(ctx, "", &fakeProvider{})
	q := Query{Mode: "aram-mayhem", Champion: 3, Position: "mid"}
	s.cache[cacheKey(q)] = &Guide{Query: q, FetchedAt: time.Now().Add(-8 * 24 * time.Hour)}
	if s.cached(q) != nil {
		t.Fatal("expired in-memory guide returned")
	}
	snap := guideSnapshot()
	snap.QueueID = 2400
	snap.Participants[0].Position = ""
	s.Observe(snap)
	if s.Snapshot().Query.Position != "mid" || s.Snapshot().Query.Opponent != 0 || s.Snapshot().Status == "position" {
		t.Fatal("Mayhem requested a lane or enemy")
	}
	s.mu.Lock()
	s.state.Base = &Guide{Query: q, Augments: []Augment{{ID: 1}, {ID: 2}, {ID: 3}, {ID: 4}}}
	s.mu.Unlock()
	got, err := s.Candidates(s.Snapshot().Scope, 3, []int{1, 2, 3})
	if err != nil || len(got.Candidates) != 3 {
		t.Fatal(err)
	}
	for _, ids := range [][]int{{1, 2, 3, 4}, {1, 1}, {99}} {
		if _, err := s.Candidates(s.Snapshot().Scope, 3, ids); err == nil {
			t.Fatal("invalid candidates accepted")
		}
	}
	snap.Participants[0].ChampionID = 99
	s.Observe(snap)
	if len(s.Snapshot().Candidates) > 0 {
		t.Fatal("old champion candidates retained")
	}
}

func TestExplicitPicksOnly(t *testing.T) {
	s := New(context.Background(), "", &fakeProvider{})
	s.state = State{Scope: "one", Query: Query{Champion: 3, Mode: "aram-mayhem"}, Base: &Guide{Augments: []Augment{{ID: 1}, {ID: 2}, {ID: 3}, {ID: 4}, {ID: 5}}}}
	before, _ := s.Candidates("one", 3, []int{1, 2})
	if len(before.Picked) > 0 {
		t.Fatal(before)
	}
	after, err := s.Pick("one", 3, 1, true)
	if err != nil || len(after.Candidates) > 0 || len(after.Picked) != 1 || len(before.Candidates) != 2 {
		t.Fatal(after, err)
	}
	if _, err = s.Candidates("one", 3, []int{1}); err == nil {
		t.Fatal("picked offered again")
	}
	for _, id := range []int{2, 3, 4} {
		if _, err = s.Pick("one", 3, id, true); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = s.Pick("one", 3, 5, true); err == nil {
		t.Fatal("fifth")
	}
	if _, err = s.Pick("two", 3, 1, false); err == nil {
		t.Fatal("wrong scope")
	}
	if _, err = s.Pick("one", 4, 1, false); err == nil {
		t.Fatal("wrong hero")
	}
	if st, err := s.Pick("one", 3, 1, false); err != nil || len(st.Picked) != 3 || after.Picked[0] != 1 {
		t.Fatal(st, err)
	}
}

func TestMayhemLocalRecordWithoutGuide(t *testing.T) {
	s := New(context.Background(), "", &fakeProvider{})
	s.state = State{Scope: "now", Status: "failed", Query: Query{Champion: 67, Mode: "aram-mayhem"}}
	if st, err := s.Candidates("now", 67, []int{1113, 3131}); err != nil || len(st.Picked) != 0 {
		t.Fatal(st, err)
	}
	if st, err := s.Pick("now", 67, 1113, true); err != nil || len(st.Picked) != 1 || len(st.Candidates) != 0 {
		t.Fatal(st, err)
	}
	if _, err := s.Pick("now", 67, 999999, true); err == nil {
		t.Fatal("unknown local card")
	}
	if st, err := s.Pick("now", 67, 1113, false); err != nil || len(st.Picked) != 0 {
		t.Fatal(st, err)
	}
	s.state.Query.Mode = "arena"
	if _, err := s.Candidates("now", 67, []int{1113}); err == nil {
		t.Fatal("mayhem cards in arena")
	}
	s.state.Query.Mode = "aram-mayhem"
	s.state.Status = "disabled"
	if _, err := s.Pick("now", 67, 1113, true); err == nil {
		t.Fatal("disabled panel accepted a pick")
	}
}
