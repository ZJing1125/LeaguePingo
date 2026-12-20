package liveprobe

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"time"
)

// Review checks the accounting of a single anonymous recording, not the
// provenance of the observations or the authenticity of the declared patch.
func Review(in io.Reader) (Summary, error) {
	return review(in, nil)
}

// ReviewRecording returns only validated scope metadata alongside the summary.
func ReviewRecording(in io.Reader) (Summary, Options, error) {
	var scope Options
	s, err := review(in, &scope)
	return s, scope, err
}

func review(in io.Reader, scope *Options) (Summary, error) {
	invalid := errors.New("incomplete or inconsistent participation report")
	bounded := &io.LimitedReader{R: in, N: (64 << 20) + 1}
	scan := bufio.NewScanner(bounded)
	scan.Buffer(nil, 2<<20)
	var header struct {
		Type, Evidence, DeclaredPatch, EventMatcher string
		Schema, DeclaredQueue                       int
		DurationMS                                  int64
	}
	if !scan.Scan() || json.Unmarshal(scan.Bytes(), &header) != nil ||
		header.Type != "header" || header.Schema != 3 || header.Evidence != "unverified-observation" ||
		header.EventMatcher != "" && header.EventMatcher != eventMatcher ||
		header.DeclaredPatch == "" || (header.DeclaredQueue != 420 && header.DeclaredQueue != 440) ||
		header.DurationMS < 1000 || header.DurationMS > 2700000 {
		return Summary{}, invalid
	}
	options := Options{Patch: header.DeclaredPatch, Queue: header.DeclaredQueue, Duration: time.Duration(header.DurationMS) * time.Millisecond}
	if !options.Valid() {
		return Summary{}, invalid
	}
	var arrivals arrivalAudit
	var stats ParticipationStats
	var attempts, successes int
	var elapsed int64
	var clock float64
	end := 0
	for scan.Scan() {
		var line struct {
			Type        string
			ElapsedMS   *int64
			Observation struct {
				EventsStatus        Status
				Events              []Event
				GameTime, MapNumber Number
				Mode                string
			}
			Participation *WindowCheck
		}
		if json.Unmarshal(scan.Bytes(), &line) != nil {
			return Summary{}, invalid
		}
		if line.Type == "summary" {
			var summary Summary
			if json.Unmarshal(scan.Bytes(), &summary) != nil || summary.Participation == nil || successes == 0 ||
				summary.Successes != successes || summary.Attempts != attempts || summary.Reason == "" {
				return Summary{}, invalid
			}
			p := summary.Participation
			if !sameCounts(p.LastHits, stats.LastHits) || !sameCounts(p.Structures, stats.Structures) || p.Windows != stats.Windows || p.Events != stats.Events || p.Matched != stats.Matched ||
				!maps.Equal(p.Outcomes, stats.Outcomes) || p.Unsupported != 0 || p.MissingRoster < 0 ||
				p.MissingRoster > successes || p.Resets < 0 || p.Resets > successes || scan.Scan() || scan.Err() != nil || bounded.N <= 0 {
				return Summary{}, invalid
			}
			if scope != nil {
				*scope = options
			}
			summary.EventMatcher = header.EventMatcher
			summary.Arrival = arrivals.EventArrival
			return summary, nil
		}
		if line.ElapsedMS == nil || *line.ElapsedMS < elapsed {
			return Summary{}, invalid
		}
		elapsed = *line.ElapsedMS
		attempts++
		if line.Type == "failure" && line.Participation == nil {
			arrivals.started = false
			arrivals.Gaps++
			continue
		}
		o := line.Observation
		if line.Type != "sample" || o.Mode != "CLASSIC" || o.MapNumber.Value == nil || *o.MapNumber.Value != 11 ||
			o.GameTime.Value == nil || *o.GameTime.Value < clock || *o.GameTime.Value > 7*24*3600 {
			return Summary{}, invalid
		}
		successes++
		clock = *o.GameTime.Value
		if !arrivals.observe(clock, o.EventsStatus, o.Events) {
			return Summary{}, invalid
		}
		if c := line.Participation; c != nil {
			if !c.valid(end, int(clock)) {
				return Summary{}, invalid
			}
			end = c.End
			stats.add(c)
		}
	}
	return Summary{}, invalid
}

func (c WindowCheck) valid(last, clock int) bool {
	if c.Start < last || c.End <= c.Start || c.End >= clock || c.End-c.Start < 120 || c.Events < 0 || c.Events > 2048 || c.Matched < 0 || c.Matched > c.Events {
		return false
	}
	if v := c.Structures; v != nil {
		if c.Outcome == "invalid-feed" || v.Windows != 1 || v.Events < 0 || v.Events > 2048 || v.Attributed < 0 || v.Attributed > v.Events ||
			v.MissingAssists < 0 || v.MissingAssists > v.Events-v.Attributed || v.Repeated < 0 || v.Repeated > 2048-v.Events-c.Events {
			return false
		}
	}
	if h := c.LastHits; h != nil {
		if c.Structures == nil || h.Windows != 1 || h.Structures != c.Structures.Events || h.MatchedStructures < 0 || h.MatchedStructures > h.Structures ||
			h.Resources < 0 || h.Resources > 2048 || h.MatchedResources < 0 || h.MatchedResources > h.Resources ||
			h.RepeatedResources < 0 || h.RepeatedResources > 2048-h.Resources-h.Structures-c.Structures.Repeated-c.Events {
			return false
		}
	}
	switch c.Outcome {
	case "consistent":
		return c.Events > 0 && c.Events == c.Matched
	case "quiet", "invalid-feed", "retimed":
		return c.Events == 0
	case "unmatched":
		return c.Matched < c.Events
	case "incomplete-kda", "mismatch":
		return c.Events == c.Matched
	}
	return false
}

func sameCounts[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
