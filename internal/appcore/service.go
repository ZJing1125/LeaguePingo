// Package appcore exposes game services independently of the desktop host.
package appcore

import (
	"context"
	"time"

	"leaguepingo/internal/apperrors"
	"leaguepingo/internal/core"
	"leaguepingo/internal/diagnostics"
	"leaguepingo/internal/engine"
	"leaguepingo/internal/guides"
	"leaguepingo/internal/livegame"
	"leaguepingo/internal/settings"
	"leaguepingo/internal/voice"
)

type Service struct {
	live                                        *livegame.Runner
	audio                                       *voice.Scheduler
	voiceChanged                                func()
	settings                                    *settings.Store
	settingsWarning, version, commit, buildTime string
	engine                                      *engine.Engine
	guides                                      *guides.Service
}

func NewService(e *engine.Engine, g *guides.Service, runners ...*livegame.Runner) *Service {
	s := &Service{engine: e, guides: g}
	if len(runners) > 0 {
		s.live = runners[0]
	}
	return s
}
func (s *Service) LiveSnapshot() livegame.Snapshot {
	if s.live == nil {
		return livegame.Snapshot{Status: "idle"}
	}
	return s.live.SnapshotFor(s.engine.Snapshot())
}
func (s *Service) Snapshot() core.Snapshot { return s.engine.Snapshot() }

func (s *Service) RefreshReview(ctx context.Context, gameID int64) (serviceValue core.Snapshot, serviceErr error) {
	return s.engine.RefreshReview(ctx, gameID)
}

func (s *Service) SetScoutQueue(queue int) (serviceValue core.Snapshot, serviceErr error) {
	return s.engine.SetScoutQueue(queue)
}

func (s *Service) CurrentPlayer(ctx context.Context, connectionID uint64) (serviceValue core.Participant, serviceErr error) {
	return TracePlayer(ctx, func(request context.Context) (core.Participant, error) {
		return s.engine.CurrentPlayer(request, connectionID)
	})
}

func (s *Service) Lookup(ctx context.Context, riotID string) (serviceValue core.Participant, serviceErr error) {
	return TracePlayer(ctx, func(request context.Context) (core.Participant, error) { return s.engine.Lookup(request, riotID) })
}

func (s *Service) LookupPlayer(ctx context.Context, key string) (serviceValue core.Participant, serviceErr error) {
	return TracePlayer(ctx, func(request context.Context) (core.Participant, error) { return s.engine.LookupPlayer(request, key) })
}

func (s *Service) RefreshRoster(ctx context.Context) (serviceValue core.Snapshot, serviceErr error) {
	return s.engine.RefreshRoster(ctx)
}

func (s *Service) RefreshLookup(ctx context.Context, riotID string) (serviceValue core.Participant, serviceErr error) {
	return TracePlayer(ctx, func(request context.Context) (core.Participant, error) {
		return s.engine.RefreshLookup(request, riotID)
	})
}

func (s *Service) RefreshPlayer(ctx context.Context, key string) (serviceValue core.Participant, serviceErr error) {
	return TracePlayer(ctx, func(request context.Context) (core.Participant, error) { return s.engine.RefreshPlayer(request, key) })
}

func (s *Service) RefreshHistory(ctx context.Context, key string, connectionID uint64) (serviceValue core.Participant, serviceErr error) {
	return TracePlayer(ctx, func(request context.Context) (core.Participant, error) {
		return s.engine.RefreshHistory(request, key, connectionID)
	})
}

func (s *Service) RetryHistory(ctx context.Context, key string, connectionID uint64) (serviceValue core.Participant, serviceErr error) {
	return TracePlayer(ctx, func(request context.Context) (core.Participant, error) {
		return s.engine.RetryHistory(request, key, connectionID)
	})
}

func (s *Service) RefreshData(ctx context.Context, key string, connectionID uint64) (serviceValue core.Participant, serviceErr error) {
	return TracePlayer(ctx, func(request context.Context) (core.Participant, error) {
		return s.engine.RefreshData(request, key, connectionID)
	})
}

func (s *Service) PrioritizePlayer(key string) { s.engine.PrioritizePlayer(key) }

func (s *Service) HistoryPage(ctx context.Context, key string, connectionID uint64, offset int) (serviceValue core.HistoryPage, serviceErr error) {
	return TraceHistory(ctx, func(request context.Context) (core.HistoryPage, error) {
		return s.engine.HistoryPage(request, key, connectionID, offset)
	})
}

func (s *Service) MatchDetail(ctx context.Context, key string, connectionID uint64, gameID int64) (serviceValue core.MatchDetail, serviceErr error) {
	return s.engine.MatchDetail(ctx, key, connectionID, gameID)
}

func (s *Service) MatchTimeline(ctx context.Context, key string, connectionID uint64, gameID int64) (serviceValue core.MatchTimeline, serviceErr error) {
	return s.engine.MatchTimeline(ctx, key, connectionID, gameID)
}

func (s *Service) LoadProfile(ctx context.Context, key string, connectionID uint64) (serviceValue core.Participant, serviceErr error) {
	return s.engine.LoadProfile(ctx, key, connectionID)
}

func (s *Service) EnsureProfile(ctx context.Context, key string, connectionID uint64) (serviceValue core.Participant, serviceErr error) {
	return s.engine.EnsureProfile(ctx, key, connectionID)
}

func (s *Service) LoadRanks(ctx context.Context, key string, connectionID uint64) (serviceValue core.Participant, serviceErr error) {
	return s.engine.LoadRanks(ctx, key, connectionID)
}

func (s *Service) ApplyGuideRunes(ctx context.Context, championID int, runes []int) (serviceValue string, serviceErr error) {
	return s.engine.ApplyGuideRunes(ctx, championID, runes)
}

func (s *Service) GuideStatus() guides.State {
	if s.guides == nil {
		return guides.State{Status: "idle"}
	}
	return s.guides.Snapshot()
}

func (s *Service) GuideCandidates(scope string, champion int, ids []int) (serviceValue guides.State, serviceErr error) {
	if s.guides == nil {
		return guides.State{Status: "idle"}, nil
	}
	return s.guides.Candidates(scope, champion, ids)
}

func (s *Service) GuidePickedAugments(scope string, champion int, id int, add bool) (serviceValue guides.State, serviceErr error) {
	if s.guides == nil {
		return guides.State{Status: "idle"}, nil
	}
	return s.guides.Pick(scope, champion, id, add)
}

func (s *Service) SelectGuide(position string, opponent int, retry bool) (serviceValue guides.State, serviceErr error) {
	if s.guides == nil {
		return guides.State{Status: "idle"}, nil
	}
	return s.guides.Select(position, opponent, retry)
}

func (s *Service) WaitForQueryIdle(ctx context.Context) (serviceErr error) {
	return s.engine.WaitForQueryIdle(ctx)
}

func (s *Service) HistoryPageForQueue(ctx context.Context, key string, connection uint64, request core.HistoryPageRequest) (serviceValue core.HistoryPage, serviceErr error) {
	return TraceHistory(ctx, func(ctx context.Context) (core.HistoryPage, error) {
		return s.engine.HistoryPageForQueue(ctx, key, connection, request)
	})
}

func (s *Service) VerifyHistoryQueue(ctx context.Context) (serviceValue core.HistoryQueueVerification, serviceErr error) {
	return s.engine.VerifyHistoryQueue(ctx)
}

// Trace IDs are attached after cache writes; they never enter persisted pages.
func TraceHistory(ctx context.Context, read func(context.Context) (core.HistoryPage, error)) (core.HistoryPage, error) {
	id := diagnostics.Responses.Begin("history")
	ctx = diagnostics.WithResponse(ctx, id)
	started := time.Now()
	page, err := read(ctx)
	if err != nil || ctx.Err() != nil {
		diagnostics.Responses.Discard(id)
		if err == nil {
			err = ctx.Err()
		}
		return core.HistoryPage{}, err
	}
	diagnostics.Responses.Stage(id, "source", time.Since(started))
	page.ResponseID = id
	diagnostics.Responses.Ready(id)
	diagnostics.Responses.Published(id)
	return page, nil
}

func TracePlayer(ctx context.Context, read func(context.Context) (core.Participant, error)) (core.Participant, error) {
	id := diagnostics.Responses.Begin("history")
	ctx = diagnostics.WithResponse(ctx, id)
	started := time.Now()
	player, err := read(ctx)
	if err != nil || ctx.Err() != nil {
		diagnostics.Responses.Discard(id)
		if err == nil {
			err = ctx.Err()
		}
		return core.Participant{}, err
	}
	diagnostics.Responses.Stage(id, "source", time.Since(started))
	player.ResponseID = id
	diagnostics.Responses.Ready(id)
	diagnostics.Responses.Published(id)
	return player, nil
}

func (s *Service) WithVoice(audio *voice.Scheduler, changed func()) *Service {
	s.audio = audio
	s.voiceChanged = changed
	return s
}
func (s *Service) ConfigureVoice(cfg settings.Voice) (settings.Voice, error) {
	settingsMu.Lock()
	defer settingsMu.Unlock()
	return s.saveVoice(cfg)
}
func (s *Service) MuteVoice(muted bool) (settings.Voice, error) {
	settingsMu.Lock()
	defer settingsMu.Unlock()
	cfg := s.settings.Snapshot().Voice
	cfg.Muted = muted
	return s.saveVoice(cfg)
}
func (s *Service) saveVoice(cfg settings.Voice) (settings.Voice, error) {
	old := s.settings.Snapshot().Voice
	cfg.Volume = max(0, min(100, cfg.Volume))
	if s.audio == nil {
		return old, apperrors.New(apperrors.AppNotReady)
	}
	s.audio.Configure(cfg)
	s.settings.SetVoice(cfg)
	if err := s.settings.Save(); err != nil {
		s.settings.SetVoice(old)
		s.audio.Configure(old)
		return old, err
	}
	if s.voiceChanged != nil && old.Enabled != cfg.Enabled {
		s.voiceChanged()
	}
	return cfg, nil
}
func (s *Service) PreviewVoice() error {
	if s.audio == nil {
		return apperrors.New(apperrors.VoiceUnavailable)
	}
	return s.audio.Preview()
}

func (s *Service) RefreshCurrentRunes(ctx context.Context) error {
	return s.engine.RefreshCurrentRunes(ctx)
}
