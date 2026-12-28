package livegame

import (
	"encoding/json"
	"math/bits"
	"slices"
	"strings"
	"time"
)

// AuditChampionID only accepts the public bundled catalog. Never export
// an unrecognized string, even in an opt-in match recording.
func AuditChampionID(raw string) int {
	name, ok := strings.CutPrefix(raw, "game_character_displayname_")
	if !ok {
		return 0
	}
	return championIDs[name]
}

func AuditChampionName(id int) string {
	if name := bundledItems.Champions[id]; name != "" {
		return "game_character_displayname_" + name
	}
	return ""
}

// AuditSeat and AuditEvent are transient decoder inputs only. The developer
// recorder must discard them before returning its anonymous observation.
type AuditSeat struct {
	RiotID, Name, Team, Champion     string
	GameName, Kills, Deaths, Assists json.RawMessage
}

type AuditEvent = wireEvent

// AuditSample retains only anonymous seats and events, including game-local event numbers.
type AuditSample struct {
	seats *roster
	kills []killRecord

	pushes, objectives []conversionEvent
	mapEvents          []auditMapEvent
	validFeed          bool
}

func ProjectAudit(rows []AuditSeat, self int, events []AuditEvent) AuditSample {
	if len(rows) != 10 || self < 0 || self >= 10 {
		return AuditSample{}
	}
	var players [10]wirePlayer
	for i, row := range rows {
		p := &players[i]
		p.RiotID, p.Name, p.GameName, p.Champion = row.RiotID, row.Name, row.GameName, row.Champion
		switch row.Team {
		case "ORDER":
			p.Team = 1
		case "CHAOS":
			p.Team = 2
		}
		p.Scores.Kills.UnmarshalJSON(row.Kills)
		p.Scores.Deaths.UnmarshalJSON(row.Deaths)
		p.Scores.Assists.UnmarshalJSON(row.Assists)
	}
	seats := projectRoster(players[:], &players[self])
	if seats == nil {
		return AuditSample{}
	}
	aliases := seatAliases(players[:], seats)
	// Anonymous samples retain only the catalog IDs and resolved seat order.
	for i := range seats {
		seats[i].unlisted = ""
	}
	var kills []killRecord
	if events != nil && len(events) <= 2048 {
		kills = projectKillList(events, aliases)
	}
	out := AuditSample{seats: seats, kills: kills, validFeed: events != nil && (len(events) == 0 || kills != nil)}
	if out.validFeed {
		matched := map[int]bool{}
		out.pushes = projectPushes(events, aliases)
		out.objectives = projectObjectives(events, aliases)
		for _, p := range out.pushes {
			matched[p.id] = true
		}
		for _, e := range events {
			category := mapCategory(e.Name)
			if category == "" {
				continue
			}
			out.mapEvents = append(out.mapEvents, auditMapEvent{
				id: *e.ID, at: e.Time, resource: category == "resource",
				resolved: lastHitSide(e.Killer, aliases, seats) != "",
				matched:  matched[*e.ID], missingAssists: len(e.Assists) == 0 || string(e.Assists) == "null",
			})
		}
	}
	return out
}

type auditMapEvent struct {
	resource, resolved      bool
	id                      int
	at                      float64
	matched, missingAssists bool
}

// ParticipationAudit follows the production ring and sealing rules. One
// instance belongs to one recording. Its private fields are never serialized.
type ParticipationAudit struct {
	review     RotationAudit
	trace      coreTrace
	counters   CounterAudit
	pending    pendingAssist
	history    timeline
	windows    contributionWindows
	revision   uint64
	counted    map[int]struct{}
	countedMap map[int]struct{}
}

type AuditResult struct {
	MissingRoster, Reset, Closed                              bool
	Start, End                                                int
	Events, Matched                                           int
	Structures, Attributed, MissingAssists, Repeated          int
	Resources, ResourceHits, StructureHits, RepeatedResources int
	Outcome                                                   string
}

// Break continuity without forgetting event numbers from already reported spans.
func (a *ParticipationAudit) Interrupt() {
	a.trace.solo = [2]uint16{}
	a.pending = pendingAssist{}
	a.history = timeline{}
	a.windows.interrupt()
}

func (a *ParticipationAudit) Observe(sample AuditSample, clock float64, patch string, now time.Time) AuditResult {
	if sample.seats == nil || patch == "" {
		a.Interrupt()
		return AuditResult{MissingRoster: true}
	}
	var champion string
	for _, s := range sample.seats {
		if s.self {
			champion = bundledItems.Champions[s.champion]
		}
	}
	raw := Raw{roster: sample.seats, Game: rawGame{Time: &clock}}
	live := Snapshot{Status: "active", Mode: "rift", GameTime: int(clock)}
	raw.kills, raw.pushes, raw.objectives = sample.kills, sample.pushes, sample.objectives
	if sample.validFeed {
		a.trace.stats.ObservedFrames++
	}
	before := a.windows.ledger.core
	a.review.correct(&a.windows, raw)
	verified := a.windows.ledger.core
	a.trace.correct(before, verified)
	if !a.history.observe(raw, live, champion, patch, now) {
		return AuditResult{}
	}
	a.revision++
	old := a.windows.segment
	a.windows.observe(&a.history, 1, a.revision, raw)
	if old != a.windows.segment || !sample.validFeed {
		a.trace.solo = [2]uint16{}
	} else {
		a.trace.observe(verified, a.windows.ledger.core, clock)
	}
	if a.windows.latest.Revision != a.revision {
		return AuditResult{Reset: old != 0 && old != a.windows.segment}
	}
	end := a.history.frames[(a.history.next+len(a.history.frames)-2)%len(a.history.frames)].sampled
	a.review.seal(&a.windows)
	result := a.auditResult(sample, end)
	a.inspectCounters(result, sample.kills, end)
	return result
}

func (a *ParticipationAudit) auditResult(sample AuditSample, end float64) AuditResult {
	c := &a.windows
	p := &c.previous
	out := AuditResult{Closed: true, Start: p.Start, End: p.End}
	if !sample.validFeed {
		out.Outcome = "invalid-feed"
		return out
	}
	// Keep this denominator independent of kill attribution and KDA.
	for _, v := range sample.mapEvents {
		if v.at <= c.previousStart || v.at > end {
			continue
		}
		if a.countedMap == nil {
			a.countedMap = make(map[int]struct{})
		}
		if _, seen := a.countedMap[v.id]; seen {
			if v.resource {
				out.RepeatedResources++
			} else {
				out.Repeated++
			}
			continue
		}
		a.countedMap[v.id] = struct{}{}
		if v.resource {
			out.Resources++
			if v.resolved {
				out.ResourceHits++
			}
			continue
		}
		if v.resolved {
			out.StructureHits++
		}
		out.Structures++
		if v.matched {
			out.Attributed++
		}
		if v.missingAssists {
			out.MissingAssists++
		}
	}
	// A corrected event time must not let a previously counted kill
	// enter another denominator. Record only IDs in evaluated windows.
	if a.counted == nil {
		a.counted = make(map[int]struct{})
	}
	for _, e := range sample.kills {
		if e.at > c.previousStart && e.at <= end {
			if _, seen := a.counted[e.id]; seen {
				out.Outcome = "retimed"
				return out
			}
		}
	}
	for _, e := range sample.kills {
		if e.at > c.previousStart && e.at <= end {
			a.counted[e.id] = struct{}{}
			out.Events++
			if e.killer != 0 {
				out.Matched++
			}
		}
	}
	if out.Matched != out.Events {
		out.Outcome = "unmatched"
		return out
	}
	quiet := out.Events == 0
	for _, s := range p.Seats {
		if !s.KDAKnown {
			out.Outcome = "incomplete-kda"
			return out
		}
		quiet = quiet && s.Takedowns == 0 && s.Deaths == 0
	}
	switch {
	case quiet:
		out.Outcome = "quiet"
	case c.latest.recentKills.known:
		out.Outcome = "consistent"
	default:
		out.Outcome = "mismatch"
	}
	return out
}

// Offline only. A later matching total does not locate the assist in time.
// Do not change the sealed interval, its usable count or live judgments.
type CounterAudit struct {
	AssistOnly, OffsetPairs               int
	PushProofs, ResourceProofs, PushPairs int
}

type pendingAssist struct {
	segment    uint64
	start, end float64
	kills      []killRecord
	delta      [10]int
}

func intervalKills(events []killRecord, start, end float64) []killRecord {
	var out []killRecord
	for _, e := range events {
		if e.at > start && e.at <= end {
			out = append(out, e)
		}
	}
	return out
}

// Compare all ten seats independently. Equal team totals can hide a
// reassignment, so only accept exact opposite deltas for each seat.
func assistDelta(p Period, events []killRecord) ([10]int, bool) {
	var delta [10]int
	for i, s := range p.Seats {
		k, d, a := s.Kills, s.Deaths, s.Assists
		for _, e := range events {
			bit := uint16(1 << i)
			switch {
			case e.killer == bit:
				k--
			case e.victim == bit:
				d--
			case e.participants&bit != 0:
				a--
			}
		}
		if !s.KDAKnown || k != 0 || d != 0 {
			return [10]int{}, false
		}
		delta[i] = a
	}
	return delta, delta != [10]int{}
}

func (a *ParticipationAudit) inspectCounters(result AuditResult, events []killRecord, end float64) {
	prev := a.pending
	a.pending = pendingAssist{}
	c := &a.windows
	for i, p := range c.pressure.proofs {
		if len(p.kills) > 0 {
			a.counters.PushProofs++
		}
		if len(c.objectives.proofs[i].kills) > 0 {
			a.counters.ResourceProofs++
		}
		if c.pressure.paired&(1<<i) != 0 {
			a.counters.PushPairs++
		}
	}
	if result.Outcome != "mismatch" {
		return
	}
	start := c.previousStart
	kills := intervalKills(events, start, end)
	delta, ok := assistDelta(c.previous, kills)
	if !ok {
		return
	}
	a.counters.AssistOnly++
	if prev.segment == c.segment && prev.end == start && slices.Equal(prev.kills, intervalKills(events, prev.start, start)) {
		opposite := true
		for i, v := range delta {
			if prev.delta[i]+v != 0 {
				opposite = false
				break
			}
		}
		if opposite {
			a.counters.OffsetPairs++
			return
		}
	}
	a.pending = pendingAssist{segment: c.segment, start: start, end: end, kills: kills, delta: delta}
}

func (a *ParticipationAudit) Counters() CounterAudit { return a.counters }

// AssistDrift counts observed seat-level discrepancies, not network latency
// or recovered assists. No identities or raw events leave the replay.
type AssistDrift struct {
	Started, Rejoined, Crossed, Interrupted int
	Over30, Over60                          int
	MinSeconds, MaxSeconds                  float64
}

type assistGap struct {
	active, crossed bool
	start           float64
}

// AssistAudit is a replay-only check independent of the sealed KDA windows.
type AssistAudit struct {
	Stats    AssistDrift
	gaps     [10]assistGap
	prev     moment
	last     time.Time
	kills    map[int]killRecord
	balanced uint16
}

func (a *AssistAudit) Interrupt() {
	for _, g := range a.gaps {
		if g.active {
			a.Stats.Interrupted++
		}
	}
	*a = AssistAudit{Stats: a.Stats}
}

// Compare cumulative assists only from a known equal baseline. Retiming,
// rewriting or deleting any kill breaks continuity even if totals still match.
func (a *AssistAudit) Observe(s AuditSample, clock float64, now time.Time, sealed bool) {
	if !s.validFeed || s.seats == nil {
		a.Interrupt()
		return
	}
	if a.kills != nil && (clock < a.prev.sampled || int(clock)-a.prev.at >= 4 ||
		now.Before(a.last) || now.Sub(a.last) >= observationLifetime || !continuous(&a.prev.seats, s.seats)) {
		a.Interrupt()
	}
	current := make(map[int]killRecord, len(s.kills))
	var totals [10]int
	for _, e := range s.kills {
		if e.at > clock || e.killer == 0 && !e.executed {
			a.Interrupt()
			return
		}
		current[e.id] = e
		for i := range totals {
			if e.participants&^e.killer&(1<<i) != 0 {
				totals[i]++
			}
		}
	}
	for id, old := range a.kills {
		if current[id] != old {
			a.Interrupt()
			break
		}
	}
	var balanced uint16
	for i, seat := range s.seats {
		if !seat.complete() {
			a.Interrupt()
			return
		}
		if int(seat.scores.Assists)-1 == totals[i] {
			balanced |= 1 << i
		}
	}
	for i, seat := range s.seats {
		g := &a.gaps[i]
		if g.active && sealed {
			g.crossed = true
		}
		if balanced&(1<<i) != 0 && g.active {
			a.Stats.rejoin(clock-g.start, g.crossed)
			*g = assistGap{}
		} else if a.balanced&(1<<i) != 0 && int(seat.scores.Assists)-1 < totals[i] {
			a.Stats.Started++
			*g = assistGap{active: true, start: clock}
		} else if g.active && int(seat.scores.Assists)-1 > totals[i] {
			a.Stats.Interrupted++
			*g = assistGap{}
		}
	}
	a.prev = moment{at: int(clock), sampled: clock, seats: *s.seats}
	a.kills, a.last, a.balanced = current, now, balanced
}

func (s *AssistDrift) rejoin(seconds float64, crossed bool) {
	if s.Rejoined == 0 || seconds < s.MinSeconds {
		s.MinSeconds = seconds
	}
	s.MaxSeconds = max(s.MaxSeconds, seconds)
	s.Rejoined++
	if crossed {
		s.Crossed++
	}
	if seconds > 30 {
		s.Over30++
	}
	if seconds > 60 {
		s.Over60++
	}
}

// CoreAudit counts observed transitions in the production ledger, not
// repeated frames or the next 120s seal. It has no opening-history input,
// so neither a surprise promotion nor the absence of one can be inferred.
type CoreAudit struct {
	FirstAt                         float64
	ObservedFrames                  int
	Entered, Exited, Retracted      int
	SoloTransfers, MultiCoreEntries int
}

type coreTrace struct {
	stats CoreAudit
	solo  [2]uint16
}

func (a *ParticipationAudit) CoreTransitions() CoreAudit { return a.trace.stats }

// Correcting an earlier attribution is not a performance decline. Break
// continuity on that side even if other members remain eligible.
func (t *coreTrace) correct(before, after uint16) {
	lost := before &^ after
	t.stats.Retracted += bits.OnesCount16(lost)
	for side := range t.solo {
		if lost&(31<<(side*5)) != 0 {
			t.solo[side] = 0
		}
	}
}

func (t *coreTrace) observe(before, after uint16, at float64) {
	gained := bits.OnesCount16(after &^ before)
	if gained > 0 && t.stats.Entered == 0 {
		t.stats.FirstAt = at
	}
	t.stats.Entered += gained
	t.stats.Exited += bits.OnesCount16(before &^ after)
	for side := range t.solo {
		mask := uint16(31 << (side * 5))
		group := after & mask
		switch bits.OnesCount16(group) {
		case 0:
			t.solo[side] = 0
		case 1:
			if t.solo[side] != 0 && t.solo[side] != group {
				t.stats.SoloTransfers++
			}
			t.solo[side] = group
		default:
			if bits.OnesCount16(before&mask) < 2 {
				t.stats.MultiCoreEntries++
			}
		}
	}
}

// These are transitions of a push candidate, not claims about overall skill.
// A missing observation can retire a reason but cannot prove a loss.
type pushChanges struct {
	entered, continued, unconfirmed, lost uint16
}

// RotationAudit is an aggregate for offline diagnosis, never ground truth.
// Counts are seat-intervals except PersonalRisk (intervals). Corrections are
// counted separately from the facts originally available at each seal.
type RotationAudit struct {
	Windows, Entered, Continued, Unconfirmed, Lost                            int
	Objective, ObjectivePush, PersonalRisk                                    int
	PushWithdrawals, ObjectiveWithdrawals, LinkedWithdrawals, RiskWithdrawals int
}

func (a *ParticipationAudit) Rotation() RotationAudit { return a.review }

func (a *RotationAudit) correct(c *contributionWindows, raw Raw) {
	before, objective, linked, risk := c.rotation.visible, c.objectives.paired, c.latest.objectivePushes, c.exposure.champion
	c.checkProofs(raw, nil)
	a.PushWithdrawals += bits.OnesCount16(before &^ c.rotation.visible)
	a.ObjectiveWithdrawals += bits.OnesCount16(objective &^ c.objectives.paired)
	a.LinkedWithdrawals += bits.OnesCount16(linked &^ c.latest.objectivePushes)
	if risk != 0 && c.exposure.champion == 0 {
		a.RiskWithdrawals++
	}
}

func (a *RotationAudit) seal(c *contributionWindows) {
	a.Windows++
	changes := c.rotation.changes
	a.Entered += bits.OnesCount16(changes.entered)
	a.Continued += bits.OnesCount16(changes.continued)
	a.Unconfirmed += bits.OnesCount16(changes.unconfirmed)
	a.Lost += bits.OnesCount16(changes.lost)
	a.Objective += bits.OnesCount16(c.objectives.paired)
	a.ObjectivePush += bits.OnesCount16(c.latest.objectivePushes)
	if c.exposure.champion != 0 {
		a.PersonalRisk++
	}
}
