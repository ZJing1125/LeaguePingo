package livegame

import (
	"strings"
	"testing"
	"time"

	"leaguepingo/internal/guides"
)

func TestQuietMapAndActualTrades(t *testing.T) {
	for _, end := range []int{899, 900, 1499, 1500} {
		var s Summary
		s.Mode, s.Recent.Start, s.Recent.End = "rift", end-120, end
		s.RiftGaps.Levels = TeamGap{EndKnown: true, End: 4}
		s.RiftGaps.Kills = TeamGap{EndKnown: true, End: 6}
		raw := Raw{Events: rawEvents{Events: []Event{{1, "GameStart", 0}}}}
		w, phase := buildSituationWindow(1, end-120, end, rankedEvidence(s, raw))
		got := summarizeSituation(SituationWindow{}, w, phase)
		if !w.Evidence.Objectives.Known || got.State != "strongLead" || got.Reversal {
			t.Fatal("quiet window lost a lead", end, got)
		}
		raw.Events.Events = append(raw.Events.Events, Event{2, "DragonKill", float64(end - 2)}, Event{3, "TurretKilled", float64(end - 1)})
		raw.mapSides = map[int]string{2: "self", 3: "opponents"}
		if m := mapContrast(rankedEvidence(s, raw)); !m.Known || m.Value != 0 || m.Conflict {
			t.Fatal("a trade is not a feed conflict", m)
		}
		delete(raw.mapSides, 2)
		if m := mapContrast(rankedEvidence(s, raw)); m.Known {
			t.Fatal("unknown owner became a quiet window", m)
		}
		raw.Events.Events[1].Name = "BaronKill"
		delete(raw.mapSides, 3)
		for owner, want := range map[string]int{"self": 1, "opponents": -1} {
			raw.mapSides[2] = owner
			w, _ := buildSituationWindow(1, end-120, end, rankedEvidence(s, raw))
			if !w.partialMap || w.Evidence.Objectives.Value != want {
				t.Fatal("unknown tower erased or overstated Baron", owner, w)
			}
		}
		missing, _ := buildSituationWindow(1, end-120, end, rankedEvidence(s, Raw{}))
		if missing.Evidence.Objectives.Known || summarizeSituation(SituationWindow{}, missing, phase).quickStatus() == "" {
			t.Fatal("missing log should retain independent direction only")
		}
	}
}

func TestRankedAggregatesAndTeamStructure(t *testing.T) {
	if metaError != nil {
		t.Fatal(metaError)
	}
	header := "patch,region,tier,queue,role,champion,phase,wins,games\n"
	rows := "16.24,KR,emerald,420,mid,103,early,600,1000\n16.24,KR,emerald,420,mid,7,early,400,1000\n" +
		"16.24,KR,emerald,420,mid,103,late,350,1000\n16.24,KR,emerald,420,mid,7,late,650,1000\n"
	table, err := readRankedData(header + rows)
	if err != nil {
		t.Fatal(err)
	}
	var live roster
	for i := range live {
		live[i].team = optionalTeam(i/5 + 1)
	}
	live[0].self, live[0].lane, live[0].champion = true, "mid", 103
	live[5].lane, live[5].champion = "mid", 7
	if table.estimate("16.24", 420, &live, 800).Value != 1 || table.estimate("16.24", 420, &live, 1500).Value != -1 ||
		table.estimate("16.24", 440, &live, 800).Known || table.estimate("16.25", 420, &live, 800).Known ||
		table.estimate("16.24", 420, &live, 900).Known {
		t.Fatal("cohort isolation or duration direction")
	}
	for _, bad := range []string{rows + rows, strings.Replace(rows, "KR", "GLOBAL", 1), strings.Replace(rows, "600", "2000", 1)} {
		if _, err := readRankedData(header + bad); err == nil {
			t.Fatal("invalid data accepted")
		}
	}
	live[1].lane = "mid"
	if table.estimate("16.24", 420, &live, 800).Known {
		t.Fatal("ambiguous lane")
	}
	var r Runner
	r.quick.Focus = [2]string{"push:103s,1,2e", "push:7"}
	w, _ := buildSituationWindow(1, 1400, 1520, RankedEvidence{})
	r.contextualize(&w, RankedEvidence{}, &live)
	if w.Evidence.Structure.Value != 1 || w.Weights.Structure == 0 {
		t.Fatal("two verified cores vs one", w)
	}
}

func TestPatchPriorAffectsCloseGamesOnly(t *testing.T) {
	var live roster
	for i := range live {
		live[i].team = optionalTeam(i/5 + 1)
	}
	live[0].self, live[0].lane, live[0].champion = true, "mid", 55
	live[5].lane, live[5].champion = "mid", 61
	live[1].lane, live[1].champion = "top", 54
	live[6].lane, live[6].champion = "top", 126
	var r Runner
	r.queue, r.gamePatch = 420, "16.24"
	assess := func(levels, kills int) SituationSummary {
		ev := RankedEvidence{
			Levels: GapFact{Known: true, End: levels},
			Kills:  GapFact{Known: true, End: kills},
		}
		ev.balance.complete = true
		w, phase := buildSituationWindow(1, 600, 720, ev)
		r.contextualize(&w, ev, &live)
		return summarizeSituation(SituationWindow{}, w, phase)
	}
	if got := assess(0, 0); got.PatchPairs != 2 || got.Meta != "allies" || got.State != "even" {
		t.Fatal("lineup alone should not call a lead", got)
	}
	if got := assess(-4, -6); got.State != "strongDeficit" {
		t.Fatal("real deficit erased", got)
	}
	live[0].self, live[5].self = false, true
	if got := assess(0, 3); got.Meta != "opponents" || got.State != "even" {
		t.Fatal("borderline combat lead should be tempered", got)
	}
	live[2].lane = "mid"
	if got := assess(0, 3); got.PatchPairs != 1 {
		t.Fatal("ambiguous mid should leave top intact", got)
	}
	for _, queue := range []int{440, 480, 450} {
		r.queue = queue
		if got := assess(0, 3); got.Meta != "" || got.State != "lead" {
			t.Fatal("solo prior leaked", queue, got)
		}
	}
	r.queue, r.gamePatch = 420, "16.25"
	if got := assess(0, 3); got.Meta != "" || got.State != "lead" {
		t.Fatal("prior used outside patch", got)
	}
}

func TestFightImpactIndependentOfObjectiveCredit(t *testing.T) {
	var p Period
	for i := range p.Seats {
		s := &p.Seats[i]
		s.KDAKnown, s.ChampionID, s.Allied = true, i+1, i < 5
	}
	p.Seats[0].Kills = 4
	p.Seats[1].Assists, p.Seats[2].Assists = 2, 2
	p.Seats[5].Deaths, p.Seats[6].Deaths = 2, 2
	events := []killRecord{
		{id: 1, at: 5, killer: 1, participants: 3, victim: 32},
		{id: 2, at: 7, killer: 1, participants: 5, victim: 64},
		{id: 3, at: 75, killer: 1, participants: 3, victim: 32},
		{id: 4, at: 79, killer: 1, participants: 5, victim: 64},
	}
	if got := recentImpact(events, &p, 0, 120); got != "1,0" {
		t.Fatal(got)
	}
	events[2].at, events[3].at = 10, 12
	if got := recentImpact(events, &p, 0, 120); got != "" {
		t.Fatal("single fight counted twice")
	}
}

func TestCoreCompletionBeforeFirstDeathAndWithdrawal(t *testing.T) {
	r, _, _, live := preparedFixture(t)
	r.gamePatch, r.queue = fixturePatch, 420
	_, guide := multiRouteGuideFixture([]guides.Build{{IDs: []int{3089}, Games: 500}, {IDs: []int{3157}, Games: 220}})
	r.baseline = baselineFrom(guide, 420, fixturePatch, "Ahri")
	raw := Raw{inventory: &inventory{champion: "Ahri", items: []int{1058}}, roster: rosterWithThreatGear(238, [7]int32{3134, 1036, 3031}, true)}
	now := time.Now()
	live.Builds = bundledItems.advise(raw, live, r.gamePatch, r.baseline)
	r.quick.Focus[1], r.quick.Feedback = "push:238", ""
	r.prepared.Recent.Opponents.Gear[0] = GearObservation{Known: true, ChampionID: 238, Added: [7]int32{3031}}
	q := r.prepareBuild(raw, live, now)
	if q.AltReason != "coreSpike" || q.AltItemID != 3157 {
		t.Fatal("missed spike", q)
	}
	r.quick.Build = q
	h := quickHold{down: true, frame: HeldQuick{Facts: r.quick, ExpiresAt: now.Add(time.Second)}}
	h.withdraw(now, r.quick)
	if h.frame.packet(1).AltBasis != "coreSpike" {
		t.Fatal("no feedback should be required")
	}
	r.quick.Focus[1] = "push:238e"
	h.withdraw(now, r.quick)
	if h.frame.Facts.Build.AltItemID != 0 || h.frame.Facts.Build.ItemID != 3089 {
		t.Fatal("stale spike or missing baseline")
	}
}

func TestEnemyCompletionsWithoutGuide(t *testing.T) {
	r, _, _, live := preparedFixture(t)
	r.gamePatch, r.queue = fixturePatch, 440
	w := &r.prepared.Recent
	gear := &w.Opponents.Gear
	gear[0] = GearObservation{Known: true, ChampionID: 238, Added: [7]int32{1036, 3036, 3031}}
	gear[1] = GearObservation{Known: true, ChampionID: 22, Added: [7]int32{3036}}
	gear[2] = GearObservation{Known: true, ChampionID: 1, Added: [7]int32{3089}}
	r.quick.Focus = [2]string{"", "push:238b,22,1e"}
	ids, pairs := r.recentCoreItems()
	if len(ids) != 2 || pairs != "238:3031,22:3036" {
		t.Fatal("pick one completed item per verified core", ids, pairs)
	}
	r.quick.Spikes = pairs
	if got := r.focusSnapshot(live); got == nil || got.Spikes != pairs {
		t.Fatal("missing desktop observation", got)
	}
	now := time.Now()
	h := quickHold{down: true, frame: r.captureQuick(r.quick, now.Add(time.Second))}
	if got := h.frame.packet(1); got.Rows["spikes"] != pairs || got.Rows["alt"] != "" {
		t.Fatal("missing quick observation or invented recommendation", got)
	}
	gear[0].Removed = [7]int32{3031, 3036}
	gear[1].Known = false
	_, r.quick.Spikes = r.recentCoreItems()
	if r.quick.Spikes != "" {
		t.Fatal("component, removed item, unobserved gear or expected core")
	}
	h.withdraw(now, r.quick)
	r.quick.Spikes = pairs
	h.withdraw(now, r.quick)
	if got := h.frame.packet(1); got.Rows["spikes"] != "" || got.Rows["opponents"] == "" {
		t.Fatal("item returned on hold or core disappeared", got)
	}
	gear[1].Known = true
	r.queue = 480
	if _, got := r.recentCoreItems(); got != "" {
		t.Fatal("ranked reference leaked to swiftplay")
	}
}

func TestImmediateAlternativeRequiresCurrentGold(t *testing.T) {
	q := QuickBuild{ItemID: 3089, GoldKnown: true, Gold: 2100, Remaining: 2300, Gap: 200, OwnedCredit: 1200}
	q.compareCompletion([]BuildAlternative{{ID: 4645, Name: "Shadowflame", Games: 250, ReusesHeldComponent: true, OwnedCredit: 1200, Remaining: 2000}})
	if q.AltReason != "completeNow" {
		t.Fatal("available mainstream route missed", q)
	}
	now := time.Now()
	q.ExpiresAt = now.Add(time.Second)
	h := quickHold{down: true, frame: HeldQuick{Facts: QuickFacts{Build: q}, ExpiresAt: q.ExpiresAt}}
	if got := h.frame.packet(1); got.AltBasis != "completeNow" || got.Rows["gold"] == "" {
		t.Fatal(got)
	}
	next := h.frame.Facts
	first := h.frame.packet(1).Rows["alt"]
	for _, gold := range []int{2101, 2299, 2000} {
		next.Build.Gold = gold
		h.withdraw(now, next)
		if got := h.frame.packet(1); got.Rows["gold"] != "" || first == "" || got.Rows["alt"] != first {
			t.Fatal("balance changed within purchase window", gold, got)
		}
	}
	for _, gold := range []int{2300, 1999, -1} {
		held := h
		next.Build.Gold, next.Build.GoldKnown = gold, gold >= 0
		held.withdraw(now, next)
		next.Build = q
		held.withdraw(now, next)
		if got := held.frame.Facts.Build; got.AltItemID != 0 || got.ItemID == 0 {
			t.Fatal("expired timing comparison returned", gold, got)
		}
	}
}
