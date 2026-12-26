package livegame

import (
	"time"

	"leaguepingo/internal/core"
)

// Internal replay interval only. No renderer setting or IPC contract.
const previewSeconds = 120

// PreparedFrame pairs the published HUD state with the summary prepared under
// the same lock. Slot batches use their own generation and frame revision.
// Neither the summary nor its revision is carried by live.snapshot.
type PreparedFrame struct {
	generation, frameRevision uint64
	Live                      Snapshot
	Summary                   Summary
	Quick                     QuickFacts
	SummaryRevision           uint64
	ExpiresAt                 time.Time // Monotonic in-process deadline, not extended by reads.
}

// PreparedFor never samples or scans history. During warm-up or after expiry
// the existing HUD remains independent and there is no paired frame.
func (r *Runner) PreparedFor(current core.Snapshot) (PreparedFrame, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	quick, expires, ok := r.quickLocked(current, time.Now())
	if !ok {
		return PreparedFrame{}, false
	}
	return PreparedFrame{
		generation: r.generation, frameRevision: r.frameRevision,
		Live:            r.snapshotLocked(),
		Summary:         r.prepared,
		Quick:           quick,
		SummaryRevision: r.summaryRevision,
		ExpiresAt:       expires,
	}, true
}

func (r *Runner) quickLocked(current core.Snapshot, now time.Time) (QuickFacts, time.Time, bool) {
	if !r.activeLocked(current) || r.prepared.Recent.Samples == 0 {
		return QuickFacts{}, time.Time{}, false
	}
	return r.preparedQuickLocked(now)
}

func (r *Runner) preparedQuickLocked(now time.Time) (QuickFacts, time.Time, bool) {
	if r.quick.Recent.End <= r.quick.Recent.Start || !r.history.fresh(now) ||
		r.latest.Status != "active" || r.latest.Mode != r.history.mode || r.latest.GameTime != r.quick.Recent.End {
		return QuickFacts{}, time.Time{}, false
	}
	expires := r.history.last.Add(observationLifetime)
	quick := r.quick
	if !now.Before(quick.Build.ExpiresAt) {
		quick.Build = QuickBuild{}
	} else if expires.Before(quick.Build.ExpiresAt) {
		quick.Build.ExpiresAt = expires
	}
	return quick, expires, true
}

// Summary is a point-in-time, anonymous Go result. It is not a HUD payload.
// A caller must read again after a session change, failure or expiry.
type Summary struct {
	Mode             string
	Recent, Previous WindowSummary
	HasPrevious      bool
	SelfChange       RateChange
	SelfChangeKnown  bool
	RiftGaps         RiftGaps
}

type WindowSummary struct {
	sampleStart, sampleEnd float64
	Start, End, Samples    int
	Self                   SeatChanges
	Allies, Opponents      TeamSummary
}

// TeamTotal exposes coverage even when a full total is unavailable.
type TeamTotal struct {
	Coverage int
	sum      int
}

func (t TeamTotal) Value() (int, bool) {
	if t.Coverage != 5 {
		return 0, false
	}
	return t.sum, true
}

func (t *TeamTotal) add(value int, known bool) {
	if known {
		t.Coverage++
		t.sum += value
	}
}

type TeamSummary struct {
	Kills, EndKills, LevelsGained, EndLevels TeamTotal
	// Match by side and champion within this game only. No lane order implied.
	Gear    [5]GearObservation
	members [5]member
}

type GearObservation struct {
	ChampionID     int
	Known          bool
	Added, Removed [7]int32
}

// SummaryFor reads both sides, both windows and mode from the same generation.
// No new sampling, callbacks, or state retained between reads.
func (r *Runner) SummaryFor(current core.Snapshot, seconds int) (Summary, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	m, ok := r.measurementsLocked(current, seconds)
	if !ok {
		return Summary{}, false
	}
	return m.summary(r.history.mode), true
}

func (m *Measurements) summary(mode string) Summary {
	out := Summary{Mode: mode, HasPrevious: m.HasPrevious}
	var self int
	out.Recent, self = m.Recent.summary()
	if mode == "rift" && out.Recent.End > out.Recent.Start {
		a, b := out.Recent.Allies, out.Recent.Opponents
		out.RiftGaps.Kills = gapOver(compareTotals(a.EndKills, b.EndKills), compareTotals(a.Kills, b.Kills))
		out.RiftGaps.Levels = gapOver(compareTotals(a.EndLevels, b.EndLevels), compareTotals(a.LevelsGained, b.LevelsGained))
	}
	if m.HasPrevious {
		out.Previous, _ = m.Previous.summary()
		out.SelfChange, out.SelfChangeKnown = m.Change(self)
	}
	return out
}

// projectRoster guarantees five seats per side and a unique self. The timeline
// discards both intervals if the roster or self association changes.
func (p *Period) summary() (WindowSummary, int) {
	out := WindowSummary{sampleStart: p.sampleStart, sampleEnd: p.sampleEnd, Start: p.Start, End: p.End, Samples: p.Samples}
	self := -1
	var allies, opponents int
	for i := range p.Seats {
		v := &p.Seats[i]
		if v.Self {
			self, out.Self = i, *v
		}
		if v.Allied {
			out.Allies.observe(allies, v)
			allies++
		} else {
			out.Opponents.observe(opponents, v)
			opponents++
		}
	}
	return out, self
}

func (t *TeamSummary) observe(index int, v *SeatChanges) {
	t.Kills.add(v.Kills, v.KillsKnown)
	t.EndKills.add(v.EndKills, v.EndKillsKnown)
	t.LevelsGained.add(v.Levels, v.LevelsKnown)
	t.EndLevels.add(v.EndLevel, v.EndLevelKnown)
	t.members[index] = participation(v)
	t.Gear[index] = GearObservation{ChampionID: v.ChampionID, Known: v.EquipmentKnown, Added: v.Added, Removed: v.Removed}
}
