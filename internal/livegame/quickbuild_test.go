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

func TestSituationalBuildPivotThreatAndWithdrawal(t *testing.T) {
	r, _, _, live := preparedFixture(t)
	r.gamePatch = fixturePatch
	r.champion = "Ahri"
	_, guide := multiRouteGuideFixture([]guides.Build{
		{IDs: []int{3089}, Games: 500},
		{IDs: []int{3157}, Games: 200},
	})
	r.baseline = baselineFrom(guide, 420, fixturePatch, "Ahri")
	gold := 800
	live.Gold = &gold
	now := time.Now()

	// Scenario 1 (1 Rod + fresh personal repeat threat): Zhonya pivot proposed with -250 delta.
	raw1 := Raw{inventory: &inventory{champion: "Ahri", items: []int{1058}}}
	live.Builds = bundledItems.advise(raw1, live, r.gamePatch, r.baseline)
	r.quick.Feedback = "repeat:238"
	q1 := r.prepareBuild(live, now)
	if q1.ItemID != 3089 || q1.AltItemID != 3157 || q1.AltOwnedCredit != 1200 || q1.AltDeltaGold != -250 || q1.AltThreatChampion != 238 {
		t.Fatalf("expected 1-rod situational pivot, got %+v", q1)
	}
	pkt1 := HeldQuick{Facts: QuickFacts{Recent: QuickWindow{Start: 120, End: 241}, Feedback: "repeat:238", Build: q1}, ExpiresAt: now.Add(time.Second)}.packet(1)
	if pkt1 == nil || pkt1.Rows["alt"] != "可转 中娅沙漏 · 复用省 1200 · 少差 250" {
		t.Fatalf("unexpected 1-rod alt row: %+v", pkt1)
	}

	// Scenario 1b (2 Rods + fresh personal repeat threat): Zhonya pivot reflects +950 tradeoff.
	raw2 := Raw{inventory: &inventory{champion: "Ahri", items: []int{1058, 1058}}}
	live.Builds = bundledItems.advise(raw2, live, r.gamePatch, r.baseline)
	q2 := r.prepareBuild(live, now)
	if q2.AltItemID != 3157 || q2.AltOwnedCredit != 1200 || q2.AltDeltaGold != 950 {
		t.Fatalf("expected 2-rod situational pivot, got %+v", q2)
	}
	pkt2 := HeldQuick{Facts: QuickFacts{Recent: QuickWindow{Start: 120, End: 241}, Feedback: "repeat:238", Build: q2}, ExpiresAt: now.Add(time.Second)}.packet(2)
	if pkt2 == nil || pkt2.Rows["alt"] != "可转 中娅沙漏 · 复用省 1200 · 多差 950" {
		t.Fatalf("unexpected 2-rod alt row: %+v", pkt2)
	}

	// Scenario 2 (Threat expires / enemy core alone without personal threat): no pivot, primary retained.
	r.quick.Feedback = "clean"
	live.Builds = bundledItems.advise(raw1, live, r.gamePatch, r.baseline)
	qNoThreat := r.prepareBuild(live, now)
	if qNoThreat.ItemID != 3089 || qNoThreat.AltItemID != 0 {
		t.Fatalf("pivot must not trigger without personal repeat threat: %+v", qNoThreat)
	}
	// Held withdrawal: threat withdraws while key is held -> alt clears, primary stays intact.
	held := quickHold{down: true, frame: HeldQuick{Facts: QuickFacts{Recent: QuickWindow{Start: 120, End: 241}, Feedback: "repeat:238", Build: q1}, ExpiresAt: now.Add(time.Second)}}
	held.withdraw(now, QuickFacts{Recent: QuickWindow{Start: 120, End: 241}, Feedback: "clean", Build: qNoThreat})
	if held.frame.Facts.Build.ItemID != 3089 || held.frame.Facts.Build.AltItemID != 0 {
		t.Fatalf("expected held alt withdrawal without dropping primary: %+v", held.frame.Facts.Build)
	}

	// Scenario 3 (No mainstream alternative or refunded rod): no pivot, primary retained.
	r.quick.Feedback = "repeat:238"
	rawEmpty := Raw{inventory: &inventory{champion: "Ahri", items: []int{}}}
	live.Builds = bundledItems.advise(rawEmpty, live, r.gamePatch, r.baseline)
	if qEmpty := r.prepareBuild(live, now); qEmpty.ItemID != 3089 || qEmpty.AltItemID != 0 {
		t.Fatalf("pivot must require reused held component: %+v", qEmpty)
	}
	_, singleGuide := multiRouteGuideFixture([]guides.Build{{IDs: []int{3089}, Games: 500}})
	r.baseline = baselineFrom(singleGuide, 420, fixturePatch, "Ahri")
	live.Builds = bundledItems.advise(raw1, live, r.gamePatch, r.baseline)
	if qSingle := r.prepareBuild(live, now); qSingle.ItemID != 3089 || qSingle.AltItemID != 0 {
		t.Fatalf("pivot must require mainstream alternative: %+v", qSingle)
	}
}
