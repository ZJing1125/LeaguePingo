package livegame

import "math"

type Snapshot struct {
	Focus        *FocusSnapshot  `json:"focus,omitempty"`
	ConnectionID uint64          `json:"connectionId"`
	GameID       int64           `json:"gameId"`
	QueueID      int             `json:"queueId"`
	CapturedAt   int64           `json:"capturedAtMs"`
	Seq          uint64          `json:"seq"`
	Status       string          `json:"status"`
	Mode         string          `json:"modeKind"`
	GameTime     int             `json:"gameTimeSec"`
	Gold         *int            `json:"playerGold,omitempty"`
	Timers       []ObjectiveCard `json:"timers"`
	RulesStatus  string          `json:"rulesStatus"`
	Builds       BuildAdvice     `json:"buildAdvice"`
}

func normalize(raw Raw, queue int, rules []ObjectiveRule) Snapshot {
	s := Snapshot{Status: "active", Mode: mode(raw.Game.MapNumber, raw.Game.Mode, queue), GameTime: int(*raw.Game.Time), Timers: []ObjectiveCard{}, RulesStatus: "unverified"}
	if raw.Active.Gold != nil && !math.IsNaN(*raw.Active.Gold) && *raw.Active.Gold >= 0 && *raw.Active.Gold < 1e7 {
		gold := int(*raw.Active.Gold)
		s.Gold = &gold
	}
	if s.Mode == "rift" && len(rules) > 0 && eventsComplete(s.GameTime, raw.Events.Events) {
		for _, event := range raw.Events.Events {
			if event.Time > *raw.Game.Time {
				return s
			}
		}
		s.Timers = timersAt(*raw.Game.Time, raw.Events.Events, rules)
		s.RulesStatus = "configured"
	}
	return s
}
