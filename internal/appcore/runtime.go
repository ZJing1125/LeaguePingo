package appcore

import (
	"context"
	"log"
	"path/filepath"
	"sync"

	"leaguepingo/internal/core"
	"leaguepingo/internal/diagnostics"
	"leaguepingo/internal/engine"
	"leaguepingo/internal/guides"
	"leaguepingo/internal/hold"
	"leaguepingo/internal/livegame"
	"leaguepingo/internal/settings"
	"leaguepingo/internal/source"
	"leaguepingo/internal/voice"
	"leaguepingo/internal/windowstate"
)

// Runtime owns the headless services. Run must finish before Close saves settings.
type Runtime struct {
	Service         *Service
	Settings        *settings.Store
	SettingsWarning bool
	emit            func(string, any)
	workers         sync.WaitGroup
	live            *livegame.Runner
	liveClient      *livegame.Client
	resources       *diagnostics.Resources
	configDir       string
	native          nativeState
}

func Open(ctx context.Context, dir string, discover engine.Discoverer, emit func(string, any)) *Runtime {
	store, settingsErr := settings.Open(filepath.Join(dir, "settings.json"))
	if emit == nil {
		emit = func(string, any) {}
	}
	r := &Runtime{Settings: store, SettingsWarning: settingsErr != nil, emit: emit, configDir: dir}
	r.resources = diagnostics.NewHostResources()
	r.native.held = hold.New(r.publishHold)
	r.native.game = windowstate.NewGameBinding()
	r.liveClient = livegame.NewClient()
	audio := voice.New(ctx, store.Snapshot().Voice, nil, filepath.Join(dir, "voice"))
	r.live = livegame.NewRunner(ctx, r.liveClient, func(name string, data any) {
		if frame, ok := data.(livegame.Snapshot); ok {
			audio.Observe(frame)
		}
		emit(name, data)
	})
	g := guides.New(ctx, filepath.Join(dir, "guide-cache"), nil)
	cfg := store.Snapshot()
	g.SetEnabled(cfg.GuidesEnabled)
	if discover == nil {
		discover = source.DiscoverTencent
	}
	e, err := engine.NewWithHistoryCache(discover, func(s core.Snapshot) {
		r.observeResources(s)
		g.Observe(s)
		r.live.Observe(s)
		r.live.SetGuide(g.Snapshot())
		r.observeNative(s)
		emit("engine.snapshot", s)
	}, filepath.Join(dir, "history-cache.json"))
	if err != nil {
		log.Print("本地战绩缓存不可用或已重建")
	}
	e.SetLiveReviewStore(r.live.ReviewStore())
	_ = e.ConfigurePostGame(cfg.AutoReturnEnabled, cfg.AutoQueueEnabled, cfg.AutoQueueDelay, cfg.AutoSkipHonor)
	_ = e.ConfigureAutoAccept(cfg.AutoAcceptEnabled, cfg.AutoAcceptDelay)
	_ = e.ConfigureAnalysisBrief(cfg.AutoAnalysisBrief, cfg.AnalysisAudience, cfg.AnalysisIncludeSelf)
	warning := ""
	if settingsErr != nil {
		warning = "本地设置读取失败，已使用默认设置"
	}
	r.Service = NewService(e, g, r.live).WithVoice(audio, nil).WithEnvironment(store, warning, "0.2.0-dev", "sidecar", "unrecorded")
	return r
}

func (r *Runtime) Run(ctx context.Context) {
	r.workers.Add(3)
	go func() { defer r.workers.Done(); r.forward(ctx) }()
	go func() { defer r.workers.Done(); r.forwardFrames(ctx) }()
	go func() { defer r.workers.Done(); r.resources.Run(ctx) }()
	r.Service.engine.Run(ctx)
	r.workers.Wait()
}

func (r *Runtime) forward(ctx context.Context) {
	e := r.Service.engine
	for {
		select {
		case <-ctx.Done():
			return
		case state := <-r.Service.guides.Changes():
			r.live.SetGuide(state)
			if state.Base != nil {
				diagnostics.Responses.Published(state.Base.ResponseID)
			}
			if state.Matchup != nil {
				diagnostics.Responses.Published(state.Matchup.ResponseID)
			}
			r.emit("guide.state", state)
		case state := <-e.PostGameChanges():
			r.emit("automation.postgame", state)
		case state := <-e.AutoAcceptChanges():
			r.emit("automation.accept", state)
		case player := <-e.PlayerUpdates():
			r.emit("player.updated", player)
		}
	}
}

func (r *Runtime) Close() error {
	if r.native.monitor != nil {
		r.native.monitor.Stop()
	}
	r.live.Close()
	r.Service.audio.Close()
	r.liveClient.Close()
	return r.Settings.Save()
}

// Bootstrap retains the current engine identity and revision in its snapshot.
func (r *Runtime) Bootstrap() any {
	snapshot := r.Service.Snapshot()
	return struct {
		Snapshot        core.Snapshot     `json:"snapshot"`
		Settings        settings.Config   `json:"settings"`
		SettingsWarning bool              `json:"settingsWarning"`
		Live            livegame.Snapshot `json:"live"`
		Guides          guides.State      `json:"guides"`
		Host            any               `json:"host"`
	}{snapshot, r.Settings.Snapshot(), r.SettingsWarning, r.live.SnapshotFor(snapshot), r.Service.GuideStatus(), r.hostStatusFor(nativeScope(snapshot))}
}
