package engine

import (
	"context"
	"leaguepingo/internal/core"
	"leaguepingo/internal/diagnostics"
	"leaguepingo/internal/source"
	"sync/atomic"
	"testing"
	"time"
)

type acceptingClient struct {
	*fakeClient
	accepted atomic.Bool
	posts    atomic.Int32
}

func (f *acceptingClient) Lobby(context.Context) ([]core.Participant, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]core.Participant(nil), f.roster...), nil
}
func (f *acceptingClient) ReadyCheck(context.Context) (core.ReadyCheck, error) {
	response := "None"
	if f.accepted.Load() {
		response = "Accepted"
	}
	return core.ReadyCheck{State: "InProgress", PlayerResponse: response}, nil
}
func (f *acceptingClient) AcceptReadyCheck(context.Context) error {
	f.posts.Add(1)
	f.accepted.Store(true)
	return nil
}

// minimalClient implements only the base Source roles (session + player
// data) and deliberately lacks ReadyCheckSource and every other optional
// role. It pins the degradation path when a capability is missing.
type minimalClient struct{}

func (minimalClient) Region() string                        { return "CN" }
func (minimalClient) Phase(context.Context) (string, error) { return "Lobby", nil }
func (minimalClient) Roster(context.Context) (int64, []core.Participant, error) {
	return 0, nil, nil
}
func (minimalClient) Name(context.Context, string) (string, error) { return "", nil }
func (minimalClient) History(context.Context, string) (core.HistoryResult, error) {
	return core.HistoryResult{}, nil
}
func (minimalClient) FindByRiotID(context.Context, string) (core.Participant, error) {
	return core.Participant{}, nil
}

// A client without ReadyCheckSource must degrade to "unsupported" instead of
// panicking or accepting: the engine's comma-ok assertion yields a nil
// client, and the readycheck controller reports that state.
func TestAutoAcceptUnsupportedWhenReadyCheckRoleMissing(t *testing.T) {
	e := New(func() (Client, error) { return minimalClient{}, nil }, nil)
	if err := e.ConfigureAutoAccept(true, 0); err != nil {
		t.Fatal(err)
	}
	e.mu.Lock()
	e.client = minimalClient{}
	e.clientVersion = 1
	e.observeAutoAcceptLocked("ReadyCheck")
	e.mu.Unlock()
	if status := e.AutoAcceptStatus().Status; status != "unsupported" {
		t.Fatalf("auto-accept status = %q; want unsupported", status)
	}
}

// The capability inventory is reported to diagnostics as a count: one failed
// record per missing role, one successful record for a complete client.
func TestRecordClientCapabilitiesCountsMissingRoles(t *testing.T) {
	wantMissing := uint64(len(source.MissingCapabilities(minimalClient{})))
	if wantMissing == 0 {
		t.Fatal("minimalClient unexpectedly implements every role")
	}
	before := diagnostics.Default.Snapshot()["source-capabilities"]
	recordClientCapabilities(minimalClient{})
	after := diagnostics.Default.Snapshot()["source-capabilities"]
	if after.Failed != before.Failed+wantMissing || after.Calls != before.Calls+wantMissing {
		t.Fatalf("source-capabilities = %+v; want %d more calls and failures", after, wantMissing)
	}
	if after.LastStatus != 500 {
		t.Fatalf("last status = %d; want 500", after.LastStatus)
	}
	before = after
	recordClientCapabilities(&source.TencentLCU{})
	after = diagnostics.Default.Snapshot()["source-capabilities"]
	if after.Failed != before.Failed || after.Calls != before.Calls+1 || after.LastStatus != 200 {
		t.Fatalf("source-capabilities = %+v; want one success, no new failure", after)
	}
}
func TestAutoAcceptDoesNotWaitForPlayerHistory(t *testing.T) {
	started := make(chan struct{}, 1)
	f := &acceptingClient{fakeClient: &fakeClient{phase: "Lobby", roster: fullTestRoster()}}
	f.historyFn = func(ctx context.Context, _ string) (core.HistoryResult, error) {
		select {
		case started <- struct{}{}:
		default:
		}
		<-ctx.Done()
		return core.HistoryResult{}, ctx.Err()
	}
	e := New(func() (Client, error) { return f, nil }, nil)
	_ = e.ConfigureAutoAccept(true, 0)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { e.Run(ctx); close(done) }()
	defer func() {
		cancel()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Error("shutdown blocked")
		}
	}()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("history did not occupy preparation lane")
	}
	f.mu.Lock()
	f.phase = "ReadyCheck"
	f.mu.Unlock()
	// Same notification path as the existing phase stream, with history still blocked.
	e.mu.Lock()
	e.observeAutoAcceptLocked("ReadyCheck")
	e.mu.Unlock()
	deadline := time.Now().Add(time.Second)
	for !f.accepted.Load() && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if !f.accepted.Load() || f.posts.Load() != 1 {
		t.Fatal("player history blocked the independent acceptance lane")
	}
}
