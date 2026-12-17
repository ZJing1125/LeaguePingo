package livegame

import (
	"strconv"
	"strings"
	"time"
)

// Recompute when LCU withdraws an opening report, even between live samples.
// A held packet may lose a row but never acquire a new one.
func (r *Runner) refreshFocus() {
	r.prepareFocus(r.latest.GameTime)
	before := r.hold.frame
	r.hold.withdraw(time.Now(), r.quick)
	r.trimNative(before)
}

func (r *Runner) prepareFocus(second int) {
	q := &r.quick
	q.Focus = [2]string{}
	q.Feedback = ""
	n := len(r.history.frames)
	if n == 0 || r.history.mode != "rift" || r.queue != 420 && r.queue != 440 || q.Recent.End <= q.Recent.Start {
		return
	}
	if q.Recent.End-q.Recent.Start >= previewSeconds {
		p := q.Recent.Self
		switch {
		case p.Known && p.Takedowns >= 2 && p.Deaths == 0:
			q.Feedback = "clean"
		case q.SelfChangeKnown && p.Known && p.Takedowns > 0 && q.SelfChange.DeathsPerMinute < 0 && q.SelfChange.TakedownsPerMinute >= 0:
			q.Feedback = "steady"
		case p.Known && p.Deaths >= 2:
			q.Feedback = "deaths"
		}
	}
	live := &r.history.frames[(r.history.next+n-1)%n].seats
	var team optionalTeam
	for _, v := range live {
		if v.self {
			team = v.team
		}
	}
	pair := r.opening.active
	if pair != nil && !pair.matches(live) {
		pair = nil
	}
	for i := range q.Focus {
		var h *handoff
		if pair != nil {
			h = pair.allies
			if i == 1 {
				h = pair.enemies
			}
			if second >= previewSeconds {
				h.settled = true
				if !h.observedEarly {
					h.hasOpening = false
				}
			} else {
				h.observedEarly = true
			}
		}
		q.Focus[i] = r.contributions.focusSide(live, team, i == 0, h, second)
	}
}

// Only public champion IDs and fixed markers leave the backend. The opening
// reference expires by game clock, including sessions joined in progress.
func (c *contributionWindows) focusSide(live *roster, team optionalTeam, allied bool, h *handoff, second int) string {
	opening := second < previewSeconds
	if opening && (h == nil || !h.hasOpening || h.settled) {
		return ""
	}
	if !opening && (c.pressure.candidates == 0 || second-c.anchor > previewSeconds) {
		return ""
	}
	var entries []string
	for i, v := range live {
		if (v.team == team) != allied {
			continue
		}
		var seat coreSeat
		if h != nil {
			seat = h.seats[v.champion]
		}
		if opening && !seat.expected || !opening && c.pressure.candidates&(1<<i) == 0 {
			continue
		}
		value := strconv.Itoa(v.champion)
		if v.self {
			value += "s"
		}
		if !opening && h != nil && h.hasOpening && seat.history && !seat.seeded {
			value += "b"
		}
		entries = append(entries, value)
	}
	if len(entries) == 0 {
		return ""
	}
	prefix := "push"
	if opening {
		prefix = "seed" + strconv.Itoa(h.coverage)
	}
	return prefix + ":" + strings.Join(entries, ",")
}
