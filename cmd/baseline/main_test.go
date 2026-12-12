package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOfflinePairs(t *testing.T) {
	dir := t.TempDir()
	write := func(name, data string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	var players []string
	for n := 9; n >= 0; n-- {
		role := []string{"TOP", "JUNGLE", "MIDDLE", "BOTTOM", "UTILITY"}[n%5]
		players = append(players, fmt.Sprintf(`{"participantId":%d,"teamId":%d,"championId":%d,"teamPosition":"%s","gameEndedInEarlySurrender":false,"puuid":"private"}`, n+1, 100+n/5*100, n+1, role))
	}
	detail := `{"metadata":{"matchId":"KR_7"},"info":{"gameId":7,"gameVersion":"16.24.1","queueId":420,"mapId":11,"gameMode":"CLASSIC","platformId":"KR","participants":[` + strings.Join(players, ",") + `]}}`
	m := write("detail", detail)
	h := write("history", `{"metadata":{"matchId":"KR_7"},"info":{"frameInterval":60000,"frames":[{"timestamp":0},
 {"timestamp":300000,"participantFrames":{"1":{"participantId":1,"level":5,"xp":2000,"totalGold":1234,"currentGold":100,"minionsKilled":0,"jungleMinionsKilled":0}}},
 {"timestamp":600000,"events":[{"type":"GAME_END","timestamp":600000}]}]}}`)
	var out bytes.Buffer
	if err := run([]string{"kr", m, h}, &out); err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		Champion, Minute, Usable int
		TotalGold                *struct{ Median float64 }
	}
	if err := json.Unmarshal(out.Bytes(), &rows); err != nil || len(rows) != 60 || strings.Contains(out.String(), "private") {
		t.Fatal("output")
	}
	for _, r := range rows {
		if r.Champion == 1 && r.Minute == 5 {
			if r.Usable != 1 || r.TotalGold == nil || r.TotalGold.Median != 1234 {
				t.Fatal(r)
			}
		} else if r.Usable != 0 || r.TotalGold != nil {
			t.Fatal(r)
		}
	}
	out.Reset()
	for _, bad := range []string{h, write("invalid", "private"), filepath.Join(dir, "private")} {
		err := run([]string{"kr", m, h, write("other", strings.ReplaceAll(strings.ReplaceAll(detail, "KR_7", "KR_8"), "gameId\":7", "gameId\":8")), bad}, &out)
		if err == nil || strings.Contains(err.Error(), "private") || out.Len() != 0 {
			t.Fatal("partial result or unsafe error")
		}
	}
}
