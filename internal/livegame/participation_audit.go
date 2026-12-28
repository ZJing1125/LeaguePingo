package livegame

import (
	"encoding/json"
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
