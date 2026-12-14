package livegame

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

// Offline only. The overlay exposes the existing anonymous measurement fixtures
// to the replay without adding a production export or a persistent data file.
func TestReplay27(t *testing.T) {
	s, _ := guideFixture()
	r := NewRunner(context.Background(), nil, nil)
	defer r.Close()
	r.owner, r.queue, r.gamePatch, r.champion = owner(s), s.QueueID, fixturePatch, "Ahri"
	read := func(mutate func(int, *roster)) Measurements {
		r.history = measuredHistory(t, mutate)
		m, ok := r.MeasurementsFor(s, 120)
		if !ok || !m.HasPrevious || m.Previous.Start != 160 || m.Previous.End != m.Recent.Start || m.Recent.End != 400 {
			t.Fatal("missing adjacent intervals")
		}
		return m
	}
	// Same totals, different co-occurrences.
	assists := func(together bool) Measurements {
		return read(func(i int, p *roster) {
			switch i {
			case 300, 330, 360, 390:
				p[0].scores.Kills++
				p[5].scores.Deaths++
				if i < 360 {
					p[1].scores.Assists++
				}
				if (i < 360) == together {
					p[2].scores.Assists++
				}
			}
		})
	}
	a, b := assists(true), assists(false)
	if a != b || a.Recent.Seats[2].Assists != 2 {
		t.Fatal("assists are not comparable")
	}

	cases := map[string]any{}
	for _, name := range []string{"full", "missing", "zero", "tied"} {
		m := read(func(i int, p *roster) {
			for j := range p {
				if p[j].self {
					p[j].level = 13 // counter encodes observed level + 1
					if name == "tied" {
						p[j].level--
					}
					if name != "zero" && (i == 200 || i == 320 || i == 370) {
						p[j].scores.Assists++
					}
				}
			}
			if i == 350 {
				p[5].level++
			}
			if name == "missing" && i == 350 {
				p[0].scores.Kills = 0
			}
			if name == "zero" {
				return
			}
			switch i {
			case 200, 320, 370:
				p[1].scores.Kills++
				p[5].scores.Deaths++
			case 330, 380:
				p[2].scores.Kills++
				p[6].scores.Deaths++
			}
		})
		for j, v := range m.Recent.Seats {
			if !v.Self {
				continue
			}
			delta, ok := m.Change(j)
			if !ok {
				t.Fatal("lost independent personal counts")
			}
			cases[name] = map[string]any{"rateChange": delta.TakedownsPerMinute, "before": m.Previous.Seats, "after": m.Recent.Seats}
		}
	}
	for _, kind := range []string{"session", "queue", "disconnect", "connection", "account", "version", "stale"} {
		next := s
		switch kind {
		case "session":
			next.GameID++
		case "queue":
			next.QueueID = 450
		case "disconnect":
			next.Connected = false
		case "connection":
			next.ConnectionID++
		case "account":
			next.SelfKey = "other"
		case "version":
			next.GameVersion = "99.99.1"
		case "stale":
			r.history.last = r.history.last.Add(-4 * time.Second)
		}
		if _, ok := r.MeasurementsFor(next, 120); ok {
			t.Fatal("invalid scope", kind)
		}
	}
	var gaps [2][2]int
	for i, owned := range [][]int{{1058}, {1058, 1058}} {
		for j, target := range []int{3089, 3157} {
			cost, ok := bundledItems.quote(target, owned)
			if !ok {
				t.Fatal("missing recipe")
			}
			gaps[i][j] = max(0, cost-800)
		}
	}
	cases["gaps"] = gaps
	cases["version"] = bundledItems.Version
	data, err := json.Marshal(cases)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("REPLAY27=%s", data)
}
