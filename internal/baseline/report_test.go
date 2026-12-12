package baseline

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"
)

func fixture(id int64, early, late, end int) (match, timeline) {
	var m match
	var history timeline
	m.Metadata.MatchID = fmt.Sprintf("KR_%d", id)
	history.Metadata = m.Metadata
	i := &m.Info
	i.GameID, i.PlatformID, i.GameVersion, i.GameMode, i.QueueID, i.MapID = id, "KR", "16.24.1.2", "CLASSIC", 420, 11
	for n := range 10 {
		pos := []string{"TOP", "JUNGLE", "MIDDLE", "BOTTOM", "UTILITY"}[n%5]
		i.Participants = append(i.Participants, participant{n + 1, 100 + n/5*100, n + 1, pos, new(false)})
	}
	history.Info.FrameInterval = 60000
	for _, point := range [][2]int{{0, 0}, {299900, early}, {300001, 9999}, {600000, late}} {
		if point[0] >= end {
			continue
		}
		f := frame{Timestamp: new(point[0]), ParticipantFrames: map[string]sample{}}
		for _, p := range i.Participants {
			f.ParticipantFrames[strconv.Itoa(p.ParticipantID)] = sample{p.ParticipantID, new(5), new(100), new(point[1]), new(10), new(2)}
		}
		history.Info.Frames = append(history.Info.Frames, f)
	}
	history.Info.Frames = append(history.Info.Frames, frame{Timestamp: &end, Events: []event{{Type: "GAME_END", Timestamp: &end}}})
	return m, history
}

func add(d *Dataset, m match, h timeline) error {
	a, _ := json.Marshal(m)
	b, _ := json.Marshal(h)
	return d.Add(bytes.NewReader(a), bytes.NewReader(b))
}

func TestCoverage(t *testing.T) {
	var d Dataset
	for i := range 5 {
		m, h := fixture(int64(i+1), 1000+i*100, 3000, 700000)
		switch i {
		case 0:
			m, h = fixture(1, 1000, 3000, 600000)
		case 1:
			delete(h.Info.Frames[3].ParticipantFrames, "1")
		case 2:
			h.Info.Frames[3].Timestamp = new(540000)
		case 3:
			delete(h.Info.Frames[1].ParticipantFrames, "1")
		case 4:
			h.Info.Frames[1].ParticipantFrames["1"] = sample{ParticipantID: 1}
		}
		if err := add(&d, m, h); err != nil {
			t.Fatal(err)
		}
	}
	rows := d.Rows()
	a, b, c := rows[0], rows[10], rows[20]
	if a.Started != 5 || a.Ongoing != 5 || a.Usable != 3 || *a.TotalGold != (Quartiles{1050, 1100, 1150}) || a.AgeMS.Median != 100 || a.CS.Median != 12 {
		t.Fatal(a)
	}
	if b.Started != 5 || b.Ongoing != 4 || b.Usable != 2 || b.TotalGold.Median != 3000 {
		t.Fatal(b)
	}
	if c.Started != 5 || c.Ongoing != 0 || c.Usable != 0 || c.TotalGold != nil {
		t.Fatal(c)
	}
	data, _ := json.Marshal(rows)
	if strings.Contains(string(data), "KR_") || !strings.Contains(string(data), `"Patch":"16.24"`) {
		t.Fatal("unexpected output")
	}
}

func TestRejectBeforeMutation(t *testing.T) {
	var d Dataset
	for n, edit := range []func(*match, *timeline){
		func(m *match, h *timeline) { h.Metadata.MatchID = "KR_2" },
		func(m *match, h *timeline) { m.Info.PlatformID = "CN" },
		func(m *match, h *timeline) { m.Info.GameVersion = "16.x" },
		func(m *match, h *timeline) { m.Info.QueueID = 1700 },
		func(m *match, h *timeline) { m.Info.Participants[0].TeamPosition = "" },
		func(m *match, h *timeline) { m.Info.Participants[0].ParticipantID = 2 },
		func(m *match, h *timeline) { m.Info.Participants[0].TeamID = 200 },
		func(m *match, h *timeline) { m.Info.Participants[0].GameEndedInEarlySurrender = new(true) },
		func(m *match, h *timeline) { h.Info.Frames[1].Timestamp = new(0) },
		func(m *match, h *timeline) { h.Info.Frames[4].Events = nil },
		func(m *match, h *timeline) { h.Info.Frames[1].ParticipantFrames["1"] = sample{ParticipantID: 2} },
		func(m *match, h *timeline) {
			h.Info.Frames[1].Events = []event{{Type: "ITEM_UNDO", Timestamp: new(100), ParticipantID: 1}}
		},
	} {
		m, h := fixture(1, 1000, 3000, 700000)
		edit(&m, &h)
		if add(&d, m, h) == nil || len(d.Rows()) != 0 {
			t.Fatal(n)
		}
	}
	m, h := fixture(1, 1000, 3000, 700000)
	h.Info.Frames[1].Events = []event{
		{Type: "ITEM_PURCHASED", Timestamp: new(100), ParticipantID: 1, ItemID: 12},
		{Type: "ITEM_SOLD", Timestamp: new(200), ParticipantID: 1, ItemID: 12},
		{Type: "ITEM_UNDO", Timestamp: new(300), ParticipantID: 1, AfterID: 12},
	}
	if add(&d, m, h) != nil || add(&d, m, h) == nil || d.Rows()[0].Started != 1 {
		t.Fatal("duplicate")
	}
}

func TestIsolationAndGrowth(t *testing.T) {
	var d Dataset
	for i, late := range []int{3050, 3900, 2400, 3000, 3000, 3000} {
		m, h := fixture(int64(i+1), 1500, late, 700000)
		switch i {
		case 3:
			m.Info.QueueID = 440
		case 4:
			m.Info.GameVersion = "16.23.1"
		case 5:
			m.Info.Participants[0].TeamPosition, m.Info.Participants[1].TeamPosition = "JUNGLE", "TOP"
		}
		if err := add(&d, m, h); err != nil {
			t.Fatal(err)
		}
	}
	a, b := d.Rows()[0], d.Rows()[10]
	if a.Started != 3 || a.TotalGold.Q1 != a.TotalGold.Q3 || *b.TotalGold != (Quartiles{2725, 3050, 3475}) {
		t.Fatal(a, b)
	}
}

func TestMechanics(t *testing.T) {
	const input = `{"other":[],"Characters/Kayle/Spells/KaylePassiveAbility/KaylePassive":{"mSpell":{"DataValues":[
 {"name":"LevelForPassiveRank0","values":[1.0]},
 {"name":"LevelForPassiveRank1","values":[6,6]},
 {"name":"LevelForPassiveRank2","values":[11]},
 {"name":"LevelForPassiveRank3","values":[16]}]}}}`
	if got, err := KayleLevels(strings.NewReader(input)); err != nil || got != [4]int{1, 6, 11, 16} {
		t.Fatal(got, err)
	}
	for _, change := range []string{"6,7", "12", "6.5", ""} {
		if _, err := KayleLevels(strings.NewReader(strings.Replace(input, "6,6", change, 1))); err == nil {
			t.Fatal(change)
		}
	}
}

func TestSameOpeningDifferentTrajectories(t *testing.T) {
	// Two opposing top laners have the same opening gap in all three matches.
	// A later difference must come from observed data, never from elapsed time alone.
	for _, gap := range []int{100, 500, -400} {
		m, h := fixture(1, 1500, 3000+gap, 700000)
		*h.Info.Frames[1].ParticipantFrames["6"].TotalGold = 1000
		*h.Info.Frames[3].ParticipantFrames["6"].TotalGold = 3000
		var d Dataset
		if err := add(&d, m, h); err != nil {
			t.Fatal(err)
		}
		differences := map[int]float64{}
		for _, row := range d.Rows() {
			if row.Position != "TOP" || row.Usable == 0 {
				continue
			}
			switch row.Champion {
			case 1:
				differences[row.Minute] += row.TotalGold.Median
			case 6:
				differences[row.Minute] -= row.TotalGold.Median
			}
		}
		if differences[5] != 500 || differences[10] != float64(gap) {
			t.Fatal(differences)
		}
	}
}
