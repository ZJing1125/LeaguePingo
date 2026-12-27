//go:build electroncheck

package livegame

import (
	"bytes"
	"context"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// Exercise the Go producers and the compiled host together. Only synthetic
// snapshots cross stdin. Normal Go tests need neither Node nor a host build.
func TestElectronRankedBridge(t *testing.T) {
	var frames bytes.Buffer
	enc := json.NewEncoder(&frames)
	synctest.Test(t, func(t *testing.T) {
		for _, queue := range []int{420, 440} {
			replayRankedBridge(t, enc, queue)
		}
	})
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "node", "../../scripts/check-live-bridge.cjs")
	cmd.Stdin = &frames
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compiled Electron rejected ranked replay: %v\n%s", err, out)
	}
}

func replayRankedBridge(t *testing.T, enc *json.Encoder, queue int) {
	r, _, _ := bindingFixture(t)
	r.history = timeline{}
	r.champion = "Lux"
	r.connection, r.game, r.queue = 3, 42, queue
	r.emit = func(string, any) {}
	// Lux assists both allied conversions without being a finisher.
	raw := readTen(t, strings.Replace(tenRows(true), "private0#X", "private4#X", 1))
	if !raw.roster[2].self {
		t.Fatal("expected the allied assister in seat 3")
	}
	raw.mapSides = make(map[int]string)
	live := normalize(raw, queue, nil)
	for sec := 0; sec <= 450; sec++ {
		*raw.Game.Time, live.GameTime = float64(sec), sec
		switch sec {
		case 14, 134, 65, 185:
			side := uint16(1)
			if sec == 65 || sec == 185 {
				side = 32
			}
			addConversion(&raw, sec, sec*10, side, 1)
			raw.pushes[len(raw.pushes)-1].kind = "TurretKilled"
		case 153:
			// A second independent target in the same fight is not a third win.
			raw.objectives = []conversionEvent{{kind: "DragonKill", at: 153, id: 8200, participants: 1}}
		case 300:
			// Withdraw only the second allied tower. Keep the verified dragon.
			raw.pushes = append(raw.pushes[:2], raw.pushes[3:]...)
		case 400:
			// A correction invalidates one side's first conversion only.
			raw.kills[0].at++
		}
		// Delay one panel assist only in the 440 replay.
		if queue == 440 {
			switch sec {
			case 134:
				raw.roster[2].scores.Assists--
			case 138:
				raw.roster[2].scores.Assists++
			}
		}
		// Alternate sides to cover both mixed and unambiguous rolling windows.
		if sec%100 == 10 {
			side := "allies"
			if sec%200 > 100 {
				side = "opponents"
			}
			for i, name := range []string{"DragonKill", "TurretKilled"} {
				id := 10000 + sec + i
				raw.Events.Events = append(raw.Events.Events, Event{ID: id, Name: name, Time: float64(sec)})
				raw.mapSides[id] = side
			}
		}
		r.recordLocked(raw, live, time.Now())
		if sec < 120 {
			continue
		}
		held := r.captureQuick(r.quick, time.Now().Add(observationLifetime))
		if err := enc.Encode([2]any{r.Snapshot(), held.packet(uint64(sec))}); err != nil {
			t.Fatal(err)
		}
	}
}
