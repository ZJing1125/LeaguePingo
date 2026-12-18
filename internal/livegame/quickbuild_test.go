package livegame

import (
	"testing"
	"time"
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
