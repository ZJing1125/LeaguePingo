package livegame

import (
	"fmt"
	"time"
)

// NativeQuick is a bounded, anonymous projection. Later messages contain
// only a subset of the original keys, never replacement values.
type NativeQuick struct {
	Press      uint64            `json:"press"`
	Expires    int64             `json:"expires"`
	BuildUntil int64             `json:"buildUntil"`
	Start      int               `json:"start"`
	End        int               `json:"end"`
	Rows       map[string]string `json:"rows"`
}

func (h HeldQuick) packet(id uint64) *NativeQuick {
	if h.ExpiresAt.IsZero() {
		return nil
	}
	w := h.Facts.Recent
	rows := make(map[string]string, 6)
	p := &NativeQuick{Press: id, Expires: h.ExpiresAt.UnixMilli(), Start: w.Start, End: w.End, Rows: rows}
	for i, key := range []string{"allies", "opponents"} {
		if v := h.Facts.Focus[i]; v != "" {
			rows[key] = v
		}
	}
	if h.Facts.Feedback != "" {
		rows["feedback"] = h.Facts.Feedback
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
		if q.AltItemID != 0 && parseRepeatThreat(h.Facts.Feedback) == q.AltThreatChampion {
			rows["alt"] = formatQuickAlt(q)
		}
	}
	if len(rows) == 0 {
		return nil
	}
	return p
}

func formatQuickAlt(q QuickBuild) string {
	prefix := "保命备选"
	switch q.AltDamageType {
	case "physical":
		prefix = "防物理"
	case "magic":
		prefix = "防魔法"
	case "mixed":
		prefix = "防混合"
	}
	if q.AltThreatCore && prefix != "保命备选" {
		prefix += "核心"
	}
	costText := formatQuickAltCost(q)
	return fmt.Sprintf("%s · 可转 %s · 复用省 %d · %s", prefix, q.AltName, q.AltOwnedCredit, costText)
}

func formatQuickAltCost(q QuickBuild) string {
	if !q.GoldKnown {
		if q.AltDeltaGold < 0 {
			return fmt.Sprintf("合成少花 %d", -q.AltDeltaGold)
		}
		if q.AltDeltaGold > 0 {
			return fmt.Sprintf("合成多花 %d", q.AltDeltaGold)
		}
		return "合成同价"
	}
	altGap := max(0, q.AltRemaining-q.Gold)
	if q.Gap == 0 && altGap == 0 {
		if q.AltDeltaGold < 0 {
			return fmt.Sprintf("均够买(少花 %d)", -q.AltDeltaGold)
		}
		if q.AltDeltaGold > 0 {
			return fmt.Sprintf("均够买(多花 %d)", q.AltDeltaGold)
		}
		return "均够买(同价)"
	}
	if q.Gap > 0 && altGap == 0 {
		return fmt.Sprintf("现可直购(主路线差 %d)", q.Gap)
	}
	if q.Gap == 0 && altGap > 0 {
		return fmt.Sprintf("主路线够买(转装差 %d)", altGap)
	}
	if altGap < q.Gap {
		return fmt.Sprintf("少差 %d", q.Gap-altGap)
	}
	if altGap > q.Gap {
		return fmt.Sprintf("多差 %d", altGap-q.Gap)
	}
	return "缺口相同"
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
	if !r.hold.down {
		r.press++
		now := time.Now()
		r.hold.down = true
		if !r.closed && r.parent.Err() == nil && r.connection == connection && game > 0 && r.game == game {
			if q, expires, ok := r.preparedQuickLocked(now); ok {
				r.hold.frame = HeldQuick{Facts: q, ExpiresAt: expires}
			}
		}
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
		Press uint64   `json:"press"`
		Keys  []string `json:"keys"`
	}{r.press, keys})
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
