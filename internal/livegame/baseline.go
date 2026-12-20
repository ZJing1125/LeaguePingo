package livegame

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"leaguepingo/internal/core"
	"leaguepingo/internal/guides"
)

func owner(s core.Snapshot) string {
	return fmt.Sprintf("%d:%s:%d", s.ConnectionID, s.SelfKey, s.GameID)
}

func selfChampion(s core.Snapshot) string {
	if s.SelfKey == "" {
		return ""
	}
	for _, p := range s.Participants {
		if p.Key == s.SelfKey && p.ChampionState != "intent" {
			return bundledItems.Champions[p.ChampionID]
		}
	}
	return ""
}

// SetGuide consumes the existing guide publication; it never fetches, selects a
// guide, or accepts a renderer-provided URL. Old scopes/revisions are ignored.
func (r *Runner) SetGuide(state guides.State) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed || r.cancel == nil || state.Scope != r.owner || state.Revision < r.guideRevision {
		return
	}
	r.guideRevision = state.Revision
	next := baselineFrom(state, r.queue, r.gamePatch, r.champion)
	if r.quick.Build.ItemID != 0 && (next.version != r.baseline.version || next.reference != r.baseline.reference ||
		!next.expires.Equal(r.baseline.expires) || !slices.Equal(next.ids, r.baseline.ids)) {
		r.quick.Build = QuickBuild{}
		before := r.hold.frame
		r.hold.frame.Facts.Build = QuickBuild{}
		r.trimNative(before)
		r.frameRevision++
	}
	r.baseline = next
}

func baselineFrom(s guides.State, queue int, gamePatch, champion string) baseline {
	g := s.Base
	spec, supported := core.ScoutModeFor(queue)
	if !supported || s.Status == "disabled" || s.Stale || s.VersionMismatch || g == nil || champion == "" || !strings.EqualFold(bundledItems.Champions[s.Query.Champion], champion) {
		return baseline{}
	}
	if g.Ledger != nil && g.Ledger.BlocksLiveBaseline() {
		return baseline{}
	}
	if s.Query.Mode != spec.Guide || s.Query.Patch != gamePatch || g.Query.Patch != gamePatch || patch(g.Version) != gamePatch || gamePatch == "" {
		return baseline{}
	}
	if g.Query.Champion != s.Query.Champion || g.Query.Mode != s.Query.Mode || g.Query.Position != s.Query.Position || g.Query.Opponent != 0 {
		return baseline{}
	}
	if time.Since(g.FetchedAt) < 0 || time.Since(g.FetchedAt) >= 6*time.Hour {
		return baseline{}
	}
	if g.BuildsStatus != nil && (g.BuildsStatus.State != "ready" || patch(g.BuildsStatus.Version) != gamePatch) {
		return baseline{}
	}
	for _, section := range g.Builds {
		if section.Label != "核心装备" || len(section.Options) == 0 {
			continue
		}
		ids := section.Options[0].IDs
		if len(ids) == 0 || len(ids) > 6 {
			return baseline{}
		}
		return baseline{champion: champion, patch: gamePatch, version: g.Version, ids: append([]int{}, ids...), reference: s.Reference, expires: g.FetchedAt.Add(6 * time.Hour)}
	}
	return baseline{}
}
