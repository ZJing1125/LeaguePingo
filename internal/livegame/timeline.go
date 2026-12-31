package livegame

import (
	"bytes"
	"cmp"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"time"

	"leaguepingo/internal/core"
)

// These optional fields must never invalidate the existing clock/inventory path.
// Zero encoding means unavailable, one represents a measured zero.
type counter uint32

func (c *counter) UnmarshalJSON(b []byte) error {
	*c = 0
	if n, err := strconv.ParseUint(string(b), 10, 32); err == nil && n <= 1_000_000 {
		*c = counter(n + 1)
	}
	return nil
}

type optionalTeam uint8

func (v *optionalTeam) UnmarshalJSON(b []byte) error {
	*v = 0
	switch string(b) {
	case `"ORDER"`:
		*v = 1
	case `"CHAOS"`:
		*v = 2
	}
	return nil
}

type scoreFields struct{ Kills, Deaths, Assists, CreepScore counter }

func (s *scoreFields) UnmarshalJSON(b []byte) error {
	type fields scoreFields
	*s = scoreFields{}
	if bytes.HasPrefix(b, []byte("{")) {
		return json.Unmarshal(b, (*fields)(s))
	}
	return nil
}

var championIDs = func() map[string]int {
	ids := make(map[string]int)
	for id, name := range bundledItems.Champions {
		ids[name] = id
	}
	return ids
}()

type seat struct {
	champion  int
	unlisted  string // canonical game key only for champions newer than our catalog
	lane      string
	team      optionalTeam
	self      bool
	level     counter
	scores    scoreFields
	gear      [7]int32 // zero is an empty slot only when gearKnown
	gearKnown bool
}
type roster [10]seat

func projectRoster(rows []wirePlayer, self *wirePlayer) *roster {
	if len(rows) != 10 {
		return nil
	}
	var out roster
	order := 0
	for i := range rows {
		p := &rows[i]
		name, ok := strings.CutPrefix(p.Champion, "game_character_displayname_")
		id := championIDs[name]
		if !ok || name == "" || p.Team == 0 {
			return nil
		}
		if p.Team == 1 {
			order++
		}
		s := seat{champion: id, lane: livePosition(p.Position), team: p.Team, self: p == self, level: p.Level, scores: p.Scores}
		if id == 0 {
			s.unlisted = name
		}
		if s.level <= 1 || s.level > 101 {
			s.level = 0
		}
		if p.Items != nil && len(*p.Items) <= 7 {
			s.gearKnown = true
			for _, item := range *p.Items {
				if item.ID == nil || *item.ID <= 0 || *item.ID > 1e7 || item.Slot == nil || *item.Slot < 0 || *item.Slot >= 7 || s.gear[*item.Slot] != 0 || item.Count == nil || *item.Count < 1 || *item.Count > 100 {
					s.gearKnown = false
					s.gear = [7]int32{}
					break
				}
				s.gear[*item.Slot] = int32(*item.ID)
			}
		}
		out[i] = s
	}
	if order != 5 {
		return nil
	}
	slices.SortFunc(out[:], func(a, b seat) int {
		if a.team != b.team {
			return int(a.team) - int(b.team)
		}
		if a.champion == b.champion {
			return strings.Compare(a.unlisted, b.unlisted)
		}
		return a.champion - b.champion
	})
	for i := 1; i < len(out); i++ {
		if out[i].team == out[i-1].team && out[i].champion == out[i-1].champion && out[i].unlisted == out[i-1].unlisted {
			return nil
		}
	}
	return &out
}

type moment struct {
	sampled float64
	at      int
	seats   roster
}

const capacityFrames = 301
const observationLifetime = 4 * time.Second

// Runner owns this ring under its mutex. Never sent over IPC or persisted.
type timeline struct {
	frames []moment
	next   int
	last   time.Time
	mode   string
}

func (p seat) complete() bool {
	return p.scores.Kills != 0 && p.scores.Deaths != 0 && p.scores.Assists != 0
}

func continuous(prev, cur *roster) bool {
	for i, p := range prev {
		c := cur[i]
		if p.champion != c.champion || p.unlisted != c.unlisted || p.team != c.team || p.self != c.self {
			return false
		}
		if c.complete() && p.complete() && (c.scores.Kills < p.scores.Kills || c.scores.Deaths < p.scores.Deaths || c.scores.Assists < p.scores.Assists) {
			return false
		}
	}
	return true
}

// observe returns true only for a new or corrected observation.
func (h *timeline) observe(raw Raw, s Snapshot, champion, gamePatch string, now time.Time) bool {
	if raw.roster == nil || s.Status != "active" || s.Mode == "other" || gamePatch == "" {
		*h = timeline{}
		return false
	}
	for _, p := range raw.roster {
		if p.self && bundledItems.Champions[p.champion] != champion {
			*h = timeline{}
			return false
		}
	}
	at := s.GameTime
	sampled := float64(at)
	if raw.Game.Time != nil && int(*raw.Game.Time) == at {
		sampled = *raw.Game.Time
	}
	if len(h.frames) > 0 {
		last := &h.frames[(h.next+len(h.frames)-1)%len(h.frames)]
		switch {
		case !h.fresh(now) || h.mode != s.Mode || at < last.at || at-last.at >= 4 || !continuous(&last.seats, raw.roster):
			*h = timeline{}
		case at == last.at:
			// Replace, never append or renew the freshness of a paused clock.
			if last.seats == *raw.roster {
				return false
			}
			// Revalidate the new adjacency. An incomplete last sample can
			// conceal a rollback against the preceding game second.
			if n := len(h.frames); n > 1 && !continuous(&h.frames[(h.next+n-2)%n].seats, raw.roster) {
				*h = timeline{}
				break
			}
			last.sampled = sampled
			last.seats = *raw.roster
			return true
		}
	}
	if h.frames == nil {
		h.frames = make([]moment, 0, capacityFrames)
	}
	frame := moment{at: at, sampled: sampled, seats: *raw.roster}
	if len(h.frames) < capacityFrames {
		h.frames = append(h.frames, frame)
	} else {
		h.frames[h.next] = frame
	}
	h.next = (h.next + 1) % capacityFrames
	h.last = now
	h.mode = s.Mode
	return true
}

// Reject incomplete intervals per seat. A missing score never becomes zero.
type interval struct {
	start, end                     moment
	valid                          [10]bool
	levelOK, csOK, gearOK, killsOK [10]bool
	samples                        int
}

func (h *timeline) fresh(now time.Time) bool {
	return !now.Before(h.last) && now.Sub(h.last) < observationLifetime
}

func (h *timeline) window(seconds int, now time.Time) (interval, bool) {
	n := len(h.frames)
	if n < 2 || seconds <= 0 || !h.fresh(now) {
		return interval{}, false
	}
	return h.endingAt(seconds, 1)
}

// offset is one-based from newest. Adjacent intervals share one boundary.
func (h *timeline) endingAt(seconds, offset int) (interval, bool) {
	n := len(h.frames)
	var w interval
	w.end = h.frames[(h.next+n-offset)%n]
	for i, p := range w.end.seats {
		w.valid[i] = p.complete()
		w.levelOK[i] = p.level != 0
		w.csOK[i] = p.scores.CreepScore != 0
		w.killsOK[i] = p.scores.Kills != 0
		w.gearOK[i] = p.gearKnown
	}
	later := &w.end
	for i := offset + 1; i <= n; i++ {
		start := &h.frames[(h.next+n-i)%n]
		for j, p := range start.seats {
			q := later.seats[j]
			w.valid[j] = w.valid[j] && p.complete()
			w.levelOK[j] = w.levelOK[j] && p.level != 0 && p.level <= q.level
			w.csOK[j] = w.csOK[j] && p.scores.CreepScore != 0 && p.scores.CreepScore <= q.scores.CreepScore
			w.killsOK[j] = w.killsOK[j] && p.scores.Kills != 0 && p.scores.Kills <= q.scores.Kills
			w.gearOK[j] = w.gearOK[j] && p.gearKnown
		}
		later = start
		if w.end.at-start.at >= seconds {
			w.samples = i - offset + 1
			w.start = *start
			return w, true
		}
	}
	return interval{}, false
}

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

// ActivityChange separates participation frequency from share of team kills.
// No direction implies a player's performance improved or deteriorated.
type ActivityChange struct {
	TakedownRate, DeathRate, TeamKillRate, ParticipationShare RateDirection
}

type RateDirection struct {
	Known bool
	Sign  int // -1, 0, +1
}

// Counts and elapsed game seconds come from bounded timeline windows.
// Compare fractions without rounding percentages or assuming equal durations.
func rateDirection(oldCount, oldBase, newCount, newBase int) RateDirection {
	if oldBase <= 0 || newBase <= 0 {
		return RateDirection{}
	}
	return RateDirection{true, cmp.Compare(int64(newCount)*int64(oldBase), int64(oldCount)*int64(newBase))}
}

// Activity compares only adjacent windows of the same anonymous summary.
// A missing teammate can hide the team denominator without hiding self.
func (s *Summary) Activity() ActivityChange {
	a, b := &s.Previous, &s.Recent
	if !s.HasPrevious {
		return ActivityChange{}
	}
	return compareActivity(a, b, &a.Allies, &b.Allies, participation(&a.Self), participation(&b.Self))
}

func participation(v *SeatChanges) member {
	return member{kills: v.Kills, takedowns: v.Takedowns, deaths: v.Deaths, known: v.KDAKnown, shareKnown: v.ParticipationKnown}
}

func compareActivity(a, b *WindowSummary, left, right *TeamSummary, prev, cur member) ActivityChange {
	da, db := a.End-a.Start, b.End-b.Start
	if a.End != b.Start || da <= 0 || db <= 0 {
		return ActivityChange{}
	}
	var out ActivityChange
	if prev.known && cur.known {
		out.TakedownRate = rateDirection(prev.takedowns, da, cur.takedowns, db)
		out.DeathRate = rateDirection(prev.deaths, da, cur.deaths, db)
	}
	x, okA := left.Kills.Value()
	y, okB := right.Kills.Value()
	if okA && okB {
		out.TeamKillRate = rateDirection(x, da, y, db)
		if out.TakedownRate.Known && prev.shareKnown && cur.shareKnown {
			out.ParticipationShare = rateDirection(prev.takedowns, x, cur.takedowns, y)
		}
	}
	return out
}

// RiftGaps describes two scoreboard facts within Summary.Recent. Neither
// is a proxy for gold, overall advantage or the ability to finish the game.
type RiftGaps struct {
	Kills, Levels TeamGap
}

// Signed differences from the local player's perspective. A tied endpoint
// is observable even when an earlier gap makes the path incomparable.
type TeamGap struct {
	Start, End int
	EndKnown   bool
	Movement   GapMovement
}

type GapMovement uint8

const (
	GapUnknown GapMovement = iota
	GapUnchanged
	GapOpened
	GapWidened
	GapNarrowed
	GapTied
	GapReversed
)

// Only reconstruct the start from all ten uninterrupted counters. A single
// missing or regressed counter invalidates the change, even if it recovered.
func gapOver(end, gain TeamPair) TeamGap {
	if !end.Known {
		return TeamGap{}
	}
	g := TeamGap{EndKnown: true, End: end.Allies - end.Opponents}
	if !gain.Known {
		return g
	}
	g.Start = g.End - (gain.Allies - gain.Opponents)
	switch {
	case g.Start == g.End:
		g.Movement = GapUnchanged
	case g.Start == 0:
		g.Movement = GapOpened
	case g.End == 0:
		g.Movement = GapTied
	case (g.Start > 0) != (g.End > 0):
		g.Movement = GapReversed
	case g.Start > 0 && g.End < g.Start, g.Start < 0 && g.End > g.Start:
		g.Movement = GapNarrowed
	default:
		g.Movement = GapWidened
	}
	return g
}

// Positive evidence only. No activity never implies out of combat.
func (h *timeline) audioEvidence() (bool, bool) {
	n := len(h.frames)
	if n < 2 {
		return false, false
	}
	last := h.frames[(h.next+n-1)%n]
	for i, cur := range last.seats {
		if !cur.self {
			continue
		}
		joined := false
		for j := 2; j <= n; j++ {
			prev := h.frames[(h.next+n-j)%n]
			if last.at-prev.at > 8 {
				break
			}
			p := prev.seats[i]
			if !p.self || cur.champion != p.champion {
				break
			}
			a, b := p.scores, cur.scores
			gained := a.Kills > 0 && b.Kills > a.Kills || a.Assists > 0 && b.Assists > a.Assists
			if j == 2 {
				joined = gained
			}
			if gained || a.Deaths > 0 && b.Deaths > a.Deaths {
				return joined, true
			}
		}
	}
	return false, false
}
