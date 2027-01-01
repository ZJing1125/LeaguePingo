package rpc

import (
	"context"
	"encoding/json"

	"leaguepingo/internal/appcore"
	"leaguepingo/internal/core"
	"leaguepingo/internal/settings"
)

func businessMethods(s *appcore.Service) map[string]Handler {
	return map[string]Handler{
		"/api/v1/rpc/business/ConfigureVoice": func(_ context.Context, raw []json.RawMessage) (any, error) {
			var cfg settings.Voice
			if err := decodeArgs(raw, &cfg); err != nil {
				return nil, err
			}
			return s.ConfigureVoice(cfg)
		},
		"/api/v1/rpc/business/MuteVoice": func(_ context.Context, raw []json.RawMessage) (any, error) {
			var muted bool
			if err := decodeArgs(raw, &muted); err != nil {
				return nil, err
			}
			return s.MuteVoice(muted)
		},
		"/api/v1/rpc/business/LiveSnapshot": func(_ context.Context, raw []json.RawMessage) (any, error) {
			if err := decodeArgs(raw); err != nil {
				return nil, err
			}
			return s.LiveSnapshot(), nil
		},
		"/api/v1/rpc/business/RefreshCurrentRunes": func(ctx context.Context, raw []json.RawMessage) (any, error) {
			if err := decodeArgs(raw); err != nil {
				return nil, err
			}
			return nil, s.RefreshCurrentRunes(ctx)
		},
		"/api/v1/rpc/business/PreviewVoice": func(_ context.Context, raw []json.RawMessage) (any, error) {
			if err := decodeArgs(raw); err != nil {
				return nil, err
			}
			return nil, s.PreviewVoice()
		},
		"/api/v1/rpc/business/Snapshot":            handleSnapshot(s),
		"/api/v1/rpc/business/RefreshReview":       handleRefreshReview(s),
		"/api/v1/rpc/business/SetScoutQueue":       handleSetScoutQueue(s),
		"/api/v1/rpc/business/CurrentPlayer":       handleCurrentPlayer(s),
		"/api/v1/rpc/business/Lookup":              handleLookup(s),
		"/api/v1/rpc/business/LookupPlayer":        handleLookupPlayer(s),
		"/api/v1/rpc/business/RefreshRoster":       handleRefreshRoster(s),
		"/api/v1/rpc/business/RefreshLookup":       handleRefreshLookup(s),
		"/api/v1/rpc/business/RefreshPlayer":       handleRefreshPlayer(s),
		"/api/v1/rpc/business/RefreshHistory":      handleRefreshHistory(s),
		"/api/v1/rpc/business/RetryHistory":        handleRetryHistory(s),
		"/api/v1/rpc/business/RefreshData":         handleRefreshData(s),
		"/api/v1/rpc/business/PrioritizePlayer":    handlePrioritizePlayer(s),
		"/api/v1/rpc/business/HistoryPage":         handleHistoryPage(s),
		"/api/v1/rpc/business/MatchDetail":         handleMatchDetail(s),
		"/api/v1/rpc/business/MatchTimeline":       handleMatchTimeline(s),
		"/api/v1/rpc/business/LoadProfile":         handleLoadProfile(s),
		"/api/v1/rpc/business/EnsureProfile":       handleEnsureProfile(s),
		"/api/v1/rpc/business/LoadRanks":           handleLoadRanks(s),
		"/api/v1/rpc/business/ApplyGuideRunes":     handleApplyGuideRunes(s),
		"/api/v1/rpc/business/GuideStatus":         handleGuideStatus(s),
		"/api/v1/rpc/business/GuideCandidates":     handleGuideCandidates(s),
		"/api/v1/rpc/business/GuidePickedAugments": handleGuidePickedAugments(s),
		"/api/v1/rpc/business/SelectGuide":         handleSelectGuide(s),
		"/api/v1/rpc/business/WaitForQueryIdle":    handleWaitForQueryIdle(s),
		"/api/v1/rpc/business/HistoryPageForQueue": handleHistoryPageForQueue(s),
		"/api/v1/rpc/business/VerifyHistoryQueue":  handleVerifyHistoryQueue(s),
	}
}
func handleSnapshot(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {

		if err := decodeArgs(raw); err != nil {
			return nil, err
		}
		return s.Snapshot(), nil
	}
}
func handleRefreshReview(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {
		var gameID int64
		if err := decodeArgs(raw, &gameID); err != nil {
			return nil, err
		}
		return s.RefreshReview(ctx, gameID)
	}
}
func handleSetScoutQueue(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {
		var queue int
		if err := decodeArgs(raw, &queue); err != nil {
			return nil, err
		}
		return s.SetScoutQueue(queue)
	}
}
func handleCurrentPlayer(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {
		var connectionID uint64
		if err := decodeArgs(raw, &connectionID); err != nil {
			return nil, err
		}
		return s.CurrentPlayer(ctx, connectionID)
	}
}
func handleLookup(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {
		var riotID string
		if err := decodeArgs(raw, &riotID); err != nil {
			return nil, err
		}
		return s.Lookup(ctx, riotID)
	}
}
func handleLookupPlayer(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {
		var key string
		if err := decodeArgs(raw, &key); err != nil {
			return nil, err
		}
		return s.LookupPlayer(ctx, key)
	}
}
func handleRefreshRoster(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {

		if err := decodeArgs(raw); err != nil {
			return nil, err
		}
		return s.RefreshRoster(ctx)
	}
}
func handleRefreshLookup(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {
		var riotID string
		if err := decodeArgs(raw, &riotID); err != nil {
			return nil, err
		}
		return s.RefreshLookup(ctx, riotID)
	}
}
func handleRefreshPlayer(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {
		var key string
		if err := decodeArgs(raw, &key); err != nil {
			return nil, err
		}
		return s.RefreshPlayer(ctx, key)
	}
}
func handleRefreshHistory(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {
		var key string
		var connectionID uint64
		if err := decodeArgs(raw, &key, &connectionID); err != nil {
			return nil, err
		}
		return s.RefreshHistory(ctx, key, connectionID)
	}
}
func handleRetryHistory(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {
		var key string
		var connectionID uint64
		if err := decodeArgs(raw, &key, &connectionID); err != nil {
			return nil, err
		}
		return s.RetryHistory(ctx, key, connectionID)
	}
}
func handleRefreshData(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {
		var key string
		var connectionID uint64
		if err := decodeArgs(raw, &key, &connectionID); err != nil {
			return nil, err
		}
		return s.RefreshData(ctx, key, connectionID)
	}
}
func handlePrioritizePlayer(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {
		var key string
		if err := decodeArgs(raw, &key); err != nil {
			return nil, err
		}
		s.PrioritizePlayer(key)
		return nil, nil
	}
}
func handleHistoryPage(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {
		var key string
		var connectionID uint64
		var offset int
		if err := decodeArgs(raw, &key, &connectionID, &offset); err != nil {
			return nil, err
		}
		return s.HistoryPage(ctx, key, connectionID, offset)
	}
}
func handleMatchDetail(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {
		var key string
		var connectionID uint64
		var gameID int64
		if err := decodeArgs(raw, &key, &connectionID, &gameID); err != nil {
			return nil, err
		}
		return s.MatchDetail(ctx, key, connectionID, gameID)
	}
}
func handleMatchTimeline(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {
		var key string
		var connectionID uint64
		var gameID int64
		if err := decodeArgs(raw, &key, &connectionID, &gameID); err != nil {
			return nil, err
		}
		return s.MatchTimeline(ctx, key, connectionID, gameID)
	}
}
func handleLoadProfile(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {
		var key string
		var connectionID uint64
		if err := decodeArgs(raw, &key, &connectionID); err != nil {
			return nil, err
		}
		return s.LoadProfile(ctx, key, connectionID)
	}
}
func handleEnsureProfile(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {
		var key string
		var connectionID uint64
		if err := decodeArgs(raw, &key, &connectionID); err != nil {
			return nil, err
		}
		return s.EnsureProfile(ctx, key, connectionID)
	}
}
func handleLoadRanks(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {
		var key string
		var connectionID uint64
		if err := decodeArgs(raw, &key, &connectionID); err != nil {
			return nil, err
		}
		return s.LoadRanks(ctx, key, connectionID)
	}
}
func handleApplyGuideRunes(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {
		var championID int
		var runes []int
		if err := decodeArgs(raw, &championID, &runes); err != nil {
			return nil, err
		}
		return s.ApplyGuideRunes(ctx, championID, runes)
	}
}

func handleGuideStatus(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {

		if err := decodeArgs(raw); err != nil {
			return nil, err
		}
		return s.GuideStatus(), nil
	}
}
func handleGuideCandidates(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {
		var scope string
		var champion int
		var ids []int
		if err := decodeArgs(raw, &scope, &champion, &ids); err != nil {
			return nil, err
		}
		return s.GuideCandidates(scope, champion, ids)
	}
}

func handleGuidePickedAugments(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {
		var scope string
		var champion int
		var id int
		var add bool
		if err := decodeArgs(raw, &scope, &champion, &id, &add); err != nil {
			return nil, err
		}
		return s.GuidePickedAugments(scope, champion, id, add)
	}
}
func handleSelectGuide(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {
		var position string
		var opponent int
		var retry bool
		if err := decodeArgs(raw, &position, &opponent, &retry); err != nil {
			return nil, err
		}
		return s.SelectGuide(position, opponent, retry)
	}
}
func handleWaitForQueryIdle(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {

		if err := decodeArgs(raw); err != nil {
			return nil, err
		}
		return nil, s.WaitForQueryIdle(ctx)
	}
}
func handleHistoryPageForQueue(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {
		var key string
		var connection uint64
		var request core.HistoryPageRequest
		if err := decodeArgs(raw, &key, &connection, &request); err != nil {
			return nil, err
		}
		return s.HistoryPageForQueue(ctx, key, connection, request)
	}
}
func handleVerifyHistoryQueue(s *appcore.Service) Handler {
	return func(ctx context.Context, raw []json.RawMessage) (any, error) {

		if err := decodeArgs(raw); err != nil {
			return nil, err
		}
		return s.VerifyHistoryQueue(ctx)
	}
}
