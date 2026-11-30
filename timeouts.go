package main

import "time"

// Central timeout policy for the desktop shell (AR5). Every duration below
// was an inline literal before; the values are unchanged, only moved here
// and named by role.
const (
	// offlineSmokeQuitDelay is how long the offline smoke run stays up
	// before it quits itself.
	offlineSmokeQuitDelay = 35 * time.Second

	// windowEventDebounce collapses a burst of native move/resize events
	// into one client-frame read.
	windowEventDebounce = 35 * time.Millisecond

	// companionReconcileDelay is the default interval between companion
	// (overlay/sidebar) reconciliations.
	companionReconcileDelay = 8 * time.Second

	// companionReconcileFastDelay is the reconcile interval while the
	// companion is visible in pregame or in game.
	companionReconcileFastDelay = 2 * time.Second
)
