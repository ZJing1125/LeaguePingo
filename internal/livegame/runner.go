package livegame

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"leaguepingo/internal/core"
)

type Reader interface {
	Read(context.Context) (Raw, error)
}

type Runner struct {
	mu         sync.Mutex
	reader     Reader
	emit       func(string, any)
	parent     context.Context
	cancel     context.CancelFunc
	connection uint64
	game       int64
	queue      int
	generation uint64
	seq        uint64
	last       string
	latest     Snapshot
	workers    sync.WaitGroup
	closed     bool
}

func NewRunner(ctx context.Context, reader Reader, emit func(string, any)) *Runner {
	return &Runner{reader: reader, emit: emit, parent: ctx}
}

func (r *Runner) Observe(s core.Snapshot) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return
	}
	active := s.Connected && s.GameID > 0 && (s.Phase == "GameStart" || s.Phase == "InProgress")
	if !active && r.cancel == nil && r.game == 0 && r.last != "" {
		return
	}
	if active && r.cancel != nil && r.connection == s.ConnectionID && r.game == s.GameID && r.queue == s.QueueID {
		return
	}
	if r.cancel != nil {
		r.cancel()
		r.cancel = nil
	}
	r.generation++
	r.last = ""
	if !active {
		r.game = 0
		r.publishLocked(Snapshot{Status: "idle", Mode: "other", Timers: []ObjectiveCard{}, RulesStatus: "unverified"})
		return
	}
	r.connection, r.game, r.queue = s.ConnectionID, s.GameID, s.QueueID
	ctx, cancel := context.WithCancel(r.parent)
	r.cancel = cancel
	r.workers.Add(1)
	go r.run(ctx, r.generation, s.QueueID)
}

func (r *Runner) run(ctx context.Context, generation uint64, queue int) {
	defer r.workers.Done()
	for ctx.Err() == nil {
		raw, err := r.reader.Read(ctx)
		s := Snapshot{Status: "unavailable", Mode: "other", Timers: []ObjectiveCard{}, RulesStatus: "unverified"}
		if err == nil {
			s = normalize(raw, queue, nil)
		}
		r.mu.Lock()
		if ctx.Err() != nil || generation != r.generation {
			r.mu.Unlock()
			return
		}
		r.publishLocked(s)
		r.mu.Unlock()
		delay := time.Second
		if err != nil {
			delay = 2 * time.Second
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func (r *Runner) publishLocked(s Snapshot) {
	data, _ := json.Marshal(s)
	if string(data) == r.last {
		return
	}
	r.last = string(data)
	r.seq++
	s.Seq = r.seq
	r.latest = s
	r.emit("live.snapshot", s)
}

func (r *Runner) Snapshot() Snapshot {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := r.latest
	if s.Status == "" {
		s.Status = "idle"
		s.Mode = "other"
		s.RulesStatus = "unverified"
	}
	s.Timers = append([]ObjectiveCard{}, s.Timers...)
	if s.Gold != nil {
		gold := *s.Gold
		s.Gold = &gold
	}
	return s
}

func (r *Runner) Close() {
	r.mu.Lock()
	r.closed = true
	if r.cancel != nil {
		r.cancel()
	}
	r.generation++
	r.mu.Unlock()
	r.workers.Wait()
}
