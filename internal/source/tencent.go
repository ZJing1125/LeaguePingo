package source

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"leaguepingo/internal/apperrors"
	"leaguepingo/internal/core"
	"leaguepingo/internal/lcu"
)

type TencentLCU struct {
	client         *lcu.Client
	selfMu         sync.Mutex
	selfPUUID      string
	selfName       string
	sgpMu          sync.Mutex
	sgp            *sgpHistory
	sgpEpoch       uint64
	historyAuth    sgpAuthLane
	rankAuth       sgpAuthLane
	channels       sgpChannels
	pageReads      sharedHistoryPages
	verifiedQueues map[string]map[int]bool
	metaMu         sync.Mutex
	meta           SessionMetadata
	masteryMu      sync.Mutex
	masteries      map[string]cachedMastery
}

func (*TencentLCU) Region() string { return "CN" }

func (s *TencentLCU) NativeProcess() (uint32, uint64) {
	if s.client == nil {
		return 0, 0
	}
	return s.client.NativeProcess()
}
func (s *TencentLCU) ResetIdentity() {
	s.metaMu.Lock()
	s.meta = SessionMetadata{}
	s.metaMu.Unlock()
	s.selfMu.Lock()
	s.selfPUUID, s.selfName = "", ""
	s.selfMu.Unlock()
	s.sgpMu.Lock()
	s.sgpEpoch++
	s.verifiedQueues = nil
	s.pageReads.reset()
	if s.sgp != nil {
		s.sgp.token, s.sgp.origin, s.sgp.platform = "", "", ""
		s.sgp.leagueToken = ""
		s.sgp.expires, s.sgp.leagueExpires = time.Time{}, time.Time{}
		s.sgp.pages.clear()
		s.sgp.heads = nil
	}
	s.sgpMu.Unlock()
	s.channels.history.reset()
	s.channels.rank.reset()
	s.channels.detail.reset()
	s.channels.group.reset()
	s.masteryMu.Lock()
	s.masteries = nil
	s.masteryMu.Unlock()
}

func DiscoverTencent() (Source, error) {
	client, err := lcu.Discover()
	if err != nil {
		return nil, err
	}
	return &TencentLCU{client: client}, nil
}

func (s *TencentLCU) Phase(ctx context.Context) (string, error) {
	raw, err := s.client.Get(ctx, "/lol-gameflow/v1/gameflow-phase")
	if err != nil {
		return "", err
	}
	var phase string
	err = json.Unmarshal(raw, &phase)
	if err != nil {
		return "", apperrors.Normalize(err, apperrors.InvalidResponse)
	}
	return phase, nil
}

func (s *TencentLCU) WatchPhase(ctx context.Context, notify func(string)) error {
	return s.client.WatchPhase(ctx, notify)
}

func (s *TencentLCU) WatchSession(ctx context.Context, phase func(string), lobby func()) error {
	return s.client.WatchSession(ctx, phase, lobby)
}

func (s *TencentLCU) ReadyCheck(ctx context.Context) (core.ReadyCheck, error) {
	return s.client.ReadyCheck(ctx)
}
func (s *TencentLCU) ApplyGuideRunes(ctx context.Context, hero string, ids []int, current func() bool) (string, error) {
	return s.client.ApplyGuideRunes(ctx, hero, ids, current)
}

func (s *TencentLCU) AcceptReadyCheck(ctx context.Context) error {
	return s.client.AcceptReadyCheck(ctx)
}
func (s *TencentLCU) WatchReadyCheck(ctx context.Context, notify func()) error {
	return s.client.WatchReadyCheck(ctx, notify)
}

func (s *TencentLCU) WatchChampSelect(ctx context.Context, notify func()) error {
	return s.client.WatchChampSelect(ctx, notify)
}

func (s *TencentLCU) ChampSelectRoster(ctx context.Context) (int64, []core.Participant, error) {
	id, roster, meta, err := s.ReadSelection(ctx, s.SessionMetadata())
	if err == nil {
		s.rememberSession(meta)
	}
	return id, roster, err
}

func (s *TencentLCU) Roster(ctx context.Context) (int64, []core.Participant, error) {
	id, roster, meta, err := s.ReadGame(ctx)
	if err == nil {
		s.rememberSession(meta)
	}
	return id, roster, err
}

func (s *TencentLCU) Lobby(ctx context.Context) ([]core.Participant, error) {
	roster, meta, err := s.ReadLobby(ctx)
	if err == nil {
		s.rememberSession(meta)
	}
	return roster, err
}

func (s *TencentLCU) CurrentQueue() int { return s.SessionMetadata().QueueID }

func (s *TencentLCU) rememberQueue(raw []byte, lobby bool) { s.rememberMetadata(raw, lobby) }

func knownCount(players []core.Participant) int {
	n := 0
	for _, p := range players {
		if core.IsKnownPUUID(p.PUUID) {
			n++
		}
	}
	return n
}

func (s *TencentLCU) currentPUUID(ctx context.Context) (string, error) {
	s.selfMu.Lock()
	defer s.selfMu.Unlock()
	if s.selfPUUID != "" {
		return s.selfPUUID, nil
	}
	raw, err := s.client.Get(ctx, "/lol-summoner/v1/current-summoner")
	if err != nil {
		return "", err
	}
	var profile struct {
		core.NameFields
		PUUID string `json:"puuid"`
	}
	if json.Unmarshal(raw, &profile) != nil || !core.IsKnownPUUID(profile.PUUID) {
		return "", errors.New("无法确认当前账号的阵营")
	}
	s.selfPUUID, s.selfName = profile.PUUID, profile.Name()
	return profile.PUUID, nil
}

func (s *TencentLCU) AccountIdentity(ctx context.Context) (string, error) {
	raw, err := s.client.Get(ctx, "/lol-summoner/v1/current-summoner")
	if err != nil {
		return "", err
	}
	var p struct {
		core.NameFields
		PUUID string `json:"puuid"`
	}
	if json.Unmarshal(raw, &p) != nil || !core.IsKnownPUUID(p.PUUID) {
		return "", errors.New("客户端当前账号身份暂不可核验")
	}
	s.selfMu.Lock()
	if s.selfPUUID != p.PUUID || !core.IsPlaceholderName(p.Name()) {
		s.selfName = p.Name()
	}
	s.selfPUUID = p.PUUID
	s.selfMu.Unlock()
	return p.PUUID, nil
}

func (s *TencentLCU) CachedAccountName(puuid string) string {
	s.selfMu.Lock()
	defer s.selfMu.Unlock()
	if puuid == s.selfPUUID {
		return s.selfName
	}
	return ""
}

func (s *TencentLCU) CachedAccountIdentity() string {
	s.selfMu.Lock()
	defer s.selfMu.Unlock()
	return s.selfPUUID
}

func (s *TencentLCU) Name(ctx context.Context, puuid string) (string, error) {
	s.selfMu.Lock()
	name, self := s.selfName, s.selfPUUID
	s.selfMu.Unlock()
	if puuid == self && name != "" {
		return name, nil
	}
	if !core.IsKnownPUUID(puuid) {
		return "", errors.New("玩家名称不可用")
	}
	raw, err := s.client.Get(ctx, "/lol-summoner/v2/summoners/puuid/"+url.PathEscape(puuid))
	if err != nil {
		return "", err
	}
	var profile struct {
		core.NameFields
		PUUID string `json:"puuid"`
	}
	if err := json.Unmarshal(raw, &profile); err != nil {
		return "", err
	}
	if profile.PUUID != puuid || !core.IsKnownPUUID(puuid) || profile.Name() == "" {
		return "", errors.New("玩家名称不可用")
	}
	return profile.Name(), nil
}

// sgpAttemptCap bounds one regional summary attempt. The caller budget (12s for
// a manual read, 6s during preparation) must keep enough time for the verified
// LCU fallback, whose own round trip was measured near a second on CN clients.
const sgpAttemptCap = 4 * time.Second

// sgpAttemptWindow never takes more than half of the remaining caller budget
// and never exceeds sgpAttemptCap, so a slow service can only fail itself.
func sgpAttemptWindow(ctx context.Context) time.Duration {
	window := sgpAttemptCap
	if deadline, ok := ctx.Deadline(); ok {
		if half := time.Until(deadline) / 2; half < window {
			window = half
		}
	}
	if window < time.Millisecond {
		return time.Millisecond
	}
	return window
}

func (s *TencentLCU) History(ctx context.Context, puuid string) (core.HistoryResult, error) {
	// Use the same verified SUMMARY contract for the first and later pages so
	// participation and both line-ups do not disappear only on page one.
	sgpCtx, cancel := context.WithTimeout(ctx, sgpAttemptWindow(ctx))
	page, err := s.sgpHistoryPage(sgpCtx, puuid, 0)
	cancel()
	if err == nil {
		return core.HistoryResult{Matches: page.Matches, Meta: page.Meta}, nil
	}
	if ctx.Err() != nil {
		return core.HistoryResult{}, apperrors.Request(ctx, ctx.Err(), apperrors.DataService)
	}
	// Keep the local client as a bounded fallback when the verified regional
	// summary service is unavailable.
	serviceErr := err
	page, err = s.lcuHistoryPage(ctx, puuid, 0, 20)
	page.Meta.Service = historyServiceState(serviceErr)
	if err != nil {
		if ctx.Err() != nil {
			return core.HistoryResult{Meta: page.Meta}, apperrors.Request(ctx, ctx.Err(), apperrors.DataService)
		}
		return core.HistoryResult{Meta: page.Meta}, serviceErr
	}
	return core.HistoryResult{Matches: page.Matches, Meta: page.Meta}, nil
}

func (s *TencentLCU) HistoryPage(ctx context.Context, puuid string, offset int) (core.HistoryPage, error) {
	if !core.IsKnownPUUID(puuid) || offset < 0 || offset > 980 {
		return core.HistoryPage{}, errors.New("战绩分页参数无效（最多浏览 1000 条）")
	}
	// Same split as History: the remote page cannot spend the whole manual
	// budget before the local prefix fallback is attempted.
	sgpCtx, cancel := context.WithTimeout(ctx, sgpAttemptWindow(ctx))
	page, err := s.sgpHistoryPage(sgpCtx, puuid, offset)
	cancel()
	if err == nil {
		return page, nil
	}
	if ctx.Err() != nil {
		return core.HistoryPage{}, apperrors.Request(ctx, ctx.Err(), apperrors.DataService)
	}
	// Some CN clients ignore begIndex. A single verified prefix is a limited
	// fallback, never evidence that the account only has 50 lifetime games.
	page, fallbackErr := s.lcuHistoryPage(ctx, puuid, offset, 50)
	if fallbackErr != nil {
		if ctx.Err() != nil {
			return core.HistoryPage{}, apperrors.Request(ctx, ctx.Err(), apperrors.DataService)
		}
		return core.HistoryPage{}, apperrors.Normalize(err, apperrors.DataUnavailable)
	}
	page.LimitReason = "完整战绩服务暂不可用，当前仅展示客户端最近至多 50 场混合模式记录；不能据此判断该模式无战绩。"
	page.Meta.Service = historyServiceState(err)
	page.HasMore = false
	return page, nil
}

func (s *TencentLCU) lcuHistoryPage(ctx context.Context, puuid string, offset, count int) (core.HistoryPage, error) {
	if !core.IsKnownPUUID(puuid) || offset < 0 || (count != 20 && count != 50) || offset >= count {
		return core.HistoryPage{}, errors.New("客户端历史参数无效")
	}
	// Prefix retrieval is deliberate: do not trust begIndex on CN clients.
	raw, err := s.client.Get(ctx, fmt.Sprintf("/lol-match-history/v1/products/lol/%s/matches?begIndex=0&endIndex=%d", url.PathEscape(puuid), count-1))
	if err != nil {
		return core.HistoryPage{}, err
	}
	var envelope struct {
		Games struct {
			Begin *int              `json:"gameIndexBegin"`
			Games []json.RawMessage `json:"games"`
		} `json:"games"`
	}
	if json.Unmarshal(raw, &envelope) != nil || envelope.Games.Games == nil || (envelope.Games.Begin != nil && *envelope.Games.Begin != 0) {
		return core.HistoryPage{}, errors.New("客户端战绩页范围异常")
	}
	if len(envelope.Games.Games) > count {
		return core.HistoryPage{}, errors.New("客户端有限历史范围不能提供此页")
	}
	if offset > len(envelope.Games.Games) {
		return core.HistoryPage{}, errors.New("客户端未提供所请求的后续记录")
	}
	envelope.Games.Games = envelope.Games.Games[offset:]
	raw, _ = json.Marshal(envelope)
	result, err := core.ParseHistory(raw, puuid)
	if err != nil {
		return core.HistoryPage{}, err
	}
	result.Meta.Scope = fmt.Sprintf("客户端已核验混合模式记录，第 %d 条起", offset+1)
	return core.HistoryPage{Matches: result.Matches, Meta: result.Meta, Offset: offset, NextOffset: offset + result.Meta.Returned, HasMore: result.Meta.Returned >= 20 && offset+result.Meta.Returned <= 980}, nil
}

func (s *TencentLCU) FindByRiotID(ctx context.Context, riotID string) (core.Participant, error) {
	riotID, err := core.NormalizeRiotID(riotID)
	if err != nil {
		return core.Participant{}, err
	}
	name, tag, _ := strings.Cut(riotID, "#")
	// The current CN client exposes a structured alias lookup. One explicit
	// request only: do not retry a timeout through the legacy name endpoint.
	raw, err := s.client.LookupSummonerAlias(ctx, name, tag)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return core.Participant{}, apperrors.Normalize(err, apperrors.RequestTimeout)
		}
		if errors.Is(err, context.Canceled) {
			return core.Participant{}, apperrors.Normalize(err, apperrors.RequestCanceled)
		}
		return core.Participant{}, apperrors.Normalize(err, apperrors.DataUnavailable)
	}
	var profiles []struct {
		PUUID    string `json:"puuid"`
		GameName string `json:"gameName"`
		TagLine  string `json:"tagLine"`
	}
	if err := json.Unmarshal(raw, &profiles); err != nil || profiles == nil {
		return core.Participant{}, apperrors.New(apperrors.InvalidResponse)
	}
	if len(profiles) == 0 {
		return core.Participant{}, apperrors.New(apperrors.PlayerNotFound)
	}
	if len(profiles) != 1 {
		return core.Participant{}, apperrors.New(apperrors.PlayerIdentityUnavailable)
	}
	profile := profiles[0]
	if !core.IsKnownPUUID(profile.PUUID) || !strings.EqualFold(profile.GameName, name) || !strings.EqualFold(profile.TagLine, tag) {
		return core.Participant{}, apperrors.New(apperrors.PlayerIdentityUnavailable)
	}
	return core.Participant{Key: profile.PUUID, PUUID: profile.PUUID,
		DisplayName: profile.GameName + "#" + profile.TagLine, IdentityState: core.IdentityKnown,
		PrivacyState: "unknown", HistoryState: core.HistoryPending}, nil
}

func (s *TencentLCU) MatchDetail(ctx context.Context, gameID int64, target string) (core.MatchDetail, error) {
	if gameID <= 0 || !core.IsKnownPUUID(target) {
		return core.MatchDetail{}, apperrors.New(apperrors.InvalidMatch)
	}
	localCtx, cancel := context.WithTimeout(ctx, matchReadBudget)
	raw, err := s.client.Get(localCtx, fmt.Sprintf("/lol-match-history/v1/games/%d", gameID))
	cancel()
	if err == nil {
		return core.ParseMatchDetail(raw, gameID, target)
	}
	if ctx.Err() != nil {
		return core.MatchDetail{}, ctx.Err()
	}
	raw, platform, err := s.sgpGameData(ctx, gameID, "SUMMARY", "/sgp-detail")
	if err != nil {
		return core.MatchDetail{}, apperrors.Normalize(err, apperrors.DataUnavailable)
	}
	return core.ParseSGPMatchDetail(raw, gameID, target, platform)
}

func (s *TencentLCU) LobbyControl(ctx context.Context) (core.LobbyControl, error) {
	return s.client.LobbyControl(ctx)
}
func (s *TencentLCU) PlayAgain(ctx context.Context) error { return s.client.PlayAgain(ctx) }
func (s *TencentLCU) HonorBallot(ctx context.Context) (int64, bool, error) {
	return s.client.HonorBallot(ctx)
}
func (s *TencentLCU) CompleteHonorBallot(ctx context.Context) error {
	return s.client.CompleteHonorBallot(ctx)
}
func (s *TencentLCU) HonorVoteCompletion(ctx context.Context) (int64, error) {
	return s.client.HonorVoteCompletion(ctx)
}
func (s *TencentLCU) PostGameSequence(ctx context.Context) (string, error) {
	return s.client.PostGameSequence(ctx)
}
func (s *TencentLCU) ContinuePostGameProgress(ctx context.Context) error {
	return s.client.ContinuePostGameProgress(ctx)
}
func (s *TencentLCU) StartSearch(ctx context.Context) error { return s.client.StartSearch(ctx) }

func (s *TencentLCU) CurrentRunes(ctx context.Context) (*core.RuneCheck, error) {
	return s.client.CurrentRunes(ctx)
}
