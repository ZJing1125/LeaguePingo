package liveprobe

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestMatchReplayChecksWindowInputs(t *testing.T) {
	for _, scenario := range []string{"event-names", "consistent", "unmatched", "gap", "quiet", "mismatch", "incomplete-kda", "invalid-feed", "retimed", "roster"} {
		t.Run(scenario, func(t *testing.T) {
			var buf bytes.Buffer
			r, err := startMatch(&buf, "16.24", 440)
			if err != nil {
				t.Fatal(err)
			}
			for sec := 0; sec <= 241; sec++ {
				var l links
				o := decodeAuditFrame(t, sec, scenario, &l)
				var fail error
				if scenario == "gap" && sec >= 50 && sec <= 54 {
					fail = errors.New("PRIVATE")
				}
				if reason, err := r.accept(time.Duration(sec)*time.Second, time.Millisecond, o, l, fail); err != nil || reason != "" {
					t.Fatal(reason, err)
				}
			}
			if err := r.finish(242*time.Second, "cancelled"); err != nil {
				t.Fatal(err)
			}
			m, err := ReplayMatch(bytes.NewReader(buf.Bytes()))
			if err != nil || m.ChangedWindows != 0 || m.Participation.Windows < 1 || m.Attempts != 242 {
				t.Fatalf("replay failed: %v %+v", err, m)
			}
			if len(m.Sweep) != 2 || m.Sweep[0].Offset != 30 || m.Sweep[1].Offset != 90 {
				t.Fatal("expected separate replay anchors")
			}
			if scenario == "consistent" && (m.Live.ObservedFrames != 242 || m.ShiftedLive.ObservedFrames != 182 ||
				m.Sweep[0].Live.ObservedFrames != 212 || m.Sweep[1].Live.ObservedFrames != 152) {
				t.Fatal("missing or pooled anchor frames", m.Live, m.ShiftedLive, m.Sweep)
			}
			if scenario == "quiet" && (m.Live.Entered != 0 || m.ShiftedLive.Entered != 0 ||
				m.Sweep[0].Live.Entered != 0 || m.Sweep[1].Live.Entered != 0) {
				t.Fatal("quiet windows cannot create a core")
			}
			if scenario == "event-names" {
				p := m.Participation
				if p.Matched != 1 || p.Outcomes["consistent"] != 1 || p.LastHits.MatchedResources != 1 || p.LastHits.MatchedStructures != 2 || m.GameOnly != 7 || m.Exact != 0 {
					t.Fatalf("lost game name reference or attribution: %+v %+v", p, m)
				}
			}
			z, err := gzip.NewReader(bytes.NewReader(buf.Bytes()))
			if err != nil {
				t.Fatal(err)
			}
			plain, err := io.ReadAll(z)
			if err != nil {
				t.Fatal(err)
			}
			for _, s := range []string{"PRIVATE", "legacy", "Ahri", "#TAG", "minion", "riotId", "KillerName"} {
				if bytes.Contains(plain, []byte(s)) {
					t.Fatal("leaked a raw identity or string")
				}
			}
			if partial, err := ReplayMatch(bytes.NewReader(buf.Bytes()[:buf.Len()-8])); err == nil || partial.Successes == 0 {
				t.Fatal("truncation must retain a readable prefix but fail verification")
			}
		})
	}
}

func TestOneLaunchWaitsAndStopsAfterOneGame(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var buf bytes.Buffer
		c := NewClient()
		defer c.Close()
		calls, starts := 0, 0
		c.http.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
			if r.URL.String() != endpoint || r.Method != "GET" {
				t.Fatal("unexpected request")
			}
			calls++
			if calls <= 180 || calls > 190 && calls <= 194 {
				return nil, errors.New("PRIVATE")
			}
			end := ""
			if calls == 200 {
				end = `{"EventID":0,"EventName":"GameEnd","EventTime":99}`
			}
			body := fmt.Sprintf(`{"gameData":{"mapNumber":11,"gameMode":"CLASSIC","gameTime":%d},"events":{"Events":[%s]}}`, calls, end)
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
		})
		reason, err := RecordMatch(t.Context(), &buf, c, "16.24", 420, func() { starts++ })
		if err != nil || calls != 200 || starts != 1 || reason != "game-end" {
			t.Fatal(reason, calls, starts, err)
		}
		m, err := ReplayMatch(&buf)
		if err != nil || m.Attempts != 20 || m.Successes != 16 || m.Queue != 420 {
			t.Fatal(err, m)
		}
	})
}

func TestMatchLimits(t *testing.T) {
	for _, tc := range []struct {
		name    string
		elapsed time.Duration
		noData  bool
		sec     int
		want    string
	}{
		{"pregame", waitBudget, true, 0, "no-game"},
		{"restart", time.Minute, false, 2, "clock-reset"},
		{"long-game", time.Hour, false, 3605, ""},
		{"limit", matchBudget, false, 7205, "time-limit"},
		{"disconnected", lossBudget, true, 0, "connection-lost"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var b bytes.Buffer
			r, _ := startMatch(&b, "16.24", 420)
			if tc.name != "pregame" {
				var l links
				o := decodeAuditFrame(t, 5, "quiet", &l)
				if why, err := r.accept(0, 0, o, l, nil); why != "" || err != nil {
					t.Fatal(why, err)
				}
			}
			var l links
			o := decodeAuditFrame(t, tc.sec, "quiet", &l)
			var fail error
			if tc.noData {
				fail = errInvalid
			}
			if stop, err := r.accept(tc.elapsed, 0, o, l, fail); stop != tc.want || err != nil {
				t.Fatal(stop, err)
			}
		})
	}
	if _, err := startMatch(io.Discard, "16.24", 2400); err == nil {
		t.Fatal("accepted wrong queue")
	}
	if _, err := startMatch(brokenWriter{}, "16.24", 440); err == nil {
		t.Fatal("write failure ignored")
	}
}

func TestFrameTokensRejectUnknownsAndPreserveCollisions(t *testing.T) {
	src := `{"gameData":{"mapNumber":11,"gameMode":"CLASSIC","gameTime":8},"allPlayers":[
 {"riotId":"PRIVATE#A","riotIdGameName":"PRIVATE","position":"JUNGLE"},{"riotId":"PRIVATE#B","riotIdGameName":"PRIVATE","position":"PRIVATE"}],
 "events":{"Events":[{"EventID":0,"EventTime":6,"EventName":"ChampionKill","KillerName":"PRIVATE","VictimName":"OTHER","Assisters":[]},{"EventID":1,"EventTime":7,"EventName":"PRIVATE"}]}}`
	var l links
	if _, err := decode([]byte(src), &l); err != nil {
		t.Fatal(err)
	}
	var state replayState
	if err := state.observeFeed(&l); err != nil || state.report.Ambiguous != 1 || state.report.Unlisted != 1 {
		t.Fatal(err, state.report)
	}
	b, _ := json.Marshal(l)
	if bytes.Contains(b, []byte("PRIVATE")) || bytes.Contains(b, []byte("OTHER")) || l.Positions[0] != "JUNGLE" || l.Positions[1] != "" {
		t.Fatal("not sanitized")
	}
}

func TestMatchObjectiveDetailsAreWhitelisted(t *testing.T) {
	src := `{"gameData":{"mapNumber":11,"gameMode":"CLASSIC","gameTime":45},"events":{"Events":[
		{"EventID":0,"EventTime":1,"EventName":"DragonKill","DragonType":"Elder","Stolen":"True"},
		{"EventID":1,"EventTime":2,"EventName":"TurretKilled","TurretKilled":"Turret_T2_C_01_A"},
		{"EventID":2,"EventTime":3,"EventName":"InhibKilled","InhibKilled":"Barracks_T1_L1"},
		{"EventID":3,"EventTime":4,"EventName":"GameEnd","Result":"Win"},
		{"EventID":4,"EventTime":5,"EventName":"DragonKill","DragonType":"PRIVATE","Stolen":"PRIVATE"},
		{"EventID":5,"EventTime":6,"EventName":"TurretKilled","TurretKilled":"Turret_T2_C_01_A_PRIVATE"},
		{"EventID":6,"EventTime":7,"EventName":"GameEnd","Result":"PRIVATE"}
	]}}`
	var l links
	if _, err := decode([]byte(src), &l); err != nil || l.Feed == nil || len(*l.Feed) != 7 {
		t.Fatal("missing fixture events")
	}
	for i, want := range []string{"Elder", "Turret_T2_C_01_A", "Barracks_T1_L1", "Win", "", "", ""} {
		got := (*l.Feed)[i].Objective
		if got.Kind != want || i == 0 && (got.Stolen == nil || !*got.Stolen) || i > 0 && got.Stolen != nil {
			t.Fatal("bad objective projection", i)
		}
	}
}
