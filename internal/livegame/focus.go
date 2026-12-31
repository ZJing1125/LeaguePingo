package livegame

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Recompute when LCU withdraws an opening report, even between live samples.
// The new evaluation applies to the desktop and the next press.
func (r *Runner) refreshFocus() {
	r.prepareFocus(r.latest.GameTime)
	r.projectDecision(r.latest)
	// An LCU correction is not a new live sample. Preserve its original expiry.
	old := r.latest.Focus
	next := r.focusSnapshot(r.latest)
	if old == nil && next == nil || old != nil && next != nil && *old == *next {
		return
	}
	r.seq++
	r.latest.Focus = next
	r.latest.Seq = r.seq
	r.last = ""
	r.emit("live.snapshot", r.latest)
}

func (r *Runner) prepareFocus(second int) {
	r.prepareFocusWith(second, r.savedEvidence(r.latest))
}

func (r *Runner) prepareFocusWith(second int, evidence RankedEvidence) {
	q := &r.quick
	q.Focus = [2]string{}
	q.Decision = Decision{}
	q.Situation, q.Growth = "", ""
	q.Spikes = ""
	r.situation = SituationSummary{}
	q.PushStart, q.PushEnd = 0, 0
	q.Feedback = ""
	q.ExposureStart, q.ExposureEnd = 0, 0
	n := len(r.history.frames)
	if n == 0 || r.history.mode != "rift" || !liveAnalysisQueue(r.queue) || q.Recent.End <= q.Recent.Start {
		return
	}
	live := &r.history.frames[(r.history.next+n-1)%n].seats
	var team optionalTeam
	for _, v := range live {
		if v.self {
			team = v.team
		}
	}
	pair := r.opening.active
	if pair != nil && !pair.matches(live) {
		pair = nil
	}
	if pair != nil {
		r.reviewMem.retractSurprises(pair.allies)
	}
	if q.Recent.End-q.Recent.Start >= previewSeconds && second == q.Recent.End {
		killer, expStart, expEnd := r.contributions.exposureAt(second)
		q.Feedback = personalFeedback(q, &r.prepared, r.opening.verifiedRole(), killer, evidence)
		if strings.HasPrefix(q.Feedback, "repeat:") && expEnd > expStart {
			q.ExposureStart, q.ExposureEnd = expStart, expEnd
		}
	}
	for i := range q.Focus {
		var h *handoff
		if pair != nil {
			h = pair.allies
			if i == 1 {
				h = pair.enemies
			}
			if second >= previewSeconds {
				h.settled = true
				if !h.observedEarly {
					h.hasOpening = false
				}
			} else {
				h.observedEarly = true
				r.contributions.ledger.seedExpected(live, team, i == 0, h)
			}
		}
		q.Focus[i] = r.contributions.focusSide(live, team, i == 0, h, second)
	}
	// Swiftplay has a different pace. Compare ranked games only.
	if (r.queue == 420 || r.queue == 440) && q.Recent.End-q.Recent.Start >= previewSeconds && second == q.Recent.End {
		_, q.Spikes = r.recentCoreItems()
		cur, phase := buildSituationWindow(r.generation, q.Recent.Start, q.Recent.End, evidence)
		r.contextualize(&cur, evidence, live)
		r.situation = r.situations.observe(cur, phase)
		q.Situation = r.situation.quickStatus()
		q.Growth = r.situation.Growth
		q.Decision = teamDecision(live, team, *q, r.contributions.routes(), phase, r.opening.verifiedRole())
		r.plays.project(q, live, r.opening.verifiedRole())
	}
	// Do not wait for another death when a repeated direct threat has
	// independently become a verified finisher. A core alone is insufficient.
	if q.Recent.End-q.Recent.Start >= previewSeconds && second == q.Recent.End &&
		q.Recent.Self.Known && q.Recent.Self.Deaths == 1 && !strings.HasPrefix(q.Feedback, "repeat:") {
		killer, start, end := r.contributions.exposureAt(second)
		if confirmedCoreThreat(killer, start, end, q.Focus[1]) {
			q.Feedback = "repeat:" + strconv.Itoa(killer)
			q.ExposureStart, q.ExposureEnd = start, end
		}
	}
	if strings.HasPrefix(q.Focus[0], "push:") || strings.HasPrefix(q.Focus[1], "push:") {
		if w := r.contributions.rotation.window; w.End > w.Start {
			q.PushStart, q.PushEnd = w.Start, w.End
		}
	}
	r.recordReviewFocusLocked(live, team, pair)
}

// Only public champion IDs and fixed markers leave the backend. Opening
// expected cores persist past 120s with the "e" (unverified) marker until
// either promoted by two live conversions or retired by three missed teamfights.
func (c *contributionWindows) focusSide(live *roster, team optionalTeam, allied bool, h *handoff, second int) string {
	opening := second < previewSeconds
	if opening && (h == nil || !h.hasOpening || h.settled) {
		return ""
	}
	if !opening && second-c.anchor > previewSeconds && c.lastSample.at != second {
		return ""
	}
	var entries []string
	for i, v := range live {
		if v.champion == 0 || (v.team == team) != allied {
			continue
		}
		var seat coreSeat
		if h != nil {
			seat = h.seats[v.champion]
		}
		bit := uint16(1 << i)
		isLive := !opening && c.rotation.visible&bit != 0
		isExpected := !opening && !isLive && c.ledger.expected&bit != 0 && h != nil && h.hasOpening && seat.expected
		if opening && !seat.expected || !opening && !isLive && !isExpected {
			continue
		}
		value := strconv.Itoa(v.champion)
		if v.self {
			value += "s"
		}
		if isLive && h != nil && h.isSurprise(v.champion) {
			value += "b"
		} else if isExpected {
			value += "e"
		}
		entries = append(entries, value)
	}
	if len(entries) == 0 {
		return ""
	}
	prefix := "push"
	if opening {
		prefix = "seed" + strconv.Itoa(h.coverage)
	}
	return prefix + ":" + strings.Join(entries, ",")
}

// FocusSnapshot is the same anonymous evidence used by the held packet.
// The enclosing live snapshot supplies scope, sequence and observation time.
// Absence on a newer frame withdraws all previous conclusions.
type FocusSnapshot struct {
	Decision       Decision         `json:"decision,omitzero"`
	Progress       progressSummary  `json:"progress,omitzero"`
	Signals        windowSignals    `json:"signals,omitzero"`
	Push           PushWindow       `json:"push,omitzero"`
	Evidence       RankedEvidence   `json:"evidence,omitzero"`
	Situation      SituationSummary `json:"situation,omitzero"`
	ExpiresAt      int64            `json:"expiresAtMs"`
	Role           string           `json:"role,omitempty"`
	ActivityTrend  string           `json:"activityTrend,omitempty"`
	DeathTrend     string           `json:"deathTrend,omitempty"`
	RepeatedKiller int              `json:"repeatedKiller,omitempty"`
	ExposureStart  int              `json:"exposureStart"`
	ExposureEnd    int              `json:"exposureEnd"`
	Generation     uint64           `json:"generation"`
	Start          int              `json:"start"`
	End            int              `json:"end"`
	Allies         string           `json:"allies,omitempty"`
	Opponents      string           `json:"opponents,omitempty"`
	Feedback       string           `json:"feedback,omitempty"`
	Spikes         string           `json:"spikes,omitempty"`
	Impact         string           `json:"impact,omitempty"`
}

func (r *Runner) savedEvidence(s Snapshot) RankedEvidence {
	if old := s.Focus; old != nil && old.Generation == r.generation && old.End == s.GameTime {
		return old.Evidence
	}
	return RankedEvidence{}
}

func (r *Runner) focusSnapshot(s Snapshot) *FocusSnapshot {
	return r.focusWithEvidence(s, r.savedEvidence(s))
}

func (r *Runner) focusWithEvidence(s Snapshot, evidence RankedEvidence) *FocusSnapshot {
	q := r.quick
	killer, start, end := r.contributions.exposureAt(s.GameTime)
	if s.Status != "active" || s.Mode != "rift" || !liveAnalysisQueue(r.queue) || q.Recent.Start >= q.Recent.End ||
		q.Recent.End != s.GameTime || (evidence == (RankedEvidence{}) && killer == 0 && q.Focus == [2]string{} && q.Feedback == "") {
		return nil
	}
	out := &FocusSnapshot{Decision: q.Decision, Evidence: evidence, Situation: r.situation, Impact: q.Impact, Spikes: q.Spikes, ExpiresAt: r.history.last.Add(observationLifetime).UnixMilli(), RepeatedKiller: killer, ExposureStart: start, ExposureEnd: end, Generation: r.generation, Start: q.Recent.Start, End: q.Recent.End, Allies: q.Focus[0], Opponents: q.Focus[1], Feedback: q.Feedback}

	if strings.HasPrefix(out.Allies, "push:") || strings.HasPrefix(out.Opponents, "push:") {
		out.Push = r.contributions.rotation.window
		if out.Push.End > out.Push.Start {
			out.Push.Routes = r.contributions.routes()
		}
	}
	// The desktop projection already includes the killer and both bounds.
	if strings.HasPrefix(out.Feedback, "repeat:") {
		out.Feedback = ""
	}
	if r.queue == 420 || r.queue == 440 {
		out.Progress = r.contributions.mapSummary(s.GameTime)
	}
	out.Signals = r.windowSignals(evidence)
	out.Role = r.opening.verifiedRole()
	if a := r.prepared.Activity(); !evidence.selfAssistConflict && !evidence.priorAssistConflict && a.TakedownRate.Known && a.DeathRate.Known && r.prepared.Recent.End == q.Recent.End {
		out.ActivityTrend = focusDirection(a.TakedownRate.Sign)
		out.DeathTrend = focusDirection(a.DeathRate.Sign)
	}
	return out
}

func confirmedCoreThreat(killer, start, end int, focus string) bool {
	return killer > 0 && end > start && slices.Contains(ConfirmedCoreIDs(focus), killer)
}

func focusDirection(change int) string {
	switch {
	case change > 0:
		return "up"
	case change < 0:
		return "down"
	default:
		return "flat"
	}
}

// Live roles affect which fact is selected, never the player's score.
func personalFeedback(q *QuickFacts, s *Summary, role string, killer int, evidence RankedEvidence) string {
	p := q.Recent.Self
	confirmed := !evidence.selfAssistConflict
	comparable := confirmed && !evidence.priorAssistConflict
	if !p.Known {
		return ""
	}
	// A repeated direct risk takes priority over an improving death rate.
	if p.Deaths > 0 && killer > 0 && (p.Deaths >= 2 || role == "adc") {
		return "repeat:" + strconv.Itoa(killer)
	}
	if p.Deaths == 0 && s.Recent.Start == q.Recent.Start && s.Recent.End == q.Recent.End {
		switch role {
		case "top":
			if evidence.Structure != "" && evidence.StructureSide == "self" {
				return "pushClean"
			}
		case "jungle":
			if evidence.Resource != "" && evidence.ResourceSide == "self" {
				return "objectiveClean"
			}
		case "support":
			if confirmed && s.Recent.Self.Assists >= 2 && p.ParticipationKnown {
				return "assistClean"
			}
		case "mid":
			if trend := s.Activity().TakedownRate; comparable && trend.Known && trend.Sign > 0 && p.Takedowns >= 2 && p.ParticipationKnown {
				return "tempoClean"
			}
		case "adc":
			if confirmed && p.Takedowns >= 2 && p.ParticipationKnown {
				return "surviveClean"
			}
		}
	}
	// Prefer a verified recovery over the generic zero-death line when
	// the player stayed involved. Never encourage simply sitting out.
	if comparable && q.SelfChangeKnown && p.ParticipationKnown && p.Deaths == 0 &&
		p.Takedowns >= 2 && q.SelfChange.DeathsPerMinute < 0 && q.SelfChange.TakedownsPerMinute >= 0 {
		return "steady"
	}
	if confirmed && p.Takedowns >= 2 && p.Deaths == 0 {
		return "clean"
	}
	if comparable && q.SelfChangeKnown && p.Takedowns > 0 && q.SelfChange.DeathsPerMinute < 0 && q.SelfChange.TakedownsPerMinute >= 0 {
		return "steady"
	}
	if p.Deaths >= 2 {
		return "deaths"
	}
	return ""
}

// The role is verified by the client. A duplicate or conflicting lane
// cannot stand in for the opposing player, even when their level is known.
func laneLevelGap(live *roster, role string) (int, bool) {
	if role == "" {
		return 0, false
	}
	var own, other *seat
	for i := range live {
		p := &live[i]
		if p.lane != role {
			continue
		}
		if p.level <= 1 {
			return 0, false
		}
		if p.self {
			if own != nil {
				return 0, false
			}
			own = p
		} else {
			if other != nil {
				return 0, false
			}
			other = p
		}
	}
	if own == nil || other == nil || own.team == other.team || own.team == 0 || other.team == 0 {
		return 0, false
	}
	return int(own.level) - int(other.level), true
}

func newFinishedItem(self SeatChanges) string {
	if !self.EquipmentKnown {
		return ""
	}
	for _, id := range self.Added {
		it := bundledItems.Items[int(id)]
		if it.Purchasable && len(it.From) > 0 && len(it.Into) == 0 && it.SpecialRecipe == 0 &&
			slices.Contains(it.Maps, 11) && !bundledItems.isBoots(int(id)) && !slices.Contains(self.Removed[:], id) {
			return it.Name
		}
	}
	return ""
}

func (r *Runner) projectDecision(s Snapshot) {
	second := s.GameTime
	q := &r.quick
	if (r.queue != 420 && r.queue != 440) || q.Recent.End != second || q.Recent.End-q.Recent.Start < previewSeconds || len(r.history.frames) == 0 {
		return
	}
	n := len(r.history.frames)
	end := &r.history.frames[(r.history.next+n-1)%n]
	if end.at != second {
		return
	}
	var before *roster
	for i := range r.history.frames {
		if r.history.frames[i].at == q.Recent.Start {
			before = &r.history.frames[i].seats
			break
		}
	}
	var change SeatChanges
	if r.prepared.Recent.Start == q.Recent.Start && r.prepared.Recent.End == second {
		change = r.prepared.Recent.Self
	}
	role := r.opening.verifiedRole()
	q.personal(&end.seats, before, change, role)
	q.Decision.resourceWindow(s, role)
}

func (q *QuickFacts) personal(live, before *roster, change SeatChanges, role string) {
	var parts []string
	d := &q.Decision
	d.Personal, d.Priority = "", ""
	coreID := 0
	for _, s := range live {
		if s.self {
			coreID = s.champion
		}
	}
	if coreID <= 0 {
		return
	}
	ownCore := slices.Contains(ConfirmedCoreIDs(q.Focus[0]), coreID)
	if ownCore {
		parts = append(parts, "本局核心")
	}
	slipping := false
	if gap, ok := laneLevelGap(live, role); ok {
		parts = append(parts, fmt.Sprintf("同位置等级差 %+d", gap))
		if before != nil {
			prior, valid := laneLevelGap(before, role)
			if valid && prior > 0 && gap < prior {
				slipping = true
				parts = append(parts, fmt.Sprintf("等级优势收窄（此前 +%d）", prior))
			}
		}
	}
	item := newFinishedItem(change)
	if item != "" {
		parts = append(parts, "近两分钟成装："+item)
	}
	if q.Build.ItemID > 0 && q.Build.GoldKnown {
		if q.Build.Gap == 0 {
			parts = append(parts, q.Build.Name+"金币已够")
		} else {
			parts = append(parts, fmt.Sprintf("%s还差 %d 金", q.Build.Name, q.Build.Gap))
		}
	}
	risk := q.Feedback == "deaths" || strings.HasPrefix(q.Feedback, "repeat:")
	if risk {
		d.Priority = "threat"
		if ownCore {
			d.Headline = "你是核心，优先保命"
		} else if role == "adc" {
			d.Headline = "持续受压，拉开输出距离"
		} else {
			d.Headline = "近期阵亡风险高，留好退路"
		}
	} else if q.Growth == "" {
		switch {
		case q.Feedback == "steady":
			d.Headline = "参战稳定，阵亡减少"
		case slipping && (role == "top" || role == "adc"):
			d.Headline = "等级优势收窄，留意兵线"
		case item != "" && (role == "mid" || role == "adc"):
			d.Headline = "近期成装，关注输出窗口"
		case ownCore && role == "adc":
			d.Headline = "你是核心，优先保证存活"
		}
	}
	if !risk && (role == "adc" || role == "top" || role == "mid") && q.Build.ItemID > 0 && q.Build.GoldKnown && q.Build.Gap <= 300 {
		d.Priority = "item"
	}
	d.Personal = strings.Join(parts, " · ")
}
