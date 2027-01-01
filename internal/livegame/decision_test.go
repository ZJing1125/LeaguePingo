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

func TestPersonalContextAndRoleWithdrawal(t *testing.T) {
	live := decisionRoster()
	live[3].lane, live[8].lane = "adc", "adc"
	live[3].level, live[8].level = 12, 12
	prior := *live
	prior[8].level = 10
	assess := func(feedback string) Decision {
		q := QuickFacts{Focus: [2]string{"push:222s", ""}, Feedback: feedback, Build: QuickBuild{ItemID: 3031, Name: "无尽之刃", GoldKnown: true, Gap: 200}}
		q.personal(live, &prior, SeatChanges{}, "adc")
		return q.Decision
	}
	if d := assess(""); !strings.Contains(d.Personal, "此前 +2") || !strings.Contains(d.Personal, "本局核心") || d.Priority != "item" {
		t.Fatal(d)
	}
	if d := assess("repeat:238"); d.Priority != "threat" || !strings.Contains(d.Headline, "保命") {
		t.Fatal(d)
	}
	if d := assess("steady"); !strings.Contains(d.Headline, "阵亡减少") {
		t.Fatal(d)
	}
	live[9].lane = "adc"
	if d := assess(""); strings.Contains(d.Personal, "等级") {
		t.Fatal(d)
	}
	q := QuickFacts{Focus: [2]string{"push:222se", ""}}
	change := SeatChanges{EquipmentKnown: true, Added: [7]int32{3031}}
	q.personal(live, nil, change, "adc")
	if strings.Contains(q.Decision.Personal, "本局核心") || !strings.Contains(q.Decision.Personal, "成装") {
		t.Fatal(q.Decision)
	}
	change.Removed = change.Added
	if newFinishedItem(change) != "" {
		t.Fatal("sold item retained")
	}
	r := Runner{queue: 420, quick: QuickFacts{Recent: QuickWindow{End: 300}}}
	r.prepareFocus(301)
	r.projectDecision(Snapshot{GameTime: 301})
	if r.quick.Decision != (Decision{}) {
		t.Fatal("stale advice")
	}
}

func TestResourceWindowPrioritiesAndHistory(t *testing.T) {
	raw := Raw{mapSides: map[int]string{1: "self", 2: "opponents", 3: "allies", 4: "allies", 5: "opponents", 6: "opponents", 7: "opponents"}}
	raw.Events.Events = []Event{{0, "GameStart", 0}, {1, "DragonKill", 320}, {2, "HordeKill", 480}, {3, "DragonKill", 640}, {4, "TurretKilled", 700}, {5, "HeraldKill", 905}, {6, "InhibKilled", 966}, {7, "HordeKill", 967}, {8, "BaronKill", 1200}}
	rules := DefaultRuleRegistry().Lookup("16.25", 11, "CLASSIC", 440)
	raw.Game.MapNumber, raw.Game.Mode = 11, "CLASSIC"
	read := func(now int, role string) Decision {
		sec := float64(now)
		raw.Game.Time = &sec
		s := normalize(raw, 440, rules)
		d := Decision{}
		d.resourceWindow(s, role)
		return d
	}
	if d := read(1250, "jungle"); d.resourceLabel != "已确认小龙 2 : 0" || d.resourceSeconds != 0 || !strings.Contains(d.Resources, "小龙×2") || !strings.Contains(d.Resources, "巢虫×2") || strings.Count(d.Resources, "推进") != 1 || strings.Contains(d.Resources, "大龙") {
		t.Fatal(d)
	}
	raw.Events.Events = raw.Events.Events[:1]
	for _, role := range []string{"mid", "support", "jungle"} {
		if d := read(239, role); d.Headline != "" {
			t.Fatal(d)
		}
		if d := read(240, role); d.Priority != "resource" || !strings.Contains(d.Headline, "准备") {
			t.Fatal(d)
		}
		if d := read(255, role); !strings.Contains(d.Headline, "临近") {
			t.Fatal(d)
		}
		if d := read(300, role); d.Headline != "" || d.Priority != "" {
			t.Fatal(d)
		}
	}
	if d := read(260, "adc"); d.Priority != "" || d.Headline != "" {
		t.Fatal(d)
	}
	raw.Events.Events = nil
	if d := read(260, "mid"); d != (Decision{}) {
		t.Fatal("incomplete feed", d)
	}
}
