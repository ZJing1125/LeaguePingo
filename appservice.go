package main

import (
	"context"

	"leaguepingo/internal/appcore"
	"leaguepingo/internal/apperrors"
	"leaguepingo/internal/core"
	"leaguepingo/internal/diagnostics"
	"leaguepingo/internal/engine"
	"leaguepingo/internal/guides"
	"leaguepingo/internal/livegame"
	"leaguepingo/internal/settings"
	"leaguepingo/internal/updatecheck"
	"leaguepingo/internal/voice"
)

// AppService is the small UI boundary; all game data remains inside the Go engine.
type AppService struct {
	live              *livegame.Runner
	audio             *voice.Scheduler
	voiceChanged      func()
	resources         *diagnostics.Resources
	guides            *guides.Service
	engine            *engine.Engine
	overlay           *overlayController
	settings          *settings.Store
	updates           *updatecheck.Checker
	quitApp           func()
	configDir         string
	settingsWarning   string
	configureShortcut func(string) error
	configureHold     func(bool, string) error
}

func (s *AppService) Snapshot() core.Snapshot { return s.business().Snapshot() }

func (s *AppService) RefreshReview(ctx context.Context, gameID int64) (serviceValue core.Snapshot, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().RefreshReview(ctx, gameID)
}

func (s *AppService) SetScoutQueue(queue int) (serviceValue core.Snapshot, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().SetScoutQueue(queue)
}

func (s *AppService) CurrentPlayer(ctx context.Context, connectionID uint64) (serviceValue core.Participant, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().CurrentPlayer(ctx, connectionID)
}

func (s *AppService) Lookup(ctx context.Context, riotID string) (serviceValue core.Participant, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().Lookup(ctx, riotID)
}

func (s *AppService) ToggleOverlay() bool {
	return s.overlay.toggle().Visible
}

func (s *AppService) OverlayStatus() OverlayState { return s.overlay.snapshot() }
func (s *AppService) AuxiliaryReady()             { s.overlay.frontendReady() }
func (s *AppService) SetSidebarCollapsed(collapsed bool) OverlayState {
	return s.overlay.collapse(collapsed)
}
func (s *AppService) HideOverlay() OverlayState { return s.overlay.hide() }
func (s *AppService) SetOverlayPinned(pinned bool) (serviceValue OverlayState, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	state := s.overlay.setPinned(pinned)
	if s.settings != nil {
		s.settings.SetPinned(pinned)
		if err := s.settings.Save(); err != nil {
			return state, err
		}
	}
	return state, nil
}
func (s *AppService) LookupPlayer(ctx context.Context, key string) (serviceValue core.Participant, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().LookupPlayer(ctx, key)
}
func (s *AppService) RefreshRoster(ctx context.Context) (serviceValue core.Snapshot, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().RefreshRoster(ctx)
}
func (s *AppService) RefreshLookup(ctx context.Context, riotID string) (serviceValue core.Participant, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().RefreshLookup(ctx, riotID)
}
func (s *AppService) RefreshPlayer(ctx context.Context, key string) (serviceValue core.Participant, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().RefreshPlayer(ctx, key)
}
func (s *AppService) RefreshHistory(ctx context.Context, key string, connectionID uint64) (serviceValue core.Participant, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().RefreshHistory(ctx, key, connectionID)
}

func (s *AppService) RetryHistory(ctx context.Context, key string, connectionID uint64) (serviceValue core.Participant, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().RetryHistory(ctx, key, connectionID)
}

func (s *AppService) RefreshData(ctx context.Context, key string, connectionID uint64) (serviceValue core.Participant, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().RefreshData(ctx, key, connectionID)
}
func (s *AppService) PrioritizePlayer(key string) { s.business().PrioritizePlayer(key) }

func (s *AppService) HistoryPage(ctx context.Context, key string, connectionID uint64, offset int) (serviceValue core.HistoryPage, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().HistoryPage(ctx, key, connectionID, offset)
}

func (s *AppService) MatchDetail(ctx context.Context, key string, connectionID uint64, gameID int64) (serviceValue core.MatchDetail, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().MatchDetail(ctx, key, connectionID, gameID)
}

func (s *AppService) MatchTimeline(ctx context.Context, key string, connectionID uint64, gameID int64) (serviceValue core.MatchTimeline, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().MatchTimeline(ctx, key, connectionID, gameID)
}

func (s *AppService) LoadProfile(ctx context.Context, key string, connectionID uint64) (serviceValue core.Participant, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().LoadProfile(ctx, key, connectionID)
}

func (s *AppService) EnsureProfile(ctx context.Context, key string, connectionID uint64) (serviceValue core.Participant, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().EnsureProfile(ctx, key, connectionID)
}

func (s *AppService) LoadRanks(ctx context.Context, key string, connectionID uint64) (serviceValue core.Participant, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().LoadRanks(ctx, key, connectionID)
}

func (s *AppService) ApplyGuideRunes(ctx context.Context, championID int, runes []int) (serviceValue string, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().ApplyGuideRunes(ctx, championID, runes)
}

func (s *AppService) GuideStatus() guides.State { return s.business().GuideStatus() }

func (s *AppService) GuideCandidates(scope string, champion int, ids []int) (serviceValue guides.State, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().GuideCandidates(scope, champion, ids)
}

func (s *AppService) GuidePickedAugments(scope string, champion int, id int, add bool) (serviceValue guides.State, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().GuidePickedAugments(scope, champion, id, add)
}
func (s *AppService) SelectGuide(position string, opponent int, retry bool) (serviceValue guides.State, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().SelectGuide(position, opponent, retry)
}

func (s *AppService) WaitForQueryIdle(ctx context.Context) (serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().WaitForQueryIdle(ctx)
}

func (s *AppService) HistoryPageForQueue(ctx context.Context, key string, connection uint64, request core.HistoryPageRequest) (serviceValue core.HistoryPage, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().HistoryPageForQueue(ctx, key, connection, request)
}
func (s *AppService) VerifyHistoryQueue(ctx context.Context) (serviceValue core.HistoryQueueVerification, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().VerifyHistoryQueue(ctx)
}

func (s *AppService) UpdateStatus() updatecheck.State {
	if s.updates == nil {
		return updatecheck.State{Status: "idle", CurrentVersion: Version, CurrentCommit: Commit}
	}
	return s.updates.Snapshot()
}

func (s *AppService) CheckForUpdates(ctx context.Context) updatecheck.State {
	if s.updates == nil {
		return updatecheck.State{Status: "unavailable", CurrentVersion: Version, CurrentCommit: Commit}
	}
	return s.updates.Check(ctx)
}

func (s *AppService) InstallUpdate(ctx context.Context) (serviceValue updatecheck.State, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	if s.updates == nil {
		return updatecheck.State{Status: "unavailable", CurrentVersion: Version, CurrentCommit: Commit}, nil
	}
	return s.updates.Install(ctx, s.quitApp)
}

func (s *AppService) CancelUpdate() updatecheck.State {
	if s.updates == nil {
		return updatecheck.State{Status: "idle", CurrentVersion: Version, CurrentCommit: Commit}
	}
	return s.updates.Cancel()
}

func (s *AppService) business() *appcore.Service {
	return appcore.NewService(s.engine, s.guides, s.live).WithVoice(s.audio, s.voiceChanged).WithEnvironment(s.settings, s.settingsWarning, Version, Commit, BuildTime)
}

func (s *AppService) ConfigureVoice(cfg settings.Voice) (serviceValue settings.Voice, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().ConfigureVoice(cfg)
}
func (s *AppService) MuteVoice(muted bool) (serviceValue settings.Voice, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().MuteVoice(muted)
}
func (s *AppService) PreviewVoice() (serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().PreviewVoice()
}

func (s *AppService) RefreshCurrentRunes(ctx context.Context) (serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().RefreshCurrentRunes(ctx)
}

func (s *AppService) LiveSnapshot() (serviceValue livegame.Snapshot, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().LiveSnapshot(), nil
}
