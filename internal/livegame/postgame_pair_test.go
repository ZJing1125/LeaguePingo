package livegame

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"testing"

	"leaguepingo/internal/core"
)

// Offline diagnostic only. Inputs belong to one authenticated capture, never
// to an anonymous archive guessed from champion names or wall clock times.
type killPairInput struct {
	game, post core.Snapshot
	detail     core.MatchDetail
	seats      roster
	kills      []killRecord // final cumulative event list, not appended polls
	spans      [][2]int64   // closed intervals observed in game milliseconds
}

type killPairCounts struct {
	Agree, Different, Unknown          int
	Before, Gap, After                 [2]int
	Unmatched, Ambiguous, Unidentified [2]int
}

// Require the same session and a bijection from the verified postgame roster
// to the sorted anonymous seats. No cross-account or fuzzy translation.
func (in *killPairInput) seatIndex() map[int]uint16 {
	g, p, d := in.game, in.post, in.detail
	if !g.Connected || !p.Connected || g.Phase != "InProgress" || p.Phase != "EndOfGame" ||
		g.ConnectionID == 0 || g.ConnectionID != p.ConnectionID || g.ConnectionID != d.ConnectionID ||
		g.Region == "" || g.Region != p.Region || !core.IsKnownPUUID(g.SelfKey) || g.SelfKey != p.SelfKey ||
		g.GameID <= 0 || g.GameID != p.GameID || g.GameID != d.GameID || g.MapID != 11 || p.MapID != 11 ||
		d.MapID == nil || *d.MapID != 11 || d.Partial || len(d.Players) != 10 || g.RosterError != "" ||
		g.QueueID != p.QueueID || (g.QueueID != 420 && g.QueueID != 440) ||
		patch(g.GameVersion) == "" || g.GameVersion != p.GameVersion {
		return nil
	}
	var selfID int
	for _, participant := range g.Participants {
		if participant.Key == g.SelfKey {
			if selfID != 0 || participant.IdentityState != core.IdentityKnown || participant.PUUID != g.SelfKey ||
				participant.Stale || participant.ChampionState != "selected" || participant.Team != "ally" || participant.ChampionID <= 0 {
				return nil
			}
			selfID = participant.ChampionID
		}
	}
	index := map[int]uint16{}
	var used uint16
	var targets int
	for _, player := range d.Players {
		s := player.Summary
		if s.GameID != g.GameID || s.QueueID != g.QueueID || s.GameVersion != g.GameVersion ||
			core.IsRemake(s) || s.ChampionID <= 0 || player.ParticipantID <= 0 || index[player.ParticipantID] != 0 {
			return nil
		}
		if player.Target {
			targets++
			if s.ChampionID != selfID {
				return nil
			}
		}
		var bit uint16
		for i, seat := range in.seats {
			if seat.champion == s.ChampionID && int(seat.team)*100 == player.TeamID {
				if bit != 0 || seat.self != player.Target || int(seat.team) != 1+i/5 {
					return nil
				}
				bit = 1 << i
			}
		}
		if bit == 0 || used&bit != 0 {
			return nil
		}
		used |= bit
		index[player.ParticipantID] = bit
	}
	if targets != 1 || used != 1023 {
		return nil
	}
	return index
}

type pairIdentity struct {
	ms     int64
	victim uint16
}

type hitEvidence struct {
	killer, participants uint16
	known                bool
}

// No inferred clock correction. A shifted timestamp remains unmatched.
// Keep all candidates until uniqueness is established on both sides.
func (in *killPairInput) compare(raw []byte) (killPairCounts, bool) {
	var counts killPairCounts
	var header struct{ GameID int64 }
	index := in.seatIndex()
	if index == nil || in.kills == nil || len(in.spans) == 0 || len(raw) > 8<<20 ||
		json.Unmarshal(raw, &header) != nil || header.GameID != in.game.GameID {
		return counts, false
	}
	for i, span := range in.spans {
		if span[0] < 0 || span[0] > span[1] || span[1] > 43200000 || i > 0 && in.spans[i-1][1] >= span[0] {
			return counts, false
		}
	}
	timeline, err := core.ParseMatchTimeline(raw, in.detail)
	if err != nil {
		return counts, false
	}
	pairs := map[pairIdentity][2][]hitEvidence{}
	add := func(side int, key pairIdentity, hit hitEvidence) {
		i, _ := slices.BinarySearchFunc(in.spans, key.ms, func(span [2]int64, ms int64) int {
			return int(span[1] - ms)
		})
		switch {
		case key.ms < in.spans[0][0]:
			counts.Before[side]++
		case i == len(in.spans):
			counts.After[side]++
		case key.ms < in.spans[i][0]:
			counts.Gap[side]++
		case key.victim == 0 || key.victim > 512 || key.victim&(key.victim-1) != 0:
			counts.Unidentified[side]++
		default:
			group := pairs[key]
			group[side] = append(group[side], hit)
			pairs[key] = group
		}
	}
	seen := map[int]bool{}
	for _, k := range in.kills {
		if k.id < 0 || seen[k.id] || math.IsNaN(k.at) || k.at <= 0 || k.at > 43200 {
			return killPairCounts{}, false
		}
		seen[k.id] = true
		add(0, pairIdentity{int64(math.Round(k.at * 1000)), k.victim}, hitEvidence{k.killer, k.participants, !k.executed && k.killer != 0})
	}
	for _, e := range timeline.Events {
		if e.Type != "CHAMPION_KILL" {
			continue
		}
		a := e.Attribution()
		killer := index[e.KillerID]
		hit := hitEvidence{killer, killer, a.Owner == "valid" && (a.Assists == "empty" || a.Assists == "valid")}
		for _, id := range a.AssistIDs {
			hit.participants |= index[id]
		}
		add(1, pairIdentity{e.Timestamp, index[e.VictimID]}, hit)
	}
	for _, group := range pairs {
		left, right := group[0], group[1]
		switch {
		case len(left) > 1 || len(right) > 1:
			counts.Ambiguous[0] += len(left)
			counts.Ambiguous[1] += len(right)
		case len(left) == 0 || len(right) == 0:
			counts.Unmatched[0] += len(left)
			counts.Unmatched[1] += len(right)
		case !left[0].known || !right[0].known:
			counts.Unknown++
		case left[0] != right[0]:
			counts.Different++
		default:
			counts.Agree++
		}
	}
	return counts, true
}

func postgameFixture(t *testing.T) killPairInput {
	t.Helper()
	r, _, game := bindingFixture(t)
	game.ConnectionID, game.GameID, game.GameVersion = 3, 42, "16.24.1.2"
	game.QueueID, game.Connected, game.Phase = 420, true, "InProgress"
	in := killPairInput{
		game: game, post: game, seats: r.history.frames[0].seats,
		detail: core.MatchDetail{ConnectionID: 3, GameID: 42, MapID: new(11)},
		spans:  [][2]int64{{30000, 60000}, {71000, 80000}},
	}
	in.post.Phase = "EndOfGame"
	for i, seat := range in.seats {
		in.detail.Players = append(in.detail.Players, core.MatchPlayer{
			ParticipantID: 10 - i, TeamID: int(seat.team) * 100, Target: seat.self,
			Summary: core.Match{GameID: 42, GameVersion: game.GameVersion, QueueID: 420, ChampionID: seat.champion},
		})
	}
	slices.Reverse(in.detail.Players)
	in.kills = projectKillList([]wireEvent{{
		ID: new(1), Time: 30.125, Name: "ChampionKill",
		Killer: json.RawMessage(`"a"`), Victim: json.RawMessage(`"b"`), Assists: json.RawMessage(`["c"]`),
	}}, map[string]uint16{"a": 1, "b": 32, "c": 2})
	return in
}

func postgameTimeline(at int, extra string, duplicate bool) []byte {
	event := fmt.Sprintf(`{"timestamp":%d,"type":"CHAMPION_KILL","killerId":10,"victimId":5%s}`, at, extra)
	if duplicate {
		event += "," + event
	}
	return []byte(`{"gameId":42,"frames":[{"timestamp":90000,"events":[` + event + `]}]}`)
}

func TestPostgamePairTimeAndAttribution(t *testing.T) {
	in := postgameFixture(t)
	const assist = `,"assistingParticipantIds":[9]`
	for _, tc := range []struct {
		name  string
		at    int
		extra string
		want  killPairCounts
	}{
		{"same", 30125, assist, killPairCounts{Agree: 1}},
		{"absent", 30125, "", killPairCounts{Unknown: 1}},
		{"solo", 30125, `,"assistingParticipantIds":[]`, killPairCounts{Different: 1}},
		{"duplicate", 30125, assist, killPairCounts{Ambiguous: [2]int{1, 2}}},
		{"shift", 30126, assist, killPairCounts{Unmatched: [2]int{1, 1}}},
		{"before", 29999, assist, killPairCounts{Before: [2]int{0, 1}, Unmatched: [2]int{1, 0}}},
		{"gap", 60001, assist, killPairCounts{Gap: [2]int{0, 1}, Unmatched: [2]int{1, 0}}},
		{"after", 80001, assist, killPairCounts{After: [2]int{0, 1}, Unmatched: [2]int{1, 0}}},
	} {
		got, ok := in.compare(postgameTimeline(tc.at, tc.extra, tc.name == "duplicate"))
		if !ok || got != tc.want {
			t.Error(tc.name, got, ok)
		}
	}
	in.game.QueueID, in.post.QueueID = 440, 440
	for i := range in.detail.Players {
		in.detail.Players[i].Summary.QueueID = 440
	}
	in.kills[0].at = 71
	if got, ok := in.compare(postgameTimeline(71000, assist, false)); !ok || got.Agree != 1 {
		t.Fatal("closed segment endpoint")
	}
	in.kills[0].at = 61
	if got, ok := in.compare(postgameTimeline(61000, assist, false)); !ok || got.Gap != [2]int{1, 1} || got.Agree != 0 {
		t.Fatal("gap promoted to observed kill")
	}
}

func TestPostgamePairRejectsUnboundEvidence(t *testing.T) {
	for _, change := range []func(*killPairInput){
		func(x *killPairInput) { x.post.GameID++ },
		func(x *killPairInput) { x.detail.ConnectionID++ },
		func(x *killPairInput) { x.post.SelfKey = "other" },
		func(x *killPairInput) { x.post.Region = "" },
		func(x *killPairInput) { x.game.Participants = nil },
		func(x *killPairInput) { x.post.QueueID = 440 },
		func(x *killPairInput) { x.detail.Players[0].Summary.GameVersion = "16.25" },
		func(x *killPairInput) { x.detail.Players[1].ParticipantID = x.detail.Players[0].ParticipantID },
		func(x *killPairInput) { x.seats[1] = x.seats[0] },
		func(x *killPairInput) { x.spans[1][0] = x.spans[0][1] },
		func(x *killPairInput) { x.kills = append(x.kills, x.kills[0]) },
		func(x *killPairInput) { x.kills = nil },
	} {
		in := postgameFixture(t)
		change(&in)
		if _, ok := in.compare(postgameTimeline(30125, "", false)); ok {
			t.Fatal("unbound pair accepted")
		}
	}
	in := postgameFixture(t)
	if _, ok := in.compare([]byte(`{"frames":[{"timestamp":90000,"events":[]}]}`)); ok {
		t.Fatal("missing game ID accepted")
	}
}
