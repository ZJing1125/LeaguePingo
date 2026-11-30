package source

import "time"

// Central timeout and budget policy (AR5). Every duration below was an
// inline literal before; the values are unchanged, only moved here and
// named by role.
//
// Two constants are exported because the engine pins a cross-package
// invariant against them (see internal/engine/timeouts_test.go):
// BasicProfileBudget + ProfileMasteryBudget <= the smallest profile
// caller budget (1500ms + 300ms <= 2000ms).
const (
	// BasicProfileBudget bounds the basic-profile read inside Profile
	// (summoner lookup plus the optional local icon).
	BasicProfileBudget = 1500 * time.Millisecond

	// ProfileMasteryBudget bounds the champion-mastery read inside
	// Profile. It runs after the basic read, under the same caller
	// budget, so the two must fit together (see the note above).
	ProfileMasteryBudget = 300 * time.Millisecond

	// masteryCacheFreshness is how long cached champion-mastery data
	// counts as fresh.
	masteryCacheFreshness = 5 * time.Minute

	// historyQueueVerifyBudget bounds one history-queue verification
	// (2400 only): identity plus the sampled pages it checks.
	historyQueueVerifyBudget = 45 * time.Second

	// matchReadBudget bounds one LCU match-history read (game detail or
	// game timeline).
	matchReadBudget = 2 * time.Second

	// quantileSampleBudget bounds one whole quantile-sampling run: it
	// reads up to four pages per target across the sampled accounts.
	quantileSampleBudget = 90 * time.Second

	// quantilePageBudget bounds one SGP page read during quantile sampling.
	quantilePageBudget = 6 * time.Second

	// quantileHistoryPageBudget bounds one HistoryPage read during
	// quantile sampling (two pages at most per target).
	quantileHistoryPageBudget = 5 * time.Second

	// sgpHTTPSafetyNet is the SGP HTTP client's hard timeout. It sits
	// above the adaptive page ceiling (8s); every caller still passes
	// its own shorter budget, so this only catches a hung transport.
	sgpHTTPSafetyNet = 9 * time.Second

	// sgpTokenLifetime is how long a fetched SGP token (regular or
	// league) is reused before it is refreshed.
	sgpTokenLifetime = 2 * time.Minute

	// sharedHistoryBudget bounds one shared history flight: concurrent
	// readers for the same key share the single in-flight load.
	sharedHistoryBudget = 8 * time.Second
)
