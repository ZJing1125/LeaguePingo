package livegame

import (
	"encoding/json"
	"time"
)

// AuditSeat and AuditEvent are transient decoder inputs only. The developer
// recorder must discard them before returning its anonymous observation.
type AuditSeat struct {
	RiotID, Name, Team, Champion string
	Kills, Deaths, Assists       json.RawMessage
}

type AuditEvent = wireEvent

// AuditSample retains only anonymous seats and events, including game-local event numbers.
type AuditSample struct {
	seats     *roster
	kills     []killRecord
	ids       []int
	validFeed bool
}

func ProjectAudit(rows []AuditSeat, self int, events []AuditEvent) AuditSample {
	if len(rows) != 10 || self < 0 || self >= 10 {
		return AuditSample{}
	}
	var players [10]wirePlayer
	for i, row := range rows {
		p := &players[i]
		p.RiotID, p.Name, p.Champion = row.RiotID, row.Name, row.Champion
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
	kills := projectKills(events, players[:], seats)
	out := AuditSample{seats: seats, kills: kills, validFeed: events != nil && (len(events) == 0 || kills != nil)}
	if len(kills) > 0 {
		for _, event := range events {
			if event.Name == "ChampionKill" {
				out.ids = append(out.ids, *event.ID)
			}
		}
	}
	return out
}

// ParticipationAudit follows the production ring and sealing rules. One
// instance belongs to one recording. Its private fields are never serialized.
type ParticipationAudit struct {
	history  timeline
	windows  contributionWindows
	revision uint64
	counted  map[int]struct{}
}

type AuditResult struct {
	MissingRoster, Reset, Closed bool
	Start, End                   int
	Events, Matched              int
	Outcome                      string
}

// Break continuity without forgetting event numbers from already reported spans.
func (a *ParticipationAudit) Interrupt() {
	a.history = timeline{}
	a.windows = contributionWindows{}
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
	if !a.history.observe(raw, live, champion, patch, now) {
		return AuditResult{}
	}
	a.revision++
	old := a.windows.segment
	a.windows.observe(&a.history, 1, a.revision, sample.kills)
	if a.windows.latest.Revision != a.revision {
		return AuditResult{Reset: old != 0 && old != a.windows.segment}
	}
	end := a.history.frames[(a.history.next+len(a.history.frames)-2)%len(a.history.frames)].sampled
	return a.auditResult(sample, end)
}

func (a *ParticipationAudit) auditResult(sample AuditSample, end float64) AuditResult {
	c := &a.windows
	p := &c.previous
	out := AuditResult{Closed: true, Start: p.Start, End: p.End}
	if !sample.validFeed {
		out.Outcome = "invalid-feed"
		return out
	}
	// A corrected event time must not let a previously counted kill
	// enter another denominator. Record only IDs in evaluated windows.
	if a.counted == nil {
		a.counted = make(map[int]struct{})
	}
	for i, e := range sample.kills {
		if e.at > c.previousStart && e.at <= end {
			if _, seen := a.counted[sample.ids[i]]; seen {
				out.Outcome = "retimed"
				return out
			}
		}
	}
	for i, e := range sample.kills {
		if e.at > c.previousStart && e.at <= end {
			a.counted[sample.ids[i]] = struct{}{}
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
