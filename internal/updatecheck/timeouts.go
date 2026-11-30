package updatecheck

import "time"

// Central HTTP timeout policy (AR5). Both values were inline literals
// before; they are unchanged, only moved here and named by role.
const (
	// checkHTTPTimeout bounds one release-check request (downloads.json
	// or the GitHub Releases API).
	checkHTTPTimeout = 5 * time.Second

	// updaterHTTPTimeout bounds one updater request (the full update
	// flow, which may follow the COS mirror and GitHub).
	updaterHTTPTimeout = 8 * time.Second
)
