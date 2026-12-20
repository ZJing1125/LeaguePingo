package liveprobe

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"time"
)

const (
	matchSchema = 4
	waitBudget  = time.Hour
	matchBudget = 2 * time.Hour
	lossBudget  = 45 * time.Second
)

type matchHeader struct {
	Schema  int    `json:"schema"`
	Matcher string `json:"matcher"`
	Queue   int    `json:"declaredQueue"`
	Patch   string `json:"declaredPatch"`
}

func (h matchHeader) valid() bool {
	return h.Schema == matchSchema && h.Matcher == eventMatcher && (h.Queue == 420 || h.Queue == 440) && h.Patch != "" &&
		(Options{Duration: time.Second, Patch: h.Patch, Queue: h.Queue}).Valid()
}

type matchLine struct {
	Elapsed     int64        `json:"elapsedMs"`
	ReadMS      int64        `json:"readMs,omitempty"`
	Failure     string       `json:"failure,omitempty"`
	Observation *Observation `json:"observation,omitempty"`
	Links       *links       `json:"links,omitempty"`
	Check       *WindowCheck `json:"check,omitempty"`
	End         string       `json:"end,omitempty"`
	Samples     int          `json:"samples,omitempty"`
}
type matchRecorder struct {
	recorder
	z           *gzip.Writer
	feed        *[]linkEvent
	first, last time.Duration
}

func startMatch(out io.Writer, patch string, queue int) (*matchRecorder, error) {
	h := matchHeader{matchSchema, eventMatcher, queue, patch}
	if !h.valid() {
		return nil, errors.New("invalid ranked match settings")
	}
	z, err := gzip.NewWriterLevel(out, gzip.BestSpeed)
	if err != nil {
		return nil, err
	}
	r := &matchRecorder{z: z}
	r.patch = patch
	r.encoder = json.NewEncoder(z)
	r.summary.Participation = &ParticipationStats{}
	if err = r.encoder.Encode(h); err == nil {
		err = z.Flush()
	}
	if err != nil {
		return nil, err
	}
	return r, nil
}

func (r *matchRecorder) write(line matchLine) error {
	if err := r.encoder.Encode(line); err != nil {
		return err
	}
	// A forced exit can leave a partial gzip stream. Only completed lines
	// are recoverable, and a missing footer never passes verification.
	return r.z.Flush()
}

func (r *matchRecorder) accept(elapsed, latency time.Duration, o Observation, l links, readErr error) (string, error) {
	row := matchLine{Elapsed: elapsed.Milliseconds(), ReadMS: latency.Milliseconds()}
	// Loading screens may briefly expose an incomplete clock or unknown mode.
	if readErr == nil && o.Mode == "unknown" {
		readErr = errInvalid
	}
	if readErr != nil {
		if r.previous == nil {
			if elapsed >= waitBudget {
				return "no-game", nil
			}
			return "", nil
		}
		r.audit.Interrupt()
		r.feed = nil
		row.Failure = "unavailable"
		if errors.Is(readErr, errInvalid) {
			row.Failure = "invalid-response"
		}
		if elapsed-r.last >= lossBudget {
			return "connection-lost", r.write(row)
		}
		return "", r.write(row)
	}
	if o.Mode != "CLASSIC" || o.MapNumber.Value == nil || *o.MapNumber.Value != 11 {
		return "unsupported-mode", nil
	}
	if r.previous == nil {
		r.first = elapsed
	} else if *o.GameTime.Value < *r.previous.GameTime.Value {
		return "clock-reset", nil
	}
	r.last = elapsed
	ended := false
	for _, e := range o.Events {
		if e.Name == "GameEnd" {
			ended = true
		}
	}
	if l.Feed != nil && reflect.DeepEqual(r.feed, l.Feed) {
		l.Feed = nil
	} else {
		r.feed = l.Feed
	}
	// The feed, including its complete event order and revisions, is
	// already in links. Do not duplicate event objects in every second.
	if !l.Invalid {
		o.Events = nil
	}
	row.Check = r.inspect(o, row.Elapsed)
	row.Observation = &o
	row.Links = &l
	if err := r.write(row); err != nil {
		return "", err
	}
	r.summary.Successes++
	r.previous = &o
	if ended {
		return "game-end", nil
	}
	if elapsed-r.first >= matchBudget {
		return "time-limit", nil
	}
	return "", nil
}

func (r *matchRecorder) finish(elapsed time.Duration, reason string) error {
	if err := r.write(matchLine{Elapsed: elapsed.Milliseconds(), End: reason, Samples: r.summary.Successes}); err != nil {
		return err
	}
	return r.z.Close()
}

// RecordMatch waits for one game without spending its sampling budget in lobby.
// It shares the ordinary probe's fixed local GET, timeout and response cap.
func RecordMatch(ctx context.Context, out io.Writer, c *Client, patch string, queue int, started func()) (string, error) {
	r, err := startMatch(out, patch, queue)
	if err != nil {
		return "", err
	}
	start := time.Now()
	stop := ""
	for stop == "" && ctx.Err() == nil {
		var fields links
		before := time.Now()
		o, readErr := c.read(ctx, &fields)
		if ctx.Err() != nil {
			break
		}
		first := r.previous == nil
		stop, err = r.accept(time.Since(start), time.Since(before), o, fields, readErr)
		if err != nil {
			return "", err
		}
		if first && r.previous != nil && started != nil {
			started()
		}
		if stop != "" {
			break
		}
		delay := time.Second
		if readErr != nil {
			delay = 2 * time.Second
		}
		select {
		case <-ctx.Done():
		case <-time.After(delay):
		}
	}
	if stop == "" {
		stop = "cancelled"
	}
	return stop, r.finish(time.Since(start), stop)
}
