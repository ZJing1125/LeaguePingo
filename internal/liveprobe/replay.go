package liveprobe

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"time"

	"leaguepingo/internal/livegame"
)

var errArchive = errors.New("incomplete or inconsistent match archive")

// MatchReport distinguishes all observed references (including pre-start
// and tail events) from the narrower, sealed participation intervals.
type MatchReport struct {
	AssistDrift                       livegame.AssistDrift
	Rotation                          livegame.RotationAudit
	Live, ShiftedLive                 livegame.CoreAudit
	Shifted                           livegame.CounterAudit
	ShiftedWindows, ShiftedConsistent int
	// Sweep re-runs the same unchanged archive with other window anchors so
	// boundary sensitivity is measured, never tuned away or pooled.
	Sweep            []SweepPoint
	TrailingFailures int
	Counters         livegame.CounterAudit
	Summary
	Queue                                         int
	Patch                                         string
	First, Last                                   float64
	Exact, GameOnly, Ambiguous, Missing, Unlisted int
	Corrections, Removed, ChangedWindows          int
}

// SweepPoint is one shadow anchor (seconds after the first observation).
type SweepPoint struct {
	Offset                int
	Windows, Consistent   int
	PushProofs, Resources int
	PushPairs             int
	Live                  livegame.CoreAudit
}

// sweepOffsets are diagnostic anchors only; 60 stays the published shadow.
var sweepOffsets = [...]int{30, 90}

type replayState struct {
	drift livegame.AssistAudit
	recorder
	report   MatchReport
	shifted  livegame.ParticipationAudit
	sweep    [len(sweepOffsets)]livegame.ParticipationAudit
	sweepWin [len(sweepOffsets)][2]int
	arrivals arrivalAudit
	feed     *[]linkEvent
	seen     map[int]linkEvent
	elapsed  int64
}

func (r *replayState) reference(code int, seats []linkSeat) {
	if code == notOnRoster {
		r.report.Unlisted++
		return
	}
	if code <= 0 {
		r.report.Missing++
		return
	}
	matches, legacy := 0, false
	for _, p := range seats {
		if p.ID == code || p.Name == code {
			legacy = true
			matches++
		} else if p.Game == code {
			matches++
		}
	}
	switch {
	case matches == 0:
		r.report.Unlisted++
	case matches > 1:
		r.report.Ambiguous++
	case legacy:
		r.report.Exact++
	default:
		r.report.GameOnly++
	}
}
func (r *replayState) observeFeed(l *links) error {
	if l.Invalid {
		r.feed = nil
		if l.Feed != nil {
			return errArchive
		}
		return nil
	}
	if l.Feed == nil {
		if r.feed == nil {
			return errArchive
		}
		l.Feed = r.feed
		return nil
	}
	if len(*l.Feed) > 2048 {
		return errArchive
	}
	current := make(map[int]linkEvent, len(*l.Feed))
	for _, e := range *l.Feed {
		if e.ID < 0 || e.ID > 1e7 || e.Time < 0 || e.Time > 7*24*3600 || len(e.Assists) > 4 || (!knownEvent(e.Name) && e.Name != "other") {
			return errArchive
		}
		current[e.ID] = e
		if old, ok := r.seen[e.ID]; ok {
			// Token renumbering alone is not a time/type revision.
			if old.Event != e.Event {
				r.report.Corrections++
			}
			continue
		}
		switch e.Name {
		case "ChampionKill":
			r.reference(e.Victim, l.Roster)
		case "DragonKill", "HeraldKill", "HordeKill", "VoidGrubKill", "BaronKill", "AtakhanKill", "TurretKilled", "InhibKilled":
		default:
			continue
		}
		r.reference(e.Killer, l.Roster)
		for _, a := range e.Assists {
			r.reference(a, l.Roster)
		}
	}
	for id := range r.seen {
		if _, ok := current[id]; !ok {
			r.report.Removed++
		}
	}
	r.seen = current
	r.feed = l.Feed
	return nil
}
func (r *replayState) accept(line *matchLine) error {
	if line.Elapsed < r.elapsed || line.Elapsed > (waitBudget+matchBudget+time.Minute).Milliseconds() || line.ReadMS < 0 {
		return errArchive
	}
	r.elapsed = line.Elapsed
	m := &r.report
	m.Attempts++
	if line.Failure != "" {
		if (line.Failure != "unavailable" && line.Failure != "invalid-response") || line.Observation != nil || line.Links != nil || line.Check != nil {
			return errArchive
		}
		m.TrailingFailures++
		r.audit.Interrupt()
		r.drift.Interrupt()
		r.shifted.Interrupt()
		for i := range r.sweep {
			r.sweep[i].Interrupt()
		}
		r.arrivals.observe(0, "", nil)
		r.feed = nil
		return nil
	}
	o, l := line.Observation, line.Links
	if o == nil || l == nil || o.Mode != "CLASSIC" || o.MapNumber.Value == nil || *o.MapNumber.Value != 11 ||
		o.GameTime.Value == nil || *o.GameTime.Value < m.Last || *o.GameTime.Value > 7*24*3600 ||
		len(o.Players) > 32 || len(l.Roster) > 32 || len(l.Positions) > 32 || len(o.Events) > 4096 || !l.Invalid && len(o.Events) > 0 {
		return errArchive
	}
	if err := r.observeFeed(l); err != nil {
		return err
	}
	if m.Successes == 0 {
		m.First = *o.GameTime.Value
	}
	m.Last = *o.GameTime.Value
	if !r.observeArrivals(l, m.Last) {
		return errArchive
	}
	o.audit = l.rebuild(o.Players)
	// Sensitivity check only. This shadow run never changes recorded outcomes.
	if m.Last-m.First >= 60 {
		result := r.shifted.Observe(o.audit, m.Last, r.patch, time.UnixMilli(line.Elapsed))
		if result.Closed {
			m.ShiftedWindows++
		}
		if result.Outcome == "consistent" {
			m.ShiftedConsistent++
		}
	}
	for i, offset := range sweepOffsets {
		if m.Last-m.First < float64(offset) {
			continue
		}
		result := r.sweep[i].Observe(o.audit, m.Last, r.patch, time.UnixMilli(line.Elapsed))
		if result.Closed {
			r.sweepWin[i][0]++
		}
		if result.Outcome == "consistent" {
			r.sweepWin[i][1]++
		}
	}
	check := r.inspect(*o, line.Elapsed)
	r.drift.Observe(o.audit, m.Last, time.UnixMilli(line.Elapsed), check != nil)
	if !reflect.DeepEqual(check, line.Check) {
		m.ChangedWindows++
	}
	if check != nil {
		m.Participation.add(check)
	}
	m.TrailingFailures = 0
	m.Successes++
	return nil
}

// ReplayMatch re-executes the matcher and KDA comparisons. It never trusts
// the saved decisions as ground truth. Prefix recovery is diagnostic only.
func ReplayMatch(in io.Reader) (MatchReport, error) {
	var r replayState
	z, err := gzip.NewReader(io.LimitReader(in, 64<<20))
	if err != nil {
		return r.report, errArchive
	}
	defer z.Close()
	scan := bufio.NewScanner(io.LimitReader(z, 256<<20))
	scan.Buffer(nil, 2<<20)
	var header matchHeader
	if !scan.Scan() || json.Unmarshal(scan.Bytes(), &header) != nil || !header.valid() {
		return r.report, errArchive
	}
	r.patch = header.Patch
	r.report.Queue, r.report.Patch = header.Queue, header.Patch
	r.report.EventMatcher = header.Matcher
	r.report.Participation = &ParticipationStats{Outcomes: map[string]int{}}
	r.summary.Participation = r.report.Participation
	for scan.Scan() {
		var line matchLine
		if json.Unmarshal(scan.Bytes(), &line) != nil {
			return r.report, errArchive
		}
		if line.End != "" {
			switch line.End {
			case "game-end", "connection-lost", "clock-reset", "unsupported-mode", "time-limit", "cancelled", "no-game":
			default:
				return r.report, errArchive
			}
			if line.Elapsed < r.elapsed || line.Observation != nil || line.Failure != "" || line.Links != nil || line.Check != nil || line.Samples != r.report.Successes ||
				line.Samples == 0 || scan.Scan() || scan.Err() != nil {
				return r.report, errArchive
			}
			r.report.Reason = line.End
			r.report.Rotation = r.audit.Rotation()
			r.report.Live = r.audit.CoreTransitions()
			r.report.ShiftedLive = r.shifted.CoreTransitions()
			r.report.Counters = r.audit.Counters()
			r.report.AssistDrift = r.drift.Stats
			r.report.Shifted = r.shifted.Counters()
			for i, offset := range sweepOffsets {
				c := r.sweep[i].Counters()
				r.report.Sweep = append(r.report.Sweep, SweepPoint{Offset: offset, Windows: r.sweepWin[i][0], Consistent: r.sweepWin[i][1],
					PushProofs: c.PushProofs, Resources: c.ResourceProofs, PushPairs: c.PushPairs, Live: r.sweep[i].CoreTransitions()})
			}
			r.report.Arrival = r.arrivals.EventArrival
			return r.report, nil
		}
		if err := r.accept(&line); err != nil {
			return r.report, err
		}
	}
	return r.report, errArchive
}

// Schema 4 repeats the full feed on changes. Passing the unchanged
// prefix to the incremental arrival counter would invent duplicates.
func (r *replayState) observeArrivals(l *links, clock float64) bool {
	if l.Invalid {
		return r.arrivals.observe(clock, "", nil)
	}
	var changed []Event
	for _, e := range *l.Feed {
		if e.Name != "ChampionKill" && e.Name != "TurretKilled" && e.Name != "InhibKilled" {
			continue
		}
		if prev, ok := r.arrivals.seen[e.ID]; !ok || prev != e.Event {
			changed = append(changed, e.Event)
		}
	}
	return r.arrivals.observe(clock, Present, changed)
}
