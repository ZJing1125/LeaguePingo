package liveprobe

import "time"

// These counts concern sealed, non-overlapping windows only. No per-seat
// identifiers, relationship graphs or attribution details enter the report.
type StructureCounts struct {
	Windows        int `json:"windows"`
	Events         int `json:"events"`
	Attributed     int `json:"attributed"`
	MissingAssists int `json:"missingAssists"`
	Repeated       int `json:"repeated"`
}

func (stats *ParticipationStats) AddStructures(c *StructureCounts) {
	if c == nil {
		return
	}
	if stats.Structures == nil {
		stats.Structures = &StructureCounts{}
	}
	v := stats.Structures
	v.Windows += c.Windows
	v.Events += c.Events
	v.Attributed += c.Attributed
	v.MissingAssists += c.MissingAssists
	v.Repeated += c.Repeated
}

// A uniquely matched last hit requires no assist list and is independent of
// full structure attribution. Track its own denominator for mixed report sets.
type LastHitCounts struct {
	Windows           int `json:"windows"`
	Resources         int `json:"resources"`
	MatchedResources  int `json:"matchedResources"`
	RepeatedResources int `json:"repeatedResources"`
	Structures        int `json:"structures"`
	MatchedStructures int `json:"matchedStructures"`
}

func (stats *ParticipationStats) AddLastHits(c *LastHitCounts) {
	if c == nil {
		return
	}
	if stats.LastHits == nil {
		stats.LastHits = &LastHitCounts{}
	}
	v := stats.LastHits
	v.Windows += c.Windows
	v.Resources += c.Resources
	v.MatchedResources += c.MatchedResources
	v.RepeatedResources += c.RepeatedResources
	v.Structures += c.Structures
	v.MatchedStructures += c.MatchedStructures
}

type ParticipationStats struct {
	LastHits      *LastHitCounts   `json:"lastHits,omitempty"`
	Structures    *StructureCounts `json:"structures,omitempty"`
	Unsupported   int              `json:"unsupportedFrames"`
	MissingRoster int              `json:"missingRosterFrames"`
	Resets        int              `json:"continuityResets"`
	Windows       int              `json:"windows"`
	Events        int              `json:"events"`
	Matched       int              `json:"matched"`
	Outcomes      map[string]int   `json:"outcomes"`
}

type WindowCheck struct {
	LastHits   *LastHitCounts   `json:"lastHits,omitempty"`
	Structures *StructureCounts `json:"structures,omitempty"`
	Start      int              `json:"startSec"`
	End        int              `json:"endSec"`
	Events     int              `json:"events"`
	Matched    int              `json:"matched"`
	Outcome    string           `json:"outcome"`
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
	check := &WindowCheck{Start: result.Start, End: result.End, Events: result.Events, Matched: result.Matched, Outcome: result.Outcome}
	if result.Outcome != "invalid-feed" {
		check.LastHits = &LastHitCounts{Windows: 1, Resources: result.Resources, MatchedResources: result.ResourceHits,
			RepeatedResources: result.RepeatedResources, Structures: result.Structures, MatchedStructures: result.StructureHits}
		check.Structures = &StructureCounts{Windows: 1, Events: result.Structures, Attributed: result.Attributed, MissingAssists: result.MissingAssists, Repeated: result.Repeated}
	}
	return check
}

func (stats *ParticipationStats) add(result *WindowCheck) {
	stats.AddStructures(result.Structures)
	stats.AddLastHits(result.LastHits)
	stats.Windows++
	stats.Events += result.Events
	stats.Matched += result.Matched
	if stats.Outcomes == nil {
		stats.Outcomes = make(map[string]int)
	}
	stats.Outcomes[result.Outcome]++
}
