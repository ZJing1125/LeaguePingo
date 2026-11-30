package guides

import "time"

// Central timeout and cache policy (AR5). Every duration below was an
// inline literal before; the values are unchanged, only moved here and
// named by role.
//
// Relationships pinned by tests (see timeouts_test.go):
//   - defaultFetchTimeout > opggHTTPTimeout (the whole fetch budget must
//     leave room for more than one HTTP round trip; BUG-0072: 8s total,
//     5s per HTTP request).
//   - guideCacheFreshness < guideCacheRetention (a guide is fresh for 6
//     hours and retained for 7 days).
const (
	// defaultFetchTimeout bounds one whole guide fetch (all queries).
	defaultFetchTimeout = 8 * time.Second

	// opggHTTPTimeout bounds one HTTP request to the OP.GG endpoint.
	opggHTTPTimeout = 5 * time.Second

	// guideCacheFreshness is how long a cached guide counts as fresh.
	guideCacheFreshness = 6 * time.Hour

	// selectionDebounce is the delay after a selection change before a
	// guide fetch starts; repeated snapshots never restart it.
	selectionDebounce = 800 * time.Millisecond

	// failureCooldown is how long a failed guide fetch blocks retries
	// for the same query.
	failureCooldown = 30 * time.Second

	// guideCacheRetention is how long a cached guide is kept on disk.
	guideCacheRetention = 7 * 24 * time.Hour
)
