package rpc

import (
	"context"
	"encoding/json"

	"leaguepingo/internal/appcore"
)

func measurementMethods(s *appcore.Service) map[string]Handler {
	return map[string]Handler{
		"/api/v1/rpc/diagnostics/RecordUIResponse": func(ctx context.Context, raw []json.RawMessage) (any, error) {
			var category string
			var elapsedMS float64
			if err := decodeArgs(raw, &category, &elapsedMS); err != nil {
				return nil, err
			}
			s.RecordUIResponse(category, elapsedMS)
			return nil, nil
		},
		"/api/v1/rpc/diagnostics/AcknowledgeResponse": func(ctx context.Context, raw []json.RawMessage) (any, error) {
			var id uint64
			var uiMS float64
			if err := decodeArgs(raw, &id, &uiMS); err != nil {
				return nil, err
			}
			s.AcknowledgeResponse(id, uiMS)
			return nil, nil
		},
	}
}
