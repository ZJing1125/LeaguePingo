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
	seq := initial.LiveSeq
	if seq == 0 || seq != r.Snapshot().Seq || initial.Generation != r.generation {
		t.Fatal("first frame lost source version")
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
	if initial.Press != id || initial.LiveSeq != seq || initial.Rows["kills"] != "" {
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

func TestHeldAlternativeGoldDependencies(t *testing.T) {
	now := time.Now()
	until := now.Add(time.Second)
	f := QuickFacts{Recent: QuickWindow{Start: 180, End: 300}, Feedback: "repeat:238",
		Build: QuickBuild{ItemID: 3089, Remaining: 2300, GoldKnown: true, Gold: 2100, Gap: 200, ExpiresAt: until,
			AltItemID: 3157, AltThreatChampion: 238, AltDamageType: "physical", AltRemaining: 2050, AltDeltaGold: -250}}
	f.Recent.Self.Known = true
	f.Recent.Self.Deaths = 2
	before := HeldQuick{Facts: f, ExpiresAt: until}
	first := before.packet(1)
	if first.Rows["gold"] != "持有 2100 · 原路线差 200 · 备选够买" || !strings.HasSuffix(first.Rows["alt"], "合成少花 250") {
		t.Fatal(first.Rows)
	}
	for _, reason := range []string{"missing", "changed", "withdrawn"} {
		next := f
		next.Recent.End++
		switch reason {
		case "missing":
			next.Build.GoldKnown = false
		case "changed":
			next.Build.Gold++
		case "withdrawn":
			next.Build.clearAlt()
		}
		r := Runner{press: 1, hold: quickHold{down: true, frame: before}}
		keep := map[string]bool{}
		r.emit = func(topic string, v any) {
			var event struct{ Keys []string }
			data, _ := json.Marshal(v)
			if topic != "hold.trim" || json.Unmarshal(data, &event) != nil {
				t.Fatal(topic)
			}
			for _, k := range event.Keys {
				keep[k] = true
			}
		}
		r.hold.withdraw(now, next)
		r.trimNative(before)
		if keep["gold"] || !keep["build"] || keep["alt"] != (reason != "withdrawn") {
			t.Fatalf("%s: %+v", reason, keep)
		}
	}
}

func TestRepeatedNativePressCannotReplayExpiredOrForeignFrame(t *testing.T) {
	for _, cause := range []string{"game", "connection", "expiry", "closed"} {
		t.Run(cause, func(t *testing.T) {
			r, s, _, _ := preparedFixture(t)
			var packet *NativeQuick
			send := func(p *NativeQuick) { packet = p }
			r.PublishNativeHold(s.ConnectionID, s.GameID, true, send)
			if packet == nil {
				t.Fatal("missing valid first press")
			}
			game, conn := s.GameID, s.ConnectionID
			switch cause {
			case "game":
				game++
			case "connection":
				conn++
			case "expiry":
				r.hold.frame.ExpiresAt = time.Now().Add(-time.Second)
			case "closed":
				r.closed = true
			}
			r.PublishNativeHold(conn, game, true, send)
			if packet != nil {
				t.Fatal("replayed invalid press")
			}
			r.PublishNativeHold(s.ConnectionID, s.GameID, true, send)
			if packet != nil {
				t.Fatal("repopulated a withdrawn press")
			}
		})
	}
}

func TestNativeQuickProjectsIndependentPushAndExposureSpans(t *testing.T) {
	now := time.Now()
	until := now.Add(time.Second)
	f := QuickFacts{
		Recent:        QuickWindow{Start: 1320, End: 1440, Self: QuickActivity{Known: true, Takedowns: 3, Deaths: 2}},
		Focus:         [2]string{"push:103sb,51b", "push:238b"},
		PushStart:     1200,
		PushEnd:       1440,
		Feedback:      "repeat:238",
		ExposureStart: 1200,
		ExposureEnd:   1440,
	}
	pkt := HeldQuick{Generation: 1, LiveSeq: 2, Facts: f, ExpiresAt: until}.packet(1)
	if pkt == nil || pkt.Start != 1320 || pkt.End != 1440 ||
		pkt.PushStart == nil || *pkt.PushStart != 1200 || pkt.PushEnd != 1440 ||
		pkt.ExposureStart == nil || *pkt.ExposureStart != 1200 || pkt.ExposureEnd != 1440 {
		t.Fatalf("missing independent evidence spans: %+v", pkt)
	}
	// Held withdrawal of push and feedback must clear their spans too.
	held := quickHold{down: true, frame: HeldQuick{Generation: 1, LiveSeq: 2, Facts: f, ExpiresAt: until}}
	next := f
	next.Focus = [2]string{}
	next.Feedback = "clean"
	held.withdraw(now, next)
	if held.frame.Facts.PushStart != 0 || held.frame.Facts.PushEnd != 0 ||
		held.frame.Facts.ExposureStart != 0 || held.frame.Facts.ExposureEnd != 0 {
		t.Fatalf("withdrawn push/feedback retained evidence spans: %+v", held.frame.Facts)
	}
}

func TestNativeQuickZeroBoundIsNotOmitted(t *testing.T) {
	h := HeldQuick{ExpiresAt: time.Now().Add(time.Second), Facts: QuickFacts{Focus: [2]string{"push:103s", ""}, PushEnd: 125, ExposureEnd: 240, Feedback: "repeat:22"}}
	b, err := json.Marshal(h.packet(1))
	if err != nil || !strings.Contains(string(b), `"exposureStart":0`) || !strings.Contains(string(b), `"pushStart":0`) {
		t.Fatalf("incomplete time ranges %s (%v)", b, err)
	}
	h.Facts.Focus[0] = "push:103se"
	if p := h.packet(1); p.PushStart != nil || p.PushEnd != 0 {
		t.Fatal("unverified core received a proof span")
	}
}
