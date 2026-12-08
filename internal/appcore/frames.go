package appcore

import (
	"context"
	"time"

	"leaguepingo/internal/companion"
	"leaguepingo/internal/windowstate"
)

func (r *Runtime) forwardFrames(ctx context.Context) {
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	var previous windowstate.Frame
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			delay := time.Second
			if !r.native.enabled.Load() {
				timer.Reset(delay)
				continue
			}
			frame := windowstate.Frame{Access: windowstate.UnknownAccess()}
			snapshot := r.Service.Snapshot()
			scope := nativeScope(snapshot)
			r.observeNative(snapshot)
			changed := false
			if companion.Pregame(snapshot) || companion.InGame(snapshot) {
				pid, created := r.Service.engine.ClientProcess(snapshot.ConnectionID)
				frame, changed = r.native.game.Capture(scope, pid, created)
			}
			frame.ConnectionID = snapshot.ConnectionID
			frame.GameID = snapshot.GameID
			if !r.sameGameScope(scope) {
				timer.Reset(delay)
				continue
			}
			if companion.Pregame(snapshot) && frame.ClientActive {
				delay = 16 * time.Millisecond
			}
			if changed {
				r.native.held.Allow(false)
			}
			r.native.held.Allow(scope.InGame && frame.GameAvailable)
			r.native.mu.Lock()
			r.native.frame, r.native.checked = frame, time.Now()
			r.native.mu.Unlock()
			if frame != previous {
				r.emit("window.frame", frame)
				previous = frame
			}
			timer.Reset(delay)
		}
	}
}
