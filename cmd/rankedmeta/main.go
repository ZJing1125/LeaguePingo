// Command rankedmeta reduces authorized KR Match-V5 NDJSON offline.
// It does not contact Riot, read profiles or infer rank from a match result.
package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type participant struct {
	ChampionID                int
	TeamID                    int
	TeamPosition              string
	Win                       *bool
	GameEndedInEarlySurrender bool
}

type match struct {
	Metadata struct{ MatchID string }
	Info     struct {
		PlatformID, GameVersion      string
		MapID, QueueID, GameDuration int
		Participants                 []participant
	}
}

var lanes = map[string]string{"TOP": "top", "JUNGLE": "jungle", "MIDDLE": "mid", "BOTTOM": "adc", "UTILITY": "support"}

type counts struct{ wins, games int }

func (m *match) usable(patch string) bool {
	info := &m.Info
	if info.PlatformID != "KR" || !strings.HasPrefix(m.Metadata.MatchID, "KR_") ||
		!strings.HasPrefix(info.GameVersion, patch+".") || info.MapID != 11 ||
		info.QueueID != 420 && info.QueueID != 440 || len(info.Participants) != 10 ||
		info.GameDuration < 240 || info.GameDuration > 14400 {
		return false
	}
	if id, err := strconv.ParseUint(m.Metadata.MatchID[3:], 10, 64); err != nil || id == 0 {
		return false
	}
	var teams [2]int
	var winners [2]bool
	seen := map[int]bool{}
	for _, p := range info.Participants {
		if p.GameEndedInEarlySurrender || p.TeamID != 100 && p.TeamID != 200 ||
			p.Win == nil || p.ChampionID < 1 || p.ChampionID > 9999 || seen[p.ChampionID] {
			return false
		}
		seen[p.ChampionID] = true
		side := p.TeamID/100 - 1
		if teams[side] > 0 && winners[side] != *p.Win {
			return false
		}
		teams[side]++
		winners[side] = *p.Win
	}
	return teams == [2]int{5, 5} && winners[0] != winners[1]
}

func (m *match) add(cells map[string]counts) {
	phase := "early"
	if m.Info.GameDuration >= 1500 {
		phase = "late"
	} else if m.Info.GameDuration >= 900 {
		phase = "mid"
	}
	type position struct {
		team int
		lane string
	}
	tally := make(map[position]int)
	for _, p := range m.Info.Participants {
		tally[position{p.TeamID, p.TeamPosition}]++
	}
	for _, p := range m.Info.Participants {
		lane := lanes[p.TeamPosition]
		if lane == "" || tally[position{p.TeamID, p.TeamPosition}] != 1 {
			continue
		}
		k := fmt.Sprintf("%d,%s,%d,%s", m.Info.QueueID, lane, p.ChampionID, phase)
		c := cells[k]
		c.games++
		if *p.Win {
			c.wins++
		}
		cells[k] = c
	}
}

func reduce(in io.Reader, out io.Writer, patch, tier string) error {
	if !regexp.MustCompile(`^[1-9][0-9]?\.(0|[1-9][0-9]?)$`).MatchString(patch) ||
		!slices.Contains([]string{"all", "emerald+", "diamond+", "master+", "challenger"}, tier) {
		return errors.New("specify -patch and the input cohort -tier")
	}
	rows := map[string]counts{}
	seen := map[string]bool{}
	scanner := bufio.NewScanner(in)
	scanner.Buffer(nil, 2<<20)
	for scanner.Scan() {
		var m match
		if json.Unmarshal(scanner.Bytes(), &m) != nil {
			return errors.New("expected one Match-V5 object per line")
		}
		if !m.usable(patch) || seen[m.Metadata.MatchID] {
			continue
		}
		seen[m.Metadata.MatchID] = true
		m.add(rows)
	}
	if scanner.Err() != nil || len(rows) == 0 {
		return errors.New("no usable cohort or incomplete input")
	}
	keys := make([]string, 0, len(rows))
	for k := range rows {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	w := csv.NewWriter(out)
	if err := w.Write(strings.Split("patch,region,tier,queue,role,champion,phase,wins,games", ",")); err != nil {
		return err
	}
	for _, k := range keys {
		row := append([]string{patch, "KR", tier}, strings.Split(k, ",")...)
		if err := w.Write(append(row, strconv.Itoa(rows[k].wins), strconv.Itoa(rows[k].games))); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}

func main() {
	patch := flag.String("patch", "", "game patch, e.g. 16.24")
	tier := flag.String("tier", "", "preselected population, e.g. all or emerald+")
	flag.Parse()
	if err := reduce(os.Stdin, os.Stdout, *patch, *tier); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
