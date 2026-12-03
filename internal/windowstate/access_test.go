package windowstate

import (
	"sync"
	"testing"
	"time"
)

func TestAccessQueriesAreBoundedAndInvalidateOnWindowOrPIDChange(t *testing.T) {
	now := time.Unix(100, 0)
	calls := 0
	r := accessReader{now: func() time.Time { return now }, query: func(uint32) Elevation { calls++; return ElevationStandard }}
	key := processKey{pid: 10, window: 20}
	for range 100 {
		if r.read(2, key) != ElevationStandard {
			t.Fatal("lost known status")
		}
	}
	if calls != 1 {
		t.Fatalf("polled token %d times", calls)
	}
	now = now.Add(6 * time.Second)
	r.read(2, key)
	if calls != 2 {
		t.Fatal("expired access was not refreshed")
	}
	r.read(2, processKey{pid: 10, window: 21})
	r.read(2, processKey{pid: 11, window: 21})
	if calls != 4 {
		t.Fatal("new process/window reused stale status")
	}
	now = now.Add(-time.Hour)
	r.read(2, processKey{pid: 11, window: 21})
	if calls != 5 {
		t.Fatal("clock rollback extended cache indefinitely")
	}
	r.read(2, processKey{})
	if calls != 5 {
		t.Fatal("missing process triggered token I/O")
	}
}

func TestUnknownAccessIsCachedButNeverClassifiedAsStandard(t *testing.T) {
	queries := 0
	r := accessReader{now: time.Now, query: func(pid uint32) Elevation {
		queries++
		if pid == 1 {
			return ElevationStandard
		}
		if pid == 2 {
			return ElevationElevated
		}
		return ElevationUnknown
	}}
	for range 10 {
		a := r.snapshot(processKey{pid: 1}, processKey{}, processKey{pid: 3})
		if a.Game != ElevationUnknown || a.ElevationMismatch {
			t.Fatal("failed read manufactured a privilege claim")
		}
	}
	if queries != 2 {
		t.Fatal("failed token reads retried at frame rate")
	}
	if a := r.snapshot(processKey{pid: 1}, processKey{}, processKey{pid: 2}); !a.ElevationMismatch {
		t.Fatal("known game elevation mismatch was omitted")
	}
	if a := r.snapshot(processKey{pid: 2}, processKey{}, processKey{pid: 1}); a.ElevationMismatch {
		t.Fatal("higher helper misclassified as lower")
	}
	if a := r.snapshot(processKey{pid: 1}, processKey{}, processKey{}); a.Game != ElevationUnknown || a.ElevationMismatch {
		t.Fatal("lost target retained the previous mismatch")
	}
}

func TestConcurrentReadersShareOneTokenObservation(t *testing.T) {
	now := time.Now()
	calls := 0
	r := accessReader{now: func() time.Time { return now }, query: func(uint32) Elevation { calls++; return ElevationElevated }}
	var workers sync.WaitGroup
	for range 32 {
		workers.Go(func() { r.read(1, processKey{pid: 1, window: 2}) })
	}
	workers.Wait()
	if calls != 1 {
		t.Fatal("concurrent capture duplicated token queries")
	}
}

func TestClientAccessInvalidatesOnReusedProcessAndWindowIdentity(t *testing.T) {
	calls := 0
	r := accessReader{now: time.Now, query: func(uint32) Elevation {
		calls++
		if calls == 1 {
			return ElevationElevated
		}
		return ElevationStandard
	}}
	first := processKey{pid: 42, window: 50, created: 100}
	if r.read(1, first) != ElevationElevated {
		t.Fatal("initial status")
	}
	second := first
	second.created = 200
	if r.read(1, second) != ElevationStandard || calls != 2 {
		t.Fatal("reused PID/window retained old elevation")
	}
}
