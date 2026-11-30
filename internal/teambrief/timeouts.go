package teambrief

import "time"

// Central timeout policy (AR5). Every duration below was an inline literal
// before; the values are unchanged, only moved here and named by role.
const (
	// briefWait is the default wait before a brief is sent: the
	// champ-select hard timeout (8s, BUG-0164).
	briefWait = 8 * time.Second

	// chatPollInterval is how often the chat room is polled while
	// discovering the conversation to send the brief to.
	chatPollInterval = 750 * time.Millisecond

	// chatDiscoveryFloor is the minimum budget for chat discovery, even
	// if briefWait were shortened: discovery runs for at least 8s, or
	// wait+3s, whichever is longer.
	chatDiscoveryFloor = 8 * time.Second

	// chatDiscoveryExtra is the extra time chat discovery gets beyond
	// the brief wait: discovery runs for wait+3s when that exceeds the
	// floor, so the room is found before the brief is due.
	chatDiscoveryExtra = 3 * time.Second

	// briefSendBudget bounds one brief send request.
	briefSendBudget = 4 * time.Second
)
