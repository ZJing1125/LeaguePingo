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

const minAlternativeRouteGames = 30

func sameRoutes(a, b []buildRoute) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].games != b[i].games || !slices.Equal(a[i].ids, b[i].ids) {
			return false
		}
	}
	return true
}

func routeSeen(routes []buildRoute, ids []int) bool {
	for _, r := range routes {
		if slices.Equal(r.ids, ids) {
			return true
		}
	}
	return false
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
	changed := next.version != r.baseline.version || next.reference != r.baseline.reference ||
		!next.expires.Equal(r.baseline.expires) || !sameRoutes(next.routes, r.baseline.routes)
	r.baseline = next
	if !changed {
		return
	}
	if r.quick.Build.ItemID != 0 || r.hold.frame.Facts.Build.ItemID != 0 {
		r.quick.Build = QuickBuild{}
		before := r.hold.frame
		r.hold.frame.Facts.Build = QuickBuild{}
		r.trimNative(before)
	}
	// A guide change is not a new game sample. Revoke both live surfaces
	// immediately, preserving the original capture and focus expiry times.
	if r.latest.Builds.Status == "ready" {
		r.latest.Builds = BuildAdvice{Status: "baseline-unavailable", Suggestions: []BuildItem{}}
		r.seq++
		r.latest.Seq = r.seq
		r.last = ""
		r.emit("live.snapshot", r.latest)
	}
	r.frameRevision++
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
		primary := section.Options[0]
		if len(primary.IDs) == 0 || len(primary.IDs) > 6 {
			return baseline{}
		}
		routes := []buildRoute{{ids: append([]int{}, primary.IDs...), games: primary.Games}}
		// Multi-route comparison requires a verified mainstream primary sample;
		// sampleless primary routes stay single-route only.
		if primary.Games >= minAlternativeRouteGames {
			for _, opt := range section.Options[1:] {
				if len(opt.IDs) == 0 || len(opt.IDs) > 6 || opt.Games < minAlternativeRouteGames || opt.Games*10 < primary.Games {
					continue
				}
				if routeSeen(routes, opt.IDs) {
					continue
				}
				routes = append(routes, buildRoute{ids: append([]int{}, opt.IDs...), games: opt.Games})
			}
		}
		return baseline{
			champion:  champion,
			patch:     gamePatch,
			version:   g.Version,
			ids:       routes[0].ids,
			routes:    routes,
			reference: s.Reference,
			expires:   g.FetchedAt.Add(6 * time.Hour),
		}
	}
	return baseline{}
}
