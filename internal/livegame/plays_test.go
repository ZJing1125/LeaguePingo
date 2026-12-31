package livegame

import (
	"strings"
	"testing"
)

func TestSupportAnchorNeedsIndependentWinsAndParticipation(t *testing.T) {
	p := Period{sampleEnd: 120}
	for i := range p.Seats {
		p.Seats[i].KDAKnown = true
	}
	a := &p.Seats[0]
	a.Assists, a.ParticipationKnown, a.Participation = 4, true, 1
	for _, i := range []int{1, 2} {
		p.Seats[i].Kills, p.Seats[i].Assists = 2, 2
	}
	p.Seats[5].Deaths, p.Seats[6].Deaths = 2, 2
	var raw Raw
	for _, at := range []float64{10, 60} {
		raw.kills = append(raw.kills, killRecord{at: at, killer: 2, participants: 7, victim: 32}, killRecord{at: at, killer: 4, participants: 7, victim: 64})
	}
	if anchorSeats(raw, &p) != 0 {
		t.Fatal("no conversion")
	}
	raw.objectives = []conversionEvent{{kind: "DragonKill", at: 18, participants: 1}}
	if got := anchorSeats(raw, &p); got != 1 {
		t.Fatalf("zero-kill support, got %b", got)
	}
	raw.objectives[0].participants = 2
	if anchorSeats(raw, &p) != 0 {
		t.Fatal("borrowed teammate's conversion")
	}
	raw.objectives = nil
	raw.pushes = []conversionEvent{{kind: "TurretKilled", at: 20, participants: 3}}
	if anchorSeats(raw, &p) != 1 {
		t.Fatal("shared tower")
	}
	a.Participation = 0.59
	if anchorSeats(raw, &p) != 0 {
		t.Fatal("low participation")
	}
	a.Participation = 1
	a.Assists--
	if anchorSeats(raw, &p) != 0 {
		t.Fatal("uncertain assists")
	}
	a.Assists++
	raw.kills[2].at, raw.kills[3].at = 11, 11
	if anchorSeats(raw, &p) != 0 {
		t.Fatal("one burst counted twice")
	}
	separate := []killRecord{{at: 10, killer: 1, participants: 3, victim: 32}, {at: 10, killer: 4, participants: 12, victim: 64}}
	if eligibleSeats(separate, 0) != 0 {
		t.Fatal("disjoint simultaneous kills merged")
	}
}
func TestSoloBuildingRequiresExplicitZeroAndQuietWindow(t *testing.T) {
	r := Runner{connection: 1, game: 2}
	live := roster{{champion: 114, team: 1, self: true}}
	r.recordReviewFocusLocked(&live, 1, nil)
	raw := Raw{roster: &live, kills: []killRecord{}}
	raw.Events.Events = []Event{{ID: 0, Name: "GameStart", Time: 1}, {ID: 1, Name: "TurretKilled", Time: 65}}
	id := 1
	e := wireEvent{Name: "TurretKilled", ID: &id, Time: 65, Killer: []byte(`"A"`)}
	for _, assist := range []string{"", "null", `["B"]`, `["?"]`, "[]"} {
		e.Assists = []byte(assist)
		raw.pushes = projectPushes([]wireEvent{e}, map[string]uint16{"A": 1, "B": 2})
		r.plays.soloBuildings(&r.reviewMem, raw, 94)
		if r.plays.towers != 0 {
			t.Fatal("premature")
		}
		r.plays.soloBuildings(&r.reviewMem, raw, 95)
		if (r.plays.towers == 1) != (assist == "[]") {
			t.Fatalf("assist %q", assist)
		}
	}
	sum := r.reviewStore.Load(1, 2)
	if sum == nil || len(sum.Nodes) != 1 || sum.Nodes[0].Kind != "soloTower" || sum.Nodes[0].Second != 65 || len(sum.AllyPushChampions) > 0 {
		t.Fatal(sum)
	}
	r.plays.soloBuildings(&r.reviewMem, raw, 188)
	if r.plays.towers != 0 || r.reviewStore.Load(1, 2) == nil {
		t.Fatal("expire short cue only")
	}
	raw.kills = []killRecord{{at: 66, killer: 1, participants: 3}}
	r.plays.soloBuildings(&r.reviewMem, raw, 188)
	if r.reviewStore.Load(1, 2) != nil {
		t.Fatal("late fight correction")
	}
	raw.kills = []killRecord{}
	raw.pushes[0].kind = "InhibKilled"
	r.plays.soloBuildings(&r.reviewMem, raw, 100)
	if r.plays.inhibitors != 1 || r.reviewMem.nodes()[0].Kind != "soloInhibitor" {
		t.Fatal("inhibitor")
	}
}
func TestPlayHeadlinesRespectRoleAndGrowth(t *testing.T) {
	live := roster{{champion: 114, team: 1, self: true}, {champion: 12, team: 1}, {champion: 24, team: 2}}
	for role, want := range map[string]string{"top": "单人推进有效", "mid": "兼顾边线", "jungle": "资源衔接", "adc": "输出距离", "support": "核心保护"} {
		var q QuickFacts
		p := teamPlays{towers: 5, anchors: 2}
		p.project(&q, &live, role)
		if !strings.Contains(q.Decision.Headline, want) || !strings.Contains(q.Decision.Allies, "高参团支点") || !strings.Contains(q.Decision.Enemies, "单人拆塔") {
			t.Fatal(role, q.Decision)
		}
		q = QuickFacts{Growth: "growth"}
		p.project(&q, &live, role)
		if q.Decision.Headline != "" {
			t.Fatal("overrode growth")
		}
	}
}
