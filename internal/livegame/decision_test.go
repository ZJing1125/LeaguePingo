package livegame

import (
	"strings"
	"testing"
)

func decisionRoster() *roster {
	var r roster
	for i, id := range []int{89, 111, 99, 222, 10, 238, 119, 22, 64, 58} {
		r[i] = seat{champion: id, team: optionalTeam(i/5 + 1), self: i == 3}
	}
	return &r
}

func TestDecisionReplacesCoreAndDropsUnsupportedAdvice(t *testing.T) {
	live := decisionRoster()
	q := QuickFacts{Focus: [2]string{"push:222s,10e", "push:238,119"}, Situation: "lead"}
	routes := CoreRoutes{{ChampionID: 222, Structures: 2}}
	read := func() Decision { return teamDecision(live, 1, q, routes, "mid", "support") }
	first := read()
	if first.Headline == "" || !strings.Contains(first.Allies, "单核") || !strings.Contains(first.Allies, "推塔") || !strings.Contains(first.Enemies, "双核") || first.damage != "physical" {
		t.Fatal(first)
	}
	q.Focus[0] = "push:10,222s"
	if d := read(); d.Headline != "" || !strings.Contains(d.Allies, "接团") {
		t.Fatal(d)
	}
	q.Focus[0] = "push:10"
	if d := read(); d.Allies == first.Allies || strings.Contains(d.Allies, "推塔") {
		t.Fatal(d)
	}
	live[5].champion = 84
	if read().damage != "" {
		t.Fatal("magic assassin counted as physical")
	}
	live[6].champion = 0
	live[7].champion = 0
	if d := read(); d.Enemies != "" || d.Headline != "" {
		t.Fatal(d)
	}
}
