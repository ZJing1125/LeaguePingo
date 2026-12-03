package appcore

import (
	"context"
	"encoding/json"
	"leaguepingo/internal/core"
	"leaguepingo/internal/hold"
	"leaguepingo/internal/windowstate"
	"testing"
)

func TestNativeObserverNotificationDoesNotReenterEngine(t *testing.T) {
	var events int
	r := &Runtime{emit: func(_ string, v any) {
		events++
		data, err := json.Marshal(v)
		if err != nil || len(data) == 0 {
			t.Fatal("invalid hold DTO")
		}
	}}
	r.native.game = windowstate.NewGameBinding()
	r.native.held = hold.New(r.publishHold)
	// Service is deliberately nil: callbacks must use the cached observer scope.
	r.native.held.Allow(true)
	r.observeNative(core.Snapshot{Connected: true, ConnectionID: 1, GameID: 7, Phase: "InProgress"})
	if events < 2 || r.native.held.Desired() {
		t.Fatal("scope invalidation did not publish safely")
	}
}

func TestInactiveGameActionsFailWithoutNativeCalls(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r := Open(ctx, t.TempDir(), nil, nil)
	t.Cleanup(func() { _ = r.Close() })
	if r.AuthorizeGame(1, 0, 0, 0) || r.FocusGame(ctx, 1, 0, 0, 0) {
		t.Fatal("inactive game authorized")
	}
}
