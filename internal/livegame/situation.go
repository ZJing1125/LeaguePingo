package livegame

import (
	"cmp"
	"strings"
)

// SituationSummary is the live, anonymous projection of RiftScale.Explain.
// Keep the source patch distinct from the observed state.
// Strengths and Shortfalls are comma-separated axis keys so FocusSnapshot stays comparable.
type SituationSummary struct {
	Growth     string `json:"growth,omitempty"`
	Phase      string `json:"phase,omitempty"`
	PriorPatch string `json:"priorPatch,omitempty"`
	PatchPairs int    `json:"patchPairs,omitempty"`
	Meta       string `json:"meta,omitempty"`
	State      string `json:"state,omitempty"`
	Trend      string `json:"trend,omitempty"`
	Reversal   bool   `json:"reversal,omitempty"`
	Strengths  string `json:"strengths,omitempty"`
	Shortfalls string `json:"shortfalls,omitempty"`
}

var liveRiftScale = RiftScale{Slight: 30, Strong: 80}

func riftPhase(second int) (string, Dimensions[int]) {
	switch {
	case second < 840:
		return "early", Dimensions[int]{Development: 40, Combat: 30, Objectives: 30}
	case second < 1500:
		return "mid", Dimensions[int]{Development: 25, Combat: 35, Objectives: 40}
	default:
		return "late", Dimensions[int]{Development: 15, Combat: 35, Objectives: 50}
	}
}

func gapContrast(g GapFact, slight, strong int) Contrast {
	if !g.Known {
		return Contrast{}
	}
	switch {
	case g.End >= strong:
		return Contrast{Value: 2, Known: true}
	case g.End >= slight:
		return Contrast{Value: 1, Known: true}
	case g.End <= -strong:
		return Contrast{Value: -2, Known: true}
	case g.End <= -slight:
		return Contrast{Value: -1, Known: true}
	default:
		return Contrast{Value: 0, Known: true}
	}
}

func eventContrast(name, side string, mixed bool, major ...string) Contrast {
	if mixed {
		return Contrast{Conflict: true}
	}
	if name == "" {
		return Contrast{}
	}
	mag := 1
	for _, m := range major {
		if name == m {
			mag = 2
			break
		}
	}
	switch side {
	case "self", "allies":
		return Contrast{Value: mag, Known: true}
	case "enemy", "opponents":
		return Contrast{Value: -mag, Known: true}
	default:
		return Contrast{}
	}
}

func buildSituationWindow(generation uint64, start, end int, ev RankedEvidence) (SituationWindow, string) {
	phase, weights := riftPhase(end)
	observed := mapContrast(ev)
	return SituationWindow{
		Mode:       "rift",
		Generation: generation,
		Start:      start,
		End:        end,
		Weights:    weights,
		partialMap: observed.Known && (ev.balance.unattributed || !ev.balance.complete && (ev.Resource == "" || ev.Structure == "")),
		Evidence: Dimensions[Contrast]{
			Development: gapContrast(ev.Levels, 2, 4),
			Combat:      gapContrast(ev.Kills, 3, 6),
			Objectives:  observed,
		},
	}, phase
}

func summarizeSituation(prev, cur SituationWindow, phase string) SituationSummary {
	if !cur.validScope() {
		return SituationSummary{}
	}
	comp, axes := liveRiftScale.Explain(prev, cur)
	// The first confirmation of a second team's core adds context to
	// today's assessment. Compare changes on common axes so that a new
	// input cannot either create a reversal or mask a genuine map swing.
	if cur.follows(prev) && comp.Current.Kind == ExactBand && !comp.TrendKnown {
		a, b := prev, cur
		changed := a.Evidence.Structure.Known != b.Evidence.Structure.Known
		metaChanged := a.Evidence.Scaling.Known != b.Evidence.Scaling.Known || a.patchPairs != b.patchPairs
		if changed || metaChanged {
			for _, w := range []*SituationWindow{&a, &b} {
				if changed {
					w.Weights.Objectives += w.Weights.Structure
					w.Weights.Structure = 0
				}
				if metaChanged {
					w.Weights.Objectives += w.Weights.Scaling
					w.Weights.Scaling = 0
				}
			}
			common := liveRiftScale.Compare(a, b)
			if common.TrendKnown && common.Trend != 0 {
				comp.TrendKnown, comp.Trend = true, common.Trend
			}
		}
	}
	// A newly covered category cannot by itself establish a change.
	if cur.partialMap || prev.partialMap {
		comp.ReversalCandidate = false
		if cur.partialMap != prev.partialMap {
			comp.TrendKnown = false
		}
	}
	// Limits on a missing or conflicted objective log must not erase
	// matching, independently observed leads. Never infer a reversal here.
	if comp.Current.Kind == Insufficient || comp.Current.Kind == Conflicting {
		a, b := cur.Evidence.Development, cur.Evidence.Combat
		if a.Known && b.Known && a.Value*b.Value > 0 && !cur.Evidence.Objectives.Known {
			comp.Current = Assessment{Kind: DirectionOnly, Band: signOf(a.Value)}
		}
	}
	out := SituationSummary{
		Phase:    phase,
		State:    assessmentState(comp.Current),
		Reversal: comp.ReversalCandidate,
	}
	out.Growth = growthAdvice(cur, out.State)
	if c := cur.prior; c.Known {
		out.PatchPairs = cur.patchPairs
		if cur.patchPairs > 0 {
			out.PriorPatch = priorPatch
		}
		out.Meta = [3]string{"opponents", "even", "allies"}[1+signOf(c.Value)]
	}
	if comp.TrendKnown {
		switch {
		case comp.Trend > 0:
			out.Trend = "improving"
		case comp.Trend < 0:
			out.Trend = "worsening"
		default:
			out.Trend = "flat"
		}
	}
	var strengths, shortfalls []string
	names := [5]string{"development", "combat", "objectives", "scaling", "structure"}
	for i, ax := range axes.axes() {
		if !ax.Current.Known || ax.Current.Conflict {
			continue
		}
		if ax.Current.Value > 0 {
			strengths = append(strengths, names[i])
		} else if ax.Current.Value < 0 {
			shortfalls = append(shortfalls, names[i])
		}
	}
	out.Strengths = strings.Join(strengths, ",")
	out.Shortfalls = strings.Join(shortfalls, ",")
	if out.State == "unknown" && out.Strengths == "" && out.Shortfalls == "" {
		return SituationSummary{}
	}
	return out
}

func assessmentState(a Assessment) string {
	switch a.Kind {
	case Conflicting:
		return "conflicting"
	case DirectionOnly:
		if a.Band > 0 {
			return "ahead"
		}
		return "behind"
	case ExactBand:
		switch a.Band {
		case 2:
			return "strongLead"
		case 1:
			return "lead"
		case 0:
			return "even"
		case -1:
			return "deficit"
		case -2:
			return "strongDeficit"
		}
	}
	return "unknown"
}

// The rolling window advances roughly once per second. Keep the exact
// predecessor ending at the sampled start, including across a skipped second.
// Never compare two overlapping windows or bridge a break in continuity.
type situationHistory struct {
	byEnd [capacityFrames]SituationWindow
}

// Counters are observations at a specific time. Only map events can
// be corrected retrospectively by the current cumulative event feed.
func (h *situationHistory) evidenceFor(generation uint64, s Summary, raw Raw) RankedEvidence {
	if !s.HasPrevious || s.Recent.Start < previewSeconds {
		return rankedEvidence(s, raw)
	}
	slot := &h.byEnd[s.Recent.Start%capacityFrames]
	if !slot.validScope() || slot.Generation != generation || slot.End != s.Recent.Start {
		return rankedEvidence(s, raw)
	}
	if s.Previous.Start != slot.Start || s.Previous.End != slot.End {
		*slot = SituationWindow{}
		return rankedEvidence(s, raw)
	}
	var prior RankedEvidence
	current := rankedPair(s, raw, &prior)
	updated, _ := buildSituationWindow(generation, slot.Start, slot.End, prior)
	slot.Evidence.Objectives = updated.Evidence.Objectives
	slot.partialMap = updated.partialMap
	return current
}

func (h *situationHistory) observe(cur SituationWindow, phase string) SituationSummary {
	if !cur.validScope() {
		return SituationSummary{}
	}
	prev := h.byEnd[cur.Start%capacityFrames]
	h.byEnd[cur.End%capacityFrames] = cur
	return summarizeSituation(prev, cur, phase)
}

// The held header presents the same current assessment as the desktop.
// Incomplete evidence may still support a direction. Never announce a
// candidate reversal as confirmed, or promote a single axis to a team lead.
func (s SituationSummary) quickStatus() string {
	switch s.State {
	case "strongLead", "lead", "even", "deficit", "strongDeficit", "ahead", "behind":
		if s.Trend != "" {
			return s.State + ":" + s.Trend
		}
		return s.State
	}
	return ""
}

func signOf(n int) int { return cmp.Compare(n, 0) }

// Both sides can take objectives in one window. Net all of them instead
// of treating a trade as inconsistent input or rewarding only the last hit.
func mapContrast(ev RankedEvidence) Contrast {
	b := ev.balance
	if b.complete {
		// Keep only the gain that survives crediting every unknown
		// objective to the trailing side.
		if b.unattributed {
			if b.net <= b.uncertain && b.net >= -b.uncertain {
				return Contrast{}
			}
			b.net -= signOf(b.net) * b.uncertain
		}
		return Contrast{Known: true, Value: max(-2, min(2, b.net))}
	}
	// A partial feed can establish a specific gain, never a quiet window.
	a := eventContrast(ev.Resource, ev.ResourceSide, ev.mixedResources, "BaronKill")
	c := eventContrast(ev.Structure, ev.StructureSide, ev.mixedStructures, "InhibKilled")
	if a.Conflict || c.Conflict {
		return Contrast{Conflict: true}
	}
	if (!a.Known && !c.Known) || b.unattributed {
		return Contrast{}
	}
	return Contrast{Known: true, Value: max(-2, min(2, a.Value+c.Value))}
}

// A completed item swing and recent exchanges can temper accumulated
// leads by one step. Neither can create a gold or damage estimate.
func adjustAxis(c Contrast, change int) Contrast {
	if c.Known && !c.Conflict {
		c.Value = max(-2, min(2, c.Value+signOf(change)))
	}
	return c
}

func (r *Runner) contextualize(w *SituationWindow, ev RankedEvidence, live *roster) {
	signals := r.windowSignals(ev)
	d := &w.Evidence
	if signals.GearKnown {
		d.Development = adjustAxis(d.Development, signals.AllyDelta-signals.EnemyDelta)
	}
	if g := ev.Kills; g.Comparable && (g.End-g.Start >= 2 || g.Start-g.End >= 2) {
		d.Combat = adjustAxis(d.Combat, g.End-g.Start)
	}
	// Count independent finishers, not participants or expected cores.
	// Prefer breadth only when both teams have demonstrated a route.
	a, b := len(ConfirmedCoreIDs(r.quick.Focus[0])), len(ConfirmedCoreIDs(r.quick.Focus[1]))
	if a > 0 && b > 0 {
		d.Structure = Contrast{Known: true, Value: cmp.Compare(a, b)}
		w.Weights.Structure = 10
		w.Weights.Objectives -= w.Weights.Structure
	}
	w.prior, w.patchPairs = patchPrior(r.gamePatch, r.queue, live)
	d.Scaling = w.prior
	if (r.queue == 420 || r.queue == 440) && sameSeason(r.gamePatch, priorPatch) {
		if now, remaining, ok := lineupPower(live, w.End); ok {
			w.remaining = remaining
			if signals.GearKnown {
				w.itemTempo = signals.AllyDelta - signals.EnemyDelta
			}
			d.Scaling = Contrast{Known: true, Value: signOf(w.prior.Value + now)}
		}
	}
	if d.Scaling.Value != 0 {
		w.Weights.Scaling = max(1, w.patchPairs)
		w.Weights.Objectives -= w.Weights.Scaling
	}
}

// 16.24 qualitative power windows, not measured win rates. Each champion
// contributes at most one point per phase. Unlisted picks have no vote.
type powerCurve struct{ early, mid, late int }

var powerWindows = func() map[int]powerCurve {
	m := map[int]powerCurve{}
	add := func(c powerCurve, ids ...int) {
		for _, id := range ids {
			m[id] = c
		}
	}
	// Early pressure / lane bullies
	add(powerCurve{1, 0, -1}, 2, 5, 19, 58, 60, 64, 80, 119, 421)
	add(powerCurve{1, 0, 0}, 21, 22, 43, 51, 53, 59, 76, 111, 126, 133, 555)
	// Mid-game spikes
	add(powerCurve{0, 1, -1}, 7, 56, 91, 121, 238, 246, 950)
	add(powerCurve{0, 1, 0}, 1, 3, 4, 6, 28, 39, 50, 55, 61, 62, 68, 79, 81, 82, 84, 85, 89, 90, 99, 103, 105, 120, 122, 127, 131, 150, 163, 164, 234, 254, 266, 360, 517, 711, 799)
	// Late carries and scaling utility
	add(powerCurve{-1, 0, 1}, 8, 10, 11, 13, 16, 18, 23, 24, 26, 29, 30, 38, 41, 45, 67, 69, 75, 96, 112, 136, 145, 203, 221, 222, 235, 268, 516, 523, 777, 887, 901)
	add(powerCurve{0, 0, 1}, 14, 15, 17, 31, 34, 36, 37, 40, 44, 57, 98, 101, 115, 117, 134, 147, 157, 161, 200, 202, 223, 245, 498)
	// Relatively stable utility or flexible timing
	add(powerCurve{}, 12, 20, 25, 32, 33, 48, 54, 63, 72, 78, 86, 113, 154, 201, 267, 412, 427, 432, 497, 526, 875, 888)
	return m
}()

func lineupPower(live *roster, second int) (current, remaining int, ok bool) {
	if live == nil {
		return
	}
	var n [3]int
	var self optionalTeam
	var diff powerCurve
	for _, p := range live {
		if p.team != 1 && p.team != 2 {
			return
		}
		if p.self {
			self = p.team
		}
		c, known := powerWindows[p.champion]
		if !known {
			continue
		}
		n[p.team]++
		side := 1
		if p.team == 2 {
			side = -1
		}
		diff.early += side * c.early
		diff.mid += side * c.mid
		diff.late += side * c.late
	}
	if self == 0 || n[1] < 4 || n[2] < 4 {
		return
	}
	phase, _ := riftPhase(second)
	now := diff.early
	if phase == "mid" {
		now = diff.mid
	}
	if phase == "late" {
		now = diff.late
	}
	if self == 2 {
		now, diff.late = -now, -diff.late
	}
	if now >= 2 || now <= -2 {
		current = signOf(now)
	}
	// Both the late edge and the change must be material. Once late,
	// there is no unplayed power window left to promise.
	delta := diff.late - now
	if diff.late >= 3 && delta >= 3 || diff.late <= -3 && delta <= -3 {
		remaining = delta
	}
	return current, remaining, true
}

func growthAdvice(w SituationWindow, state string) string {
	if w.remaining == 0 || state == "conflicting" || state == "unknown" {
		return ""
	}
	d, c := w.Evidence.Development, w.Evidence.Combat
	if !c.Known || c.Conflict || d.Conflict {
		return ""
	}
	// Finished-item tempo corroborates development, not an inferred gold total.
	gear := w.itemTempo
	leading := state == "lead" || state == "strongLead" || state == "ahead"
	if leading && w.remaining < 0 && c.Value >= 0 && d.Value >= 0 && (c.Value > 0 || gear > 0 && d.Value > 0) {
		return "accelerate"
	}
	if w.remaining > 0 && (state == "deficit" || state == "behind") && c.Value >= -1 && c.Value <= 0 && d.Value >= -1 && d.Value <= 0 && (c.Value < 0 || gear < 0 && d.Value < 0) {
		return "scale"
	}
	return ""
}

// KR Emerald+ ranked solo/duo. Derived lane coefficients, see docs/LIVEGAME.md.
const priorPatch = "16.24"

type metaCell struct {
	champion int
	role     string
}

func matchedLanes(live *roster) (optionalTeam, [2]map[string]int) {
	var self optionalTeam
	var lanes [2]map[string]int
	lanes[0], lanes[1] = map[string]int{}, map[string]int{}
	for _, p := range live {
		if p.team != 1 && p.team != 2 {
			return 0, lanes
		}
		if p.self {
			self = p.team
		}
		side := lanes[p.team-1]
		if _, duplicate := side[p.lane]; duplicate {
			side[p.lane] = 0
		} else {
			side[p.lane] = p.champion
		}
	}
	return self, lanes
}

var soloPrior = func() map[metaCell]int {
	bands := make(map[metaCell]int)
	add := func(role string, value int, ids ...int) {
		for _, id := range ids {
			bands[metaCell{id, role}] = value
		}
	}
	add("top", -2, 126, 897)
	add("top", -1, 24, 67, 68, 83, 266, 777, 799)
	add("top", 0, 17, 23, 36, 48, 58, 74, 75, 79, 82, 92, 106, 114, 122, 133, 150, 875, 887)
	add("top", 1, 2, 6, 10, 14, 27, 39, 41, 85, 86, 98, 164, 240, 420, 516, 904)
	add("top", 2, 54)
	add("jungle", -2, 104, 246)
	add("jungle", -1, 11, 56, 107, 233, 234)
	add("jungle", 0, 5, 9, 20, 30, 31, 33, 35, 59, 64, 72, 77, 91, 102, 120, 121, 141, 200, 203, 245, 254, 950)
	add("jungle", 1, 28, 60, 62, 76, 113, 154, 163, 421, 427, 876)
	add("jungle", 2, 19, 143)
	add("mid", -2, 61, 268, 517)
	add("mid", -1, 13, 38, 69, 90, 112, 134, 157, 805)
	add("mid", 0, 7, 34, 84, 238, 800)
	add("mid", 1, 3, 4, 8, 45, 103, 105, 127, 131, 136, 166, 893, 910)
	add("mid", 2, 1, 55, 142, 711)
	add("adc", -2, 81)
	add("adc", -1, 51, 145)
	add("adc", 0, 15, 18, 22, 115, 236, 360, 429, 523, 804)
	add("adc", 1, 21, 29, 42, 96, 110, 119, 202, 221, 222, 498)
	add("adc", 2, 901)
	add("support", -2, 43, 80, 101, 350)
	add("support", -1, 16, 25, 50, 63, 99, 117, 902)
	add("support", 0, 37, 40, 111, 147, 223, 267, 432, 555, 888)
	add("support", 1, 12, 26, 32, 44, 53, 57, 89, 161, 412, 497, 518)
	add("support", 2, 78, 201, 235, 526)
	return bands
}()

// Compare only the same lane on both sides. A single outlier can contribute
// at most two steps, even at the opposite ends of the coefficient scale.
func patchPrior(version string, queue int, live *roster) (Contrast, int) {
	if live == nil || !sameSeason(version, priorPatch) || (queue != 420 && queue != 440) {
		return Contrast{}, 0
	}
	self, lanes := matchedLanes(live)
	if self == 0 {
		return Contrast{}, 0
	}
	var sum, pairs int
	for lane, champion := range lanes[self-1] {
		a, okA := soloPrior[metaCell{champion, lane}]
		b, okB := soloPrior[metaCell{lanes[2-self][lane], lane}]
		if okA && okB {
			sum += max(-2, min(2, a-b))
			pairs++
		}
	}
	if sum > -2 && sum < 2 {
		sum = 0
	}
	return Contrast{Known: pairs > 0, Value: signOf(sum)}, pairs
}

// Each contrast is independent evidence, not an individual player's rating.
// Callers must establish the contrasts before scoring. There is deliberately
// no conversion from a kill or level gap to a whole dimension.
type Contrast struct {
	Value    int // -2..2 from the local team's perspective
	Known    bool
	Conflict bool
}

type Dimensions[T any] struct {
	Development, Combat, Objectives, Scaling, Structure T
}

func (d Dimensions[T]) axes() [5]T {
	return [5]T{d.Development, d.Combat, d.Objectives, d.Scaling, d.Structure}
}

// No live weights, cutoffs or phase boundaries are configured here.
type RiftScale struct {
	Slight, Strong int
}

type EvidenceKind uint8

const (
	Insufficient EvidenceKind = iota
	Conflicting
	DirectionOnly
	ExactBand
)

type Assessment struct {
	Kind EvidenceKind
	Band int // exact -2..2, or sign only for DirectionOnly
}

type SituationWindow struct {
	Mode                 string
	Generation           uint64 // continuous evidence segment, reset on loss of continuity
	Start, End           int
	Evidence             Dimensions[Contrast]
	Weights              Dimensions[int]
	patchPairs           int
	remaining, itemTempo int
	prior                Contrast
	partialMap           bool // incomplete event coverage or uncertain ownership
}

func (s RiftScale) band(score int) int {
	switch {
	case score >= s.Strong:
		return 2
	case score >= s.Slight:
		return 1
	case score <= -s.Strong:
		return -2
	case score <= -s.Slight:
		return -1
	default:
		return 0
	}
}

// Missing dimensions range over every legal value. If the extremes agree on
// the leader but not the band, only the direction is defensible.
func (s RiftScale) evaluate(d Dimensions[Contrast], w Dimensions[int]) (Assessment, int, bool) {
	b := s.bounds(d, w)
	if !b.exact() {
		return b.assessment, 0, false
	}
	return b.assessment, b.low, true
}

type scoreBounds struct {
	assessment Assessment
	low, high  int
	valid      bool
}

func (b scoreBounds) exact() bool { return b.valid && b.low == b.high }

func (s RiftScale) bounds(d Dimensions[Contrast], w Dimensions[int]) scoreBounds {
	if s.Slight <= 0 || s.Strong <= s.Slight || s.Strong > 200 {
		return scoreBounds{}
	}
	weights := w.axes()
	var total, score, margin int
	for i, v := range d.axes() {
		weight := weights[i]
		if weight < 0 || weight > 100 {
			return scoreBounds{}
		}
		total += weight
		if weight == 0 {
			continue
		}
		if v.Conflict {
			return scoreBounds{assessment: Assessment{Kind: Conflicting}}
		}
		if !v.Known {
			margin += weight * 2
			continue
		}
		if v.Value < -2 || v.Value > 2 {
			return scoreBounds{}
		}
		score += weight * v.Value
	}
	if total != 100 {
		return scoreBounds{}
	}
	b := scoreBounds{low: score - margin, high: score + margin, valid: true}
	lo, hi := s.band(b.low), s.band(b.high)
	switch {
	case lo == hi:
		b.assessment = Assessment{ExactBand, lo}
	case lo > 0 || hi < 0:
		b.assessment = Assessment{DirectionOnly, cmp.Compare(lo, 0)}
	}
	return b
}

type RiftComparison struct {
	Current    Assessment
	Trend      int // -1 worsening, 0 unchanged, +1 improving
	TrendKnown bool
	// A sign change across both fixed references still needs temporal confirmation.
	ReversalCandidate bool
}

// Compare recomputes both observations under each phase's weights. A phase
// change alone must not create a trend. Unknown trends never erase an
// independently supported current assessment.
func (s RiftScale) Compare(before, now SituationWindow) RiftComparison {
	if !now.validScope() {
		return RiftComparison{}
	}
	current, _, _ := s.evaluate(now.Evidence, now.Weights)
	result := RiftComparison{Current: current}
	if current.Kind != ExactBand || !now.follows(before) {
		return result
	}
	// Losing or gaining an input is not an observed change in play.
	// A scheduled power window transition is not a witnessed comeback.
	previousPhase, _ := riftPhase(before.End)
	currentPhase, _ := riftPhase(now.End)
	if previousPhase != currentPhase {
		before.Evidence.Scaling = now.Evidence.Scaling
	}
	previous, present := before.Evidence.axes(), now.Evidence.axes()
	pw, nw := before.Weights.axes(), now.Weights.axes()
	for i, v := range previous {
		if (pw[i] > 0 || nw[i] > 0) && v.Known != present[i].Known {
			return result
		}
	}
	var trends [2]int
	reversed := true
	for i, w := range [2]Dimensions[int]{before.Weights, now.Weights} {
		a, b := s.bounds(before.Evidence, w), s.bounds(now.Evidence, w)
		if !a.valid || !b.valid {
			return result
		}
		// Every legal completion must agree. Touching intervals cannot
		// distinguish a change from parity. Only exact scores prove flat.
		switch {
		case b.low > a.high:
			trends[i] = 1
		case b.high < a.low:
			trends[i] = -1
		case !a.exact() || !b.exact():
			return result
		}
		reversed = reversed && a.exact() && b.exact() && a.assessment.Band*b.assessment.Band < 0
	}
	if trends[0] == trends[1] {
		result.TrendKnown = true
		result.Trend = trends[0]
		result.ReversalCandidate = reversed
	}
	return result
}

// AxisEvidence distinguishes a present deficit from a decline. A negative
// current value is our shortfall, a positive value the opponent's. Unknown
// or conflicting evidence never implies parity.
type AxisEvidence struct {
	Current    Contrast
	Trend      int
	TrendKnown bool
}

// Explain preserves independent observations when the aggregate trend
// cannot be justified. No player attribution or phase weights are inferred.
func (s RiftScale) Explain(before, now SituationWindow) (RiftComparison, Dimensions[AxisEvidence]) {
	if !now.validScope() {
		return RiftComparison{}, Dimensions[AxisEvidence]{}
	}
	adjacent := now.follows(before)
	axis := func(a, b Contrast) AxisEvidence {
		if b.Conflict {
			return AxisEvidence{Current: Contrast{Conflict: true}}
		}
		if !b.Known || b.Value < -2 || b.Value > 2 {
			return AxisEvidence{}
		}
		e := AxisEvidence{Current: b}
		if adjacent && a.Known && !a.Conflict && a.Value >= -2 && a.Value <= 2 {
			e.TrendKnown = true
			e.Trend = cmp.Compare(b.Value, a.Value)
		}
		return e
	}
	a, b := before.Evidence, now.Evidence
	return s.Compare(before, now), Dimensions[AxisEvidence]{
		Development: axis(a.Development, b.Development),
		Combat:      axis(a.Combat, b.Combat),
		Objectives:  axis(a.Objectives, b.Objectives),
		Scaling:     axis(a.Scaling, b.Scaling),
		Structure:   axis(a.Structure, b.Structure),
	}
}

func (w SituationWindow) validScope() bool {
	return w.Mode == "rift" && w.Generation != 0 && w.Start >= 0 && w.End > w.Start
}
func (w SituationWindow) follows(previous SituationWindow) bool {
	return previous.validScope() && previous.Generation == w.Generation && previous.End == w.Start
}
