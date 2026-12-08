package rpc

import (
	"context"
	"encoding/json"

	"leaguepingo/internal/appcore"
	"leaguepingo/internal/settings"
)

func hostSettingsMethods(runtime *appcore.Runtime) map[string]Handler {
	s := runtime.Service
	return map[string]Handler{
		"/api/v1/rpc/settings/ConfigureCompanion": func(ctx context.Context, args []json.RawMessage) (any, error) {
			var sidebar, preview bool
			var width int
			if err := decodeArgs(args, &sidebar, &preview, &width); err != nil {
				return nil, err
			}
			return s.ConfigureCompanion(sidebar, preview, width)
		},
		"/api/v1/rpc/settings/ConfigureHold": func(ctx context.Context, args []json.RawMessage) (any, error) {
			var enabled bool
			var key string
			if err := decodeArgs(args, &enabled, &key); err != nil {
				return nil, err
			}
			info, err := s.ConfigureHold(enabled, key)
			if err == nil {
				runtime.ApplyHoldSettings()
			}
			return info, err
		},
		"/api/v1/rpc/settings/ConfigureShortcut": func(ctx context.Context, args []json.RawMessage) (any, error) {
			var key string
			if err := decodeArgs(args, &key); err != nil {
				return nil, err
			}
			info, err := s.ConfigureShortcut(key)
			if err == nil {
				runtime.ApplyHoldSettings()
			}
			return info, err
		},
		"/api/v1/rpc/settings/SetOverlayPinned": func(ctx context.Context, args []json.RawMessage) (any, error) {
			var pinned bool
			if err := decodeArgs(args, &pinned); err != nil {
				return nil, err
			}
			return s.SetOverlayPinned(pinned)
		},
	}
}

func windowBoundsMethod(runtime *appcore.Runtime) Handler {
	return func(ctx context.Context, args []json.RawMessage) (any, error) {
		var main bool
		var rect settings.Rect
		if err := decodeArgs(args, &main, &rect); err != nil {
			return nil, err
		}
		return nil, runtime.SaveWindowBounds(main, rect)
	}
}
