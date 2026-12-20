package liveprobe

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

func observation(t *testing.T) Observation {
	t.Helper()
	o, err := Decode([]byte(fixture))
	if err != nil {
		t.Fatal(err)
	}
	return o
}
func newRecorder(out io.Writer) *recorder {
	return &recorder{encoder: json.NewEncoder(out), summary: Summary{Coverage: map[string]map[Status]int{}}, seen: map[Event]bool{}}
}

func TestRecorderDeduplicatesEventsAndRetainsCoverage(t *testing.T) {
	var b bytes.Buffer
	r := newRecorder(&b)
	for i := 0; i < 2; i++ {
		if stop, err := r.sample(int64(i), observation(t), nil); stop != "" || err != nil {
			t.Fatal(stop, err)
		}
	}
	if strings.Count(b.String(), `"name":"DragonKill"`) != 1 || r.summary.Coverage["player.items"][Missing] != 2 || r.summary.Coverage["player.creepScore"][Invalid] != 2 {
		t.Fatal("lost event/coverage accounting")
	}
	if strings.Contains(b.String(), "PRIVATE") {
		t.Fatal("writer leaked identity")
	}
}

func TestRecorderStopsAtResetScopeAndConnectionLoss(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*Observation)
		reason string
	}{
		{"clock", func(o *Observation) { n := 0.0; o.GameTime.Value = &n }, "clock-reset"},
		{"map", func(o *Observation) { n := 12.0; o.MapNumber.Value = &n }, "scope-changed"},
		{"mode", func(o *Observation) { o.Mode = "ARAM" }, "scope-changed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var b bytes.Buffer
			r := newRecorder(&b)
			r.sample(0, observation(t), nil)
			n := b.Len()
			o := observation(t)
			tc.change(&o)
			reason, err := r.sample(1, o, nil)
			if reason != tc.reason || err != nil || b.Len() != n {
				t.Fatal("mixed scopes")
			}
		})
	}
	r := newRecorder(io.Discard)
	r.sample(0, observation(t), nil)
	for i := 0; i < 3; i++ {
		stop, err := r.sample(int64(i), Observation{}, errors.New("PRIVATE"))
		if err != nil || (stop == "connection-lost") != (i == 2) {
			t.Fatal("failed to stop after lost connection")
		}
	}
}

type readerFunc func(context.Context) (Observation, error)

func (f readerFunc) Read(ctx context.Context) (Observation, error) { return f(ctx) }

func TestRecordCancellationAndZeroSuccessAreExplicit(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var b bytes.Buffer
	s, err := Record(ctx, &b, readerFunc(func(context.Context) (Observation, error) {
		t.Fatal("read after cancellation")
		return Observation{}, nil
	}), Options{Duration: time.Second})
	if err != nil || s.Attempts != 0 || s.Reason != "cancelled" || !strings.Contains(b.String(), "unverified-observation") {
		t.Fatal("cancelled evidence")
	}
	ctx, cancel = context.WithCancel(context.Background())
	s, err = Record(ctx, &b, readerFunc(func(context.Context) (Observation, error) { cancel(); return Observation{}, errors.New("PRIVATE") }), Options{Duration: time.Second})
	if err != nil || s.Successes != 0 || s.Attempts != 1 || strings.Contains(b.String(), "PRIVATE") {
		t.Fatal("no-data evidence")
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("PRIVATE-PATH") }

func TestOptionsAndWriterFailures(t *testing.T) {
	for _, o := range []Options{{Duration: time.Millisecond}, {Duration: 46 * time.Minute}, {Duration: time.Second, Patch: "PRIVATE"}, {Duration: time.Second, Queue: -1}} {
		if o.Valid() {
			t.Fatal("invalid options")
		}
	}
	s, err := Record(context.Background(), brokenWriter{}, nil, Options{Duration: time.Second})
	if err == nil || s.Successes != 0 || strings.Contains(err.Error(), "PRIVATE") {
		t.Fatal("write error escaped")
	}
}

func TestRecordWritesOneCompleteAnonymousObservation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var b bytes.Buffer
	s, err := Record(ctx, &b, readerFunc(func(context.Context) (Observation, error) {
		cancel()
		return observation(t), nil
	}), Options{Duration: time.Second, Patch: "16.23", Queue: 420})
	if err != nil || s.Successes != 1 || s.Attempts != 1 || s.Reason != "cancelled" {
		t.Fatal("complete record accounting")
	}
	lines := strings.Split(strings.TrimSpace(b.String()), "\n")
	if len(lines) != 3 || !strings.Contains(lines[0], `"eventMatcher":"game-name-v1"`) || strings.Contains(b.String(), "PRIVATE") {
		t.Fatal("unexpected output")
	}
	for i, kind := range []string{"header", "sample", "summary"} {
		var line struct{ Type string }
		if json.Unmarshal([]byte(lines[i]), &line) != nil || line.Type != kind {
			t.Fatal("report framing")
		}
	}
}
