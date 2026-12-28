package livegame

// QuickFacts contains eligible observations, not a ranking or an IPC contract.
// Scope, mode, revision and expiry belong to the enclosing PreparedFrame.
type QuickFacts struct {
	KillGap, LevelGap          string
	Situation                  string
	Spikes                     string
	Impact                     string
	Focus                      [2]string
	PushStart, PushEnd         int
	Feedback                   string
	ExposureStart, ExposureEnd int
	Build                      QuickBuild
	Recent, Previous           QuickWindow
	HasPrevious                bool
	SelfChange                 RateChange
	SelfChangeKnown            bool
}

type QuickWindow struct {
	Start, End              int
	Self                    QuickActivity
	TeamKills, LevelsGained TeamPair
}

// QuickActivity is local to one interval. A missing denominator never erases
// independently measured takedowns or deaths.
type QuickActivity struct {
	Takedowns, Deaths  int
	Known              bool
	Participation      float64
	ParticipationKnown bool
}

// TeamPair only exposes a comparison when both teams have complete coverage.
type TeamPair struct {
	Allies, Opponents int
	Known             bool
}

func compareTotals(ours, theirs TeamTotal) TeamPair {
	left, leftOK := ours.Value()
	right, rightOK := theirs.Value()
	if !leftOK || !rightOK {
		return TeamPair{}
	}
	return TeamPair{Allies: left, Opponents: right, Known: true}
}

func quickWindow(w *WindowSummary) QuickWindow {
	out := QuickWindow{
		Start: w.Start, End: w.End,
		TeamKills:    compareTotals(w.Allies.Kills, w.Opponents.Kills),
		LevelsGained: compareTotals(w.Allies.LevelsGained, w.Opponents.LevelsGained),
	}
	if w.Self.KDAKnown {
		out.Self = QuickActivity{Known: true, Takedowns: w.Self.Takedowns, Deaths: w.Self.Deaths}
		if w.Self.ParticipationKnown {
			out.Self.Participation = w.Self.Participation
			out.Self.ParticipationKnown = true
		}
	}
	return out
}

func (s *Summary) quickFacts() QuickFacts {
	if s.Recent.Samples == 0 {
		return QuickFacts{}
	}
	out := QuickFacts{Recent: quickWindow(&s.Recent)}
	if s.HasPrevious {
		out.HasPrevious = true
		out.Previous = quickWindow(&s.Previous)
		if s.SelfChangeKnown {
			out.SelfChange, out.SelfChangeKnown = s.SelfChange, true
		}
	}
	return out
}
