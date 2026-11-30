package settings

// ValidAutoAcceptDelay reports whether seconds is an allowed auto-accept
// delay. The accepted values are exactly the ones the UI offers (0, 1, 3, 5
// seconds); anything else falls back to the 1-second default on load and is
// rejected by Configure. Moved here from readycheck so the settings package
// no longer imports the feature packages it validates (AR11).
func ValidAutoAcceptDelay(seconds int) bool {
	return seconds == 0 || seconds == 1 || seconds == 3 || seconds == 5
}

// ValidAutoQueueDelay reports whether seconds is an allowed auto-queue
// delay. The accepted values are exactly the ones the UI offers (5, 10, 15,
// 20 seconds); anything else falls back to the 10-second default on load and
// is rejected by Configure. Moved here from postgame for the same reason.
func ValidAutoQueueDelay(seconds int) bool {
	return seconds == 5 || seconds == 10 || seconds == 15 || seconds == 20
}
