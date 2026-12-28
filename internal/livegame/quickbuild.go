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
	AltDamageType                  string
	AltRole                        string
	AltPhase                       string
	AltReason                      string
	AltLostCredit                  int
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

// parseLiveCoreIDs extracts only live-verified core champion IDs from a push:
// focus row, explicitly skipping unverified opening expected ("e") tokens.
func parseLiveCoreIDs(focus string) []int {
	if !strings.HasPrefix(focus, "push:") {
		return nil
	}
	var out []int
	for _, token := range strings.Split(strings.TrimPrefix(focus, "push:"), ",") {
		if strings.Contains(token, "e") {
			continue
		}
		id, err := strconv.Atoi(strings.TrimRight(token, "sb"))
		if err == nil && id > 0 {
			out = append(out, id)
		}
	}
	return out
}

func combinedThreatDamageProfile(r *roster, champs []int) string {
	var hasPhys, hasMagic bool
	for _, c := range champs {
		switch threatDamageProfile(r, c) {
		case "physical":
			hasPhys = true
		case "magic":
			hasMagic = true
		case "mixed":
			return "mixed"
		}
	}
	switch {
	case hasPhys && hasMagic:
		return "mixed"
	case hasPhys:
		return "physical"
	case hasMagic:
		return "magic"
	default:
		return "unknown"
	}
}

func threatDamageProfile(r *roster, threatChamp int) string {
	if r == nil || threatChamp <= 0 {
		return "unknown"
	}
	var selfTeam optionalTeam
	for _, s := range r {
		if s.self {
			selfTeam = s.team
			break
		}
	}
	for _, s := range r {
		if s.team != selfTeam && s.champion == threatChamp {
			if profile := bundledItems.inferDamageProfile(s.gear, s.gearKnown); profile != "unknown" {
				return profile
			}
			return championDamage(s.champion)
		}
	}
	return "unknown"
}

// A starting tendency only. The opponent's observed build takes priority.
func championDamage(id int) string {
	switch id {
	case 2, 5, 6, 11, 14, 15, 18, 21, 22, 23, 29, 39, 41, 42, 48, 51, 56, 58, 59, 62, 64, 67,
		72, 75, 78, 80, 81, 83, 86, 91, 92, 104, 107, 114, 119, 120, 121, 122, 126, 133, 141,
		150, 157, 164, 166, 200, 202, 203, 221, 222, 233, 234, 235, 236, 238, 240, 246, 254,
		266, 360, 420, 421, 429, 498, 523, 555, 799, 804, 875, 895, 897, 901, 904, 950:
		return "physical"
	case 1, 3, 4, 7, 8, 9, 12, 13, 16, 17, 20, 25, 26, 27, 28, 30, 31, 32, 33, 34, 37, 38,
		40, 43, 45, 50, 53, 54, 55, 57, 60, 61, 63, 68, 69, 74, 76, 79, 82, 84, 85, 89, 90,
		99, 101, 103, 105, 111, 112, 113, 115, 117, 127, 131, 134, 136, 142, 143, 147, 154,
		161, 163, 201, 223, 245, 267, 268, 350, 412, 427, 432, 497, 517, 518, 526, 711, 800,
		876, 887, 888, 893, 902, 910:
		return "magic"
	case 10, 19, 24, 35, 36, 44, 77, 96, 98, 102, 106, 110, 145, 516, 777, 805:
		return "mixed"
	}
	return "unknown"
}

func altMatchScore(alt BuildAlternative, damageType string) (int, bool) {
	if alt.ID <= 0 || alt.Name == "" || !alt.Defensive || !alt.ReusesHeldComponent ||
		alt.OwnedCredit <= 0 || alt.Remaining < 0 || alt.TotalGold-alt.OwnedCredit != alt.Remaining {
		return 0, false
	}
	switch damageType {
	case "physical":
		if alt.Armor {
			return 100, true
		}
		if alt.HP && !alt.MR {
			return 30, true
		}
		return 0, false
	case "magic":
		if alt.MR {
			return 100, true
		}
		if alt.HP && !alt.Armor {
			return 30, true
		}
		return 0, false
	case "mixed":
		if alt.Armor && alt.MR {
			return 120, true
		}
		if alt.HP {
			return 70, true
		}
		return 50, true
	default:
		// Missing or unclassified gear cannot justify a situational pivot.
		return 0, false
	}
}

// At equal mitigation, a late carry or support can prefer a completed
// alternative now. Never trade away the verified damage match for price.
func selectSituationalAlt(alts []BuildAlternative, damageType string, nowMatters bool, gold int) (BuildAlternative, bool) {
	var best BuildAlternative
	bestScore := -1
	for _, alt := range alts {
		score, ok := altMatchScore(alt, damageType)
		if !ok {
			continue
		}
		if nowMatters && gold >= 0 && alt.Remaining <= gold {
			score++
		}
		better := bestScore < 0 || score > bestScore ||
			(score == bestScore && (alt.OwnedCredit > best.OwnedCredit ||
				(alt.OwnedCredit == best.OwnedCredit && (alt.DeltaGold < best.DeltaGold ||
					(alt.DeltaGold == best.DeltaGold && alt.Games > best.Games)))))
		if better {
			best, bestScore = alt, score
		}
	}
	return best, bestScore >= 0
}

// Called under the runner lock with the guide used by advise. Do not reuse
// a published quote after a guide change, even for the same item.
func (r *Runner) prepareBuild(raw Raw, s Snapshot, now time.Time) QuickBuild {
	a := s.Builds
	if s.Mode != "rift" || s.Status != "active" || a.Status != "ready" || len(a.Suggestions) != 1 ||
		!now.Before(r.baseline.expires) || a.GuideVersion != r.baseline.version ||
		!sameSeason(r.gamePatch, a.CatalogVersion) || patch(a.GuideVersion) != r.gamePatch {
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
	if !bundledItems.isDefensiveItem(item.ID) {
		var threatChamp int
		var dmgType, reason string
		if repeatChamp := parseRepeatThreat(r.quick.Feedback); repeatChamp > 0 {
			threatChamp, reason = repeatChamp, "repeat"
			dmgType = threatDamageProfile(raw.roster, repeatChamp)
		} else if r.quick.Feedback == "deaths" {
			if cores := parseLiveCoreIDs(r.quick.Focus[1]); len(cores) > 0 {
				threatChamp, reason = cores[0], "coreDeaths"
				dmgType = combinedThreatDamageProfile(raw.roster, cores)
			}
		}
		if reason == "" && (r.queue == 420 || r.queue == 440) {
			if cores, _ := r.recentCoreItems(); len(cores) != 0 {
				threatChamp, reason = cores[0], "coreSpike"
				dmgType = combinedThreatDamageProfile(raw.roster, cores)
			}
		}
		if reason != "" {
			role := r.opening.verifiedRole()
			late := r.situation.Phase == "late" && (role == "mid" || role == "adc" || role == "support")
			alt, ok := selectSituationalAlt(a.Alternatives, dmgType, late && q.GoldKnown, q.Gold)
			if ok {
				q.setAlternative(alt, reason)
				q.AltThreatChampion = threatChamp
				q.AltDamageType = dmgType
				q.AltRole = role
				q.AltPhase = r.situation.Phase
			}
		}
		if q.AltItemID == 0 && (r.queue == 420 || r.queue == 440) && (r.situation.Phase == "mid" || r.situation.Phase == "late") {
			q.compareCompletion(a.Alternatives)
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
	// A frozen quote may differ from the current balance.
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
