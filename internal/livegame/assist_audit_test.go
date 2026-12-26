package livegame

import (
	"testing"
	"time"
)

func TestAssistDriftRequiresAnUnchangedContinuousFeed(t *testing.T) {
	for _, edit := range []string{"stable", "retime", "remove", "replace assister", "no baseline", "disconnect", "gap", "count inversion", "roster", "incomplete", "invalid"} {
		t.Run(edit, func(t *testing.T) {
			var a AssistAudit
			var seats roster
			for i := range seats {
				seats[i].scores = scoreFields{Kills: 1, Deaths: 1, Assists: 1}
			}
			s := AuditSample{validFeed: true, seats: &seats}
			observe := func(second int) { a.Observe(s, float64(second), time.Unix(int64(second), 0), second == 5) }
			if edit != "no baseline" {
				observe(0)
			}
			s.kills = []killRecord{{id: 1, at: 1, killer: 1, participants: 3, victim: 32}}
			for sec := 1; sec < 8; sec++ {
				observe(sec)
			}
			n := 8
			switch edit {
			case "retime":
				s.kills[0].at = 2
			case "remove":
				s.kills = nil
			case "replace assister":
				s.kills[0].participants = 5
			case "disconnect":
				a.Interrupt()
			case "gap":
				n += 4
			case "roster":
				seats[3].champion++
			case "incomplete":
				seats[4].scores.Assists = 0
			case "invalid":
				s.validFeed = false
			case "count inversion":
				seats[1].scores.Assists++
			}
			seats[1].scores.Assists++
			observe(n)
			want := AssistDrift{Started: 1, Interrupted: 1}
			if edit == "stable" {
				want = AssistDrift{Started: 1, Rejoined: 1, Crossed: 1, MinSeconds: 7, MaxSeconds: 7}
			}
			if edit == "no baseline" {
				want = AssistDrift{}
			}
			if a.Stats != want {
				t.Fatalf("got %+v want %+v", a.Stats, want)
			}
		})
	}
}
