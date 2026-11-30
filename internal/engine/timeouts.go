package engine

import "time"

// Central timeout and budget policy (AR5). Every duration below was an
// inline literal before; the values are unchanged, only moved here and
// named by role, so the relationships between budgets are visible in one
// place instead of scattered across call sites.
//
// Relationships pinned by tests (see timeouts_test.go):
//   - source.BasicProfileBudget + source.MasteryBudget <= queryProfileBudget
//     (the two sub-reads inside one Profile call fit the smallest profile
//     caller budget, 1500ms + 300ms <= 2000ms).
//   - reviewReadinessStep*(maxReviewAttempts-1) <= reviewBudget (the last
//     readiness retry starts at 10s, inside the 15s review window).
//   - scoutPageTimeout stays within [scoutPageFloor, scoutPageCeiling]; the
//     single SGP attempt is capped separately in source (sgpAttemptCap).
const (
	// playerDataFreshness is how long cached player data (profile, history
	// page, rank, timeline, scout stats) counts as fresh. Nine call sites
	// share this one window; a stale entry is re-read, never served.
	playerDataFreshness = 5 * time.Minute

	// phaseReadBudget bounds one Phase read from the poll loop and from
	// champ select. The tighter 2s phaseCheckBudget below is for the
	// preparation / initial-match phase checks, not the poll.
	phaseReadBudget = 5 * time.Second

	// phaseCheckBudget bounds one Phase check during preparation and the
	// initial match. A stale phase here only delays preparation, so it
	// gets the shorter budget.
	phaseCheckBudget = 2 * time.Second

	// nameReadBudget bounds one display-name lookup.
	nameReadBudget = 2 * time.Second

	// rankReadBudget bounds one rank read from the browse path.
	rankReadBudget = 3 * time.Second

	// browseProfileBudget bounds one profile read from the browse path.
	browseProfileBudget = 3 * time.Second

	// queryProfileBudget bounds one profile read from a manual query. It
	// is the smallest profile caller budget, so the Profile sub-budgets
	// (1500ms basic + 300ms mastery, in source) must fit inside it.
	queryProfileBudget = 2 * time.Second

	// preparationNameBudget bounds one display-name lookup during
	// preparation. It is 3s, unlike the 2s nameReadBudget used by the
	// manual name path: preparation reads names while the room is
	// forming and tolerates a slower first answer.
	preparationNameBudget = 3 * time.Second

	// preparationProfileBudget bounds one automatic profile read during
	// preparation, through the scheduler's automatic lane.
	preparationProfileBudget = 3 * time.Second

	// browseHistoryBudget bounds one background history-page fetch started
	// from the browse path.
	browseHistoryBudget = 8 * time.Second

	// wakeDebounce is the delay between a wake signal (lobby / champ
	// select event) and the refresh it triggers, and the value the
	// room event-to-snapshot latency is measured against.
	wakeDebounce = 250 * time.Millisecond

	// inGameRosterPoll is the poll interval while the in-game roster is
	// still incomplete.
	inGameRosterPoll = 2 * time.Second

	// gameStartRosterPoll is the poll interval during GameStart while the
	// roster is incomplete; the phase is only read after the
	// loading-screen roster budget ends.
	gameStartRosterPoll = 5 * time.Second

	// groupingReadBudget bounds one grouping read (two attempts at most).
	groupingReadBudget = 2 * time.Second

	// groupingSessionBudget bounds one whole grouping session.
	groupingSessionBudget = 6 * time.Second

	// historyRecoveryAttemptBudget bounds one history-recovery attempt
	// (at most 6s per attempt, per the recovery policy).
	historyRecoveryAttemptBudget = 6 * time.Second

	// historyRecoveryTaskBudget bounds one background history-recovery task.
	historyRecoveryTaskBudget = 12 * time.Second

	// historyWriteDebounce is the quiet period the history store waits
	// after a wake before writing the cache to disk.
	historyWriteDebounce = 500 * time.Millisecond

	// initialMatchHistoryBudget bounds one history read during the initial
	// match preparation.
	initialMatchHistoryBudget = 4 * time.Second

	// reviewReadinessStep is the spacing between readiness retries in a
	// review (attempt N waits until started + N*step). With at most 3
	// attempts the last retry starts at 10s, inside reviewBudget.
	reviewReadinessStep = 5 * time.Second

	// reviewReadBudget bounds one review fetch.
	reviewReadBudget = 3 * time.Second

	// reviewBudget bounds one whole review task (see reviewState.begin).
	reviewBudget = 15 * time.Second

	// profileRetryCooldown is how long a failed profile read stays cooling
	// before it may be retried.
	profileRetryCooldown = 30 * time.Second

	// preparationHistoryBudget bounds one history read during preparation.
	preparationHistoryBudget = 6 * time.Second

	// preparationDeadline is the window a preparation stays valid for
	// (45s, extended on activity).
	preparationDeadline = 45 * time.Second

	// preparationRetryDelay is how long preparation waits after a phase
	// failure before it may retry.
	preparationRetryDelay = 2 * time.Second

	// querySessionBudget bounds one manual query session, including
	// waiting for a cancelled foreground worker to go idle.
	querySessionBudget = 12 * time.Second

	// scoutSeasonBudget bounds one season read at the start of a scout round.
	scoutSeasonBudget = 3 * time.Second

	// scoutMasteryBudget bounds one champion-mastery read during scouting.
	scoutMasteryBudget = 2 * time.Second

	// scoutPagePace is the historic 150ms spacing between remote scout pages.
	scoutPagePace = 150 * time.Millisecond

	// discoveryThrottle is the minimum gap between client-discovery attempts.
	discoveryThrottle = 10 * time.Second
)

// scoutPageP95Factor is the multiplier applied to the recent SGP page P95
// when computing the adaptive page timeout (BUG-0084 P1-S5): twice the P95,
// never below scoutPageFloor and never above scoutPageCeiling.
const scoutPageP95Factor = 2

// maxReviewAttempts is the number of readiness attempts in a review
// (completeReview). Kept next to reviewReadinessStep so the
// step*(attempts-1) <= reviewBudget relationship stays visible.
const maxReviewAttempts = 3
