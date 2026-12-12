package livegame

import (
	"context"
	"math"
	"testing"
	"time"
)

func measuredHistory(t testing.TB, mutate func(int, *roster)) timeline {
	r := readTen(t, tenRows(true))
	var h timeline
	now := time.Now()
	for i := 0; i <= 400; i++ {
		mutate(i, r.roster)
		h.observe(r, Snapshot{Status: "active", Mode: "rift", GameTime: i}, "Ahri", fixturePatch, now.Add(time.Duration(i-400)*time.Second))
	}
	return h
}

func TestAdjacentChanges(t *testing.T) {
	h := measuredHistory(t, func(i int, r *roster) {
		switch i {
		case 300:
			r[0].scores.Deaths++
		case 301:
			r[0].scores.Kills += 2
			r[1].scores.Kills++
			r[0].scores.Assists++
			r[0].level++
			r[0].scores.CreepScore += 10
			r[0].gear = [7]int32{1001, 1001}
			r[1].gear = [7]int32{1001}
		}
	})
	m, ok := h.measure(100, time.Now())
	if !ok || !m.HasPrevious || m.Previous.Start != 200 || m.Previous.End != 300 || m.Recent.Start != 300 || m.Recent.End != 400 || m.Recent.Samples != 101 {
		t.Fatal("adjacent endpoints")
	}
	a := m.Recent.Seats[0]
	if !a.KDAKnown || a.Takedowns != 3 || a.Deaths != 0 || !a.ParticipationKnown || a.Participation != 1 || !a.CSKnown || a.ObservedCS != 10 || !a.LevelsKnown || a.Levels != 1 || !a.EquipmentKnown {
		t.Fatal(a)
	}
	if a.Added != [7]int32{0, 1001} || a.Removed != [7]int32{} || m.Recent.Seats[1].Added != [7]int32{} {
		t.Fatal("slot order or duplicates")
	}
	if !m.Recent.Seats[2].ParticipationKnown || m.Recent.Seats[2].Participation != 0 || m.Recent.Seats[5].ParticipationKnown {
		t.Fatal("zero vs undefined")
	}
	if c, ok := m.Change(0); !ok || c.TakedownsPerMinute != 1.8 || c.DeathsPerMinute != -0.6 {
		t.Fatal(c)
	}
	m.Previous.Start = 180
	if c, _ := m.Change(0); c.DeathsPerMinute != -0.5 {
		t.Fatal("unequal durations")
	}
	long, ok := h.measure(300, time.Now())
	if !ok || long.HasPrevious {
		t.Fatal("invented previous window")
	}
	if _, ok := long.Change(0); ok {
		t.Fatal("invented trend")
	}
}

func TestMeasurementMissingAndInconsistent(t *testing.T) {
	h := measuredHistory(t, func(i int, r *roster) {
		switch i {
		case 380:
			r[1].scores.Kills = 0
			r[2].gearKnown = false
			r[3].level = 0
			r[4].scores.CreepScore--
		case 381:
			r[1].scores.Kills = 3
			r[2].gearKnown = true
			r[3].level = 11
			r[4].scores.CreepScore++
			r[0].scores.Kills++
			r[5].scores.Kills++
			r[6].scores.Assists += 2
		}
	})
	m, ok := h.measure(60, time.Now())
	if !ok {
		t.Fatal("window")
	}
	v := m.Recent.Seats
	if !v[0].KDAKnown || v[0].ParticipationKnown || v[1].KDAKnown || v[2].EquipmentKnown || v[3].LevelsKnown || v[4].CSKnown || !v[5].ParticipationKnown || v[6].ParticipationKnown {
		t.Fatal("field isolation")
	}
	if _, ok := m.Change(1); ok {
		t.Fatal("missing interval")
	}
}

func TestMeasurementsScope(t *testing.T) {
	s, _ := guideFixture()
	r := NewRunner(context.Background(), nil, nil)
	r.owner, r.queue, r.gamePatch, r.champion = owner(s), s.QueueID, fixturePatch, "Ahri"
	r.history = measuredHistory(t, func(int, *roster) {})
	m, ok := r.MeasurementsFor(s, 60)
	if !ok {
		t.Fatal("valid scope")
	}
	var self, allies int
	for _, v := range m.Recent.Seats {
		if v.Self {
			self++
		}
		if v.Allied {
			allies++
		}
	}
	if self != 1 || allies != 5 {
		t.Fatal("team association")
	}
	s.GameID++
	if _, ok = r.MeasurementsFor(s, 60); ok {
		t.Fatal("stale scope")
	}
	s.GameID--
	r.Close()
	if _, ok = r.MeasurementsFor(s, 60); ok {
		t.Fatal("closed runner")
	}
}

func BenchmarkMeasurements(b *testing.B) {
	h := measuredHistory(b, func(int, *roster) {})
	now := time.Now()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, ok := h.measure(120, now); !ok {
			b.Fatal("window")
		}
	}
}

func TestIrregularIntervals(t *testing.T) {
	raw := readTen(t, tenRows(false))
	var h timeline
	now := time.Now()
	for _, sec := range []int{0, 2, 5, 7, 10, 12, 15} {
		if sec == 2 || sec == 12 {
			raw.roster[0].scores.Kills++
		}
		h.observe(raw, Snapshot{Status: "active", Mode: "rift", GameTime: sec}, "Ahri", fixturePatch, now.Add(time.Duration(sec-15)*time.Second))
	}
	// Requested 6s: 15-6=9 falls between 7 and 10. 7-6=1 falls between 0 and 2.
	m, ok := h.measure(6, now)
	if !ok || !m.HasPrevious || m.Previous.Start != 0 || m.Previous.End != 7 || m.Recent.Start != 7 || m.Recent.End != 15 || m.Recent.Samples != 4 {
		t.Fatal("actual sample times")
	}
	if change, ok := m.Change(0); !ok || math.Abs(change.TakedownsPerMinute-(60.0/8-60.0/7)) > 1e-10 {
		t.Fatal("unbalanced intervals")
	}
	if _, ok := h.measure(6, now.Add(4*time.Second)); ok {
		t.Fatal("expired measurements")
	}
}
