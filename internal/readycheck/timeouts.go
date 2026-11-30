package readycheck

import "time"

// Central timeout policy (AR5). Every duration below was an inline literal
// before; the values are unchanged, only moved here and named by role.
// The 15-second action window (BUG-0069) is never extended: the probe
// cadence and the retry delay fit inside it.
const (
	// probeInterval is the fastest the ready-check phase is re-read
	// (250ms); the countdown also never schedules sooner than this.
	probeInterval = 250 * time.Millisecond

	// actionWindow is the whole accept action window (15s). A run that
	// started longer ago than this is failed, and the action lane is
	// permitted for the same window with at most 3 attempts.
	actionWindow = 15 * time.Second

	// requestBudget bounds one phase / ready-check / accept read.
	requestBudget = 800 * time.Millisecond

	// retryDelay is the pause before the next read after a failed or
	// still-pending ready-check.
	retryDelay = 500 * time.Millisecond
)
