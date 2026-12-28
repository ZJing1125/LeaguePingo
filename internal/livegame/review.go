package livegame

import (
	"cmp"
	"slices"

	"leaguepingo/internal/core"
)

type reviewEpisode struct {
	champion, firstFight int
	allied               bool
}

type reviewProof struct {
	wins     []coreEvidence
	surprise bool
}

type liveReviewMemory struct {
	store      *core.LiveReviewStore
	connection uint64
	game       int64
	episodes   map[reviewEpisode]reviewProof
}

// Remember verified episodes, not strings formatted for a particular UI.
// A natural exit preserves the episode. A corrected event can still revoke it.
func (r *Runner) recordReviewFocusLocked(live *roster, team optionalTeam, pair *openingPair) {
	if r.connection == 0 || r.game <= 0 {
		return
	}
	m := &r.reviewMem
	if m.connection != r.connection || m.game != r.game {
		*m = liveReviewMemory{store: &r.reviewStore, connection: r.connection, game: r.game, episodes: make(map[reviewEpisode]reviewProof)}
	}
	changed := false
	for i, v := range live {
		wins := r.contributions.ledger.wins[i]
		if len(wins) < 2 || r.contributions.rotation.visible&(1<<i) == 0 {
			continue
		}
		key := reviewEpisode{v.champion, wins[0].fight, v.team == team}
		entry, known := m.episodes[key]
		oldSurprise := entry.surprise
		// A second verified route can arrive without another fight.
		if !slices.EqualFunc(entry.wins, wins, func(a, b coreEvidence) bool {
			return a.fight == b.fight && a.target == b.target && a.fallback == b.fallback
		}) {
			entry.wins = slices.Clone(wins)
		}
		entry.surprise = key.allied && pair != nil && pair.allies.isSurprise(v.champion)
		m.episodes[key] = entry
		if !known || oldSurprise != entry.surprise {
			changed = true
		}
	}
	if changed {
		m.publish()
	}
}

func (h *handoff) isSurprise(id int) bool {
	if h == nil || !h.hasOpening {
		return false
	}
	s := h.seats[id]
	return s.history && !s.seeded
}

func (m *liveReviewMemory) revalidate(index evidenceIndex) {
	if len(m.episodes) == 0 || index.fights == nil {
		return
	}

	changed := false
	for k, v := range m.episodes {
		kept := v.wins[:0]
		for _, e := range v.wins {
			if updated, ok := index.reconcile(e); ok {
				kept = append(kept, updated)
			}
		}
		if len(kept) == len(v.wins) {
			continue
		}
		changed = true
		delete(m.episodes, k)
		if len(kept) >= 2 {
			v.wins = kept
			k.firstFight = kept[0].fight
			m.episodes[k] = v
		}
	}
	if changed {
		m.publish()
	}
}

func sortedIDs(m map[int]bool) []int {
	if len(m) == 0 {
		return nil
	}
	out := make([]int, 0, len(m))
	for id := range m {
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}

func (r *Runner) ReviewStore() *core.LiveReviewStore { return &r.reviewStore }

func (r *Runner) resetReviewLocked() {
	r.reviewMem = liveReviewMemory{}
	r.reviewStore.Publish(0, 0, nil)
}

// A later withdrawal also applies to a previously retired core. It can
// invalidate an opening comparison without undoing verified live wins.
func (m *liveReviewMemory) retractSurprises(h *handoff) {
	changed := false
	for key, v := range m.episodes {
		if v.surprise && !h.isSurprise(key.champion) {
			v.surprise = false
			m.episodes[key] = v
			changed = true
		}
	}
	if changed {
		m.publish()
	}
}

func (m *liveReviewMemory) publish() {
	ally, enemy, surprise := map[int]bool{}, map[int]bool{}, map[int]bool{}
	for k, v := range m.episodes {
		if k.allied {
			ally[k.champion] = true
			if v.surprise {
				surprise[k.champion] = true
			}
		} else {
			enemy[k.champion] = true
		}
	}
	out := &core.LiveReviewSummary{AllyPushChampions: sortedIDs(ally), EnemyPushChampions: sortedIDs(enemy), AllySurpriseChampions: sortedIDs(surprise)}
	if len(out.AllyPushChampions) == 0 && len(out.EnemyPushChampions) == 0 && len(out.AllySurpriseChampions) == 0 {
		out = nil
	}
	m.store.Publish(m.connection, m.game, out)
}

// PhasePolicy is an explicit offline calibration input. No timing or
// contrast weights are shipped as live defaults.
type PhasePolicy struct {
	Patch                string
	Queue, Version       int
	MidAt, LateAt        int
	Weights              [3]Dimensions[int]
	Scale                RiftScale
	Window, Confirmation int
}

type PhaseReview struct {
	Phase             int // 1..3, or 0 for unsupported observations
	Comparison        RiftComparison
	Axes              Dimensions[AxisEvidence]
	ConfirmedReversal int
}

// PhaseReviewer belongs to one ordered match replay. A new policy, roster
// segment or patch cannot inherit a streak from the preceding one.
type PhaseReviewer struct {
	policy PhasePolicy
	watch  reversalWatch
	last   PhaseReview
}

func (p PhasePolicy) phase(second int) int {
	if second >= p.LateAt {
		return 3
	}
	if second >= p.MidAt {
		return 2
	}
	return 1
}

func (p PhasePolicy) valid() bool {
	if p.Version <= 0 || p.Patch == "" || patch(p.Patch) != p.Patch || p.Queue != 420 && p.Queue != 440 ||
		p.MidAt <= 0 || p.LateAt <= p.MidAt || p.Window <= 0 || p.Confirmation <= 0 {
		return false
	}
	for _, weights := range p.Weights {
		sum := 0
		for _, v := range weights.axes() {
			if v <= 0 || v > 100 {
				return false
			}
			sum += v
		}
		if sum != 100 {
			return false
		}
	}
	return p.Scale.Slight > 0 && p.Scale.Strong > p.Scale.Slight && p.Scale.Strong <= 200
}

// Review uses separately attributed contrasts, never raw kill counts as
// a whole axis. Scope and window bounds come from the recorded summary.
func (r *PhaseReviewer) Review(policy PhasePolicy, gamePatch string, queue int, segment, revision uint64, s *Summary, prior, current Dimensions[Contrast]) PhaseReview {
	if segment != 0 && segment < r.watch.generation {
		if policy != r.policy || patch(gamePatch) != policy.Patch || queue != policy.Queue || s == nil || s.Mode != "rift" {
			return PhaseReview{}
		}
		return r.last
	}
	if s == nil || segment == 0 || revision == 0 || !policy.valid() || patch(gamePatch) != policy.Patch || queue != policy.Queue || s.Mode != "rift" ||
		s.Recent.Start < 0 || s.Recent.End-s.Recent.Start != policy.Window || s.Recent.Samples < 2 {
		*r = PhaseReviewer{}
		return PhaseReview{}
	}
	if segment == r.watch.generation && policy.Version < r.policy.Version {
		return r.last
	}
	if r.policy != policy {
		*r = PhaseReviewer{policy: policy, watch: reversalWatch{scale: policy.Scale, duration: policy.Window, required: policy.Confirmation}}
	}
	if segment == r.watch.generation && (s.Recent.End < r.watch.last || s.Recent.End == r.watch.last && revision <= r.watch.revision) {
		return r.last
	}
	window := func(w WindowSummary, e Dimensions[Contrast]) SituationWindow {
		return SituationWindow{Mode: s.Mode, Generation: segment, Start: w.Start, End: w.End, Evidence: e, Weights: policy.Weights[policy.phase(w.End)-1]}
	}
	now := window(s.Recent, current)
	var before SituationWindow
	if s.HasPrevious && s.Previous.Samples >= 2 && s.Previous.End-s.Previous.Start == policy.Window && s.Previous.End == s.Recent.Start {
		before = window(s.Previous, prior)
	}
	comparison, axes := policy.Scale.Explain(before, now)
	r.last = PhaseReview{Phase: policy.phase(now.End), Comparison: comparison, Axes: axes, ConfirmedReversal: r.watch.observe(before, now, revision)}
	return r.last
}

// reversalWatch consumes adjacent, rolling replay windows once per game
// second. It reports a retractable state, never an instruction to notify.
// Start a new watch when the scoring policy or window duration changes.
type reversalWatch struct {
	scale                RiftScale
	duration, required   int
	generation, revision uint64
	last, since, leader  int
}

func (w *reversalWatch) confirmed() int {
	if w.leader == 0 || w.last-w.since < w.required {
		return 0
	}
	return w.leader
}

// Revisions order corrections within a game second, not independent evidence.
// A missing second or a contradicted comparison breaks the entire streak.
func (w *reversalWatch) observe(before, now SituationWindow, revision uint64) int {
	if w.required <= 0 || w.duration <= 0 || now.Generation == 0 {
		w.leader = 0
		return 0
	}
	if now.Generation < w.generation {
		return w.confirmed()
	}
	if now.Generation != w.generation {
		w.generation, w.last, w.leader = now.Generation, -1, 0
	}
	if now.End < w.last || now.End == w.last && revision <= w.revision {
		return w.confirmed()
	}
	if now.End-w.last > 1 {
		w.leader = 0
	}
	w.last, w.revision = now.End, revision
	c := w.scale.Compare(before, now)
	if !c.ReversalCandidate || now.End-now.Start != w.duration || before.End-before.Start != w.duration {
		w.leader = 0
		return 0
	}
	if leader := cmp.Compare(c.Current.Band, 0); leader != w.leader {
		w.leader, w.since = leader, now.End
	}
	return w.confirmed()
}
