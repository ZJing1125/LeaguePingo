package appcore

import (
	"sync"
	"sync/atomic"
	"time"

	"leaguepingo/internal/apperrors"
	"leaguepingo/internal/hold"
	"leaguepingo/internal/livegame"
	"leaguepingo/internal/windowstate"
)

type nativeState struct {
	holdMu    sync.Mutex
	held      *hold.State
	monitor   *hold.Monitor
	available atomic.Bool
	enabled   atomic.Bool
	mu        sync.RWMutex
	frame     windowstate.Frame
	checked   time.Time
	game      *windowstate.GameBinding
}

func (r *Runtime) EnableNative() {
	r.native.enabled.Store(true)
	r.ApplyHoldSettings()
	monitor, err := hold.StartWithForeground(r.native.held, r.boundGameForeground)
	if err == nil {
		r.native.monitor = monitor
		r.native.available.Store(true)
	}
	r.publishHold()
}

func (r *Runtime) ApplyHoldSettings() {
	cfg := r.Settings.Snapshot()
	r.native.held.Configure(cfg.HoldEnabled, hold.Key(cfg.HoldKey))
	r.native.held.SetToggle(hold.ShortcutKey(cfg.Shortcut), r.triggerToggle)
}

func (r *Runtime) triggerToggle() {
	scope, _ := r.native.game.Context()
	if scope.InGame && r.native.game.Ready(scope) {
		r.emit("window.toggle", struct{}{})
	}
}

func (r *Runtime) publishHold() {
	r.native.holdMu.Lock()
	defer r.native.holdMu.Unlock()
	warning := ""
	if !r.native.available.Load() {
		warning = apperrors.Message(apperrors.HoldUnavailable)
	}
	// Observer notifications must not re-enter the engine's mutex.
	scope, revision := r.native.game.Context()
	available := r.native.available.Load()
	down := available && r.native.held.Desired() && r.native.game.Ready(scope)
	publish := func(quick *livegame.NativeQuick) {
		r.emit("hold.state", struct {
			Quick      *livegame.NativeQuick `json:"quick,omitempty"`
			Visible    bool                  `json:"visible"`
			Available  bool                  `json:"available"`
			Warning    string                `json:"warning"`
			Connection uint64                `json:"connectionId"`
			Game       int64                 `json:"gameId"`
			Revision   uint64                `json:"gameRevision"`
		}{quick, down, available, warning, scope.Connection, scope.GameID, revision})
	}
	if r.live == nil {
		publish(nil)
		return
	}
	r.live.PublishNativeHold(scope.Connection, scope.GameID, down, publish)
}

func (r *Runtime) HostStatus() any {
	return r.hostStatusFor(nativeScope(r.Service.Snapshot()))
}

func (r *Runtime) hostStatusFor(scope windowstate.GameScope) any {
	r.native.mu.RLock()
	frame := r.native.frame
	r.native.mu.RUnlock()
	if frame.ConnectionID != scope.Connection || frame.GameID != scope.GameID {
		frame = windowstate.Frame{ConnectionID: scope.Connection, GameID: scope.GameID, Access: windowstate.UnknownAccess()}
	}
	if frame.Access.Self == "" {
		frame.Access = windowstate.UnknownAccess()
	}
	warning := ""
	if !r.native.available.Load() {
		warning = apperrors.Message(apperrors.HoldUnavailable)
	}
	boundScope, boundRevision := r.native.game.Context()
	return struct {
		HoldAvailable  bool              `json:"holdAvailable"`
		HoldVisible    bool              `json:"holdVisible"`
		HoldWarning    string            `json:"holdWarning"`
		Frame          windowstate.Frame `json:"frame"`
		HoldConnection uint64            `json:"holdConnectionId"`
		HoldGame       int64             `json:"holdGameId"`
		HoldRevision   uint64            `json:"holdGameRevision"`
	}{r.native.available.Load(), boundScope == scope && r.native.held.Desired() && r.native.game.Ready(scope), warning, frame, scope.Connection, scope.GameID, boundRevision}
}
