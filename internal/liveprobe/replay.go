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
	Rotation livegame.RotationAudit
	Summary
	Queue                                         int
	Patch                                         string
	First, Last                                   float64
	Exact, GameOnly, Ambiguous, Missing, Unlisted int
	Corrections, Removed, ChangedWindows          int
}
type replayState struct {
	recorder
	report  MatchReport
	feed    *[]linkEvent
	seen    map[int]linkEvent
	elapsed int64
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
		r.audit.Interrupt()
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
	o.audit = l.rebuild(o.Players)
	check := r.inspect(*o, line.Elapsed)
	if !reflect.DeepEqual(check, line.Check) {
		m.ChangedWindows++
	}
	if check != nil {
		m.Participation.add(check)
	}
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
			return r.report, nil
		}
		if err := r.accept(&line); err != nil {
			return r.report, err
		}
	}
	return r.report, errArchive
}
