package livegame

import (
	"testing"
	"time"

	"leaguepingo/internal/guides"
)

func TestPreparedSlotCoverage(t *testing.T) {
	r, current, raw, live := preparedFixture(t)
	r.generation = 1
	r.cancel = func() {}
	_, guide := guideFixture()
	r.SetGuide(guide)
	read := func() PreparedFrame {
		live.Builds = bundledItems.advise(raw, live, r.gamePatch, r.baseline)
		r.recordLocked(raw, live, time.Now())
		p, ok := r.PreparedFor(current)
		if !ok {
			t.Fatal("no prepared frame")
		}
		return p
	}
	first := read()
	q := first.Quick.Build
	if q.ItemID != 3006 || q.Name == "" || q.GoldKnown || q.OwnedCredit == 0 || q.ExpiresAt != first.ExpiresAt {
		t.Fatalf("missing or partial quote: %+v", q)
	}
	var s slotScheduler
	b := first.slotBatch()
	b.position, b.confirmedQuiet = "BOTTOM", true
	b.candidates = []slotCandidate{
		{slotThreat, 2, b.expires, slotReasons{personal: b.expires}},
		{slotBuild, q.fact(), q.ExpiresAt, slotReasons{phase: b.expires}},
	}
	got, _, ok := r.schedulePrepared(current, &s, b, 0)
	if !ok {
		t.Fatal("initial batch rejected")
	}
	checkSlots(t, got, 2, q.fact())

	held, shown := r.QuickWhileHeld(current, true)
	if !shown || held.Facts != first.Quick {
		t.Fatal("missing original quote")
	}
	gold := 125
	live.Gold = &gold
	next := read()
	if next.SummaryRevision != first.SummaryRevision || next.Quick.Build.fact() != q.fact() {
		t.Fatal("unexpected quote identity or summary change")
	}
	if _, _, ok := r.schedulePrepared(current, &s, b, q.fact()); ok {
		t.Fatal("accepted stale batch")
	}
	b.revision = next.frameRevision
	b.candidates = append(b.candidates, slotCandidate{slotBaron, 1, b.expires, slotReasons{personal: b.expires}})
	b.window = slotWindow{incoming: 1, start: time.Now(), end: b.expires, minGap: time.Second}
	got, quick, ok := r.schedulePrepared(current, &s, b, q.fact())
	if !ok || quick != held.Facts || !s.nextSwap.IsZero() {
		t.Fatal("new gold leaked into held view or authorized a swap")
	}
	checkSlots(t, got, 2, q.fact())
	r.QuickWhileHeld(current, false)
	next = read()
	b.revision = next.frameRevision
	got, quick, ok = r.schedulePrepared(current, &s, b, q.fact())
	if !ok || quick != next.Quick || !quick.Build.GoldKnown || quick.Build.Gold != gold || quick.Build.Gap != max(0, q.Remaining-gold) {
		t.Fatalf("incomplete same-frame quick view: %+v", quick.Build)
	}
	checkSlots(t, got, 2, 1)
	guide.Stale = true
	guide.Revision++
	r.SetGuide(guide)
	if _, _, ok := r.schedulePrepared(current, &s, b, q.fact()); ok {
		t.Fatal("accepted invalidated guide")
	}
	corrected, ok := r.PreparedFor(current)
	if !ok || corrected.Quick.Build != (QuickBuild{}) || corrected.Quick.Recent != quick.Recent {
		t.Fatal("guide withdrawal")
	}
	current.GameID++
	if _, _, ok := r.schedulePrepared(current, &s, corrected.slotBatch(), q.fact()); ok {
		t.Fatal("cross-game batch")
	}
}

func TestPreparedRejectsUnbackedCoverage(t *testing.T) {
	r, current, raw, live := preparedFixture(t)
	r.generation = 1
	p, ok := r.PreparedFor(current)
	if !ok {
		t.Fatal("no frame")
	}
	b := p.slotBatch()
	b.confirmedQuiet = true
	b.candidates = []slotCandidate{
		{slotThreat, 2, b.expires, slotReasons{personal: b.expires}},
		{slotCore, 3, b.expires, slotReasons{duty: b.expires}},
	}
	var s slotScheduler
	got, _, ok := r.schedulePrepared(current, &s, b, 0)
	if !ok {
		t.Fatal("no batch")
	}
	checkSlots(t, got, 2, 3)
	raw.roster[1].level++
	r.recordLocked(raw, live, time.Now())
	next, ok := r.PreparedFor(current)
	if !ok || next.Live.Seq != p.Live.Seq+1 || next.frameRevision == p.frameRevision {
		t.Fatal("same-second correction")
	}
	b.revision = next.frameRevision
	b.candidates = append(b.candidates, slotCandidate{slotBaron, 1, b.expires, slotReasons{personal: b.expires}})
	b.window = slotWindow{incoming: 1, start: time.Now(), end: b.expires, minGap: time.Second,
		quick: slotQuickEntry{b.generation, b.revision, slotThreat, 2, b.expires}}
	got, _, ok = r.schedulePrepared(current, &s, b, 2)
	if !ok {
		t.Fatal("corrected batch rejected")
	}
	checkSlots(t, got, 2, 3)
}

func TestPreparedPinnedQuoteBoundedByGuide(t *testing.T) {
	r, current, raw, live := preparedFixture(t)
	r.generation = 1
	_, guide := guideFixture()
	r.baseline = baselineFrom(guide, r.queue, r.gamePatch, r.champion)
	r.baseline.expires = time.Now().Add(2 * time.Second)
	live.Builds = bundledItems.advise(raw, live, r.gamePatch, r.baseline)
	r.recordLocked(raw, live, time.Now())
	p, ok := r.PreparedFor(current)
	if !ok || p.Quick.Build.ExpiresAt != r.baseline.expires {
		t.Fatal("guide deadline lost")
	}
	b := p.slotBatch()
	b.confirmedQuiet = true
	b.pins[0] = slotBuild
	id := p.Quick.Build.fact()
	b.candidates = []slotCandidate{{slotBuild, id, b.expires, slotReasons{}}}
	var s slotScheduler
	got, _, ok := r.schedulePrepared(current, &s, b, 0)
	if !ok || id == 0 || got[0].expires != r.baseline.expires || b.candidates[0].expires != p.ExpiresAt {
		t.Fatal("bad deadline or modified input")
	}
	checkSlots(t, got, id, 0)
	live.Builds = BuildAdvice{Status: "baseline-unavailable"}
	r.recordLocked(raw, live, time.Now())
	b.revision = r.frameRevision
	b.confirmedQuiet = false
	got, quick, ok := r.schedulePrepared(current, &s, b, 0)
	if !ok || quick.Build != (QuickBuild{}) {
		t.Fatal("stale quote retained")
	}
	checkSlots(t, got, 0, 0)
}

func rosterWithThreatGear(threatChamp int, gear [7]int32, known bool) *roster {
	var out roster
	out[0] = seat{champion: 103, team: 1, self: true}
	out[5] = seat{champion: threatChamp, team: 2, gear: gear, gearKnown: known}
	return &out
}

func TestSituationalBuildPivotThreatAndWithdrawal(t *testing.T) {
	r, _, _, live := preparedFixture(t)
	r.gamePatch = fixturePatch
	r.champion = "Ahri"
	// Primary Deathcap (3089), mainstream alternatives Zhonya's (3157, Armor) and Banshee's (3102, MR).
	_, guide := multiRouteGuideFixture([]guides.Build{
		{IDs: []int{3089}, Games: 500},
		{IDs: []int{3157}, Games: 220},
		{IDs: []int{3102}, Games: 180},
	})
	r.baseline = baselineFrom(guide, 420, fixturePatch, "Ahri")
	gold := 800
	live.Gold = &gold
	now := time.Now()

	// Typical 1 (Physical threat Zed 238 with Serrated Dirk + Long Sword, 1 Rod, 800g) -> Zhonya's (Armor).
	zedRaw1 := Raw{
		inventory: &inventory{champion: "Ahri", items: []int{1058}},
		roster:    rosterWithThreatGear(238, [7]int32{3134, 1036}, true),
	}
	live.Builds = bundledItems.advise(zedRaw1, live, r.gamePatch, r.baseline)
	r.quick.Feedback = "repeat:238"
	r.quick.Focus[1] = ""
	qZed := r.prepareBuild(zedRaw1, live, now)
	if qZed.ItemID != 3089 || qZed.AltItemID != 3157 || qZed.AltDamageType != "physical" || qZed.AltDeltaGold != -250 {
		t.Fatalf("expected Zhonya for physical threat, got %+v", qZed)
	}
	pktZed := HeldQuick{Facts: QuickFacts{Recent: QuickWindow{Start: 120, End: 241}, Feedback: "repeat:238", Build: qZed}, ExpiresAt: now.Add(time.Second)}.packet(1)
	if pktZed == nil || pktZed.Rows["alt"] != "中娅沙漏 · 补护甲 · 沿用无用大棒 · 合成少花 250" || pktZed.Rows["gold"] != "持有 800 · 原路线差 1500 · 备选差 1250" {
		t.Fatalf("unexpected physical alt row: %+v", pktZed)
	}

	// Role contrast: mid carry vs top/support explains role-specific survival tradeoff.
	qMid := qZed
	qMid.AltRole = "mid"
	if got := formatQuickAlt(qMid); got != "中娅沙漏 · 补护甲保输出 · 沿用无用大棒 · 合成少花 250" {
		t.Fatalf("mid role tradeoff mismatch: %s", got)
	}
	qTop := qZed
	qTop.AltRole = "top"
	if got := formatQuickAlt(qTop); got != "中娅沙漏 · 补护甲提高容错 · 沿用无用大棒 · 合成少花 250" {
		t.Fatalf("top role tradeoff mismatch: %s", got)
	}

	// Contrast 1 (Magic threat LeBlanc 7 with Lost Chapter + Amp Tome, same 1 Rod & same guide order!) -> Banshee's (MR), NOT Zhonya's!
	lbRaw1 := Raw{
		inventory: &inventory{champion: "Ahri", items: []int{1058}},
		roster:    rosterWithThreatGear(7, [7]int32{3802, 1052}, true),
	}
	live.Builds = bundledItems.advise(lbRaw1, live, r.gamePatch, r.baseline)
	r.quick.Feedback = "repeat:7"
	r.quick.Focus[1] = "push:7b"
	qLB := r.prepareBuild(lbRaw1, live, now)
	if qLB.AltItemID != 3102 || qLB.AltDamageType != "magic" {
		t.Fatalf("expected Banshee for magic threat, got %+v", qLB)
	}
	pktLB := HeldQuick{Facts: QuickFacts{Recent: QuickWindow{Start: 120, End: 241}, Feedback: "repeat:7", Focus: r.quick.Focus, Build: qLB}, ExpiresAt: now.Add(time.Second)}.packet(2)
	if pktLB == nil || pktLB.Rows["opponents"] != "push:7b" ||
		pktLB.Rows["alt"] != "女妖面纱 · 补魔抗 · 沿用无用大棒 · 合成少花 500" || pktLB.Rows["gold"] != "持有 800 · 原路线差 1500 · 备选差 1000" {
		t.Fatalf("unexpected magic alt row: %+v", pktLB)
	}

	// Contrast 2 (2400g: BOTH Deathcap 2300 and Zhonya 2050 affordable!) -> must NOT say "少差 250"!
	richGold := 2400
	live.Gold = &richGold
	live.Builds = bundledItems.advise(zedRaw1, live, r.gamePatch, r.baseline)
	r.quick.Feedback = "repeat:238"
	r.quick.Focus[1] = ""
	qRich := r.prepareBuild(zedRaw1, live, now)
	pktRich := HeldQuick{Facts: QuickFacts{Recent: QuickWindow{Start: 120, End: 241}, Feedback: "repeat:238", Build: qRich}, ExpiresAt: now.Add(time.Second)}.packet(3)
	if pktRich == nil || pktRich.Rows["alt"] != "中娅沙漏 · 补护甲 · 沿用无用大棒 · 合成少花 250" || pktRich.Rows["gold"] != "持有 2400 · 原路线够买 · 备选够买" {
		t.Fatalf("rich gold copy confused recipe delta with shortfall: %+v", pktRich)
	}

	// Contrast 3 (Unknown gold) -> recipe cost delta, never shortfall!
	live.Gold = nil
	live.Builds = bundledItems.advise(zedRaw1, live, r.gamePatch, r.baseline)
	qNoGold := r.prepareBuild(zedRaw1, live, now)
	pktNoGold := HeldQuick{Facts: QuickFacts{Recent: QuickWindow{Start: 120, End: 241}, Feedback: "repeat:238", Build: qNoGold}, ExpiresAt: now.Add(time.Second)}.packet(4)
	if pktNoGold == nil || pktNoGold.Rows["alt"] != "中娅沙漏 · 补护甲 · 沿用无用大棒 · 合成需 2050，合成少花 250" {
		t.Fatalf("unknown gold copy mismatch: %+v", pktNoGold)
	}

	// Typical 2 (2 Rods + physical threat, 800g) -> Zhonya +950 tradeoff AND 1200g unreused rod cost.
	live.Gold = &gold
	zedRaw2 := Raw{
		inventory: &inventory{champion: "Ahri", items: []int{1058, 1058}},
		roster:    rosterWithThreatGear(238, [7]int32{3134, 1036}, true),
	}
	live.Builds = bundledItems.advise(zedRaw2, live, r.gamePatch, r.baseline)
	q2 := r.prepareBuild(zedRaw2, live, now)
	pkt2 := HeldQuick{Facts: QuickFacts{Recent: QuickWindow{Start: 120, End: 241}, Feedback: "repeat:238", Build: q2}, ExpiresAt: now.Add(time.Second)}.packet(5)
	if pkt2 == nil || pkt2.Rows["alt"] != "中娅沙漏 · 补护甲 · 沿用无用大棒，少抵 1200 · 合成多花 950" || pkt2.Rows["gold"] != "持有 800 · 原路线差 300 · 备选差 1250" {
		t.Fatalf("unexpected 2-rod alt row: %+v", pkt2)
	}

	// A physical assassin is a threat before completing an item.
	starterOnlyRaw := Raw{
		inventory: &inventory{champion: "Ahri", items: []int{1058}},
		roster:    rosterWithThreatGear(238, [7]int32{1036}, true),
	}
	live.Builds = bundledItems.advise(starterOnlyRaw, live, r.gamePatch, r.baseline)
	if qStarter := r.prepareBuild(starterOnlyRaw, live, now); qStarter.ItemID != 3089 || qStarter.AltItemID != 3157 {
		t.Fatalf("missing early armor option: %+v", qStarter)
	}

	// With no gear use the champion prior.
	unknownGearRaw := Raw{
		inventory: &inventory{champion: "Ahri", items: []int{1058}},
		roster:    rosterWithThreatGear(238, [7]int32{}, false),
	}
	live.Builds = bundledItems.advise(unknownGearRaw, live, r.gamePatch, r.baseline)
	if qUnk := r.prepareBuild(unknownGearRaw, live, now); qUnk.ItemID != 3089 || qUnk.AltItemID != 3157 {
		t.Fatalf("missing champion prior: %+v", qUnk)
	}

	// Failure / withdrawal (Threat expires while held) -> next press drops the alternative.
	r.quick.Feedback = "clean"
	live.Builds = bundledItems.advise(zedRaw1, live, r.gamePatch, r.baseline)
	qNoThreat := r.prepareBuild(zedRaw1, live, now)
	if qNoThreat.ItemID != 3089 || qNoThreat.AltItemID != 0 {
		t.Fatalf("pivot must not trigger without personal repeat threat: %+v", qNoThreat)
	}
	held := quickHold{down: true, frame: HeldQuick{Facts: QuickFacts{Recent: QuickWindow{Start: 120, End: 241}, Feedback: "repeat:238", Build: qZed}, ExpiresAt: now.Add(time.Second)}}
	held.withdraw(now, QuickFacts{Recent: QuickWindow{Start: 120, End: 241}, Feedback: "clean", Build: qNoThreat})
	if held.frame.Facts.Build != qZed {
		t.Fatalf("expected held quote: %+v", held.frame.Facts.Build)
	}
}

func TestChampionPriorSupportsHealthAlternative(t *testing.T) {
	r, _, _, live := preparedFixture(t)
	r.gamePatch = fixturePatch
	_, guide := multiRouteGuideFixture([]guides.Build{
		{IDs: []int{4645}, Games: 500}, {IDs: []int{3152}, Games: 220},
	})
	r.baseline = baselineFrom(guide, 420, fixturePatch, "Ahri")
	r.quick.Feedback = "repeat:238"
	raw := Raw{inventory: &inventory{champion: "Ahri", items: []int{3145}}}
	live.Builds = bundledItems.advise(raw, live, r.gamePatch, r.baseline)
	for _, tc := range []struct {
		known bool
		gear  int32
		want  int
	}{
		{true, 3134, 3152}, {false, 0, 3152}, {true, 0, 3152}, {true, 1001, 3152},
	} {
		raw.roster = rosterWithThreatGear(238, [7]int32{tc.gear}, tc.known)
		got := r.prepareBuild(raw, live, time.Now())
		if got.ItemID != 4645 || got.AltItemID != tc.want {
			t.Fatalf("case %+v: unexpected decision %+v", tc, got)
		}
	}
}

func TestThreatProfileDefersToGear(t *testing.T) {
	for _, tc := range []struct {
		id, gear int
		want     string
	}{{238, 0, "physical"}, {7, 0, "magic"}, {145, 0, "mixed"}, {238, 3089, "magic"}, {7, 3031, "physical"}, {9999, 0, "unknown"}} {
		if got := threatDamageProfile(rosterWithThreatGear(tc.id, [7]int32{int32(tc.gear)}, true), tc.id); got != tc.want {
			t.Fatal(tc, got)
		}
	}
}

func TestGuideChangeLeavesCurrentPressAlone(t *testing.T) {
	for _, warm := range []bool{false, true} {
		r, current, raw, live := preparedFixture(t)
		r.cancel = func() {}
		_, g := guideFixture()
		r.SetGuide(g)
		live.Builds = bundledItems.advise(raw, live, r.gamePatch, r.baseline)
		r.recordLocked(raw, live, time.Now())
		before := r.SnapshotFor(current)
		if before.Builds.Status != "ready" || r.quick.Build.ItemID == 0 {
			t.Fatal("missing initial quote")
		}
		if warm {
			r.quick.Build = QuickBuild{}
		} else {
			r.press = 1
			r.hold = quickHold{down: true, frame: HeldQuick{Facts: r.quick, ExpiresAt: time.Now().Add(time.Second)}}
		}
		var sent []Snapshot
		trimmed := false
		r.emit = func(k string, v any) {
			if k == "live.snapshot" {
				sent = append(sent, v.(Snapshot))
			}
			if k == "hold.trim" {
				trimmed = true
			}
		}
		old := g
		g.Revision++
		g.Status = "disabled"
		g.Base = nil
		r.SetGuide(g)
		r.SetGuide(old)
		r.SetGuide(g)
		after := r.SnapshotFor(current)
		if len(sent) != 1 || sent[0].Builds.Status != "baseline-unavailable" ||
			sent[0].Seq <= before.Seq || sent[0].CapturedAt != before.CapturedAt ||
			sent[0].Builds.Suggestions == nil || len(sent[0].Builds.Suggestions)+len(sent[0].Builds.Alternatives) != 0 ||
			after.Builds.Status != "baseline-unavailable" || r.quick.Build.ItemID != 0 || (r.hold.frame.Facts.Build.ItemID == 0) != warm ||
			trimmed || len(r.baseline.ids) != 0 {
			t.Fatalf("inconsistent guide withdrawal warm=%v trimmed=%v events=%d", warm, trimmed, len(sent))
		}
	}
}

func TestSituationalBuildEnemyCoresAndPhaseTradeoff(t *testing.T) {
	r, _, _, live := preparedFixture(t)
	r.gamePatch = fixturePatch
	r.champion = "Ahri"
	_, guide := multiRouteGuideFixture([]guides.Build{
		{IDs: []int{3089}, Games: 500}, // Deathcap
		{IDs: []int{3157}, Games: 220}, // Zhonya's (Armor)
		{IDs: []int{3102}, Games: 180}, // Banshee's (MR)
	})
	r.baseline = baselineFrom(guide, 420, fixturePatch, "Ahri")
	gold := 800
	live.Gold = &gold
	now := time.Now()

	// Roster with physical Zed (238) and magic LeBlanc (7).
	var dualRoster roster
	dualRoster[0] = seat{champion: 103, team: 1, self: true}
	dualRoster[5] = seat{champion: 238, team: 2, gear: [7]int32{3134, 1036}, gearKnown: true}
	dualRoster[6] = seat{champion: 7, team: 2, gear: [7]int32{3802, 1052}, gearKnown: true}
	raw := Raw{inventory: &inventory{champion: "Ahri", items: []int{1058}}, roster: &dualRoster}
	live.Builds = bundledItems.advise(raw, live, r.gamePatch, r.baseline)

	// Typical: deaths + live enemy physical core -> Zhonya's with enemy-core reason.
	r.quick.Feedback = "deaths"
	r.quick.Focus[1] = "push:238"
	r.situation = SituationSummary{Phase: "late"}
	qCore := r.prepareBuild(raw, live, now)
	if qCore.AltItemID != 3157 || qCore.AltReason != "coreDeaths" || qCore.AltDamageType != "physical" || qCore.AltPhase != "late" {
		t.Fatalf("expected coreDeaths physical pivot, got %+v", qCore)
	}
	qCore.AltRole = "mid"
	if got := formatQuickAlt(qCore); got != "中娅沙漏 · 近期多次阵亡，防敌方核心 · 补护甲保命 · 沿用无用大棒 · 合成少花 250" {
		t.Fatalf("unexpected late-phase coreDeaths copy: %s", got)
	}

	// Contrast: dual live enemy cores (physical Zed + magic LeBlanc) -> mixed damage profile.
	r.quick.Focus[1] = "push:238,7"
	qMixed := r.prepareBuild(raw, live, now)
	if qMixed.AltDamageType != "mixed" || qMixed.AltReason != "coreDeaths" {
		t.Fatalf("expected mixed profile across physical+magic enemy cores, got %+v", qMixed)
	}

	// Conflicting damage types alone do not justify either resistance.
	r.quick.Feedback = "clean"
	if qClean := r.prepareBuild(raw, live, now); qClean.AltItemID != 0 {
		t.Fatalf("bare enemy core without personal deaths must not pivot: %+v", qClean)
	}

	r.quick.Focus[1] = "push:238"
	if q := r.prepareBuild(raw, live, now); q.AltReason != "soloCore" || q.AltItemID != 3157 {
		t.Fatal(q)
	}
	raw.roster = decisionRoster()
	r.quick.Decision.damage = enemyConcentration(raw.roster)
	r.quick.Focus[1] = "push:238,119"
	if q := r.prepareBuild(raw, live, now); q.AltReason != "dualCore" || q.AltItemID != 3157 {
		t.Fatal(q)
	}
	r.quick.Focus[1] = ""
	if q := r.prepareBuild(raw, live, now); q.AltReason != "stacked" || q.AltItemID != 3157 {
		t.Fatal(q)
	}
	raw.roster = &dualRoster
	// Counterexample 2: deaths + ONLY unverified opening expected core ("e") -> must NOT pivot.
	r.quick.Feedback = "deaths"
	r.quick.Focus[1] = "push:238e"
	if qExpected := r.prepareBuild(raw, live, now); qExpected.AltItemID != 0 {
		t.Fatalf("unverified expected enemy core must not trigger pivot: %+v", qExpected)
	}

	// Withdrawal: held coreDeaths alt withdraws when opponents core row clears.
	h := HeldQuick{Facts: QuickFacts{Recent: QuickWindow{Start: 120, End: 241}, Feedback: "deaths", Focus: [2]string{"", "push:238"}, Build: qCore}, ExpiresAt: now.Add(time.Second)}
	if p := h.packet(1); p == nil || p.Rows["alt"] == "" {
		t.Fatalf("expected alt row when coreDeaths is backed: %+v", p)
	}
	h.Facts.Focus[1] = ""
	if p := h.packet(2); p == nil || p.Rows["alt"] != "" {
		t.Fatalf("alt row must withdraw when enemy core row clears: %+v", p)
	}
}
