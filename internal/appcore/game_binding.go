package appcore

import (
	"context"
	"leaguepingo/internal/companion"
	"leaguepingo/internal/core"
	"leaguepingo/internal/windowstate"
)

func nativeScope(s core.Snapshot) windowstate.GameScope {
	return windowstate.GameScope{Connection: s.ConnectionID, GameID: s.GameID, InGame: companion.InGame(s)}
}

func (r *Runtime) observeNative(s core.Snapshot) {
	if r.native.game.Observe(nativeScope(s)) {
		r.native.held.Allow(false)
	}
}

func (r *Runtime) sameGameScope(scope windowstate.GameScope) bool {
	return nativeScope(r.Service.Snapshot()) == scope
}

func (r *Runtime) boundGameForeground() bool {
	scope := nativeScope(r.Service.Snapshot())
	return r.native.game.Foreground(scope) && r.sameGameScope(scope)
}

func (r *Runtime) AuthorizeGame(own uintptr, connection uint64, game int64, revision uint64) bool {
	scope := nativeScope(r.Service.Snapshot())
	if !scope.InGame || scope.Connection != connection || scope.GameID != game {
		return false
	}
	return r.native.game.CanInteract(scope, own, revision) && r.sameGameScope(scope)
}

func (r *Runtime) FocusGame(ctx context.Context, own uintptr, connection uint64, game int64, revision uint64) bool {
	scope := nativeScope(r.Service.Snapshot())
	if !scope.InGame || scope.Connection != connection || scope.GameID != game {
		return false
	}
	return r.native.game.Focus(ctx, scope, own, revision) && r.sameGameScope(scope)
}
