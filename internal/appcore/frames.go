package appcore

import (
	"context"
	"time"

	"leaguepingo/internal/companion"
	"leaguepingo/internal/windowstate"
)

func (r *Runtime) forwardFrames(ctx context.Context) {
	timer := time.NewTicker(time.Second)
	defer timer.Stop()
	var previous windowstate.Frame
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			if !r.native.enabled.Load() {
				continue
			}
			frame := windowstate.Frame{Access: windowstate.UnknownAccess()}
			snapshot := r.Service.Snapshot()
			if companion.Pregame(snapshot) || companion.InGame(snapshot) {
				frame = windowstate.Capture(companion.InGame(snapshot))
			}
			if frame != previous {
				r.native.mu.Lock()
				r.native.frame = frame
				r.native.mu.Unlock()
				r.emit("window.frame", frame)
				previous = frame
			}
		}
	}
}
