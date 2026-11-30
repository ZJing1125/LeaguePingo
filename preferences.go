package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"time"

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
var UpdateManifestURL = "https://raw.githubusercontent.com/ZJing1125/LeaguePingo/main/update.json"

type AppInfo struct {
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

func (s *AppService) Info() AppInfo {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	cfg := s.settings.Snapshot()
	return AppInfo{AutoAnalysisBrief: cfg.AutoAnalysisBrief, AnalysisAudience: cfg.AnalysisAudience, AnalysisIncludeSelf: cfg.AnalysisIncludeSelf, AutoSkipHonor: cfg.AutoSkipHonor, AutoReturnEnabled: cfg.AutoReturnEnabled, AutoQueueEnabled: cfg.AutoQueueEnabled, AutoQueueDelay: cfg.AutoQueueDelay, AutoAcceptEnabled: cfg.AutoAcceptEnabled, AutoAcceptDelay: cfg.AutoAcceptDelay, Version: Version, Commit: Commit, BuildTime: BuildTime, Shortcut: cfg.Shortcut, HoldEnabled: cfg.HoldEnabled, HoldKey: cfg.HoldKey, SidebarEnabled: cfg.SidebarEnabled, PreviewEnabled: cfg.PreviewEnabled, SidebarWidth: cfg.SidebarWidth, GuidesEnabled: cfg.GuidesEnabled, SettingsWarning: s.settingsWarning,
		GoHeapBytes: mem.HeapAlloc, Goroutines: runtime.NumGoroutine(), Requests: diagnostics.Default.Snapshot(), PerformanceScope: "仅 Go 堆；不包含 WebView2，不代表总内存、游戏 FPS 或网络延迟"}
}
func (s *AppService) ConfigureGuides(enabled bool) (serviceValue AppInfo, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	old := s.settings.Snapshot()
	s.settings.SetGuides(enabled)
	if err := s.settings.Save(); err != nil {
		s.settings.SetGuides(old.GuidesEnabled)
		return AppInfo{}, err
	}
	if s.guides != nil {
		s.guides.SetEnabled(enabled)
	}
	return s.Info(), nil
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
	b, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return "", apperrors.New(apperrors.DiagnosticWriteFailed)
	}
	dir := filepath.Join(s.configDir, "diagnostics")
	if os.MkdirAll(dir, 0700) != nil {
		return "", apperrors.New(apperrors.DiagnosticWriteFailed)
	}
	f, err := os.CreateTemp(dir, "leaguepingo-*.json")
	if err != nil {
		return "", apperrors.New(apperrors.DiagnosticWriteFailed)
	}
	name := f.Name()
	_, err = f.Write(b)
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		_ = os.Remove(name)
		return "", apperrors.New(apperrors.DiagnosticWriteFailed)
	}
	return name, nil
}

func (s *AppService) ConfigureAutoAccept(enabled bool, delay int) (serviceValue AppInfo, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	if !settings.ValidAutoAcceptDelay(delay) {
		return AppInfo{}, apperrors.New(apperrors.InvalidAcceptDelay)
	}
	old := s.settings.Snapshot()
	s.settings.SetAutoAccept(enabled, delay)
	if err := s.settings.Save(); err != nil {
		s.settings.SetAutoAccept(old.AutoAcceptEnabled, old.AutoAcceptDelay)
		return AppInfo{}, err
	}
	// The controller can only reject a delay, already validated above.
	_ = s.engine.ConfigureAutoAccept(enabled, delay)
	return s.Info(), nil
}
func (s *AppService) AutoAcceptStatus() readycheck.State { return s.engine.AutoAcceptStatus() }
func (s *AppService) SkipAutoAccept() (serviceValue readycheck.State, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.engine.SkipAutoAccept()
}

func (s *AppService) ConfigurePostGame(ret, queue bool, delay int, skipHonor bool) (serviceValue AppInfo, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	if !settings.ValidAutoQueueDelay(delay) {
		return AppInfo{}, apperrors.New(apperrors.InvalidQueueDelay)
	}
	old := s.settings.Snapshot()
	s.settings.SetPostGame(ret, queue, delay)
	s.settings.SetSkipHonor(skipHonor)
	if err := s.settings.Save(); err != nil {
		s.settings.SetPostGame(old.AutoReturnEnabled, old.AutoQueueEnabled, old.AutoQueueDelay)
		s.settings.SetSkipHonor(old.AutoSkipHonor)
		return AppInfo{}, err
	}
	// The controller can only reject a delay, already validated above.
	_ = s.engine.ConfigurePostGame(ret, queue, delay, skipHonor)
	return s.Info(), nil
}
func (s *AppService) PostGameStatus() postgame.State { return s.engine.PostGameStatus() }
func (s *AppService) CancelPostGame() (serviceValue postgame.State, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.engine.CancelPostGame()
}

func (s *AppService) ConfigureAnalysisBrief(enabled bool, audience string, includeSelf bool) (serviceValue AppInfo, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	if audience != "team" && audience != "self" {
		return AppInfo{}, apperrors.New(apperrors.InvalidResponse)
	}
	old := s.settings.Snapshot()
	s.settings.SetAnalysisBrief(enabled, audience, includeSelf)
	if err := s.settings.Save(); err != nil {
		s.settings.SetAnalysisBrief(old.AutoAnalysisBrief, old.AnalysisAudience, old.AnalysisIncludeSelf)
		return AppInfo{}, err
	}
	_ = s.engine.ConfigureAnalysisBrief(enabled, audience, includeSelf)
	return s.Info(), nil
}
func (s *AppService) PreviewAnalysisBrief() string { return s.engine.PreviewAnalysisBrief() }

func (s *AppService) PreviewAnalysisBriefWithOptions(includeSelf bool) string {
	return s.engine.PreviewAnalysisBriefWithOptions(includeSelf)
}

// Mute only the current selection, without changing the persisted opt-in.
func (s *AppService) MuteAnalysisBrief() core.AnalysisBriefState { return s.engine.MuteAnalysisBrief() }
