// Package livegame reads the local, read-only Live Client Data API.
package livegame

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"sync"
	"time"

	"leaguepingo/internal/core"
)

type Reader interface {
	Read(context.Context) (Raw, error)
}

type rankedReader interface {
	readRanked(context.Context) (Raw, error)
}

type contributionReader interface {
	readContribution(context.Context) (Raw, error)
}

type Runner struct {
	mu               sync.Mutex
	reader           Reader
	emit             func(string, any)
	parent           context.Context
	cancel           context.CancelFunc
	connection       uint64
	game             int64
	queue            int
	owner            string
	gamePatch        string
	champion         string
	augments         mayhemGuide
	plays            teamPlays
	baseline         baseline
	guideRevision    uint64
	generation       uint64
	seq              uint64
	last             string
	latest           Snapshot
	history          timeline
	opening          openingSession
	roles            roleComparison
	contributions    contributionWindows
	rules            RuleRegistry
	observedRevision uint64
	observedAt       time.Time
	workers          sync.WaitGroup
	closed           bool

	prepared        Summary
	quick           QuickFacts
	hold            quickHold
	press           uint64
	summaryRevision uint64
	frameRevision   uint64
	reviewMem       liveReviewMemory
	reviewStore     core.LiveReviewStore
	situations      situationHistory
	situation       SituationSummary
}

func NewRunner(ctx context.Context, reader Reader, emit func(string, any)) *Runner {
	return &Runner{reader: reader, emit: emit, parent: ctx, rules: DefaultRuleRegistry()}
}

// SetObjectiveRules replaces the verified objective rule registry used by
// subsequent live polls. An empty registry keeps all queues unverified.
func (r *Runner) SetObjectiveRules(reg RuleRegistry) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rules = reg
}

func (r *Runner) lookupRules(gamePatch string, mapNumber int, gameMode string, queue int) []ObjectiveRule {
	r.mu.Lock()
	reg := r.rules
	r.mu.Unlock()
	return reg.Lookup(gamePatch, mapNumber, gameMode, queue)
}

// Suspend releases an opt-in host's reader even if the last LCU revision
// has not changed. The same revision can resume on explicit enable.
func (r *Runner) Suspend() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cancel != nil {
		r.cancel()
		r.cancel = nil
		r.generation++
	}
	r.observedRevision = 0
	r.observedAt = time.Time{}
}

func (r *Runner) Observe(s core.Snapshot) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return
	}
	// Lifecycle resets must not be undone by a late publication.
	if s.Generation != 0 || r.observedRevision != 0 {
		if s.Generation < r.observedRevision || s.Generation == r.observedRevision && !r.observedAt.IsZero() && !s.UpdatedAt.After(r.observedAt) {
			return
		}
		r.observedRevision, r.observedAt = s.Generation, s.UpdatedAt
	}
	active := s.Connected && s.GameID > 0 && (s.Phase == "GameStart" || s.Phase == "InProgress")
	if !active && r.cancel == nil && r.game == 0 && r.last != "" {
		return
	}
	champion, gamePatch := selfChampion(s), patch(s.GameVersion)
	if active && r.cancel != nil && r.connection == s.ConnectionID && r.game == s.GameID && r.queue == s.QueueID && r.owner == owner(s) && r.gamePatch == gamePatch && r.champion == champion {
		r.observeOpeningLocked(s)
		r.refreshFocus()
		return
	}
	if r.cancel != nil {
		r.cancel()
		r.cancel = nil
	}
	r.generation++
	before := r.hold.frame
	r.hold.frame = HeldQuick{}
	r.trimNative(before)
	r.history = timeline{}
	r.situations, r.situation = situationHistory{}, SituationSummary{}
	r.opening = openingSession{}
	r.roles = roleComparison{}
	r.contributions = contributionWindows{}
	r.prepared = Summary{}
	r.quick = QuickFacts{}
	r.last = ""
	r.augments = mayhemGuide{}
	r.plays = teamPlays{}
	r.baseline = baseline{}
	r.guideRevision = 0
	r.resetReviewLocked()
	r.owner, r.gamePatch, r.champion = owner(s), gamePatch, champion
	if !active {
		r.game = 0
		r.publishLocked(Snapshot{Status: "idle", Mode: "other", Timers: []ObjectiveCard{}, RulesStatus: "unverified"})
		return
	}
	r.connection, r.game, r.queue = s.ConnectionID, s.GameID, s.QueueID
	r.observeOpeningLocked(s)
	r.publishLocked(Snapshot{Status: "loading", Mode: "other", Timers: []ObjectiveCard{}, RulesStatus: "unverified"})
	ctx, cancel := context.WithCancel(r.parent)
	r.cancel = cancel
	r.workers.Add(1)
	go r.run(ctx, r.generation, s.QueueID, gamePatch)
}

func (r *Runner) run(ctx context.Context, generation uint64, queue int, gamePatch string) {
	defer r.workers.Done()
	detail, canReadEvents := r.reader.(contributionReader)
	ordinary := r.reader.Read
	if ranked, ok := r.reader.(rankedReader); ok && (liveAnalysisQueue(queue) || queue == 400 || queue == 430) {
		ordinary = ranked.readRanked
	}
	read := ordinary
	for ctx.Err() == nil {
		raw, err := read(ctx)
		s := Snapshot{Status: "unavailable", Mode: "other", Timers: []ObjectiveCard{}, RulesStatus: "unverified"}
		if err == nil {
			s = normalize(raw, queue, r.lookupRules(gamePatch, raw.Game.MapNumber, raw.Game.Mode, queue))
		}
		r.mu.Lock()
		if ctx.Err() != nil || generation != r.generation {
			r.mu.Unlock()
			return
		}
		if err == nil {
			s.Builds = bundledItems.advise(raw, s, r.gamePatch, r.baseline)
		}
		r.recordLocked(raw, s, time.Now())
		// Decode participation from the same ranked response. Conversion
		// confirmation and withdrawal must not wait for a statistics seal.
		read = ordinary
		if canReadEvents && r.needsKillEvents(s.GameTime) {
			read = detail.readContribution
		}
		r.mu.Unlock()
		delay := time.Second
		if err != nil {
			delay = 2 * time.Second
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func (r *Runner) recordLocked(raw Raw, s Snapshot, now time.Time) {
	r.recheckReview(raw)
	// The fixed-capacity ring keeps its backing array for corrections and
	// wraps. A reset allocates a new ring, even at the same game second.
	var prior *moment
	bound := r.opening.active != nil || r.opening.recoveredRole != ""
	if len(r.history.frames) > 0 {
		prior = &r.history.frames[0]
	}
	changed := r.history.observe(raw, s, r.champion, r.gamePatch, now)
	newRing := prior != nil && len(r.history.frames) != 0 && prior != &r.history.frames[0]
	if newRing {
		r.situations = situationHistory{}
	}
	if bound || r.opening.pending != nil {
		if len(r.history.frames) == 0 || r.history.mode != "rift" || newRing {
			r.opening.invalidate()
		} else {
			r.opening.reconcile(raw.roster)
		}
	}
	r.compareRoles(raw.selfRole, s.GameTime, newRing)
	checkImpact := len(raw.kills) >= 4 && (r.queue == 420 || r.queue == 440)
	r.plays = teamPlays{}
	var impact string
	if changed || len(r.history.frames) == 0 {
		if len(r.history.frames) == 0 {
			r.situations, r.situation = situationHistory{}, SituationSummary{}
		}
		if liveAnalysisQueue(r.queue) {
			if len(r.history.frames) == 1 && !r.contributions.canResume(r.history.frames[0]) {
				r.resetReviewLocked()
			}
			r.contributions.observe(&r.history, r.generation, r.frameRevision+1, raw)
		}
		var next Summary
		if m, ok := r.history.measure(previewSeconds, now); ok {
			next = m.summary(r.history.mode)
			if checkImpact && m.Recent.End == s.GameTime {
				p := &m.Recent
				impact = recentImpact(raw.kills, p, p.sampleStart, p.sampleEnd)
				r.plays.anchors = anchorSeats(raw, p)
			}
		}
		if next != r.prepared {
			r.prepared = next
			r.quick = next.quickFacts()
			r.summaryRevision++
		}
	}
	r.frameRevision++
	if r.prepared.Recent.Samples == 0 {
		r.quick = r.history.warmQuick(s.GameTime, now)
	}
	r.quick.Impact = impact
	var evidence RankedEvidence
	if liveAnalysisQueue(r.queue) && r.prepared.Recent.End == s.GameTime {
		evidence = r.situations.evidenceFor(r.generation, r.prepared, raw)
		// Event attribution may change without a new player sample.
		if !changed && checkImpact {
			if w, ok := r.history.window(previewSeconds, now); ok {
				p := w.measure()
				r.quick.Impact = recentImpact(raw.kills, &p, w.start.sampled, w.end.sampled)
				r.plays.anchors = anchorSeats(raw, &p)
			}
		}
		// Rebuild from the measured window on a same-second event correction.
		r.quick.Recent.Self = quickWindow(&r.prepared.Recent).Self
		if evidence.selfAssistConflict {
			r.quick.Recent.Self.ParticipationKnown = false
			r.quick.Recent.Self.Participation = 0
		}
	}
	r.quick.KillGap = evidence.Kills.quick()
	r.quick.LevelGap = evidence.Levels.quick()
	if (r.queue == 420 || r.queue == 440) && s.Mode == "rift" && s.Status == "active" && r.reviewMem.store != nil {
		r.plays.soloBuildings(&r.reviewMem, raw, s.GameTime)
	}
	r.prepareFocusWith(s.GameTime, evidence)
	r.reviewMem.observeSignals(raw, s, r.situation)
	if r.quick.Recent.End > r.quick.Recent.Start {
		r.quick.Build = r.prepareBuild(raw, s, now)
		if q := r.quick.Build; r.quick.hasAlternative() {
			s.Builds.Pivot = BuildPivot{ID: q.AltItemID, Name: q.AltName, Remaining: q.AltRemaining, Context: q.altContext(false)}
		}
	}
	r.projectDecision(s)
	r.quick.Decision.resourceWindow(s, r.opening.verifiedRole())
	s.Mayhem = r.mayhemProjection(s, now, raw.inventory)
	r.quick.Mayhem = s.Mayhem
	before := r.hold.frame
	if s.Status == "active" && s.GameTime < before.Facts.Recent.End {
		r.hold.frame = HeldQuick{}
	} else {
		r.hold.withdraw(now, r.quick)
	}
	r.trimNative(before)
	s.Focus = r.focusWithEvidence(s, evidence)
	r.publishLocked(s)
}

func (r *Runner) publishLocked(s Snapshot) {
	if s.Status == "active" {
		s.Participation, s.RecentCombat = r.history.audioEvidence()
	}
	if s.Builds.Status == "" {
		s.Builds = BuildAdvice{Status: s.Status, Suggestions: []BuildItem{}}
	}
	data, _ := json.Marshal(s)
	if string(data) == r.last && s.Participation == r.latest.Participation && s.RecentCombat == r.latest.RecentCombat {
		return
	}
	r.last = string(data)
	r.seq++
	s.Seq = r.seq
	if r.game > 0 {
		s.ConnectionID, s.GameID, s.QueueID = r.connection, r.game, r.queue
	}
	s.CapturedAt = time.Now().UnixMilli()
	r.latest = s
	r.emit("live.snapshot", s)
}

func (r *Runner) Snapshot() Snapshot {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.snapshotLocked()
}

// Engine publication callbacks can lag its current snapshot. A bootstrap must
// not pair a new account/game with retained advice from the previous callback.
func (r *Runner) SnapshotFor(current core.Snapshot) Snapshot {
	r.mu.Lock()
	defer r.mu.Unlock()
	active := current.Connected && current.GameID > 0 && (current.Phase == "GameStart" || current.Phase == "InProgress")
	if !active || !r.matchesLocked(current) {
		status := "idle"
		if active {
			status = "loading"
		}
		return Snapshot{Seq: r.seq, Status: status, Mode: "other", Timers: []ObjectiveCard{}, RulesStatus: "unverified", Builds: BuildAdvice{Status: status, Suggestions: []BuildItem{}}}
	}
	return r.snapshotLocked()
}

func (r *Runner) snapshotLocked() Snapshot {
	s := r.latest
	if s.Focus != nil && (r.closed || time.Now().UnixMilli() >= s.Focus.ExpiresAt) {
		s.Focus = nil
	} else if s.Focus != nil {
		f := *s.Focus
		s.Focus = &f
	}
	if s.Status == "" {
		s.Status = "idle"
		s.Mode = "other"
		s.RulesStatus = "unverified"
		s.Builds.Status = "idle"
	}
	s.Timers = append([]ObjectiveCard{}, s.Timers...)
	s.Builds.Suggestions = append([]BuildItem{}, s.Builds.Suggestions...)
	for i := range s.Builds.Suggestions {
		if s.Builds.Suggestions[i].Affordable != nil {
			value := *s.Builds.Suggestions[i].Affordable
			s.Builds.Suggestions[i].Affordable = &value
		}
	}
	if s.Gold != nil {
		gold := *s.Gold
		s.Gold = &gold
	}
	return s
}

func (r *Runner) Close() {
	if r == nil {
		return
	}
	r.mu.Lock()
	r.closed = true
	r.resetReviewLocked()
	if r.cancel != nil {
		r.cancel()
	}
	r.generation++
	r.hold.frame = HeldQuick{}
	r.history = timeline{}
	r.situations, r.situation = situationHistory{}, SituationSummary{}
	r.opening = openingSession{}
	r.roles = roleComparison{}
	r.contributions = contributionWindows{}
	r.prepared = Summary{}
	r.quick = QuickFacts{}
	r.mu.Unlock()
	r.workers.Wait()
}

func (r *Runner) needsKillEvents(second int) bool {
	return liveAnalysisQueue(r.queue) && r.history.mode == "rift" && r.contributions.segment != 0 && second >= r.contributions.anchor
}

const endpoint = "https://127.0.0.1:2999/liveclientdata/allgamedata"

type Client struct{ http *http.Client }

func NewClient() *Client {
	// This transport is private to a fixed loopback endpoint. It never follows
	// redirects, uses proxies, or accepts a remote URL from the renderer.
	transport := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS12}, MaxIdleConnsPerHost: 1, IdleConnTimeout: 15 * time.Second}
	return &Client{http: &http.Client{Transport: transport, Timeout: 800 * time.Millisecond, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func (c *Client) Read(ctx context.Context) (Raw, error) {
	return c.read(ctx, (*Raw).UnmarshalJSON)
}

func (c *Client) readContribution(ctx context.Context) (Raw, error) {
	return c.read(ctx, (*Raw).decodeContribution)
}

func (c *Client) readRanked(ctx context.Context) (Raw, error) {
	return c.read(ctx, (*Raw).decodeRanked)
}

type frameDecoder func(*Raw, []byte) error

func (c *Client) read(ctx context.Context, parse frameDecoder) (Raw, error) {
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Raw{}, errors.New("live data unavailable")
	}
	response, err := c.http.Do(r)
	if err != nil {
		return Raw{}, errors.New("live data unavailable")
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return Raw{}, errors.New("live data unavailable")
	}
	return readFrame(io.LimitReader(response.Body, (2<<20)+1), parse)
}

func decode(reader io.Reader) (Raw, error) {
	return decodeFrame(reader, false)
}

func decodeFrame(reader io.Reader, contribution bool) (Raw, error) {
	if contribution {
		return readFrame(reader, (*Raw).decodeContribution)
	}
	return readFrame(reader, (*Raw).UnmarshalJSON)
}
func readFrame(reader io.Reader, parse frameDecoder) (Raw, error) {
	data, err := io.ReadAll(reader)
	if err != nil || len(data) > 2<<20 {
		return Raw{}, errors.New("invalid live data")
	}
	var raw Raw
	// The custom decoder already calls json.Unmarshal on its wire projection;
	// calling json.Unmarshal on Raw first would scan the full payload twice.
	if parse(&raw, data) != nil || raw.Game.Time == nil || *raw.Game.Time < 0 || *raw.Game.Time > 7*24*60*60 || raw.Game.MapNumber <= 0 || raw.Game.Mode == "" {
		return Raw{}, errors.New("invalid live data")
	}
	return raw, nil
}

func (c *Client) Close() { c.http.CloseIdleConnections() }

func mode(mapID int, gameMode string, queue int) string {
	if queue == 2400 {
		if mapID == 12 && (gameMode == "ARAM" || gameMode == "ARAM_MAYHEM") {
			return "hextech_aram"
		}
		return "other"
	}
	if mapID == 12 && gameMode == "ARAM" && queue == 450 {
		return "aram"
	}
	if mapID == 11 && queue == 480 && gameMode == "SWIFTPLAY" {
		return "rift"
	}
	if mapID == 11 && gameMode == "CLASSIC" {
		switch queue {
		case 400, 420, 430, 440, 480, 490, 830, 840, 850:
			return "rift"
		}
	}
	return "other"
}

// 480 has no draft. Final roster, contribution and personal observations
// can be shared. Timer defaults are scoped separately to CLASSIC.
func liveAnalysisQueue(queue int) bool {
	return queue == 420 || queue == 440 || queue == 480
}

type Snapshot struct {
	Mayhem string `json:"mayhem,omitempty"`
	// Local audio evidence only; never forwarded to either renderer.
	Participation bool `json:"-"`
	RecentCombat  bool `json:"-"`
	resources     string
	resourceBrief string
	Focus         *FocusSnapshot  `json:"focus,omitempty"`
	ConnectionID  uint64          `json:"connectionId"`
	GameID        int64           `json:"gameId"`
	QueueID       int             `json:"queueId"`
	CapturedAt    int64           `json:"capturedAtMs"`
	Seq           uint64          `json:"seq"`
	Status        string          `json:"status"`
	Mode          string          `json:"modeKind"`
	GameTime      int             `json:"gameTimeSec"`
	Gold          *int            `json:"playerGold,omitempty"`
	Timers        []ObjectiveCard `json:"timers"`
	RulesStatus   string          `json:"rulesStatus"`
	Builds        BuildAdvice     `json:"buildAdvice"`
}

func normalize(raw Raw, queue int, rules []ObjectiveRule) Snapshot {
	s := Snapshot{Status: "active", Mode: mode(raw.Game.MapNumber, raw.Game.Mode, queue), GameTime: int(*raw.Game.Time), Timers: []ObjectiveCard{}, RulesStatus: "unverified"}
	if raw.Active.Gold != nil && !math.IsNaN(*raw.Active.Gold) && *raw.Active.Gold >= 0 && *raw.Active.Gold < 1e7 {
		gold := int(*raw.Active.Gold)
		s.Gold = &gold
	}
	if s.Mode == "rift" && len(rules) > 0 && eventsComplete(s.GameTime, raw.Events.Events) {
		for _, event := range raw.Events.Events {
			if event.Time > *raw.Game.Time {
				return s
			}
		}
		s.Timers = timersAt(*raw.Game.Time, raw, rules)
		s.RulesStatus = "configured"
		if queue == 420 || queue == 440 {
			s.resources, s.resourceBrief = resourceHistory(raw)
		}
	}
	return s
}

func (r *Runner) recheckReview(raw Raw) {
	priorFinishers := r.contributions.objectives.paired
	priorPushes := r.contributions.latest.objectivePushes
	priorCore := r.contributions.ledger.core
	if r.reviewMem.game != 0 && (r.reviewMem.game != r.game || r.reviewMem.connection != r.connection) {
		r.resetReviewLocked()
	}
	r.contributions.checkProofs(raw, &r.reviewMem)
	if priorFinishers != r.contributions.objectives.paired || priorPushes != r.contributions.latest.objectivePushes || priorCore != r.contributions.ledger.core {
		// Publish a withdrawal even when the game clock has not moved.
		r.contributions.latest.Revision = r.frameRevision + 1
	}

}
