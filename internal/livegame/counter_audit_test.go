package livegame

import "testing"

func TestAssistOffsetNeedsSameSeatStreamAndSegment(t *testing.T) {
	for _, edit := range []string{"none", "different seat", "retimed", "gap", "new segment", "also deaths", "incomplete", "other outcome"} {
		t.Run(edit, func(t *testing.T) {
			var a ParticipationAudit
			period := func() Period {
				var p Period
				for i := range p.Seats {
					p.Seats[i].KDAKnown = true
				}
				return p
			}
			first := period()
			first.Seats[0].Kills = 1
			first.Seats[5].Deaths = 1
			a.windows = contributionWindows{previous: first, segment: 1}
			events := []killRecord{{id: 1, at: 10, killer: 1, participants: 3, victim: 32}}
			result := AuditResult{Outcome: "mismatch"}
			a.inspectCounters(result, events, 120)
			if edit == "gap" {
				a.Interrupt()
			}
			a.windows = contributionWindows{previous: period(), segment: 1, previousStart: 120}
			s := &a.windows.previous.Seats[1]
			s.Assists = 1
			switch edit {
			case "different seat":
				s.Assists = 0
				a.windows.previous.Seats[2].Assists = 1
			case "retimed":
				events[0].at++
			case "new segment":
				a.windows.segment++
			case "also deaths":
				s.Deaths++
			case "incomplete":
				s.KDAKnown = false
			case "other outcome":
				result.Outcome = "retimed"
			}
			a.inspectCounters(result, events, 240)
			got := a.Counters()
			if (got.OffsetPairs == 1) != (edit == "none") || (got.AssistOnly == 1) != (edit == "also deaths" || edit == "incomplete" || edit == "other outcome") {
				t.Fatal(got)
			}
		})
	}
}
