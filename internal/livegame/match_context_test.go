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
	next.Build.Gold++
	h.withdraw(now, next)
	if h.frame.Facts.Build.AltItemID != 0 || h.frame.Facts.Build.ItemID == 0 {
		t.Fatal("stale timing comparison")
	}
}
