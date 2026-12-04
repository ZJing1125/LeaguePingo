package appcore

import (
	"time"

	"leaguepingo/internal/companion"
	"leaguepingo/internal/core"
	"leaguepingo/internal/windowstate"
)

// HostDiagnostics contains observations only, never native identities or a
// promise that Windows delivered input. Reading it does no native or LCU I/O.
type HostDiagnostics struct {
	State           string             `json:"state"`
	Stage           string             `json:"stage"`
	ClientAvailable bool               `json:"clientAvailable"`
	GameAvailable   bool               `json:"gameAvailable"`
	HoldAvailable   bool               `json:"holdAvailable"`
	Access          windowstate.Access `json:"access"`
}

func (r *Runtime) HostDiagnostics() HostDiagnostics {
	snapshot := r.Service.Snapshot()
	scope, revision := r.native.game.Context()
	r.native.mu.RLock()
	frame, checked := r.native.frame, r.native.checked
	r.native.mu.RUnlock()
	held := r.native.enabled.Load() && r.native.available.Load()
	out := hostDiagnostics(snapshot, scope, revision, frame, checked, time.Now(), held)
	current, currentRevision := r.native.game.Context()
	if !r.sameGameScope(nativeScope(snapshot)) || current != scope || currentRevision != revision {
		out = HostDiagnostics{State: "pending", Stage: "inactive", HoldAvailable: held, Access: windowstate.UnknownAccess()}
	}
	return out
}

func hostDiagnostics(s core.Snapshot, bound windowstate.GameScope, revision uint64, frame windowstate.Frame, checked, now time.Time, held bool) HostDiagnostics {
	out := HostDiagnostics{State: "inactive", Stage: "inactive", HoldAvailable: held, Access: windowstate.UnknownAccess()}
	if companion.InGame(s) {
		out.Stage = "game"
	} else if companion.Pregame(s) {
		out.Stage = "pregame"
	} else {
		return out
	}
	out.State = "pending"
	if !frame.Supported || checked.IsZero() || now.Before(checked) || now.Sub(checked) > 3*time.Second || bound != nativeScope(s) || frame.ConnectionID != s.ConnectionID || frame.GameID != s.GameID || frame.GameRevision != revision {
		return out
	}
	out.State = "observed"
	out.ClientAvailable = frame.Client.Width > 0 && frame.Client.Height > 0
	out.GameAvailable = out.Stage == "game" && frame.GameAvailable
	out.Access.Self = knownElevation(frame.Access.Self)
	if out.ClientAvailable {
		out.Access.Client = knownElevation(frame.Access.Client)
	}
	if out.GameAvailable {
		out.Access.Game = knownElevation(frame.Access.Game)
	}
	out.Access.ElevationMismatch = out.Access.Self == windowstate.ElevationStandard && (out.Access.Client == windowstate.ElevationElevated || out.Access.Game == windowstate.ElevationElevated)
	return out
}

func knownElevation(value windowstate.Elevation) windowstate.Elevation {
	if value == windowstate.ElevationStandard || value == windowstate.ElevationElevated {
		return value
	}
	return windowstate.ElevationUnknown
}
