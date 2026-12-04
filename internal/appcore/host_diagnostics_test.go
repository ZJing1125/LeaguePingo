package appcore

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"leaguepingo/internal/core"
	"leaguepingo/internal/settings"
	"leaguepingo/internal/windowstate"
)

func TestHostDiagnosticsRejectsStaleOrForeignObservations(t *testing.T) {
	now := time.Unix(1000, 0)
	s := core.Snapshot{Connected: true, ConnectionID: 7, GameID: 9, Phase: "InProgress"}
	frame := windowstate.Frame{Supported: true, ConnectionID: 7, GameID: 9, GameRevision: 3, GameAvailable: true, Client: settings.Rect{Width: 800, Height: 600}, Access: windowstate.Access{Self: windowstate.ElevationStandard, Client: windowstate.ElevationElevated, Game: windowstate.ElevationElevated}}
	for _, tc := range []struct {
		name   string
		mutate func(*core.Snapshot, *windowstate.Frame, *time.Time)
	}{
		{"expired", func(_ *core.Snapshot, _ *windowstate.Frame, at *time.Time) { *at = now.Add(-4 * time.Second) }},
		{"missing clock", func(_ *core.Snapshot, _ *windowstate.Frame, at *time.Time) { *at = time.Time{} }},
		{"clock reversed", func(_ *core.Snapshot, _ *windowstate.Frame, at *time.Time) { *at = now.Add(time.Second) }},
		{"connection", func(_ *core.Snapshot, f *windowstate.Frame, _ *time.Time) { f.ConnectionID++ }},
		{"game", func(_ *core.Snapshot, f *windowstate.Frame, _ *time.Time) { f.GameID++ }},
		{"target revision", func(_ *core.Snapshot, f *windowstate.Frame, _ *time.Time) { f.GameRevision++ }},
		{"unsupported", func(_ *core.Snapshot, f *windowstate.Frame, _ *time.Time) { f.Supported = false }},
		{"disconnected", func(s *core.Snapshot, _ *windowstate.Frame, _ *time.Time) { s.Connected = false }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state, candidate, at := s, frame, now
			tc.mutate(&state, &candidate, &at)
			out := hostDiagnostics(state, nativeScope(s), 3, candidate, at, now, true)
			if out.State == "observed" || out.ClientAvailable || out.GameAvailable || out.Access != windowstate.UnknownAccess() || !out.HoldAvailable {
				t.Fatal("stale/foreign permissions survived invalidation")
			}
		})
	}
	bound := nativeScope(s)
	bound.Connection++
	if hostDiagnostics(s, bound, 3, frame, now, now, true).State != "pending" {
		t.Fatal("foreign bound context accepted")
	}
}

func TestHostDiagnosticsSeparatesMissingTargetsAndNormalizesAccess(t *testing.T) {
	now := time.Unix(1000, 0)
	s := core.Snapshot{Connected: true, ConnectionID: 1, GameID: 2, Phase: "InProgress"}
	f := windowstate.Frame{Supported: true, ConnectionID: 1, GameID: 2, GameRevision: 5, GameAvailable: true, Access: windowstate.Access{Self: windowstate.ElevationStandard, Client: windowstate.ElevationElevated, Game: windowstate.ElevationElevated}}
	out := hostDiagnostics(s, nativeScope(s), 5, f, now, now, false)
	if out.State != "observed" || out.Stage != "game" || out.ClientAvailable || !out.GameAvailable || out.Access.Client != windowstate.ElevationUnknown || !out.Access.ElevationMismatch {
		t.Fatal("missing client or game mismatch was misreported")
	}
	f.GameAvailable = false
	f.Access.ElevationMismatch = true
	out = hostDiagnostics(s, nativeScope(s), 5, f, now, now, false)
	if out.Access.Game != windowstate.ElevationUnknown || out.Access.ElevationMismatch {
		t.Fatal("missing game inherited a stale conflict")
	}
	s.Phase = "ChampSelect"
	f.GameAvailable = true
	f.Access.Self = "invalid"
	out = hostDiagnostics(s, nativeScope(s), 5, f, now, now, false)
	if out.Stage != "pregame" || out.GameAvailable || out.Access != windowstate.UnknownAccess() {
		t.Fatal("pregame fabricated a game or unknown elevation")
	}
	data, _ := json.Marshal(out)
	for _, secret := range []string{"connectionId", "gameId", "gameRevision", "pid", "window", "created", "token", "name"} {
		if strings.Contains(string(data), secret) {
			t.Fatal("native identities or game identifiers in diagnostic DTO")
		}
	}
}
