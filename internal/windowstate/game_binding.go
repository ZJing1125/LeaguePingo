package windowstate

import (
	"context"
	"sync"
	"time"
)

// GameScope is a backend context, not proof of native process ownership.
type GameScope struct {
	Connection uint64
	GameID     int64
	InGame     bool
}

type gameTarget struct {
	processKey
	rootPID     uint32
	rootCreated uint64
}

type gameOps struct {
	foreground func() uintptr
	hint       func() processKey
	resolve    func(uint32, uint64) gameTarget
	valid      func(gameTarget) bool
	own        func(uintptr) bool
	focus      func(uintptr) bool
}

// GameBinding owns one scoped target. OS reads happen outside its mutex;
// revisions reject late reads after a scope change or a competing capture.
type GameBinding struct {
	mu          sync.Mutex
	scope        GameScope
	revision     uint64
	target       gameTarget
	clientTarget gameTarget
	checked      time.Time
	hint        processKey
	root        processKey
	readVersion uint64
	ops         gameOps
	now         func() time.Time
}

func NewGameBinding() *GameBinding { return &GameBinding{ops: nativeGameOps(), now: time.Now} }

func (b *GameBinding) Context() (GameScope, uint64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.scope, b.revision
}

func (b *GameBinding) Observe(scope GameScope) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.scope == scope {
		return false
	}
	b.scope, b.target, b.clientTarget, b.root, b.hint = scope, gameTarget{}, gameTarget{}, processKey{}, processKey{}
	b.checked = time.Time{}
	b.revision++
	b.readVersion++
	return true
}

func (b *GameBinding) snapshot(scope GameScope) (gameTarget, uint64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.scope != scope || !scope.InGame || scope.Connection == 0 {
		return gameTarget{}, b.revision
	}
	return b.target, b.revision
}

func (b *GameBinding) current(scope GameScope, target gameTarget, revision uint64) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.scope == scope && b.revision == revision && b.target == target
}

func (b *GameBinding) Refresh(scope GameScope, rootPID uint32, rootCreated uint64) (gameTarget, bool) {
	b.mu.Lock()
	if b.scope != scope || !scope.InGame || scope.Connection == 0 {
		b.mu.Unlock()
		return gameTarget{}, false
	}
	if rootPID == 0 || rootCreated == 0 {
		changed := b.target.window != 0
		b.target = gameTarget{}
		b.root, b.hint, b.checked = processKey{}, processKey{}, time.Time{}
		if changed {
			b.revision++
		}
		b.readVersion++
		b.mu.Unlock()
		return gameTarget{}, changed
	}
	old, revision, root := b.target, b.revision, processKey{pid: rootPID, created: rootCreated}
	checked, previousHint, previousRoot := b.checked, b.hint, b.root
	b.readVersion++
	readVersion := b.readVersion
	b.mu.Unlock()
	now, hint := b.now(), b.ops.hint()
	age := now.Sub(checked)
	valid := old.window != 0 && old.rootPID == rootPID && old.rootCreated == rootCreated && b.ops.valid(old)
	scan := checked.IsZero() || age < 0 || age >= accessRefresh || root != previousRoot || !valid && hint.pid != 0 && hint != previousHint
	target := old
	if scan {
		target = b.ops.resolve(rootPID, rootCreated)
	} else if !valid {
		target = gameTarget{}
	}
	if scan && target.window != 0 && (!b.ops.valid(target) || target.rootPID != rootPID || target.rootCreated != rootCreated) {
		target = gameTarget{}
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.scope != scope || b.revision != revision || b.readVersion != readVersion {
		return gameTarget{}, false
	}
	changed := target != b.target
	if changed {
		b.revision++
	}
	b.target, b.root = target, root
	if hint.pid != 0 {
		b.hint = hint
	}
	if scan {
		b.checked = now
	}
	return target, changed
}

func (b *GameBinding) Ready(scope GameScope) bool {
	target, _ := b.snapshot(scope)
	return target.window != 0
}

func (b *GameBinding) Foreground(scope GameScope) bool {
	target, revision := b.snapshot(scope)
	if target.window == 0 || b.ops.foreground() != target.window || !b.ops.valid(target) {
		return false
	}
	return b.ops.foreground() == target.window && b.current(scope, target, revision)
}

// CanInteract accepts only the bound game or a verified host window. It never
// authorizes an unrelated desktop/game foreground, even if it has the same name.
func (b *GameBinding) CanInteract(scope GameScope, own uintptr, expected uint64) bool {
	target, revision := b.snapshot(scope)
	if revision != expected || target.window == 0 || !b.ops.own(own) || !b.ops.valid(target) {
		return false
	}
	foreground := b.ops.foreground()
	return (foreground == target.window || foreground == own) && b.current(scope, target, revision)
}

func (b *GameBinding) Focus(ctx context.Context, scope GameScope, own uintptr, expected uint64) bool {
	if ctx.Err() != nil {
		return false
	}
	target, revision := b.snapshot(scope)
	if revision != expected || target.window == 0 || !b.ops.own(own) || !b.ops.valid(target) {
		return false
	}
	foreground := b.ops.foreground()
	if foreground == target.window {
		return b.current(scope, target, revision)
	}
	if foreground != own || !b.current(scope, target, revision) {
		return false
	}
	// Native validation may take time; Alt+Tab must win over an old close request.
	if !b.ops.valid(target) || b.ops.foreground() != own || !b.current(scope, target, revision) || ctx.Err() != nil {
		return false
	}
	return b.ops.focus(target.window)
}
