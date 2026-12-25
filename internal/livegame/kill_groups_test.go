package livegame

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

const sharedKills = `{"EventID":10,"EventName":"ChampionKill","EventTime":60.5,"KillerName":"private0#X","VictimName":"private5#X","Assisters":["private1#X","private2#X"]},
{"EventID":11,"EventName":"ChampionKill","EventTime":120.4,"KillerName":"private0#X","VictimName":"private5#X","Assisters":[]}`

func killSample(t testing.TB, body, events string) Raw {
	t.Helper()
	raw, err := decodeFrame(strings.NewReader(strings.Replace(body, `"gameData":`, `"events":{"Events":[`+events+`]},"gameData":`, 1)), true)
	if err != nil || raw.roster == nil {
		t.Fatal("missing sample")
	}
	return raw
}

func TestClosedKillGroups(t *testing.T) {
	separate := strings.Replace(strings.Replace(sharedKills, `,"private2#X"`, "", 1), `"Assisters":[]`, `"Assisters":["private2#X"]`, 1)
	for _, flip := range []bool{true, false} {
		for _, events := range []string{sharedKills, separate} {
			r, s := summaryFixture(t, timeline{})
			r.emit = func(string, any) {}
			body := tenRows(flip)
			if flip {
				body = strings.Replace(body, "private0#X", "private5#X", 1)
			}
			raw := readTen(t, body)
			detail := false
			live := normalize(raw, s.QueueID, nil)
			now := time.Now()
			for sec := 0; sec <= 241; sec++ {
				*raw.Game.Time = float64(sec) + 0.5
				live.GameTime = sec
				if sec == 60 || sec == 120 {
					for i, v := range raw.roster {
						score := &raw.roster[i].scores
						switch bundledItems.Champions[v.champion] {
						case "Ahri":
							if v.team == 1 {
								score.Kills++
							} else {
								score.Deaths++
							}
						case "Jinx":
							if sec == 60 {
								score.Assists++
							}
						case "Ashe":
							if (events == sharedKills) == (sec == 60) {
								score.Assists++
							}
						}
					}
				}
				raw.kills = nil
				if detail {
					raw.kills = killSample(t, body, events).kills
				}
				r.recordLocked(raw, live, now)
				detail = r.needsKillEvents(sec)
				if r.needsKillEvents(sec) != (sec == 120 || sec == 240) {
					t.Fatal("unexpected detail request", sec)
				}
				if sec != 121 && sec != 241 {
					continue
				}
				c, ok := r.ContributionAfter(s, 0)
				if !ok {
					t.Fatal("no closed contribution")
				}
				a, b := championIDs["Jinx"], championIDs["Ashe"]
				got, matched := c.GroupCoverage(sec == 241, !flip, a, b)
				want := 1
				if events == separate {
					want = 2
				}
				if !matched || got != (KillCoverage{2, want, want, true, false}) {
					t.Fatal(sec, flip, got, matched)
				}
				if _, ok := c.GroupCoverage(sec == 241, flip, a, b); ok {
					t.Fatal("wrong side")
				}
				if _, ok := c.GroupCoverage(sec == 241, !flip, a, a); ok {
					t.Fatal("duplicate")
				}
				if sec == 241 {
					period := r.contributions.previous
					if current, exact := c.GroupCoverage(false, !flip, a, b); !exact || current.TeamKills != 0 || period.Start != 120 {
						t.Fatal("boundary replayed")
					}
				}
				if sec == 121 {
					if _, ok := c.GroupCoverage(true, !flip, a, b); ok {
						t.Fatal("missing previous")
					}
					for _, bad := range []string{
						"",
						strings.Replace(sharedKills, "private1", "unknown", 1),
						strings.Replace(sharedKills, "private2", "private1", 1),
						strings.Replace(sharedKills, `"EventID":11`, `"EventID":10`, 1),
						strings.Replace(sharedKills, `"EventID":11,`, "", 1),
						strings.Replace(sharedKills, `"Assisters":[]`, `"Assisters":false`, 1),
						strings.Replace(sharedKills, "120.4", "120.6", 1),
						strings.Replace(sharedKills, "private2", "private6", 1),
						strings.Replace(sharedKills, "private1", "private3", 1),
					} {
						rawBad := killSample(t, body, bad)
						period := r.contributions.previous
						c.recentKills = checkedGroups(rawBad.kills, &period, 0.5, 120.5)
						bounds, exact := c.GroupCoverage(false, !flip, a, b)
						if exact || bounds != (KillCoverage{2, 1, 2, true, false}) {
							t.Fatal("unreliable evidence", bounds)
						}
					}
				}
			}
			encoded, _ := json.Marshal(raw)
			if strings.Contains(string(encoded), "private") {
				t.Fatal("identity escaped")
			}
		}
	}
}

func TestRecheckClosedKills(t *testing.T) {
	r, s := summaryFixture(t, timeline{})
	r.emit = func(string, any) {}
	raw := killSample(t, tenRows(false), sharedKills)
	live := normalize(raw, s.QueueID, nil)
	now := time.Now()
	for sec := 0; sec <= 241; sec++ {
		live.GameTime = sec
		*raw.Game.Time = float64(sec) + 0.5
		if sec == 120 {
			for i, v := range raw.roster {
				score := &raw.roster[i].scores
				if v.self {
					score.Kills += 2
				}
				if v.champion == championIDs["Ahri"] && !v.self {
					score.Deaths += 2
				}
				if v.champion == championIDs["Ashe"] || v.champion == championIDs["Jinx"] {
					score.Assists++
				}
			}
		}
		if sec == 241 {
			body := strings.Replace(tenRows(false), `"riotId":"private3#X"`, `"riotId":"private3#X","summonerName":"private1#X"`, 1)
			raw.kills = killSample(t, body, sharedKills).kills
		}
		r.recordLocked(raw, live, now)
		if sec == 121 || sec == 241 {
			c, ok := r.ContributionAfter(s, 0)
			bounds, matched := c.GroupCoverage(sec == 241, true, championIDs["Ashe"], championIDs["Jinx"])
			if !ok || !bounds.Known || matched != (sec == 121) || bounds.Max != sec/120 {
				t.Fatal("incorrect revalidation", sec, bounds, matched)
			}
		}
	}
}

func TestDelayedAssistCancellationAcrossBoundary(t *testing.T) {
	// Causal delayed assist: prev saw event before scoreboard (-1), cur saw scoreboard (+1).
	prev := killGroups{killsKnown: true, uncertainAssists: 1 << 2, assistDelta: [10]int{2: -1}}
	cur := killGroups{killsKnown: true, uncertainAssists: 1 << 2, assistDelta: [10]int{2: +1}}
	if got := resolvedUncertainAssists(prev, cur); got != 0 {
		t.Fatalf("expected exact delayed-assist cancellation to unmask seat 2, got %b", got)
	}
	if got := mergedUncertainAssists(prev, cur); got != 0 {
		t.Fatalf("expected merged cancellation to unmask seat 2, got %b", got)
	}

	// Counterexample 1: reverse direction (+1 then -1) is NOT a delayed scoreboard assist.
	revPrev := killGroups{killsKnown: true, uncertainAssists: 1 << 2, assistDelta: [10]int{2: +1}}
	revCur := killGroups{killsKnown: true, uncertainAssists: 1 << 2, assistDelta: [10]int{2: -1}}
	if got := resolvedUncertainAssists(revPrev, revCur); got != 1<<2 {
		t.Fatalf("reverse direction must stay masked, got %b", got)
	}
	if got := mergedUncertainAssists(revPrev, revCur); got != 1<<2 {
		t.Fatalf("merged reverse direction must stay masked, got %b", got)
	}

	// Counterexample 2: non-cancelling drift (-1 then +2) must stay masked.
	badCur := killGroups{killsKnown: true, uncertainAssists: 1 << 2, assistDelta: [10]int{2: +2}}
	if got := resolvedUncertainAssists(prev, badCur); got != 1<<2 {
		t.Fatalf("non-cancelling assist drift must stay masked, got %b", got)
	}

	// Counterexample 3: unverified prev kills must never unmask cur.
	unverifiedPrev := killGroups{killsKnown: false, uncertainAssists: 1 << 2, assistDelta: [10]int{2: -1}}
	if got := resolvedUncertainAssists(unverifiedPrev, cur); got != 1<<2 {
		t.Fatalf("unverified previous window must not unmask cur, got %b", got)
	}
}

func TestExecutionDoesNotInvalidateWindowOrFight(t *testing.T) {
	body := tenRows(false)
	execEv := `{"EventID":99,"EventName":"ChampionKill","EventTime":55.0,"KillerName":"Turret_T1_C_05_A","VictimName":"private9#X","Assisters":[]}`
	raw := killSample(t, body, conversionEvents(0)+","+execEv)
	if len(raw.kills) != 3 || !raw.kills[2].executed || raw.kills[2].killer != 0 || raw.kills[2].victim == 0 {
		t.Fatalf("expected execution kill record, got %+v", raw.kills)
	}
	var p Period
	for i := range p.Seats {
		p.Seats[i] = SeatChanges{ChampionID: i + 1, Allied: i < 5, KDAKnown: true}
	}
	for _, e := range raw.kills {
		for i := range p.Seats {
			bit := uint16(1 << i)
			switch {
			case e.victim == bit:
				p.Seats[i].Deaths++
			case !e.executed && e.killer == bit:
				p.Seats[i].Kills++
			case !e.executed && e.participants&bit != 0:
				p.Seats[i].Assists++
			}
		}
	}
	kg := checkedGroups(raw.kills, &p, 0, 120)
	if !kg.known {
		t.Fatalf("turret execution must not invalidate ten-seat verification: %+v", kg)
	}
	if elig := eligibleSeats(raw.kills, 0); elig != raw.kills[0].participants&raw.kills[1].participants {
		t.Fatalf("turret execution inside fight group must not reject eligible seats, got %b", elig)
	}
	// Counterexample: unrecognized player name (not a map unit) must still fail closed.
	badEv := `{"EventID":100,"EventName":"ChampionKill","EventTime":60.0,"KillerName":"unknownPlayer","VictimName":"private9#X","Assisters":[]}`
	badRaw := killSample(t, body, badEv)
	if badRaw.kills[0].executed || badRaw.kills[0].killer != 0 {
		t.Fatalf("unknown player name must not be treated as execution: %+v", badRaw.kills[0])
	}
}

func TestPlaceholderMinusTwoAssisterDoesNotInvalidateWindow(t *testing.T) {
	body := tenRows(false)
	// A ChampionKill carrying CN 16.24 placeholder assister "-2" plus a normal teamfight in the same window.
	events := `{"EventID":10,"EventName":"ChampionKill","EventTime":30.0,"KillerName":"private0#X","VictimName":"private5#X","Assisters":["-2","private1#X","private2#X"]},` +
		`{"EventID":11,"EventName":"ChampionKill","EventTime":35.0,"KillerName":"private1#X","VictimName":"private6#X","Assisters":["private0#X","private2#X"]}`
	raw := killSample(t, body, events)
	if len(raw.kills) != 2 || raw.kills[0].killer == 0 {
		t.Fatalf("placeholder -2 assister must not invalidate kill record: %+v", raw.kills)
	}
	var p Period
	for i := range p.Seats {
		p.Seats[i] = SeatChanges{ChampionID: i + 1, Allied: i < 5, KDAKnown: true}
	}
	for _, e := range raw.kills {
		for i := range p.Seats {
			bit := uint16(1 << i)
			switch {
			case e.victim == bit:
				p.Seats[i].Deaths++
			case e.killer == bit:
				p.Seats[i].Kills++
			case e.participants&bit != 0:
				p.Seats[i].Assists++
			}
		}
	}
	kg := checkedGroups(raw.kills, &p, 0, 120)
	if !kg.known {
		t.Fatalf("placeholder -2 assister must not invalidate ten-seat window verification: %+v", kg)
	}
	if elig := eligibleSeats(raw.kills, 0); elig == 0 {
		t.Fatalf("normal teamfight alongside -2 placeholder must preserve eligible seats, got %b", elig)
	}
}
