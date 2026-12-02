// Package rpc implements the authenticated local sidecar transport.
package rpc

import (
	"encoding/json"
	"sync"
	"time"
)

type Event struct {
	Seq     uint64          `json:"seq"`
	Topic   string          `json:"topic"`
	TS      time.Time       `json:"ts"`
	Payload json.RawMessage `json:"payload"`
}

// A slow consumer is disconnected. It must bootstrap again to recover state.
type Hub struct {
	mu     sync.Mutex
	seq    uint64
	client chan Event
}

func (h *Hub) Publish(topic string, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.seq++
	if h.client == nil {
		return
	}
	select {
	case h.client <- Event{h.seq, topic, time.Now().UTC(), data}:
	default:
		close(h.client)
		h.client = nil
	}
}

func (h *Hub) subscribe() (<-chan Event, func()) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.client != nil {
		close(h.client)
	}
	c := make(chan Event, 32)
	c <- Event{h.seq, "transport.ready", time.Now().UTC(), json.RawMessage("null")}
	h.client = c
	return c, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if h.client == c {
			h.client = nil
			close(c)
		}
	}
}
