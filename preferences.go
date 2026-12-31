package main

import (
	"time"

	"leaguepingo/internal/appcore"
	"leaguepingo/internal/apperrors"
	"leaguepingo/internal/core"
	"leaguepingo/internal/diagnostics"
	"leaguepingo/internal/postgame"
	"leaguepingo/internal/readycheck"
	"leaguepingo/internal/settings"
)

var Version = "0.2.0-dev"
var Commit = "source-build"
var BuildTime = "unrecorded"

type AppInfo struct {
	Voice               settings.Voice                `json:"voice"`
	AutoAnalysisBrief   bool                          `json:"autoAnalysisBrief"`
	AnalysisAudience    string                        `json:"analysisAudience"`
	AnalysisIncludeSelf bool                          `json:"analysisIncludeSelf"`
	AutoSkipHonor       bool                          `json:"autoSkipHonor"`
	AutoReturnEnabled   bool                          `json:"autoReturnEnabled"`
	AutoQueueEnabled    bool                          `json:"autoQueueEnabled"`
	AutoQueueDelay      int                           `json:"autoQueueDelay"`
	AutoAcceptEnabled   bool                          `json:"autoAcceptEnabled"`
	AutoAcceptDelay     int                           `json:"autoAcceptDelay"`
	Version             string                        `json:"version"`
	Commit              string                        `json:"commit"`
	BuildTime           string                        `json:"buildTime"`
	Shortcut            string                        `json:"shortcut"`
	HoldEnabled         bool                          `json:"holdEnabled"`
	HoldKey             string                        `json:"holdKey"`
	SidebarEnabled      bool                          `json:"sidebarEnabled"`
	PreviewEnabled      bool                          `json:"previewEnabled"`
	SidebarWidth        int                           `json:"sidebarWidth"`
	GuidesEnabled       bool                          `json:"guidesEnabled"`
	SettingsWarning     string                        `json:"settingsWarning"`
	GoHeapBytes         uint64                        `json:"goHeapBytes"`
	Goroutines          int                           `json:"goroutines"`
	Requests            map[string]diagnostics.Metric `json:"requests"`
	PerformanceScope    string                        `json:"performanceScope"`
}

func (s *AppService) Info() AppInfo { return AppInfo(s.business().Info()) }
func (s *AppService) ConfigureGuides(enabled bool) (serviceValue AppInfo, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	value, err := s.business().ConfigureGuides(enabled)
	return AppInfo(value), err
}
func (s *AppService) ConfigureCompanion(sidebar, preview bool, width int) (serviceValue AppInfo, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	if width < 280 || width > 420 {
		return AppInfo{}, apperrors.New(apperrors.InvalidSidebarWidth)
	}
	old := s.settings.Snapshot()
	s.settings.SetCompanion(sidebar, preview, width)
	if err := s.settings.Save(); err != nil {
		s.settings.SetCompanion(old.SidebarEnabled, old.PreviewEnabled, old.SidebarWidth)
		return AppInfo{}, err
	}
	s.overlay.update(func() {
		s.overlay.state.SidebarEnabled = sidebar
		s.overlay.state.PreviewEnabled = preview
		s.overlay.state.SidebarWidth = width
	})
	return s.Info(), nil
}
func (s *AppService) ConfigureHold(enabled bool, key string) (serviceValue AppInfo, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	if !settings.ValidHoldKey(key) {
		return AppInfo{}, apperrors.New(apperrors.InvalidHoldKey)
	}
	if s.configureHold == nil {
		return AppInfo{}, apperrors.New(apperrors.AppNotReady)
	}
	if err := s.configureHold(enabled, key); err != nil {
		return AppInfo{}, err
	}
	return s.Info(), nil
}
func (s *AppService) ConfigureShortcut(key string) (serviceValue AppInfo, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	key, err := settings.NormalizeShortcut(key)
	if err != nil {
		return AppInfo{}, err
	}
	if err = s.configureShortcut(key); err != nil {
		return AppInfo{}, err
	}
	return s.Info(), nil
}
func (s *AppService) ExportDiagnostics() (serviceValue string, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	// Explicit local export: aggregate runtime state and static window warnings;
	// no player snapshot, raw source errors, process paths or credentials.
	report := struct {
		Errors      []apperrors.FailureMetric `json:"errors"`
		Created     time.Time                 `json:"created"`
		Info        AppInfo                   `json:"info"`
		Companion   *companionDiagnostics     `json:"companion,omitempty"`
		Performance performanceDiagnostics    `json:"performance"`
	}{Created: time.Now().UTC(), Info: s.Info()}
	report.Errors = apperrors.Failures.Snapshot()
	report.Performance = s.performanceDiagnostics()
	if s.overlay != nil {
		runtime := s.overlay.diagnostics()
		report.Companion = &runtime
	}
	return appcore.WriteDiagnostics(s.configDir, report)
}

func (s *AppService) ConfigureAutoAccept(enabled bool, delay int) (serviceValue AppInfo, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	value, err := s.business().ConfigureAutoAccept(enabled, delay)
	return AppInfo(value), err
}
func (s *AppService) AutoAcceptStatus() readycheck.State { return s.business().AutoAcceptStatus() }
func (s *AppService) SkipAutoAccept() (serviceValue readycheck.State, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().SkipAutoAccept()
}

func (s *AppService) ConfigurePostGame(ret, queue bool, delay int, skipHonor bool) (serviceValue AppInfo, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	value, err := s.business().ConfigurePostGame(ret, queue, delay, skipHonor)
	return AppInfo(value), err
}
func (s *AppService) PostGameStatus() postgame.State { return s.business().PostGameStatus() }
func (s *AppService) CancelPostGame() (serviceValue postgame.State, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.business().CancelPostGame()
}

func (s *AppService) ConfigureAnalysisBrief(enabled bool, audience string, includeSelf bool) (serviceValue AppInfo, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	value, err := s.business().ConfigureAnalysisBrief(enabled, audience, includeSelf)
	return AppInfo(value), err
}
func (s *AppService) PreviewAnalysisBrief() string { return s.business().PreviewAnalysisBrief() }

func (s *AppService) PreviewAnalysisBriefWithOptions(includeSelf bool) string {
	return s.business().PreviewAnalysisBriefWithOptions(includeSelf)
}

// Mute only the current selection, without changing the persisted opt-in.
func (s *AppService) MuteAnalysisBrief() core.AnalysisBriefState {
	return s.business().MuteAnalysisBrief()
}
