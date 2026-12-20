package liveprobe

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"time"

	"leaguepingo/internal/livegame"
)

type Reader interface {
	Read(context.Context) (Observation, error)
}

type Options struct {
	Duration time.Duration
	Patch    string
	Queue    int
}

func (o Options) Valid() bool {
	return o.Duration >= time.Second && o.Duration <= 45*time.Minute && o.Queue >= 0 && o.Queue <= 10000 && (o.Patch == "" || regexp.MustCompile(`^[0-9]{1,2}\.[0-9]{1,2}$`).MatchString(o.Patch))
}

// Older schema 3 reports lack this header. Their identity coverage
// cannot be recalculated from anonymized counters.
const eventMatcher = "game-name-v1"

type Summary struct {
	EventMatcher  string                    `json:"-"`
	Arrival       EventArrival              `json:"-"`
	Participation *ParticipationStats       `json:"participation,omitempty"`
	Seats         int                       `json:"observedSeats"`
	CompleteKDA   int                       `json:"completeKDA"`
	Type          string                    `json:"type"`
	Reason        string                    `json:"reason"`
	Attempts      int                       `json:"attempts"`
	Successes     int                       `json:"successes"`
	Coverage      map[string]map[Status]int `json:"coverage"`
}

type recorder struct {
	audit    livegame.ParticipationAudit
	patch    string
	encoder  *json.Encoder
	summary  Summary
	seen     map[Event]bool
	previous *Observation
	failures int
}

// Record is serial and bounded. Only sanitized projections reach the writer;
// neither raw responses nor network/JSON error text is emitted.
func Record(ctx context.Context, out io.Writer, reader Reader, opts Options) (Summary, error) {
	if !opts.Valid() {
		return Summary{}, errors.New("invalid probe options")
	}
	r := recorder{encoder: json.NewEncoder(out), summary: Summary{Type: "summary", Coverage: map[string]map[Status]int{}}, seen: map[Event]bool{}}
	if opts.Patch != "" && (opts.Queue == 420 || opts.Queue == 440) {
		r.patch = opts.Patch
		r.summary.Participation = &ParticipationStats{Outcomes: make(map[string]int)}
	}
	header := struct {
		Type          string `json:"type"`
		Schema        int    `json:"schema"`
		Evidence      string `json:"evidence"`
		DurationMS    int64  `json:"durationMs"`
		DeclaredPatch string `json:"declaredPatch,omitempty"`
		DeclaredQueue int    `json:"declaredQueue"`
		EventMatcher  string `json:"eventMatcher"`
	}{"header", 3, "unverified-observation", opts.Duration.Milliseconds(), opts.Patch, opts.Queue, eventMatcher}
	if r.encoder.Encode(header) != nil {
		return r.summary, errors.New("probe write failed")
	}
	start := time.Now()
	run, cancel := context.WithTimeout(ctx, opts.Duration)
	defer cancel()
	for run.Err() == nil {
		o, err := reader.Read(run)
		r.summary.Attempts++
		delay := time.Second
		if err != nil {
			delay = 2 * time.Second
		}
		stop, writeErr := r.sample(time.Since(start).Milliseconds(), o, err)
		if writeErr != nil {
			return r.summary, errors.New("probe write failed")
		}
		if stop != "" {
			r.summary.Reason = stop
			break
		}
		timer := time.NewTimer(delay)
		select {
		case <-run.Done():
		case <-timer.C:
		}
		timer.Stop()
	}
	if r.summary.Reason == "" {
		r.summary.Reason = "duration"
		if ctx.Err() != nil {
			r.summary.Reason = "cancelled"
		}
	}
	if r.encoder.Encode(r.summary) != nil {
		return r.summary, errors.New("probe write failed")
	}
	return r.summary, nil
}

func (r *recorder) sample(elapsed int64, o Observation, err error) (string, error) {
	if err != nil {
		code := "unavailable"
		if errors.Is(err, errInvalid) {
			code = "invalid-response"
		}
		r.failures++
		r.audit.Interrupt()
		stop := ""
		if r.previous != nil && r.failures >= 3 {
			stop = "connection-lost"
		}
		return stop, r.encoder.Encode(struct {
			Type    string `json:"type"`
			Elapsed int64  `json:"elapsedMs"`
			Code    string `json:"code"`
		}{"failure", elapsed, code})
	}
	r.failures = 0
	if r.previous != nil {
		if *o.GameTime.Value < *r.previous.GameTime.Value {
			return "clock-reset", nil
		}
		if o.Mode != r.previous.Mode || *o.MapNumber.Value != *r.previous.MapNumber.Value {
			return "scope-changed", nil
		}
	}
	fresh := make([]Event, 0)
	for _, event := range o.Events {
		if r.seen[event] {
			continue
		}
		if len(r.seen) >= 4096 {
			return "event-limit", nil
		}
		r.seen[event] = true
		fresh = append(fresh, event)
	}
	o.Events = fresh
	check := r.inspect(o, elapsed)
	o.audit = livegame.AuditSample{}
	err = r.encoder.Encode(struct {
		Type        string       `json:"type"`
		Elapsed     int64        `json:"elapsedMs"`
		Observation Observation  `json:"observation"`
		Check       *WindowCheck `json:"participation,omitempty"`
	}{"sample", elapsed, o, check})
	if err == nil {
		if check != nil {
			r.summary.Participation.add(check)
		}
		r.summary.Successes++
		r.cover(o)
		previous := o
		r.previous = &previous
	}
	return "", err
}

func (r *recorder) count(key string, status Status) {
	if r.summary.Coverage[key] == nil {
		r.summary.Coverage[key] = map[Status]int{}
	}
	r.summary.Coverage[key][status]++
}

func (r *recorder) cover(o Observation) {
	r.count("gameTime", o.GameTime.Status)
	r.count("mapNumber", o.MapNumber.Status)
	r.count("currentGold", o.Gold.Status)
	r.count("allPlayers", o.PlayersStatus)
	r.count("events", o.EventsStatus)
	for _, p := range o.Players {
		for key, v := range map[string]Number{"kills": p.Kills, "deaths": p.Deaths, "assists": p.Assists} {
			r.count("player."+key, v.Status)
			r.count(p.Relation+"."+key, v.Status)
		}
		if p.Kills.Status == Present && p.Deaths.Status == Present && p.Assists.Status == Present {
			r.summary.CompleteKDA++
		}
		r.summary.Seats++
		r.count("player.level", p.Level.Status)
		r.count("player.creepScore", p.CreepScore.Status)
		r.count("player.items", p.ItemsStatus)
		r.count(p.Relation+".creepScore", p.CreepScore.Status)
		r.count(p.Relation+".items", p.ItemsStatus)
	}
}
