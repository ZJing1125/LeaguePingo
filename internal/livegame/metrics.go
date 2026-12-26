package livegame

import (
	"time"

	"leaguepingo/internal/core"
)

// Measurements are internal, not an IPC or persistence contract.
type Measurements struct {
	Recent      Period
	Previous    Period
	HasPrevious bool
}

type Period struct {
	sampleStart, sampleEnd float64
	Start, End, Samples    int
	Seats                  [10]SeatChanges
}

type SeatChanges struct {
	ChampionID                        int
	Self, Allied                      bool
	Kills, Deaths, Assists, Takedowns int
	KillsKnown, KDAKnown              bool
	// Participation is a fraction [0,1]. Zero team kills has no defined rate.
	Participation        float64
	ParticipationKnown   bool
	Levels, ObservedCS   int
	LevelsKnown, CSKnown bool
	// Endpoint observations are independent of interval continuity.
	EndKills      int
	EndKillsKnown bool
	EndLevel      int
	EndLevelKnown bool
	// Net item IDs only. No purchase, sale, price or item timing inference.
	Added, Removed [7]int32
	EquipmentKnown bool
}

func (r *Runner) matchesLocked(current core.Snapshot) bool {
	return r.owner == owner(current) && r.queue == current.QueueID && r.gamePatch == patch(current.GameVersion) && r.champion == selfChampion(current)
}

func (r *Runner) activeLocked(current core.Snapshot) bool {
	return !r.closed && r.parent.Err() == nil && current.Connected && current.GameID > 0 &&
		(current.Phase == "GameStart" || current.Phase == "InProgress") && r.matchesLocked(current)
}

// MeasurementsFor reads both intervals from one generation, without another poll.
func (r *Runner) MeasurementsFor(current core.Snapshot, seconds int) (Measurements, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.measurementsLocked(current, seconds)
}

func (r *Runner) measurementsLocked(current core.Snapshot, seconds int) (Measurements, bool) {
	if !r.activeLocked(current) {
		return Measurements{}, false
	}
	return r.history.measure(seconds, time.Now())
}

func (h *timeline) measure(seconds int, now time.Time) (Measurements, bool) {
	w, ok := h.window(seconds, now)
	if !ok {
		return Measurements{}, false
	}
	m := Measurements{Recent: w.measure()}
	if prev, ok := h.endingAt(seconds, w.samples); ok {
		m.Previous = prev.measure()
		m.HasPrevious = true
	}
	return m, true
}

func (w *interval) measure() Period {
	out := Period{sampleStart: w.start.sampled, sampleEnd: w.end.sampled, Start: w.start.at, End: w.end.at, Samples: w.samples}
	var teamKills [3]int
	var count [3]int
	var selfTeam optionalTeam
	for i, p := range w.end.seats {
		if p.self {
			selfTeam = p.team
		}
		if w.killsOK[i] {
			v := &out.Seats[i]
			v.KillsKnown = true
			v.Kills = int(p.scores.Kills - w.start.seats[i].scores.Kills)
			teamKills[p.team] += v.Kills
			count[p.team]++
		}
	}
	for i, p := range w.end.seats {
		before := w.start.seats[i]
		v := &out.Seats[i]
		v.ChampionID = p.champion
		v.Self, v.Allied = p.self, p.team == selfTeam
		if w.valid[i] {
			v.KDAKnown = true
			v.Deaths = int(p.scores.Deaths) - int(before.scores.Deaths)
			v.Assists = int(p.scores.Assists) - int(before.scores.Assists)
			v.Takedowns = v.Kills + v.Assists
			total := teamKills[p.team]
			if count[p.team] == 5 && total > 0 && v.Takedowns <= total {
				v.ParticipationKnown = true
				v.Participation = float64(v.Takedowns) / float64(total)
			}
		}
		if p.scores.Kills != 0 {
			v.EndKills, v.EndKillsKnown = int(p.scores.Kills-1), true
		}
		if p.level > 1 {
			v.EndLevel = int(p.level - 1)
			v.EndLevelKnown = true
		}
		if w.levelOK[i] {
			v.LevelsKnown = true
			v.Levels = int(p.level - before.level)
		}
		if w.csOK[i] {
			v.CSKnown = true
			v.ObservedCS = int(p.scores.CreepScore - before.scores.CreepScore)
		}
		if w.gearOK[i] {
			v.EquipmentKnown = true
			v.Added, v.Removed = netItems(before.gear, p.gear)
		}
	}
	return out
}

// Match each physical slot at most once, regardless of slot order.
func netItems(before, after [7]int32) (added, removed [7]int32) {
	for i, id := range before {
		if id == 0 {
			continue
		}
		for j, other := range after {
			if other == id {
				before[i], after[j] = 0, 0
				break
			}
		}
	}
	return after, before
}

// RateChange compares actual elapsed game time, not the requested duration.
// A positive death rate change means more deaths per minute, not a rating.
type RateChange struct {
	TakedownsPerMinute, DeathsPerMinute float64
}

func (m *Measurements) Change(i int) (RateChange, bool) {
	if !m.HasPrevious || i < 0 || i >= len(m.Recent.Seats) {
		return RateChange{}, false
	}
	a, b := m.Previous.Seats[i], m.Recent.Seats[i]
	da, db := m.Previous.End-m.Previous.Start, m.Recent.End-m.Recent.Start
	if !a.KDAKnown || !b.KDAKnown || da <= 0 || db <= 0 || m.Previous.End != m.Recent.Start {
		return RateChange{}, false
	}
	change := func(x, y int) float64 { return 60*float64(y)/float64(db) - 60*float64(x)/float64(da) }
	return RateChange{change(a.Takedowns, b.Takedowns), change(a.Deaths, b.Deaths)}, true
}
