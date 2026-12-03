package windowstate

import (
	"context"
	"testing"
	"time"
)

func gameFixture() (*GameBinding, *gameTarget, *uintptr, *time.Time, *int) {
	target := gameTarget{processKey: processKey{pid: 20, window: 100, created: 200}, rootPID: 10, rootCreated: 100}
	foreground := target.window
	now := time.Unix(100, 0)
	scans := 0
	b := &GameBinding{now: func() time.Time { return now }, ops: gameOps{
		foreground: func() uintptr { return foreground }, hint: func() processKey { return processKey{} },
		resolve: func(uint32, uint64) gameTarget { scans++; return target }, valid: func(t gameTarget) bool { return t == target },
		own: func(h uintptr) bool { return h == 1 }, focus: func(uintptr) bool { return true },
	}}
	return b, &target, &foreground, &now, &scans
}

func TestBoundGameCannotUseAnotherGameOrOldScope(t *testing.T) {
	b, _, fore, _, _ := gameFixture()
	scope := GameScope{Connection: 1, GameID: 7, InGame: true}
	b.Observe(scope)
	b.Refresh(scope, 10, 100)
	_, revision := b.Context()
	if !b.Foreground(scope) || !b.CanInteract(scope, 1, revision) {
		t.Fatal("verified game rejected")
	}
	*fore = 999 // another game can have the same executable name; handle ownership wins
	if b.Foreground(scope) || b.CanInteract(scope, 1, revision) || b.Focus(context.Background(), scope, 1, revision) {
		t.Fatal("foreign game authorized")
	}
	*fore = 1
	if !b.CanInteract(scope, 1, revision) {
		t.Fatal("verified helper interaction rejected")
	}
	if b.CanInteract(scope, 99, revision) {
		t.Fatal("unverified host window accepted")
	}
	newer := scope
	newer.GameID = 8
	b.Observe(newer)
	if b.Ready(scope) || b.Foreground(scope) || b.CanInteract(scope, 1, revision) || b.Focus(context.Background(), scope, 1, revision) {
		t.Fatal("old game context survived")
	}
}

func TestGameResolutionIsBoundedAndInvalidatesReplacedTargets(t *testing.T) {
	b, target, _, now, scans := gameFixture()
	scope := GameScope{Connection: 1, GameID: 7, InGame: true}
	b.Observe(scope)
	b.Refresh(scope, 10, 100)
	_, old := b.Context()
	for range 50 {
		b.Refresh(scope, 10, 100)
	}
	if *scans != 1 {
		t.Fatal("repeated process enumeration")
	}
	nowNext := now.Add(5 * time.Second)
	*now = nowNext
	target.created++
	if _, changed := b.Refresh(scope, 10, 100); !changed {
		t.Fatal("replaced game was not invalidated")
	}
	_, current := b.Context()
	if old == current || b.CanInteract(scope, 1, old) {
		t.Fatal("old interaction authorization survived process restart")
	}
	b.Refresh(scope, 0, 0)
	if b.Ready(scope) {
		t.Fatal("missing LCU root retained target")
	}
}

func TestValidTargetDoesNotRescanForAnotherForeground(t *testing.T) {
	b, _, _, _, scans := gameFixture()
	scope := GameScope{Connection: 1, InGame: true}
	b.Observe(scope)
	b.Refresh(scope, 10, 100)
	b.ops.hint = func() processKey { return processKey{pid: 21, window: 101, created: 201} }
	b.Refresh(scope, 10, 100)
	b.Refresh(scope, 10, 100)
	if *scans != 1 {
		t.Fatal("foreground switching caused repeated process enumeration")
	}
}

func TestMissingTargetRetriesOnceForANewForeground(t *testing.T) {
	b, target, _, _, scans := gameFixture()
	scope := GameScope{Connection: 1, InGame: true}
	found := false
	b.ops.resolve = func(uint32, uint64) gameTarget {
		*scans++
		if found {
			return *target
		}
		return gameTarget{}
	}
	b.Observe(scope)
	b.Refresh(scope, 10, 100)
	found = true
	b.ops.hint = func() processKey { return processKey{pid: 20, window: 100, created: 200} }
	b.Refresh(scope, 10, 100)
	b.Refresh(scope, 10, 100)
	if *scans != 2 || !b.Ready(scope) {
		t.Fatal("new game did not get one immediate retry")
	}
}

func TestLateGameResolutionCannotEnterAnotherConnection(t *testing.T) {
	b, target, _, _, _ := gameFixture()
	scope := GameScope{Connection: 1, GameID: 7, InGame: true}
	b.Observe(scope)
	entered, release := make(chan struct{}), make(chan struct{})
	b.ops.resolve = func(uint32, uint64) gameTarget { close(entered); <-release; return *target }
	done := make(chan gameTarget, 1)
	go func() { got, _ := b.Refresh(scope, 10, 100); done <- got }()
	<-entered
	next := scope
	next.Connection = 2
	b.Observe(next)
	close(release)
	if got := <-done; got.window != 0 || b.Ready(next) {
		t.Fatal("late target crossed source context")
	}
}

func TestFocusNeverStealsAfterAltTabOrScopeChange(t *testing.T) {
	for _, change := range []string{"foreground", "scope", "identity"} {
		t.Run(change, func(t *testing.T) {
			b, target, fore, _, _ := gameFixture()
			scope := GameScope{Connection: 1, GameID: 7, InGame: true}
			b.Observe(scope)
			b.Refresh(scope, 10, 100)
			_, rev := b.Context()
			*fore = 1
			checks, calls := 0, 0
			b.ops.focus = func(uintptr) bool { calls++; return true }
			b.ops.valid = func(g gameTarget) bool {
				checks++
				if checks == 2 {
					switch change {
					case "foreground":
						*fore = 999
					case "scope":
						s := scope
						s.GameID = 8
						b.Observe(s)
					case "identity":
						return false
					}
				}
				return g == *target
			}
			if b.Focus(context.Background(), scope, 1, rev) || calls != 0 {
				t.Fatal("stale focus request reached native focus")
			}
		})
	}
	b, _, fore, _, _ := gameFixture()
	scope := GameScope{Connection: 1, GameID: 7, InGame: true}
	b.Observe(scope)
	b.Refresh(scope, 10, 100)
	_, rev := b.Context()
	*fore = 1
	calls := 0
	b.ops.focus = func(h uintptr) bool { calls++; return h == 100 }
	if !b.Focus(context.Background(), scope, 1, rev) || calls != 1 {
		t.Fatal("valid own-HUD return failed")
	}
}

func TestInactiveOrUnknownRootNeverReadsNativeState(t *testing.T) {
	b, _, _, _, _ := gameFixture()
	b.ops.hint = func() processKey { t.Fatal("unnecessary foreground query"); return processKey{} }
	b.ops.resolve = func(uint32, uint64) gameTarget { t.Fatal("unnecessary process enumeration"); return gameTarget{} }
	idle := GameScope{Connection: 1}
	b.Observe(idle)
	b.Refresh(idle, 10, 100)
	idle.InGame = true
	b.Observe(idle)
	b.Refresh(idle, 0, 0)
}

func TestCanceledFocusDoesNotReachNativeWindow(t *testing.T) {
	b, target, fore, _, _ := gameFixture()
	scope := GameScope{Connection: 1, GameID: 7, InGame: true}
	b.Observe(scope)
	b.Refresh(scope, 10, 100)
	_, rev := b.Context()
	*fore = 1
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	b.ops.valid = func(g gameTarget) bool { cancel(); return g == *target }
	b.ops.focus = func(uintptr) bool { calls++; return true }
	if b.Focus(ctx, scope, 1, rev) || calls != 0 {
		t.Fatal("canceled close stole focus")
	}
}
