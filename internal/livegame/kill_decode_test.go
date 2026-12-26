package livegame

import (
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func BenchmarkTenSeatEvents(b *testing.B) {
	var events []string
	for i := 1; i <= 100; i++ {
		events = append(events, fmt.Sprintf(`{"EventID":%d,"EventName":"ChampionKill","EventTime":%d,"KillerName":"private0#X","VictimName":"private5#X","Assisters":["private1#X","private2#X"]}`, i, i))
	}
	body := strings.Replace(tenRows(false), `"gameData":`, `"events":{"Events":[`+strings.Join(events, ",")+`]},"gameData":`, 1)
	body = strings.Replace(body, `"gameTime":1`, `"gameTime":101`, 1)
	b.Run("ranked", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			raw, err := readFrame(strings.NewReader(body), (*Raw).decodeRanked)
			if err != nil || len(raw.Events.Events) != 100 || len(raw.kills) != 0 {
				b.Fatal("invalid ranked frame")
			}
		}
	})
	for _, detailed := range []bool{false, true} {
		b.Run(fmt.Sprintf("detail=%t", detailed), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				raw, err := decodeFrame(strings.NewReader(body), detailed)
				if err != nil || len(raw.Events.Events) != 100 || (len(raw.kills) == 100) != detailed {
					b.Fatal("invalid benchmark frame")
				}
			}
		})
	}
}

type localSampleTransport struct {
	body     string
	requests int
}

func (f *localSampleTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.String() != endpoint || req.Method != http.MethodGet {
		return nil, fmt.Errorf("unexpected request")
	}
	f.requests++
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(f.body))}, nil
}

func TestContributionClientUsesOneReadAndUnchangedSnapshot(t *testing.T) {
	transport := &localSampleTransport{body: strings.Replace(tenRows(true), `"gameData":`, `"events":{"Events":[`+sharedKills+`]},"gameData":`, 1)}
	client := &Client{http: &http.Client{Transport: transport}}
	ordinary, err := client.Read(t.Context())
	if err != nil || len(ordinary.kills) != 0 || transport.requests != 1 {
		t.Fatal("ordinary projection")
	}
	detailed, err := client.readContribution(t.Context())
	if err != nil || len(detailed.kills) != 2 || transport.requests != 2 {
		t.Fatal("detailed projection")
	}
	detailed.kills = nil
	if !reflect.DeepEqual(ordinary, detailed) {
		t.Fatal("changed normal observations")
	}
	transport.body = strings.Repeat(" ", 2<<20) + transport.body
	if _, err = client.readContribution(t.Context()); err == nil {
		t.Fatal("accepted oversized response")
	}
}

func TestOnlyRankedRiftRequestsKillEvents(t *testing.T) {
	r := Runner{contributions: contributionWindows{anchor: 12, segment: 1}}
	for _, q := range []int{0, 420, 440, 450, 2400, 430} {
		for _, mode := range []string{"rift", "aram", "hextech_aram", "other"} {
			r.queue, r.history.mode = q, mode
			want := (q == 420 || q == 440) && mode == "rift"
			if r.needsKillEvents(11) || r.needsKillEvents(131) != want || r.needsKillEvents(132) != want {
				t.Fatal(q, mode)
			}
		}
	}
}

func TestExplicitEmptyFeedIsDistinctFromMissingObservation(t *testing.T) {
	empty := killSample(t, tenRows(true), "")
	if empty.kills == nil || len(empty.kills) != 0 {
		t.Fatal("empty event list was treated as missing")
	}
	var l coreLedger
	l.add(0, coreEvidence{fight: 5, kills: []killRecord{{id: 5}}, target: conversionEvent{id: 9}})
	if l.revalidate(indexEvidence(Raw{})) || !l.revalidate(indexEvidence(empty)) || l.hasEvidence() {
		t.Fatal("wrong correction on unavailable versus explicit empty events")
	}
}
