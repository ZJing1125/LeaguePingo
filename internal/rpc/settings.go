package rpc

import (
	"context"
	"encoding/json"
	"leaguepingo/internal/appcore"
)

func settingsMethods(s *appcore.Service) map[string]Handler {
	return map[string]Handler{
		"/api/v1/rpc/settings/Info":                            handleInfo(s),
		"/api/v1/rpc/settings/ConfigureGuides":                 handleConfigureGuides(s),
		"/api/v1/rpc/settings/ConfigureAutoAccept":             handleConfigureAutoAccept(s),
		"/api/v1/rpc/settings/AutoAcceptStatus":                handleAutoAcceptStatus(s),
		"/api/v1/rpc/settings/SkipAutoAccept":                  handleSkipAutoAccept(s),
		"/api/v1/rpc/settings/ConfigurePostGame":               handleConfigurePostGame(s),
		"/api/v1/rpc/settings/PostGameStatus":                  handlePostGameStatus(s),
		"/api/v1/rpc/settings/CancelPostGame":                  handleCancelPostGame(s),
		"/api/v1/rpc/settings/ConfigureAnalysisBrief":          handleConfigureAnalysisBrief(s),
		"/api/v1/rpc/settings/PreviewAnalysisBrief":            handlePreviewAnalysisBrief(s),
		"/api/v1/rpc/settings/PreviewAnalysisBriefWithOptions": handlePreviewAnalysisBriefWithOptions(s),
		"/api/v1/rpc/settings/MuteAnalysisBrief":               handleMuteAnalysisBrief(s),
	}
}
func handleInfo(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {

		if err := decodeArgs(raw); err != nil {
			return nil, err
		}
		return s.Info(), nil
	}
}
func handleConfigureGuides(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {
		var enabled bool
		if err := decodeArgs(raw, &enabled); err != nil {
			return nil, err
		}
		return s.ConfigureGuides(enabled)
	}
}
func handleConfigureAutoAccept(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {
		var enabled bool
		var delay int
		if err := decodeArgs(raw, &enabled, &delay); err != nil {
			return nil, err
		}
		return s.ConfigureAutoAccept(enabled, delay)
	}
}
func handleAutoAcceptStatus(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {

		if err := decodeArgs(raw); err != nil {
			return nil, err
		}
		return s.AutoAcceptStatus(), nil
	}
}
func handleSkipAutoAccept(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {

		if err := decodeArgs(raw); err != nil {
			return nil, err
		}
		return s.SkipAutoAccept()
	}
}
func handleConfigurePostGame(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {
		var ret bool
		var queue bool
		var delay int
		var skipHonor bool
		if err := decodeArgs(raw, &ret, &queue, &delay, &skipHonor); err != nil {
			return nil, err
		}
		return s.ConfigurePostGame(ret, queue, delay, skipHonor)
	}
}
func handlePostGameStatus(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {

		if err := decodeArgs(raw); err != nil {
			return nil, err
		}
		return s.PostGameStatus(), nil
	}
}
func handleCancelPostGame(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {

		if err := decodeArgs(raw); err != nil {
			return nil, err
		}
		return s.CancelPostGame()
	}
}
func handleConfigureAnalysisBrief(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {
		var enabled bool
		var audience string
		var includeSelf bool
		if err := decodeArgs(raw, &enabled, &audience, &includeSelf); err != nil {
			return nil, err
		}
		return s.ConfigureAnalysisBrief(enabled, audience, includeSelf)
	}
}
func handlePreviewAnalysisBrief(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {

		if err := decodeArgs(raw); err != nil {
			return nil, err
		}
		return s.PreviewAnalysisBrief(), nil
	}
}
func handlePreviewAnalysisBriefWithOptions(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {
		var includeSelf bool
		if err := decodeArgs(raw, &includeSelf); err != nil {
			return nil, err
		}
		return s.PreviewAnalysisBriefWithOptions(includeSelf), nil
	}
}
func handleMuteAnalysisBrief(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {

		if err := decodeArgs(raw); err != nil {
			return nil, err
		}
		return s.MuteAnalysisBrief(), nil
	}
}
