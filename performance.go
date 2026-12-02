package main

import (
	"context"

	"leaguepingo/internal/appcore"
	"leaguepingo/internal/core"
	"leaguepingo/internal/diagnostics"
	"leaguepingo/internal/engine"
)

type performanceDiagnostics struct {
	Brief        core.AnalysisBriefState         `json:"analysisBrief"`
	Publications engine.PublicationMetrics       `json:"snapshotPublications"`
	Responses    diagnostics.ResponseCounts      `json:"responses"`
	Ratings      diagnostics.TeamReadinessMetric `json:"champSelectRatings"`
	Readiness    diagnostics.ReadinessMetric     `json:"champSelectFirstData"`
	Keyboard     diagnostics.CallbackMetric      `json:"keyboardCallback"`
	Resources    diagnostics.ResourceMetric      `json:"inGameResources"`
	Scope        string                          `json:"scope"`
}

func (s *AppService) performanceDiagnostics() performanceDiagnostics {
	p := performanceDiagnostics{Responses: diagnostics.Responses.Counts(), Keyboard: diagnostics.KeyboardCallback.Snapshot(), Scope: "首批数据为后端快照发布；response分类通过本机临时编号关联后端至两帧后回执，回执含桥接返程；source含排队/解析不可与子段相加；未观测包含取消/淘汰；快照计数为本进程派发量；ui分类为可见窗口两帧后本机DOM调度时长，rating/guide从资料变化起计；compute为解析/聚合；P50/P95为各分类最近256次（含失败）；选人评级为首位及最近退出覆盖；回调仅配置键非注入事件的自身耗时；资源为局内助手及可读后代的整机归一CPU、私有字节和工作集，工作集可重复计共享页、采样会遗漏短命进程；不含游戏FPS或网络RTT。"}
	if s.engine != nil {
		p.Publications = s.engine.PublicationMetrics()
		p.Readiness = s.engine.ReadinessMetrics()
		p.Ratings = s.engine.TeamReadinessMetrics()
		p.Brief = s.engine.AnalysisBriefStatus()
	}
	if s.resources != nil {
		p.Resources = s.resources.Snapshot()
	}
	return p
}

// RecordUIResponse accepts only fixed, anonymous measurements from local views.
func (s *AppService) RecordUIResponse(category string, elapsedMS float64) {
	s.business().RecordUIResponse(category, elapsedMS)
}

func (s *AppService) AcknowledgeResponse(id uint64, uiMS float64) {
	s.business().AcknowledgeResponse(id, uiMS)
}

// Trace IDs are attached after cache writes; they never enter persisted pages.
func traceHistory(ctx context.Context, read func(context.Context) (core.HistoryPage, error)) (core.HistoryPage, error) {
	return appcore.TraceHistory(ctx, read)
}

func tracePlayer(ctx context.Context, read func(context.Context) (core.Participant, error)) (core.Participant, error) {
	return appcore.TracePlayer(ctx, read)
}
