package updatecheck

import "time"

// Central HTTP timeout policy (AR5). The value was an inline literal
// before; it is unchanged, only moved here and named by role.
const (
	// updaterHTTPTimeout bounds one updater request (the full update
	// flow, which may follow the COS mirror and GitHub).
	updaterHTTPTimeout = 8 * time.Second
)
