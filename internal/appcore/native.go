package appcore

import (
	"sync"
	"sync/atomic"

	"leaguepingo/internal/apperrors"
	"leaguepingo/internal/hold"
	"leaguepingo/internal/windowstate"
)

type nativeState struct {
	held      *hold.State
	monitor   *hold.Monitor
	available atomic.Bool
	enabled   atomic.Bool
	mu        sync.RWMutex
	frame     windowstate.Frame
}

func (r *Runtime) EnableNative() {
	r.native.enabled.Store(true)
	r.ApplyHoldSettings()
	monitor, err := hold.Start(r.native.held)
	if err == nil {
		r.native.monitor = monitor
		r.native.available.Store(true)
	}
	r.publishHold()
}

func (r *Runtime) ApplyHoldSettings() {
	cfg := r.Settings.Snapshot()
	r.native.held.Configure(cfg.HoldEnabled, hold.Key(cfg.HoldKey))
}

func (r *Runtime) publishHold() {
	warning := ""
	if !r.native.available.Load() {
		warning = apperrors.Message(apperrors.HoldUnavailable)
	}
	r.emit("hold.state", struct {
		Visible   bool   `json:"visible"`
		Available bool   `json:"available"`
		Warning   string `json:"warning"`
	}{r.native.held.Desired(), r.native.available.Load(), warning})
}

func (r *Runtime) HostStatus() any {
	return r.hostStatusFor(r.Service.Snapshot().ConnectionID)
}

func (r *Runtime) hostStatusFor(connection uint64) any {
	r.native.mu.RLock()
	frame := r.native.frame
	r.native.mu.RUnlock()
	if frame.ConnectionID != connection {
		frame = windowstate.Frame{ConnectionID: connection, Access: windowstate.UnknownAccess()}
	}
	if frame.Access.Self == "" {
		frame.Access = windowstate.UnknownAccess()
	}
	warning := ""
	if !r.native.available.Load() {
		warning = apperrors.Message(apperrors.HoldUnavailable)
	}
	return struct {
		HoldAvailable bool              `json:"holdAvailable"`
		HoldVisible   bool              `json:"holdVisible"`
		HoldWarning   string            `json:"holdWarning"`
		Frame         windowstate.Frame `json:"frame"`
	}{r.native.available.Load(), r.native.held.Desired(), warning, frame}
}
