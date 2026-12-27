package livegame

import "strconv"

// Live roles affect which fact is selected, never the player's score.
// A role-specific fact must also disappear on a role correction.
func roleFeedback(code string) bool {
	switch code {
	case "objectiveClean", "pushClean", "assistClean", "tempoClean", "surviveClean":
		return true
	}
	return false
}

func personalFeedback(q *QuickFacts, s *Summary, role string, killer int, evidence RankedEvidence) string {
	p := q.Recent.Self
	confirmed := !evidence.selfAssistConflict
	comparable := confirmed && !evidence.priorAssistConflict
	if !p.Known {
		return ""
	}
	// A repeated direct risk takes priority over an improving death rate.
	if p.Deaths > 0 && killer > 0 && (p.Deaths >= 2 || role == "adc") {
		return "repeat:" + strconv.Itoa(killer)
	}
	if p.Deaths == 0 && s.Recent.Start == q.Recent.Start && s.Recent.End == q.Recent.End {
		switch role {
		case "top":
			if evidence.Structure != "" && evidence.StructureSide == "self" {
				return "pushClean"
			}
		case "jungle":
			if evidence.Resource != "" && evidence.ResourceSide == "self" {
				return "objectiveClean"
			}
		case "support":
			if confirmed && s.Recent.Self.Assists >= 2 && p.ParticipationKnown {
				return "assistClean"
			}
		case "mid":
			if trend := s.Activity().TakedownRate; comparable && trend.Known && trend.Sign > 0 && p.Takedowns >= 2 && p.ParticipationKnown {
				return "tempoClean"
			}
		case "adc":
			if confirmed && p.Takedowns >= 2 && p.ParticipationKnown {
				return "surviveClean"
			}
		}
	}
	// Prefer a verified recovery over the generic zero-death line when
	// the player stayed involved. Never encourage simply sitting out.
	if comparable && q.SelfChangeKnown && p.ParticipationKnown && p.Deaths == 0 &&
		p.Takedowns >= 2 && q.SelfChange.DeathsPerMinute < 0 && q.SelfChange.TakedownsPerMinute >= 0 {
		return "steady"
	}
	if confirmed && p.Takedowns >= 2 && p.Deaths == 0 {
		return "clean"
	}
	if comparable && q.SelfChangeKnown && p.Takedowns > 0 && q.SelfChange.DeathsPerMinute < 0 && q.SelfChange.TakedownsPerMinute >= 0 {
		return "steady"
	}
	if p.Deaths >= 2 {
		return "deaths"
	}
	return ""
}
