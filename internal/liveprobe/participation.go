package liveprobe

import "time"

// These counts concern sealed, non-overlapping windows only. No per-seat
// identifiers, relationship graphs or attribution details enter the report.
type ParticipationStats struct {
	Unsupported   int            `json:"unsupportedFrames"`
	MissingRoster int            `json:"missingRosterFrames"`
	Resets        int            `json:"continuityResets"`
	Windows       int            `json:"windows"`
	Events        int            `json:"events"`
	Matched       int            `json:"matched"`
	Outcomes      map[string]int `json:"outcomes"`
}

type WindowCheck struct {
	Start   int    `json:"startSec"`
	End     int    `json:"endSec"`
	Events  int    `json:"events"`
	Matched int    `json:"matched"`
	Outcome string `json:"outcome"`
}

func (r *recorder) inspect(o Observation, elapsed int64) *WindowCheck {
	stats := r.summary.Participation
	if stats == nil {
		return nil
	}
	if o.Mode != "CLASSIC" || *o.MapNumber.Value != 11 {
		stats.Unsupported++
		return nil
	}
	result := r.audit.Observe(o.audit, *o.GameTime.Value, r.patch, time.UnixMilli(elapsed))
	if result.MissingRoster {
		stats.MissingRoster++
	}
	if result.Reset {
		stats.Resets++
	}
	if !result.Closed {
		return nil
	}
	return &WindowCheck{result.Start, result.End, result.Events, result.Matched, result.Outcome}
}

func (stats *ParticipationStats) add(result *WindowCheck) {
	stats.Windows++
	stats.Events += result.Events
	stats.Matched += result.Matched
	if stats.Outcomes == nil {
		stats.Outcomes = make(map[string]int)
	}
	stats.Outcomes[result.Outcome]++
}
