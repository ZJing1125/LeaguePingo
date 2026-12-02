package appcore

import (
	"math"
	"time"

	"leaguepingo/internal/diagnostics"
)

func (s *Service) RecordUIResponse(category string, elapsedMS float64) {
	switch category {
	case "room-render", "sidebar-render", "player-history-ready", "history-feedback", "history-cache-ready", "history-first-ready", "rating-render", "guide-render":
	default:
		return
	}
	if math.IsNaN(elapsedMS) || math.IsInf(elapsedMS, 0) || elapsedMS < 0 || elapsedMS > 180000 {
		return
	}
	diagnostics.Default.Record("/ui/"+category, time.Duration(elapsedMS*float64(time.Millisecond)), 200, false)
}

func (s *Service) AcknowledgeResponse(id uint64, uiMS float64) {
	if math.IsNaN(uiMS) || math.IsInf(uiMS, 0) || uiMS < 0 || uiMS > 180000 {
		return
	}
	diagnostics.Responses.Acknowledge(id, time.Duration(uiMS*float64(time.Millisecond)))
}
