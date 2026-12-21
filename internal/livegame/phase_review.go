package livegame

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
