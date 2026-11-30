package core

import "time"

// Central window policy (AR5). Every duration below was an inline literal
// before; the values are unchanged, only moved here and named by role.
//
// SampleWindow and TwelveHourWindow are exported because the engine applies
// the same domain rules when it prepares scout samples; there is one
// 30-day window and one 12-hour window for the whole product, not one per
// package.
const (
	// SampleWindow is the look-back for the analysis and scout samples:
	// matches from the last 30 days (BUG-0159/0164).
	SampleWindow = 30 * 24 * time.Hour

	// TwelveHourWindow is the 12-hour coverage boundary in scout
	// progress: a full 12-hour range needs a record reaching its start.
	TwelveHourWindow = 12 * time.Hour

	// playedAtFutureTolerance is how far into the future a playedAt
	// timestamp may be before it is treated as invalid (clock skew).
	playedAtFutureTolerance = 24 * time.Hour
)
