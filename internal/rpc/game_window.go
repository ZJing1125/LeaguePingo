package rpc

import (
	"context"
	"encoding/json"
	"strconv"

	"leaguepingo/internal/appcore"
	"leaguepingo/internal/apperrors"
)

func gameWindowMethod(runtime *appcore.Runtime, focus bool) Handler {
	return func(ctx context.Context, args []json.RawMessage) (any, error) {
		var own string
		var connection uint64
		var game int64
		var revision uint64
		if err := decodeArgs(args, &own, &connection, &game, &revision); err != nil {
			return nil, err
		}
		handle, err := strconv.ParseUint(own, 10, 64)
		if err != nil || uint64(uintptr(handle)) != handle || game < 0 {
			return nil, apperrors.New(apperrors.InvalidResponse)
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if focus {
			return runtime.FocusGame(ctx, uintptr(handle), connection, game, revision), nil
		}
		return runtime.AuthorizeGame(uintptr(handle), connection, game, revision), nil
	}
}
