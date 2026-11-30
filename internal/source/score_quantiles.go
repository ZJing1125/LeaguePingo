package source

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/url"
	"sort"
	"sync"
	"time"

	"leaguepingo/internal/core"
	"leaguepingo/internal/lcu"
)

// SampleHorseScoreQuantiles runs an explicit, read-only, idle-client calibration
// sweep across up to maxTargets fellow players from the current account's recent
// SGP match summaries. It returns strictly redacted score quantiles JSON with no
// summoner names, PUUIDs, game IDs, URLs, or credentials.
func SampleHorseScoreQuantiles(parent context.Context, maxTargets int) ([]byte, error) {
	if maxTargets <= 0 {
		maxTargets = 60
	}
	if maxTargets > 80 {
		maxTargets = 80
	}
	c, err := lcu.Discover()
	if err != nil {
		return nil, errors.New("未检测到已登录的国服客户端")
	}
	s := &TencentLCU{client: c}
	defer func() {
		c.HTTP.CloseIdleConnections()
		if s.sgp != nil && s.sgp.http != nil {
			s.sgp.http.CloseIdleConnections()
		}
		s.ResetIdentity()
	}()
	ctx, cancel := context.WithTimeout(parent, quantileSampleBudget)
	defer cancel()
	self, err := s.currentPUUID(ctx)
	if err != nil || !core.IsKnownPUUID(self) {
		return nil, errors.New("当前账号身份不可用")
	}
	guard := func() error { return verifyIdleSamplerClient(ctx, s, self) }
	if err := guard(); err != nil {
		return nil, err
	}
	targets := discoverIdleSamplePUUIDs(ctx, s, self, maxTargets)
	pooled, byQueue := sampleTargetsQuantiles(ctx, s, targets, guard)
	if err := guard(); err != nil {
		return nil, err
	}
	report := map[string]any{
		"ok":             true,
		"playersSampled": len(targets),
		"pooled":         computeQuantileStats(pooled),
		"queues":         formatQuantileSummary(byQueue),
	}
	return json.Marshal(report)
}

func verifyIdleSamplerClient(ctx context.Context, s *TencentLCU, self string) error {
	phase, err := s.Phase(ctx)
	if err != nil {
		return errors.New("客户端阶段不可用")
	}
	switch phase {
	case "None", "Lobby", "EndOfGame", "PreEndOfGame", "WaitingForStats":
	default:
		return errors.New("请在客户端空闲大厅或结算界面执行采样，不要在选人或对局中运行")
	}
	cur, err := s.AccountIdentity(ctx)
	if err != nil || cur != self {
		return errors.New("客户端账号已切换或断线")
	}
	return nil
}

func sampleTargetsQuantiles(ctx context.Context, s *TencentLCU, targets []string, guard func() error) ([]float64, map[int][]float64) {
	var mu sync.Mutex
	byQueue := map[int][]float64{}
	var pooled []float64
	sem := make(chan struct{}, 6)
	var wg sync.WaitGroup
	now := time.Now().UTC()
	for _, id := range targets {
		if ctx.Err() != nil || guard() != nil {
			break
		}
		wg.Add(1)
		sem <- struct{}{}
		go func(puuid string) {
			defer wg.Done()
			defer func() { <-sem }()
			if ctx.Err() != nil {
				return
			}
			matches := collectBoundedSamplePages(ctx, s, puuid)
			mu.Lock()
			defer mu.Unlock()
			for _, q := range []int{420, 440, 450, 2400, 430, 400} {
				a := core.BuildPlayerAnalysis(matches, q, now, true)
				if a != nil && a.State == "ready" && a.Score != nil && a.ScoredGames >= 5 {
					byQueue[q] = append(byQueue[q], *a.Score)
					pooled = append(pooled, *a.Score)
				}
			}
		}(id)
	}
	wg.Wait()
	return pooled, byQueue
}

func discoverIdleSamplePUUIDs(ctx context.Context, s *TencentLCU, self string, maxTargets int) []string {
	out := []string{self}
	seen := map[string]bool{self: true}
	gate := &s.channels.history
	session, err := s.sgpSession(ctx, false, gate)
	if err != nil {
		return out
	}
	for _, offset := range []string{"0", "20", "40", "60"} {
		if len(out) >= maxTargets || ctx.Err() != nil {
			break
		}
		reqCtx, cancel := context.WithTimeout(ctx, quantilePageBudget)
		path := "/match-history-query/v1/products/lol/player/" + url.PathEscape(self) + "/SUMMARY?startIndex=" + offset + "&count=20"
		raw, err := s.getSGPAuthorized(reqCtx, session, path, "/sgp-history", gate)
		cancel()
		if err != nil {
			break
		}
		var env struct {
			Games []struct {
				Metadata struct {
					Participants []string `json:"participants"`
				} `json:"metadata"`
			} `json:"games"`
		}
		if json.Unmarshal(raw, &env) != nil || len(env.Games) == 0 {
			break
		}
		for _, g := range env.Games {
			for _, id := range g.Metadata.Participants {
				if core.IsKnownPUUID(id) && !seen[id] {
					seen[id] = true
					out = append(out, id)
					if len(out) >= maxTargets {
						return out
					}
				}
			}
		}
	}
	return out
}

func collectBoundedSamplePages(ctx context.Context, s *TencentLCU, puuid string) []core.Match {
	var all []core.Match
	offset := 0
	for pageIdx := 0; pageIdx < 2 && ctx.Err() == nil; pageIdx++ {
		pageCtx, cancel := context.WithTimeout(ctx, quantileHistoryPageBudget)
		page, err := s.HistoryPage(pageCtx, puuid, offset)
		cancel()
		if err != nil || len(page.Matches) == 0 {
			break
		}
		all = append(all, page.Matches...)
		if !page.HasMore || page.NextOffset <= offset {
			break
		}
		offset = page.NextOffset
	}
	return all
}

func computeQuantileStats(vals []float64) map[string]float64 {
	if len(vals) == 0 {
		return nil
	}
	cp := append([]float64(nil), vals...)
	sort.Float64s(cp)
	pick := func(p float64) float64 {
		idx := p * float64(len(cp)-1)
		lo, hi := int(math.Floor(idx)), int(math.Ceil(idx))
		return math.Round((cp[lo]+(cp[hi]-cp[lo])*(idx-float64(lo)))*10) / 10
	}
	sum := 0.0
	for _, v := range cp {
		sum += v
	}
	return map[string]float64{
		"n": float64(len(cp)), "min": cp[0], "p10": pick(.10), "p20": pick(.20),
		"p25": pick(.25), "p50": pick(.50), "p75": pick(.75), "p80": pick(.80),
		"p90": pick(.90), "max": cp[len(cp)-1], "mean": math.Round(sum/float64(len(cp))*10) / 10,
	}
}

func formatQuantileSummary(scoresByQueue map[int][]float64) map[int]map[string]float64 {
	out := map[int]map[string]float64{}
	for q, vals := range scoresByQueue {
		if stats := computeQuantileStats(vals); stats != nil {
			out[q] = stats
		}
	}
	return out
}
