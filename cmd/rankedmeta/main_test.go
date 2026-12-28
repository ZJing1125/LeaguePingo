package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestRankedInputCohorts(t *testing.T) {
	var m match
	m.Metadata.MatchID = "KR_100"
	m.Info.PlatformID, m.Info.GameVersion = "KR", "16.24.123"
	m.Info.MapID, m.Info.QueueID, m.Info.GameDuration = 11, 420, 1499
	for i := range 10 {
		won := i < 5
		lane := []string{"TOP", "JUNGLE", "MIDDLE", "BOTTOM", "UTILITY"}[i%5]
		m.Info.Participants = append(m.Info.Participants, participant{
			ChampionID: i + 1, TeamID: 100 * (1 + i/5), TeamPosition: lane, Win: &won,
		})
	}
	var in, out bytes.Buffer
	enc := json.NewEncoder(&in)
	add := func() {
		if err := enc.Encode(m); err != nil {
			t.Fatal(err)
		}
	}
	add()
	add()
	m.Metadata.MatchID = "KR_101"
	m.Info.QueueID, m.Info.GameDuration = 440, 1500
	m.Info.Participants[0].TeamPosition = ""
	add()
	m.Metadata.MatchID, m.Info.GameVersion = "KR_102", "16.23.1"
	add()
	m.Metadata.MatchID, m.Info.GameVersion = "KR_103", "16.24.1"
	m.Info.Participants[3].GameEndedInEarlySurrender = true
	add()
	if err := reduce(&in, &out, "16.24", "all"); err != nil {
		t.Fatal(err)
	}
	s := out.String()
	if strings.Contains(s, "KR_") || strings.Count(s, "\n") != 20 || !strings.Contains(s, "420,mid,3,mid,1,1") ||
		!strings.Contains(s, "440,support,10,late,0,1") || strings.Contains(s, "440,top,1,") {
		t.Fatal("wrong scope or denominator", s)
	}
	out.Reset()
	if err := reduce(strings.NewReader("PRIVATE"), &out, "16.24", "all"); err == nil || out.Len() > 0 || strings.Contains(err.Error(), "PRIVATE") {
		t.Fatal("invalid input exposed")
	}
}
