package appcore

import (
	"runtime"
	"sync"

	"leaguepingo/internal/apperrors"
	"leaguepingo/internal/core"
	"leaguepingo/internal/diagnostics"
	"leaguepingo/internal/postgame"
	"leaguepingo/internal/readycheck"
	"leaguepingo/internal/settings"
)

// Mutations are serialized across the old desktop and sidecar adapters.
var settingsMu sync.Mutex

func (s *Service) WithEnvironment(store *settings.Store, warning, version, commit, build string) *Service {
	s.settings = store
	s.settingsWarning = warning
	s.version = version
	s.commit = commit
	s.buildTime = build
	return s
}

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

func (s *Service) Info() AppInfo {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	cfg := s.settings.Snapshot()
	return AppInfo{AutoAnalysisBrief: cfg.AutoAnalysisBrief, AnalysisAudience: cfg.AnalysisAudience, AnalysisIncludeSelf: cfg.AnalysisIncludeSelf, AutoSkipHonor: cfg.AutoSkipHonor, AutoReturnEnabled: cfg.AutoReturnEnabled, AutoQueueEnabled: cfg.AutoQueueEnabled, AutoQueueDelay: cfg.AutoQueueDelay, AutoAcceptEnabled: cfg.AutoAcceptEnabled, AutoAcceptDelay: cfg.AutoAcceptDelay, Version: s.version, Commit: s.commit, BuildTime: s.buildTime, Shortcut: cfg.Shortcut, HoldEnabled: cfg.HoldEnabled, HoldKey: cfg.HoldKey, SidebarEnabled: cfg.SidebarEnabled, PreviewEnabled: cfg.PreviewEnabled, SidebarWidth: cfg.SidebarWidth, GuidesEnabled: cfg.GuidesEnabled, SettingsWarning: s.settingsWarning,
		GoHeapBytes: mem.HeapAlloc, Goroutines: runtime.NumGoroutine(), Requests: diagnostics.Default.Snapshot(), PerformanceScope: "仅 Go 堆；不包含 WebView2，不代表总内存、游戏 FPS 或网络延迟"}
}

func (s *Service) ConfigureGuides(enabled bool) (serviceValue AppInfo, serviceErr error) {
	settingsMu.Lock()
	defer settingsMu.Unlock()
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

func (s *Service) ConfigureAutoAccept(enabled bool, delay int) (serviceValue AppInfo, serviceErr error) {
	settingsMu.Lock()
	defer settingsMu.Unlock()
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

func (s *Service) AutoAcceptStatus() readycheck.State { return s.engine.AutoAcceptStatus() }

func (s *Service) SkipAutoAccept() (serviceValue readycheck.State, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.engine.SkipAutoAccept()
}

func (s *Service) ConfigurePostGame(ret, queue bool, delay int, skipHonor bool) (serviceValue AppInfo, serviceErr error) {
	settingsMu.Lock()
	defer settingsMu.Unlock()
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

func (s *Service) PostGameStatus() postgame.State { return s.engine.PostGameStatus() }

func (s *Service) CancelPostGame() (serviceValue postgame.State, serviceErr error) {
	defer apperrors.Present(&serviceErr)
	return s.engine.CancelPostGame()
}

func (s *Service) ConfigureAnalysisBrief(enabled bool, audience string, includeSelf bool) (serviceValue AppInfo, serviceErr error) {
	settingsMu.Lock()
	defer settingsMu.Unlock()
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

func (s *Service) PreviewAnalysisBrief() string { return s.engine.PreviewAnalysisBrief() }

func (s *Service) PreviewAnalysisBriefWithOptions(includeSelf bool) string {
	return s.engine.PreviewAnalysisBriefWithOptions(includeSelf)
}

func (s *Service) MuteAnalysisBrief() core.AnalysisBriefState { return s.engine.MuteAnalysisBrief() }
