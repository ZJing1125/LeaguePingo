package livegame

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"leaguepingo/internal/core"
)

// QuickFacts contains eligible observations, not a ranking or an IPC contract.
// Scope, mode, revision and expiry belong to the enclosing PreparedFrame.
type QuickFacts struct {
	Mayhem                     string
	Decision                   Decision
	KillGap, LevelGap          string
	Situation, Growth, Phase   string
	Spikes                     string
	Impact                     string
	Focus                      [2]string
	PushStart, PushEnd         int
	Feedback                   string
	ExposureStart, ExposureEnd int
	Build                      QuickBuild
	Recent, Previous           QuickWindow
	HasPrevious                bool
	SelfChange                 RateChange
	SelfChangeKnown            bool
}

type QuickWindow struct {
	Start, End              int
	Self                    QuickActivity
	TeamKills, LevelsGained TeamPair
}

// QuickActivity is local to one interval. A missing denominator never erases
// independently measured takedowns or deaths.
type QuickActivity struct {
	Takedowns, Deaths  int
	Known              bool
	Participation      float64
	ParticipationKnown bool
}

// TeamPair only exposes a comparison when both teams have complete coverage.
type TeamPair struct {
	Allies, Opponents int
	Known             bool
}

func compareTotals(ours, theirs TeamTotal) TeamPair {
	left, leftOK := ours.Value()
	right, rightOK := theirs.Value()
	if !leftOK || !rightOK {
		return TeamPair{}
	}
	return TeamPair{Allies: left, Opponents: right, Known: true}
}

func quickWindow(w *WindowSummary) QuickWindow {
	out := QuickWindow{
		Start: w.Start, End: w.End,
		TeamKills:    compareTotals(w.Allies.Kills, w.Opponents.Kills),
		LevelsGained: compareTotals(w.Allies.LevelsGained, w.Opponents.LevelsGained),
	}
	if w.Self.KDAKnown {
		out.Self = QuickActivity{Known: true, Takedowns: w.Self.Takedowns, Deaths: w.Self.Deaths}
		if w.Self.ParticipationKnown {
			out.Self.Participation = w.Self.Participation
			out.Self.ParticipationKnown = true
		}
	}
	return out
}

func (s *Summary) quickFacts() QuickFacts {
	if s.Recent.Samples == 0 {
		return QuickFacts{}
	}
	out := QuickFacts{Recent: quickWindow(&s.Recent)}
	if s.HasPrevious {
		out.HasPrevious = true
		out.Previous = quickWindow(&s.Previous)
		if s.SelfChangeKnown {
			out.SelfChange, out.SelfChangeKnown = s.SelfChange, true
		}
	}
	return out
}

// HeldQuick is a value snapshot. The first deadline never moves forward.
type HeldQuick struct {
	Generation, LiveSeq uint64
	Facts               QuickFacts
	ExpiresAt           time.Time
}

type quickHold struct {
	down  bool
	frame HeldQuick
}

// QuickWhileHeld accepts the current key state. A repeated down is a read,
// never another press, even if the initial press had no usable data.
func (r *Runner) QuickWhileHeld(current core.Snapshot, down bool) (HeldQuick, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !down {
		r.hold = quickHold{}
		return HeldQuick{}, false
	}
	now := time.Now()
	if !r.hold.down {
		r.hold.down = true
		if quick, expires, ok := r.quickLocked(current, now); ok {
			r.hold.frame = r.captureQuick(quick, expires)
		}
	}
	if !r.activeLocked(current) || r.hold.frame.Generation != r.generation {
		r.hold.frame = HeldQuick{}
	}
	r.hold.withdraw(now, r.quick)
	return r.hold.frame, !r.hold.frame.ExpiresAt.IsZero()
}

// Read the press-time facts unchanged. Only clock rollback or the original
// deadline can invalidate the whole frame within the same game.
func (h *quickHold) withdraw(now time.Time, next QuickFacts) {
	end := next.Recent.End
	if !now.Before(h.frame.ExpiresAt) || end > 0 && end < h.frame.Facts.Recent.End {
		h.frame = HeldQuick{}
	}
}

// Preserve both the facts and their source version for the entire press.
func (r *Runner) captureQuick(q QuickFacts, expires time.Time) HeldQuick {
	return HeldQuick{Generation: r.generation, LiveSeq: r.latest.Seq, Facts: q, ExpiresAt: expires}
}

// NativeQuick carries the anonymous snapshot captured at key-down.
type NativeQuick struct {
	Generation      uint64            `json:"generation"`
	LiveSeq         uint64            `json:"liveSeq"`
	Press           uint64            `json:"press"`
	Expires         int64             `json:"expires"`
	BuildUntil      int64             `json:"buildUntil"`
	AltBasis        string            `json:"altBasis,omitempty"`
	Start           int               `json:"start"`
	End             int               `json:"end"`
	PushStart       *int              `json:"pushStart,omitempty"`
	PushEnd         int               `json:"pushEnd,omitempty"`
	ExposureStart   *int              `json:"exposureStart,omitempty"`
	ExposureEnd     int               `json:"exposureEnd,omitempty"`
	Phase           string            `json:"phase,omitempty"`
	Resource        string            `json:"resource,omitempty"`
	ResourceSeconds int               `json:"resourceSeconds,omitempty"`
	BuildItemID     int               `json:"buildItemId,omitempty"`
	AltItemID       int               `json:"altItemId,omitempty"`
	BuildGap        *int              `json:"buildGap,omitempty"`
	AltGap          *int              `json:"altGap,omitempty"`
	AltReason       string            `json:"altReason,omitempty"`
	AltSaving       int               `json:"altSaving,omitempty"`
	Rows            map[string]string `json:"rows"`
}

func (h HeldQuick) packet(id uint64) *NativeQuick {
	if h.ExpiresAt.IsZero() {
		return nil
	}
	w := h.Facts.Recent
	rows := make(map[string]string, 6)
	p := &NativeQuick{Generation: h.Generation, LiveSeq: h.LiveSeq, Press: id, Expires: h.ExpiresAt.UnixMilli(), Start: w.Start, End: w.End, Rows: rows}
	for i, key := range []string{"allies", "opponents"} {
		if v := h.Facts.Focus[i]; v != "" {
			rows[key] = v
		}
	}
	if (len(ConfirmedCoreIDs(rows["allies"])) > 0 || len(ConfirmedCoreIDs(rows["opponents"])) > 0) && h.Facts.PushEnd > h.Facts.PushStart {
		p.PushStart, p.PushEnd = new(h.Facts.PushStart), h.Facts.PushEnd
	}
	if h.Facts.Spikes != "" {
		rows["spikes"] = h.Facts.Spikes
	}
	if h.Facts.Impact != "" {
		rows["impact"] = h.Facts.Impact
	}
	if h.Facts.Decision.Headline != "" {
		rows["decision"] = h.Facts.Decision.Headline
	}
	if h.Facts.Situation != "" {
		rows["situation"] = h.Facts.Situation
		if h.Facts.Growth != "" {
			rows["growth"] = h.Facts.Growth
		}
	}
	if h.Facts.Feedback != "" {
		rows["feedback"] = h.Facts.Feedback
		if strings.HasPrefix(h.Facts.Feedback, "repeat:") && h.Facts.ExposureEnd > h.Facts.ExposureStart {
			p.ExposureStart, p.ExposureEnd = new(h.Facts.ExposureStart), h.Facts.ExposureEnd
		}
	}
	if w.Self.Known {
		rows["self"] = fmt.Sprintf("%d / %d", w.Self.Takedowns, w.Self.Deaths)
	}
	if w.Self.ParticipationKnown {
		rows["share"] = fmt.Sprintf("%.0f%%", w.Self.Participation*100)
	}
	if h.Facts.KillGap != "" {
		rows["kills"] = h.Facts.KillGap
	} else if v := w.TeamKills; v.Known {
		rows["kills"] = fmt.Sprintf("%d : %d", v.Allies, v.Opponents)
	}
	if h.Facts.LevelGap != "" {
		rows["levels"] = h.Facts.LevelGap
	} else if v := w.LevelsGained; v.Known {
		rows["levels"] = fmt.Sprintf("+%d : +%d", v.Allies, v.Opponents)
	}
	if d := h.Facts.Decision; h.Facts.Mayhem == "" {
		p.Phase = h.Facts.Phase
		p.Resource, p.ResourceSeconds = d.resourceLabel, d.resourceSeconds
		if p.Resource == "" {
			p.Resource = d.Resources
		}
	}
	if h.Facts.Mayhem != "" {
		clear(rows)
		rows["mayhem"] = h.Facts.Mayhem
	}
	p.addBuild(h.Facts)
	if len(rows) == 0 && p.Resource != "" {
		rows["resource"] = p.Resource
	}
	if len(rows) == 0 {
		return nil
	}
	return p
}

func (p *NativeQuick) addBuild(f QuickFacts) {
	q, rows := f.Build, p.Rows
	if q.ItemID == 0 {
		return
	}
	p.BuildItemID = q.ItemID
	p.BuildUntil = q.ExpiresAt.UnixMilli()
	key := "build"
	if q.Reference {
		key = "reference"
	}
	rows[key] = fmt.Sprintf("%s · 已抵扣 %d · 合成需 %d", q.Name, q.OwnedCredit, q.Remaining)
	if q.GoldKnown {
		p.BuildGap = new(max(0, q.Gap))
		rows["gold"] = fmt.Sprintf("持有 %d · 还差 %d", q.Gold, q.Gap)
		if q.Gap == 0 {
			rows["gold"] = fmt.Sprintf("持有 %d · 金币足够", q.Gold)
		}
	}
	if f.hasAlternative() {
		p.AltItemID, p.AltSaving = q.AltItemID, -q.AltDeltaGold
		p.AltReason = q.AltDefense
		if q.AltReason == "completeNow" {
			p.AltReason = "可先成装"
		} else if name := core.ChampionName(q.AltThreatChampion); q.AltThreatChampion > 0 && name != "" {
			p.AltReason = strings.TrimSuffix("防"+name+" · "+q.AltDefense, " · ")
		}
		if q.AltComponent != "" && q.AltLostCredit == 0 {
			p.AltReason = strings.TrimPrefix(p.AltReason+" · 沿用"+q.AltComponent, " · ")
		}
		if q.GoldKnown {
			p.AltGap = new(max(0, q.AltRemaining-q.Gold))
		}
		rows["alt"] = formatQuickAlt(q)
		if q.AltReason == "completeNow" || q.AltReason == "coreSpike" {
			p.AltBasis = q.AltReason
		}
		if q.GoldKnown {
			rows["gold"] = fmt.Sprintf("持有 %d · 原路线%s · 备选%s", q.Gold, gapText(q.Gap), gapText(q.AltRemaining-q.Gold))
		}
	}
}

func (f QuickFacts) hasAlternative() bool {
	q := f.Build
	if q.AltItemID == 0 {
		return false
	}
	if q.AltReason == "completeNow" {
		return q.GoldKnown && q.AltRemaining <= q.Gold && q.Gold < q.Remaining
	}
	if q.AltReason == "mayhem" {
		return f.Mayhem != ""
	}
	if q.AltReason == "stacked" {
		return f.Decision.damage == q.AltDamageType && f.Decision.damage != ""
	}
	if q.AltReason == "coreSpike" || q.AltReason == "soloCore" || q.AltReason == "dualCore" {
		return slices.Contains(ConfirmedCoreIDs(f.Focus[1]), q.AltThreatChampion)
	}
	if q.AltReason == "coreDeaths" {
		return f.Feedback == "deaths" && slices.Contains(ConfirmedCoreIDs(f.Focus[1]), q.AltThreatChampion)
	}
	return parseRepeatThreat(f.Feedback) == q.AltThreatChampion
}

func formatQuickAlt(q QuickBuild) string {
	return q.AltName + " · " + q.altContext(true)
}

func (q QuickBuild) altContext(quick bool) string {
	if q.AltReason == "mayhem" {
		return q.AltDefense
	}
	var parts []string
	switch q.AltReason {
	case "repeat":
		// The quick feedback row already names the repeated threat.
		if !quick {
			parts = append(parts, "多次被同一人击杀")
		}
	case "completeNow":
		parts = append(parts, "可先成装")
	case "coreDeaths":
		parts = append(parts, "近期多次阵亡，防敌方核心")
	case "soloCore":
		parts = append(parts, "敌方单核"+core.ChampionName(q.AltThreatChampion))
	case "dualCore":
		parts = append(parts, "敌方双核同伤型")
	case "stacked":
		if q.AltDamageType == "physical" {
			parts = append(parts, "敌方物理集中")
		} else {
			parts = append(parts, "敌方魔法集中")
		}
	case "coreSpike":
		parts = append(parts, "敌方核心新成装")
	}
	if q.AltDefense != "" {
		benefit := q.AltDefense
		switch q.AltRole {
		case "mid", "adc":
			if q.AltPhase == "late" {
				benefit += "保命"
			} else {
				benefit += "保输出"
			}
		case "top", "jungle":
			benefit += "提高容错"
		case "support":
			benefit += "保命"
		}
		parts = append(parts, benefit)
	}
	part := "沿用" + q.AltComponent
	if q.AltLostCredit > 0 {
		part += fmt.Sprintf("，少抵 %d", q.AltLostCredit)
	}
	cost := "合成同价"
	if q.AltDeltaGold < 0 {
		cost = fmt.Sprintf("合成少花 %d", -q.AltDeltaGold)
	} else if q.AltDeltaGold > 0 {
		cost = fmt.Sprintf("合成多花 %d", q.AltDeltaGold)
	}
	if quick && !q.GoldKnown {
		cost = fmt.Sprintf("合成需 %d，%s", q.AltRemaining, cost)
	}
	return strings.Join(append(parts, part, cost), " · ")
}

func gapText(gap int) string {
	if gap <= 0 {
		return "够买"
	}
	return fmt.Sprintf("差 %d", gap)
}

// PublishNativeHold is called off the keyboard hook. The engine may already
// be locked. Validate against the runner's own scope, and enqueue the initial
// event under the same lock as withdrawals so they cannot overtake it.
func (r *Runner) PublishNativeHold(connection uint64, game int64, down bool, publish func(*NativeQuick)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !down {
		r.hold = quickHold{}
		publish(nil)
		return
	}
	now := time.Now()
	valid := !r.closed && r.parent.Err() == nil && r.connection == connection && game > 0 && r.game == game
	if !r.hold.down {
		r.press++
		r.hold.down = true
		if valid {
			if q, expires, ok := r.preparedQuickLocked(now); ok {
				r.hold.frame = r.captureQuick(q, expires)
			}
		}
	}
	// Repeat callbacks can only preserve or revoke the original press.
	if !valid || r.hold.frame.Generation != r.generation || !now.Before(r.hold.frame.ExpiresAt) {
		r.hold.frame = HeldQuick{}
	} else {
		r.hold.withdraw(now, r.quick)
	}
	publish(r.hold.frame.packet(r.press))
}

func (r *Runner) trimNative(before HeldQuick) {
	if r.press == 0 || before == r.hold.frame || before.ExpiresAt.IsZero() {
		return
	}
	r.emit("hold.trim", struct {
		Press uint64   `json:"press"`
		Keys  []string `json:"keys"`
	}{r.press, []string{}})
}

// While the full comparison is warming up, expose only the interval actually
// observed. Its start is after any reconnect or break in roster continuity.
// Compute during sampling, never on a key press.
func (h *timeline) warmQuick(end int, now time.Time) QuickFacts {
	if len(h.frames) < 2 {
		return QuickFacts{}
	}
	oldest := h.frames[h.next%len(h.frames)].at
	if end <= oldest || end-oldest >= previewSeconds {
		return QuickFacts{}
	}
	w, ok := h.window(end-oldest, now)
	if !ok {
		return QuickFacts{}
	}
	period := w.measure()
	recent, _ := period.summary()
	return QuickFacts{Recent: quickWindow(&recent)}
}

// Internal replay interval only. No renderer setting or IPC contract.
const previewSeconds = 120

// PreparedFrame pairs the published HUD state with the summary prepared under
// the same lock. Slot batches use their own generation and frame revision.
// Neither the summary nor its revision is carried by live.snapshot.
type PreparedFrame struct {
	generation, frameRevision uint64
	Live                      Snapshot
	Summary                   Summary
	Quick                     QuickFacts
	SummaryRevision           uint64
	ExpiresAt                 time.Time // Monotonic in-process deadline, not extended by reads.
}

// PreparedFor never samples or scans history. During warm-up or after expiry
// the existing HUD remains independent and there is no paired frame.
func (r *Runner) PreparedFor(current core.Snapshot) (PreparedFrame, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	quick, expires, ok := r.quickLocked(current, time.Now())
	if !ok {
		return PreparedFrame{}, false
	}
	return PreparedFrame{
		generation: r.generation, frameRevision: r.frameRevision,
		Live:            r.snapshotLocked(),
		Summary:         r.prepared,
		Quick:           quick,
		SummaryRevision: r.summaryRevision,
		ExpiresAt:       expires,
	}, true
}

func (r *Runner) quickLocked(current core.Snapshot, now time.Time) (QuickFacts, time.Time, bool) {
	if !r.activeLocked(current) || (r.prepared.Recent.Samples == 0 && r.quick.Mayhem == "") {
		return QuickFacts{}, time.Time{}, false
	}
	return r.preparedQuickLocked(now)
}

func (r *Runner) preparedQuickLocked(now time.Time) (QuickFacts, time.Time, bool) {
	if r.queue == 2400 && r.quick.Mayhem == "" {
		return QuickFacts{}, time.Time{}, false
	}
	if r.quick.Recent.End <= r.quick.Recent.Start || !r.history.fresh(now) ||
		r.latest.Status != "active" || r.latest.Mode != r.history.mode || r.latest.GameTime != r.quick.Recent.End {
		return QuickFacts{}, time.Time{}, false
	}
	expires := r.history.last.Add(observationLifetime)
	quick := r.quick
	if !now.Before(quick.Build.ExpiresAt) {
		quick.Build = QuickBuild{}
	} else if expires.Before(quick.Build.ExpiresAt) {
		quick.Build.ExpiresAt = expires
	}
	return quick, expires, true
}

// Summary is a point-in-time, anonymous Go result. It is not a HUD payload.
// A caller must read again after a session change, failure or expiry.
type Summary struct {
	Mode             string
	Recent, Previous WindowSummary
	HasPrevious      bool
	SelfChange       RateChange
	SelfChangeKnown  bool
	RiftGaps         RiftGaps
}

type WindowSummary struct {
	sampleStart, sampleEnd float64
	Start, End, Samples    int
	Self                   SeatChanges
	Allies, Opponents      TeamSummary
}

// TeamTotal exposes coverage even when a full total is unavailable.
type TeamTotal struct {
	Coverage int
	sum      int
}

func (t TeamTotal) Value() (int, bool) {
	if t.Coverage != 5 {
		return 0, false
	}
	return t.sum, true
}

func (t *TeamTotal) add(value int, known bool) {
	if known {
		t.Coverage++
		t.sum += value
	}
}

type TeamSummary struct {
	Kills, EndKills, LevelsGained, EndLevels TeamTotal
	// Match by side and champion within this game only. No lane order implied.
	Gear    [5]GearObservation
	members [5]member
}

type GearObservation struct {
	ChampionID     int
	Known          bool
	Added, Removed [7]int32
}

// SummaryFor reads both sides, both windows and mode from the same generation.
// No new sampling, callbacks, or state retained between reads.
func (r *Runner) SummaryFor(current core.Snapshot, seconds int) (Summary, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	m, ok := r.measurementsLocked(current, seconds)
	if !ok {
		return Summary{}, false
	}
	return m.summary(r.history.mode), true
}

func (m *Measurements) summary(mode string) Summary {
	out := Summary{Mode: mode, HasPrevious: m.HasPrevious}
	var self int
	out.Recent, self = m.Recent.summary()
	if mode == "rift" && out.Recent.End > out.Recent.Start {
		a, b := out.Recent.Allies, out.Recent.Opponents
		out.RiftGaps.Kills = gapOver(compareTotals(a.EndKills, b.EndKills), compareTotals(a.Kills, b.Kills))
		out.RiftGaps.Levels = gapOver(compareTotals(a.EndLevels, b.EndLevels), compareTotals(a.LevelsGained, b.LevelsGained))
	}
	if m.HasPrevious {
		out.Previous, _ = m.Previous.summary()
		out.SelfChange, out.SelfChangeKnown = m.Change(self)
	}
	return out
}

// projectRoster guarantees five seats per side and a unique self. The timeline
// discards both intervals if the roster or self association changes.
func (p *Period) summary() (WindowSummary, int) {
	out := WindowSummary{sampleStart: p.sampleStart, sampleEnd: p.sampleEnd, Start: p.Start, End: p.End, Samples: p.Samples}
	self := -1
	var allies, opponents int
	for i := range p.Seats {
		v := &p.Seats[i]
		if v.Self {
			self, out.Self = i, *v
		}
		if v.Allied {
			out.Allies.observe(allies, v)
			allies++
		} else {
			out.Opponents.observe(opponents, v)
			opponents++
		}
	}
	return out, self
}

func (t *TeamSummary) observe(index int, v *SeatChanges) {
	t.Kills.add(v.Kills, v.KillsKnown)
	t.EndKills.add(v.EndKills, v.EndKillsKnown)
	t.LevelsGained.add(v.Levels, v.LevelsKnown)
	t.EndLevels.add(v.EndLevel, v.EndLevelKnown)
	t.members[index] = participation(v)
	t.Gear[index] = GearObservation{ChampionID: v.ChampionID, Known: v.EquipmentKnown, Added: v.Added, Removed: v.Removed}
}
