package livegame

import (
	"strings"
	"time"

	"leaguepingo/internal/core"
)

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
	quick, expires, ok := r.quickLocked(current, now)
	if !r.hold.down {
		r.hold.down = true
		if ok {
			r.hold.frame = r.captureQuick(quick, expires)
		}
	}
	if !ok {
		r.hold.frame = HeldQuick{}
	}
	r.hold.withdraw(now, quick)
	return r.hold.frame, !r.hold.frame.ExpiresAt.IsZero()
}

// Called for every observation, including corrections between two reads.
// A rolling interval with a later end does not rewrite the historic interval
// captured on press. Only the latest game second can be corrected in place.
func (h *quickHold) withdraw(now time.Time, next QuickFacts) {
	if !h.down || h.frame.ExpiresAt.IsZero() {
		return
	}
	q := &h.frame.Facts
	if !now.Before(h.frame.ExpiresAt) || next.Recent.End < q.Recent.End {
		h.frame = HeldQuick{}
		return
	}
	if next.Impact != q.Impact {
		q.Impact = ""
	}
	if next.Situation != q.Situation {
		q.Situation = ""
	}
	for i, v := range q.Focus {
		if v != next.Focus[i] {
			q.Focus[i] = ""
		}
	}
	if q.Focus[1] == "" || q.Spikes != next.Spikes {
		q.Spikes = ""
	}
	if !strings.HasPrefix(q.Focus[0], "push:") && !strings.HasPrefix(q.Focus[1], "push:") {
		q.PushStart, q.PushEnd = 0, 0
	} else if q.PushStart != next.PushStart || q.PushEnd != next.PushEnd {
		q.PushStart, q.PushEnd = 0, 0
	}
	if (strings.HasPrefix(q.Feedback, "repeat:") || roleFeedback(q.Feedback)) && next.Feedback != q.Feedback {
		q.Feedback = ""
		q.ExposureStart, q.ExposureEnd = 0, 0
	}
	if strings.HasPrefix(q.Feedback, "repeat:") && (q.ExposureStart != next.ExposureStart || q.ExposureEnd != next.ExposureEnd) {
		q.ExposureStart, q.ExposureEnd = 0, 0
	}
	if next.Recent.End == q.Recent.End {
		if next.Feedback != q.Feedback {
			q.Feedback = ""
		}
		q.Recent.withdraw(next.Recent)
		if q.KillGap != next.KillGap {
			q.KillGap = ""
			q.Recent.TeamKills = TeamPair{}
		}
		if q.LevelGap != next.LevelGap {
			q.LevelGap = ""
			q.Recent.LevelsGained = TeamPair{}
		}
		if !q.Recent.Self.Known {
			q.Feedback = ""
		}
		if q.HasPrevious {
			if !next.HasPrevious {
				q.HasPrevious = false
				q.Previous = QuickWindow{}
			} else {
				q.Previous.withdraw(next.Previous)
			}
		}
		if !q.HasPrevious || !next.SelfChangeKnown || q.SelfChange != next.SelfChange ||
			!q.Previous.Self.Known || !q.Recent.Self.Known {
			q.SelfChangeKnown = false
			q.SelfChange = RateChange{}
		}
	}
	if q.Build.ItemID != 0 {
		if !now.Before(q.Build.ExpiresAt) || !q.Build.sameQuote(next.Build) {
			q.Build = QuickBuild{}
		} else {
			// The original gold row includes both gaps when an alternative is shown.
			dropAlt := q.Build.AltItemID != 0 && (!altStillBacked(h.frame) || !q.Build.sameAlt(next.Build) ||
				q.Build.AltReason == "completeNow" && !next.Build.canFinishFirst())
			if dropAlt || !next.Build.GoldKnown || q.Build.Gold != next.Build.Gold {
				q.Build.GoldKnown = false
				q.Build.Gold, q.Build.Gap = 0, 0
			}
			if dropAlt {
				q.Build.clearAlt()
			}
		}
	}
}

func (q QuickBuild) canFinishFirst() bool {
	return q.GoldKnown && q.AltRemaining <= q.Gold && q.Gold < q.Remaining
}

func (q QuickBuild) sameQuote(other QuickBuild) bool {
	return q.ItemID == other.ItemID && q.Name == other.Name && q.Reference == other.Reference &&
		q.Remaining == other.Remaining && q.OwnedCredit == other.OwnedCredit
}

func (q QuickBuild) sameAlt(other QuickBuild) bool {
	return q.AltItemID == other.AltItemID && q.AltName == other.AltName &&
		q.AltRemaining == other.AltRemaining && q.AltOwnedCredit == other.AltOwnedCredit &&
		q.AltDeltaGold == other.AltDeltaGold && q.AltThreatChampion == other.AltThreatChampion &&
		q.AltDamageType == other.AltDamageType && q.AltRole == other.AltRole &&
		q.AltLostCredit == other.AltLostCredit && q.AltReason == other.AltReason && q.AltPhase == other.AltPhase
}

func (w *QuickWindow) withdraw(next QuickWindow) {
	if w.Start != next.Start || w.End != next.End {
		*w = QuickWindow{}
		return
	}
	if w.TeamKills != next.TeamKills {
		w.TeamKills = TeamPair{}
	}
	if w.LevelsGained != next.LevelsGained {
		w.LevelsGained = TeamPair{}
	}
	a, b := &w.Self, next.Self
	if !b.Known || a.Takedowns != b.Takedowns || a.Deaths != b.Deaths {
		*a = QuickActivity{}
	} else if !b.ParticipationKnown || a.Participation != b.Participation {
		a.ParticipationKnown = false
		a.Participation = 0
	}
}

// Freeze the exact source version. A later withdrawal may trim rows but
// cannot make a held packet appear to originate from a newer snapshot.
func (r *Runner) captureQuick(q QuickFacts, expires time.Time) HeldQuick {
	return HeldQuick{Generation: r.generation, LiveSeq: r.latest.Seq, Facts: q, ExpiresAt: expires}
}
