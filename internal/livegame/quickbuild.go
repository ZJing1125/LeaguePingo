package livegame

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"leaguepingo/internal/core"
)

// QuickBuild holds the entire baseline quote by value. Missing gold never
// means zero gold. A quote does not establish a threat or a reason to pivot.
type QuickBuild struct {
	ItemID, Remaining, OwnedCredit int
	Name                           string
	Reference                      bool
	GoldKnown                      bool
	Gold, Gap                      int
	ExpiresAt                      time.Time
	AltItemID                      int
	AltName                        string
	AltRemaining                   int
	AltOwnedCredit                 int
	AltDeltaGold                   int
	AltThreatChampion              int
}

func (q *QuickBuild) clearAlt() {
	q.AltItemID = 0
	q.AltName = ""
	q.AltRemaining = 0
	q.AltOwnedCredit = 0
	q.AltDeltaGold = 0
	q.AltThreatChampion = 0
}

func parseRepeatThreat(feedback string) int {
	if !strings.HasPrefix(feedback, "repeat:") {
		return 0
	}
	id, err := strconv.Atoi(strings.TrimPrefix(feedback, "repeat:"))
	if err != nil || id <= 0 {
		return 0
	}
	return id
}

// Called under the runner lock with the guide used by advise. Do not reuse
// a published quote after a guide change, even for the same item.
func (r *Runner) prepareBuild(s Snapshot, now time.Time) QuickBuild {
	a := s.Builds
	if s.Mode != "rift" || s.Status != "active" || a.Status != "ready" || len(a.Suggestions) != 1 ||
		!now.Before(r.baseline.expires) || a.GuideVersion != r.baseline.version ||
		r.gamePatch == "" || patch(a.CatalogVersion) != r.gamePatch || patch(a.GuideVersion) != r.gamePatch {
		return QuickBuild{}
	}
	item := a.Suggestions[0]
	if item.ID <= 0 || item.Name == "" || item.Reason != "guide-next-core" ||
		item.TotalGold <= 0 || item.Remaining < 0 || item.OwnedCredit < 0 || item.TotalGold-item.OwnedCredit != item.Remaining {
		return QuickBuild{}
	}
	q := QuickBuild{ItemID: item.ID, Name: item.Name, Reference: a.Reference,
		Remaining: item.Remaining, OwnedCredit: item.OwnedCredit, ExpiresAt: r.baseline.expires}
	if s.Gold != nil {
		q.GoldKnown, q.Gold = true, *s.Gold
		q.Gap = max(0, q.Remaining-q.Gold)
	}
	// Propose a situational defensive pivot only when fresh personal repeat
	// threat evidence exists, primary is non-defensive, and a mainstream
	// defensive alternative actually reuses a held component.
	if threatChamp := parseRepeatThreat(r.quick.Feedback); threatChamp > 0 && !bundledItems.isDefensiveItem(item.ID) {
		for _, alt := range a.Alternatives {
			if alt.ID <= 0 || alt.Name == "" || !alt.Defensive || !alt.ReusesHeldComponent ||
				alt.OwnedCredit <= 0 || alt.Remaining < 0 || alt.TotalGold-alt.OwnedCredit != alt.Remaining {
				continue
			}
			q.AltItemID = alt.ID
			q.AltName = alt.Name
			q.AltRemaining = alt.Remaining
			q.AltOwnedCredit = alt.OwnedCredit
			q.AltDeltaGold = alt.DeltaGold
			q.AltThreatChampion = threatChamp
			break
		}
	}
	return q
}

// Reserve the high bit for a baseline equipment fact. Only its numbers may
// refresh in place. Reference and non-reference quotes are distinct.
func (q QuickBuild) fact() uint64 {
	if q.ItemID <= 0 || q.ItemID > 1<<31-1 {
		return 0
	}
	key := uint64(1)<<63 | uint64(q.ItemID)
	if q.Reference {
		key |= uint64(1) << 62
	}
	return key
}

// Bind the batch to a single complete frame. Only an explicitly requested
// baseline quote can yield. Never infer coverage from an item ID alone.
func (p *PreparedFrame) slotBatch() slotBatch {
	return slotBatch{generation: p.generation, revision: p.frameRevision, mode: p.Live.Mode, expires: p.ExpiresAt}
}

// schedulePrepared returns both views together. A delayed caller cannot use a
// stale frame or its own assertion of coverage to authorize a swap.
func (r *Runner) schedulePrepared(current core.Snapshot, s *slotScheduler, b slotBatch, outgoing uint64) ([2]slotCandidate, QuickFacts, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	quick, expires, ok := r.quickLocked(current, now)
	if !ok || b.generation != r.generation || b.revision != r.frameRevision || b.mode != r.latest.Mode {
		return [2]slotCandidate{}, QuickFacts{}, false
	}
	b.window.quick = slotQuickEntry{}
	if expires.Before(b.expires) {
		b.expires = expires
	}
	q := quick.Build
	// Withdraw stale equipment facts even when pinned or frozen. Keep the
	// caller's input intact and avoid a copy when no correction is needed.
	copied := false
	for i, c := range b.candidates {
		if c.module != slotBuild || (c.fact == q.fact() && !c.expires.After(q.ExpiresAt)) {
			continue
		}
		if !copied {
			b.candidates = slices.Clone(b.candidates)
			copied = true
		}
		if c.fact != q.fact() {
			b.candidates[i] = slotCandidate{}
		} else {
			b.candidates[i].expires = q.ExpiresAt
		}
	}
	// While down, the latest backend quote alone cannot prove visibility.
	// A frozen view may have lost the gold gap or have a shorter lifetime.
	covered := true
	if r.hold.down {
		r.hold.withdraw(now, quick)
		held := r.hold.frame.Facts.Build
		covered = held == q
		quick = r.hold.frame.Facts
	}
	if covered && b.mode == "rift" && outgoing != 0 && outgoing == q.fact() && now.Before(q.ExpiresAt) {
		b.window.quick = slotQuickEntry{b.generation, b.revision, slotBuild, outgoing, q.ExpiresAt}
	}
	return s.update(now, b), quick, true
}
