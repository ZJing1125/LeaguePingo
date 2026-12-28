package livegame

import (
	_ "embed"
	"encoding/csv"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

// A release may ship aggregate Korean ranked results. No player data,
// external calls, or manual strength ratings are required during play.
//
//go:embed ranked_meta.csv
var rankedData string

type metaCell struct {
	queue, champion int
	role            string
}

type bucket struct{ wins, games int }

type metaTable struct {
	patch, tier string
	cells       map[metaCell][3]bucket
}

var rankedMeta, metaError = readRankedData(rankedData)

func readRankedData(data string) (metaTable, error) {
	r := csv.NewReader(strings.NewReader(data))
	fields, err := r.Read()
	if err != nil || !slices.Equal(fields, strings.Split("patch,region,tier,queue,role,champion,phase,wins,games", ",")) {
		return metaTable{}, fmt.Errorf("invalid ranked header")
	}
	t := metaTable{cells: make(map[metaCell][3]bucket)}
	for line := 2; ; line++ {
		row, err := r.Read()
		if err == io.EOF {
			return t, nil
		}
		invalid := fmt.Errorf("invalid ranked aggregate at line %d", line)
		if err != nil || patch(row[0]) != row[0] || row[0] == "" || row[1] != "KR" || !validPopulation(row[2]) {
			return metaTable{}, invalid
		}
		if t.patch == "" {
			t.patch, t.tier = row[0], row[2]
		}
		if t.patch != row[0] || t.tier != row[2] || !slices.Contains([]string{"top", "jungle", "mid", "adc", "support"}, row[4]) {
			return metaTable{}, invalid
		}
		queue, e1 := strconv.Atoi(row[3])
		id, e2 := strconv.Atoi(row[5])
		win, e3 := strconv.Atoi(row[7])
		n, e4 := strconv.Atoi(row[8])
		phase := slices.Index([]string{"early", "mid", "late"}, row[6])
		if e1 != nil || e2 != nil || e3 != nil || e4 != nil || queue != 420 && queue != 440 ||
			id <= 0 || id > 9999 || phase < 0 || n < 1 || n > 1_000_000_000 || win < 0 || win > n {
			return metaTable{}, invalid
		}
		k := metaCell{queue, id, row[4]}
		v := t.cells[k]
		if v[phase].games != 0 {
			return metaTable{}, invalid
		}
		v[phase] = bucket{win, n}
		t.cells[k] = v
	}
}

// Shrink patch win rate toward parity and duration buckets toward the
// champion baseline. A duration association is only a weak prior.
func metaRate(v [3]bucket, phase int) float64 {
	var n, wins float64
	for _, b := range v {
		n += float64(b.games)
		wins += float64(b.wins)
	}
	base := (wins + 100) / (n + 200)
	b := v[phase]
	return (float64(b.wins) + 400*base) / (float64(b.games) + 400)
}

func matchedLanes(live *roster) (optionalTeam, [2]map[string]int) {
	var self optionalTeam
	var lanes [2]map[string]int
	lanes[0], lanes[1] = map[string]int{}, map[string]int{}
	for _, p := range live {
		if p.team != 1 && p.team != 2 {
			return 0, lanes
		}
		if p.self {
			self = p.team
		}
		side := lanes[p.team-1]
		if _, duplicate := side[p.lane]; duplicate {
			side[p.lane] = 0
		} else {
			side[p.lane] = p.champion
		}
	}
	return self, lanes
}

func (t metaTable) estimate(version string, queue int, live *roster, second int) Contrast {
	if live == nil || t.patch == "" || version != t.patch {
		return Contrast{}
	}
	self, lanes := matchedLanes(live)
	if self == 0 {
		return Contrast{}
	}
	phase, _ := riftPhase(second)
	i := slices.Index([]string{"early", "mid", "late"}, phase)
	var delta float64
	var pairs int
	for _, lane := range []string{"top", "jungle", "mid", "adc", "support"} {
		a := t.cells[metaCell{queue, lanes[self-1][lane], lane}]
		b := t.cells[metaCell{queue, lanes[2-self][lane], lane}]
		if a[i].games == 0 || b[i].games == 0 {
			continue
		}
		delta += max(-0.1, min(0.1, metaRate(a, i)-metaRate(b, i)))
		pairs++
	}
	if pairs == 0 {
		return Contrast{}
	}
	// Unmatched lanes contribute nothing. Even all five cannot dominate.
	var value int
	if delta >= 0.05 {
		value = 1
	} else if delta <= -0.05 {
		value = -1
	}
	return Contrast{Known: true, Value: value}
}
