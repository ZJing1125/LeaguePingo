package lcu

import "time"

// Central timeout policy (AR5). Every duration below was an inline literal
// before; the values are unchanged, only moved here and named by role.
const (
	// httpTimeout bounds one LCU REST request.
	httpTimeout = 5 * time.Second

	// dialBudget bounds one websocket dial to the local client.
	dialBudget = 5 * time.Second

	// writeBudget bounds one websocket write (one event subscription).
	writeBudget = 3 * time.Second
)
