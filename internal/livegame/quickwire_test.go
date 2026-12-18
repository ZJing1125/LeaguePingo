package livegame

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestNativeQuickFirstFrameAndWithdrawal(t *testing.T) {
	r, s, raw, live := preparedFixture(t)
	var initial *NativeQuick
	send := func(down bool) {
		r.PublishNativeHold(s.ConnectionID, s.GameID, down, func(p *NativeQuick) { initial = p })
	}
	send(true)
	if initial == nil || initial.Press == 0 || initial.End != 401 || initial.Rows["kills"] == "" || initial.Expires != r.history.last.Add(observationLifetime).UnixMilli() {
		t.Fatalf("missing first frame: %+v", initial)
	}
	id := initial.Press
	data, _ := json.Marshal(initial)
	if strings.Contains(string(data), "private") || strings.Contains(string(data), "champion") {
		t.Fatal("identity leaked")
	}
	var calls int
	r.emit = func(topic string, v any) {
		if topic != "hold.trim" {
			return
		}
		calls++
		var keep struct {
			Press uint64
			Keys  []string
		}
		data, _ := json.Marshal(v)
		if json.Unmarshal(data, &keep) != nil || keep.Press != id || len(keep.Keys) == 0 {
			t.Fatal("withdrawal scope")
		}
		for _, key := range keep.Keys {
			if key == "kills" || initial.Rows[key] == "" {
				t.Fatal("incorrect surviving keys")
			}
		}
	}
	kills := raw.roster[6].scores.Kills
	raw.roster[6].scores.Kills = 0
	r.recordLocked(raw, live, time.Now())
	raw.roster[6].scores.Kills = kills
	r.recordLocked(raw, live, time.Now())
	if calls != 1 {
		t.Fatalf("%d withdrawals", calls)
	}
	send(true)
	if initial.Press != id || initial.Rows["kills"] != "" {
		t.Fatal("late refill")
	}
	send(false)
	if initial != nil {
		t.Fatal("release retained content")
	}
	send(true)
	if initial.Press == id || initial.Rows["kills"] == "" {
		t.Fatal("repress")
	}
}

func TestNativeQuickEmptyScope(t *testing.T) {
	r, s, _, _ := preparedFixture(t)
	for _, connection := range []uint64{s.ConnectionID + 1, s.ConnectionID} {
		r.PublishNativeHold(connection, s.GameID, true, func(p *NativeQuick) {
			if p != nil {
				t.Fatal("foreign or late frame")
			}
		})
	}
}

func TestNativeQuickWarmup(t *testing.T) {
	r, s := summaryFixture(t, timeline{})
	r.connection, r.game = s.ConnectionID, s.GameID
	r.emit = func(string, any) {}
	raw := readTen(t, tenRows(false))
	var frame *NativeQuick
	send := func(down bool) {
		r.PublishNativeHold(s.ConnectionID, s.GameID, down, func(v *NativeQuick) { frame = v })
	}
	record := func(sec float64) {
		*raw.Game.Time = sec
		r.recordLocked(raw, normalize(raw, s.QueueID, nil), time.Now())
	}
	record(715)
	send(true)
	if frame != nil {
		t.Fatal("invented interval")
	}
	record(716)
	send(true)
	if frame != nil {
		t.Fatal("filled empty press")
	}
	send(false)
	send(true)
	if frame == nil || frame.Start != 715 || frame.End != 716 || frame.Rows["kills"] != "0 : 0" {
		t.Fatalf("warm interval: %+v", frame)
	}
	assertNoPair(t, r, s)
	send(false)
	record(730)
	send(true)
	if frame != nil {
		t.Fatal("bridged clock gap")
	}
}

func TestFocusDeadlineFollowsQuickObservation(t *testing.T) {
	r, s, _, live := preparedFixture(t)
	r.quick.Feedback = "clean"
	r.latest.Focus = r.focusSnapshot(live)
	var pressed *NativeQuick
	r.PublishNativeHold(s.ConnectionID, s.GameID, true, func(p *NativeQuick) { pressed = p })
	fresh := r.SnapshotFor(s)
	if pressed == nil || fresh.Focus == nil || fresh.Focus.ExpiresAt != pressed.Expires {
		t.Fatal("inconsistent quick and bootstrap deadlines")
	}
	// Simulate new inventory data published after the last advancing clock.
	r.latest.CapturedAt = time.Now().UnixMilli()
	r.latest.Focus.ExpiresAt = r.latest.CapturedAt
	if got := r.SnapshotFor(s); got.Focus != nil || got.Status != "active" {
		t.Fatal("expired evidence in active bootstrap")
	}
	r.latest.Focus.ExpiresAt = pressed.Expires
	r.Close()
	if r.Snapshot().Focus != nil {
		t.Fatal("closed runner retained focus")
	}
}
