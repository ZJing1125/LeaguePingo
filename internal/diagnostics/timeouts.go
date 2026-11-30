package diagnostics

import "time"

// Central timeout policy (AR5). The value below was an inline literal
// before; it is unchanged, only moved here and named.
const (
	// spanExpiry is how long a response span may live unacknowledged
	// before it is dropped as unobserved.
	spanExpiry = 3 * time.Minute
)
