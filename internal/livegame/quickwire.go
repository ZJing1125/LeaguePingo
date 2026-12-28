package livegame

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// NativeQuick is a bounded, anonymous projection. Later messages contain
// only a subset of the original keys, never replacement values.
type NativeQuick struct {
	Generation    uint64            `json:"generation"`
	LiveSeq       uint64            `json:"liveSeq"`
	Press         uint64            `json:"press"`
	Expires       int64             `json:"expires"`
	BuildUntil    int64             `json:"buildUntil"`
	AltBasis      string            `json:"altBasis,omitempty"`
	Start         int               `json:"start"`
	End           int               `json:"end"`
	PushStart     *int              `json:"pushStart,omitempty"`
	PushEnd       int               `json:"pushEnd,omitempty"`
	ExposureStart *int              `json:"exposureStart,omitempty"`
	ExposureEnd   int               `json:"exposureEnd,omitempty"`
	Rows          map[string]string `json:"rows"`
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
	if (len(parseLiveCoreIDs(rows["allies"])) > 0 || len(parseLiveCoreIDs(rows["opponents"])) > 0) && h.Facts.PushEnd > h.Facts.PushStart {
		p.PushStart, p.PushEnd = new(h.Facts.PushStart), h.Facts.PushEnd
	}
	if h.Facts.Spikes != "" {
		rows["spikes"] = h.Facts.Spikes
	}
	if h.Facts.Impact != "" {
		rows["impact"] = h.Facts.Impact
	}
	if h.Facts.Situation != "" {
		rows["situation"] = h.Facts.Situation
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
	if q := h.Facts.Build; q.ItemID != 0 {
		p.BuildUntil = q.ExpiresAt.UnixMilli()
		key := "build"
		if q.Reference {
			key = "reference"
		}
		rows[key] = fmt.Sprintf("%s · 已抵扣 %d · 合成需 %d", q.Name, q.OwnedCredit, q.Remaining)
		if q.GoldKnown {
			rows["gold"] = fmt.Sprintf("持有 %d · 还差 %d", q.Gold, q.Gap)
			if q.Gap == 0 {
				rows["gold"] = fmt.Sprintf("持有 %d · 金币足够", q.Gold)
			}
		}
		if altStillBacked(h) {
			rows["alt"] = formatQuickAlt(q)
			if q.AltReason == "completeNow" || q.AltReason == "coreSpike" {
				p.AltBasis = q.AltReason
			}
			if q.GoldKnown {
				rows["gold"] = fmt.Sprintf("持有 %d · 原路线%s · 备选%s", q.Gold, gapText(q.Gap), gapText(q.AltRemaining-q.Gold))
			}
		}
	}
	if len(rows) == 0 {
		return nil
	}
	return p
}

func altStillBacked(h HeldQuick) bool {
	q := h.Facts.Build
	if q.AltItemID == 0 {
		return false
	}
	if q.AltReason == "completeNow" {
		// A held frame drops stale numbers. withdraw still checks affordability
		// against the latest observation before retaining this row.
		return q.canFinishFirst() || (!q.GoldKnown && q.AltRemaining < q.Remaining)
	}
	if q.AltReason == "coreSpike" {
		return slices.Contains(parseLiveCoreIDs(h.Facts.Focus[1]), q.AltThreatChampion)
	}
	if q.AltReason == "coreDeaths" {
		return h.Facts.Feedback == "deaths" && slices.Contains(parseLiveCoreIDs(h.Facts.Focus[1]), q.AltThreatChampion)
	}
	return parseRepeatThreat(h.Facts.Feedback) == q.AltThreatChampion
}

func formatQuickAlt(q QuickBuild) string {
	if q.AltReason == "completeNow" {
		return fmt.Sprintf("可先成装 · %s · 复用散件，合成需 %d 金", q.AltName, q.AltRemaining)
	}
	prefix := "保命备选"
	switch q.AltDamageType {
	case "physical":
		prefix = "防物理"
	case "magic":
		prefix = "防魔法"
	case "mixed":
		prefix = "防混合"
	}
	if q.AltReason == "coreDeaths" {
		prefix += "·敌核"
	} else if q.AltReason == "coreSpike" {
		prefix += "·敌核新成装"
	}
	tradeoff := "换生存延后原装"
	if q.AltLostCredit > 0 {
		tradeoff = fmt.Sprintf("闲置散件 %d", q.AltLostCredit)
	} else if q.AltRole == "mid" || q.AltRole == "adc" {
		if q.AltPhase == "late" {
			tradeoff = "后期保活延后原装"
		} else {
			tradeoff = "保输出延后原装"
		}
	} else if q.AltRole == "top" || q.AltRole == "jungle" || q.AltRole == "support" {
		tradeoff = "补抗性延后原装"
	}
	// The held frame can only lose rows. Keep balance-dependent claims in gold.
	costText := "合成同价"
	if q.AltDeltaGold < 0 {
		costText = fmt.Sprintf("合成少花 %d", -q.AltDeltaGold)
	} else if q.AltDeltaGold > 0 {
		costText = fmt.Sprintf("合成多花 %d", q.AltDeltaGold)
	}
	return fmt.Sprintf("%s · 可转 %s · %s · 复用省 %d · %s", prefix, q.AltName, tradeoff, q.AltOwnedCredit, costText)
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
	if !valid || !now.Before(r.hold.frame.ExpiresAt) {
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
	keys := []string{}
	if p := r.hold.frame.packet(r.press); p != nil {
		for k := range p.Rows {
			keys = append(keys, k)
		}
	}
	r.emit("hold.trim", struct {
		Press        uint64   `json:"press"`
		Keys         []string `json:"keys"`
		DropPush     bool     `json:"dropPush,omitempty"`
		DropExposure bool     `json:"dropExposure,omitempty"`
	}{r.press, keys, before.Facts.PushEnd > 0 && r.hold.frame.Facts.PushEnd == 0, before.Facts.ExposureEnd > 0 && r.hold.frame.Facts.ExposureEnd == 0})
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
