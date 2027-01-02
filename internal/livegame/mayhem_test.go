package livegame

import (
	"encoding/json"
	"leaguepingo/internal/guides"
	"strings"
	"testing"
	"time"
)

func TestMayhemGuideAndWindow(t *testing.T) {
	now := time.Now()
	r := Runner{queue: 2400, champion: "Ahri", gamePatch: "16.24"}
	query := guides.Query{Mode: "aram-mayhem", Champion: 103, Patch: "16.24"}
	state := guides.State{Query: query, Status: "ready", Base: &guides.Guide{Query: query, Version: "16.24", FetchedAt: now, Augments: []guides.Augment{{ID: 2, Tier: 2, Name: "B"}, {ID: 1, Tier: 0, Name: "A"}}}}
	r.augments = r.publicAugments(state)
	if r.augments.top[0].ID != 1 {
		t.Fatal(r.augments)
	}
	state.Query.Champion = 99
	if r.publicAugments(state).top[0].ID != 0 {
		t.Fatal("cross-hero guide")
	}
	state.Query = query
	state.Stale = true
	if r.publicAugments(state).top[0].ID != 0 {
		t.Fatal("stale guide")
	}
	raw := readTen(t, tenRows(false))
	raw.Game.MapNumber, raw.Game.Mode = 12, "ARAM_MAYHEM"
	gold := 500.0
	raw.Active.Gold = &gold
	s := normalize(raw, 2400, nil)
	r.baseline = baseline{mayhem: true, champion: "Ahri", version: "16.24", patch: "16.24", ids: []int{3089}, expires: now.Add(time.Hour)}
	s.Builds = bundledItems.advise(raw, s, "16.24", r.baseline)
	build := r.prepareBuild(raw, s, now)
	if build.ItemID != 3089 || build.Gap != build.Remaining-500 || build.AltItemID != 0 {
		t.Fatalf("%+v %+v", s.Builds, build)
	}
	s.GameTime = 150
	w := &r.prepared.Recent
	w.Start, w.End, w.Samples = 30, 150, 121
	w.Self = SeatChanges{KDAKnown: true, Takedowns: 4}
	w.Opponents.Gear[0] = GearObservation{ChampionID: 103, Known: true, Added: [7]int32{3089}}
	w.Opponents.members[0] = member{known: true, kills: 3}
	data := r.mayhemProjection(s, now, nil)
	var b mayhemBrief
	if json.Unmarshal([]byte(data), &b) != nil || b.Self == nil || *b.Self != 4 || b.Streak != 3 || b.Item != 3089 || b.Enemy != 103 {
		t.Fatal(data)
	}
	held := HeldQuick{ExpiresAt: now.Add(time.Second), Facts: QuickFacts{Mayhem: data, LevelGap: "gap", Build: build}}
	packet := held.packet(1)
	if packet.Rows["levels"] != "" || packet.Rows["mayhem"] != data || packet.Rows["gold"] == "" {
		t.Fatal(packet.Rows)
	}
	w.Opponents.members[0].deaths = 1
	w.Opponents.Gear[0].Known = false
	if strings.Contains(r.mayhemProjection(s, now, nil), "enemy") {
		t.Fatal("invalid threat")
	}
	w.Start++
	s.Builds = BuildAdvice{}
	if r.mayhemProjection(s, now.Add(7*time.Hour), nil) != "" {
		t.Fatal("expired and short")
	}
	r.queue = 450
	if r.mayhemProjection(s, now, nil) != "" {
		t.Fatal("wrong queue")
	}
}

func TestMayhemBriefCarriesSourceAndKeepsCatalogLocal(t *testing.T) {
	now := time.Now()
	r := Runner{queue: 2400, champion: "Ahri", gamePatch: "16.25"}
	q := guides.Query{Mode: "aram-mayhem", Champion: 103}
	g := &guides.Guide{Query: q, Version: "16.24", FetchedAt: now, Ledger: &guides.SourceLedger{ActualRegion: "cn"}, Augments: []guides.Augment{{ID: 1056, Name: "A", Description: "local"}, {ID: 999999, Name: "B", Description: "fallback"}}}
	state := guides.State{Base: g, Query: q}
	s := Snapshot{Mode: "hextech_aram", Status: "active"}
	r.augments = r.publicAugments(state)
	var b mayhemBrief
	if err := json.Unmarshal([]byte(r.mayhemProjection(s, now, nil)), &b); err != nil || b.Hero != 103 || b.Region != "cn" || b.Version != "16.24" || len(b.Top) != 2 || b.Top[0].Description != "" || b.Top[1].Description != "fallback" {
		t.Fatal(b, err)
	}
	g.Ledger, g.Version = nil, ""
	v := r.publicAugments(state)
	if v.top[0].ID == 0 || v.region != "unknown" || v.version != "" {
		t.Fatal(v)
	}
	g.Version = "15.24"
	if r.publicAugments(state).top[0].ID != 0 {
		t.Fatal("cross season")
	}
}

func TestMayhemRarityAndConfirmedPriority(t *testing.T) {
	g := mayhemGuide{hero: 84}
	list := []guides.Augment{{ID: 1056, Name: "mana", Rarity: 4}}
	for _, r := range []int{8, 4, 1} {
		for i := 1; i <= 4; i++ {
			list = append(list, guides.Augment{ID: r*10000 + i, Name: "test", Rarity: r})
		}
	}
	list = append(list, guides.Augment{ID: 1225, Name: "hit", Tier: 1, Rarity: 4})
	g.rank(list)
	if g.top[3].Rarity != 4 || g.top[6].Rarity != 1 || g.risks[0].ID != 1056 || g.top[0].Linked {
		t.Fatal(g)
	}
	g = mayhemGuide{hero: 84, picked: [4]int{1022}}
	g.rank(list)
	if g.top[0].ID != 1225 || !g.top[0].Linked {
		t.Fatal(g)
	}
}

func TestOnlyConfirmedMayhemCanChangeBuild(t *testing.T) {
	now := time.Now()
	r := Runner{champion: "Vayne", queue: 2400, gamePatch: "16.24"}
	query := guides.Query{Mode: "aram-mayhem", Champion: 67, Patch: "16.24", Position: "mid"}
	state := guides.State{Query: query, Status: "ready", Candidates: []int{1022, 1225}, Base: &guides.Guide{
		Query: query, Version: "16.24", FetchedAt: now, Builds: []guides.BuildSection{{Label: "核心装备", Options: []guides.Build{{IDs: []int{3031}}, {IDs: []int{3124}}}}},
	}}
	r.baseline = baselineFrom(state, 2400, "16.24", r.champion)
	raw := Raw{inventory: &inventory{champion: r.champion, items: []int{1037}}}
	gold := 600
	quote := func() (Snapshot, *NativeQuick) {
		r.augments = r.publicAugments(state)
		s := Snapshot{Status: "active", Mode: "hextech_aram", Gold: &gold}
		s.Builds = bundledItems.advise(raw, s, r.gamePatch, r.baseline)
		r.projectMayhem(&s, raw.inventory, now)
		r.quick.Build = r.prepareBuild(raw, s, now)
		return s, HeldQuick{ExpiresAt: now.Add(time.Second), Facts: r.quick}.packet(1)
	}
	s, p := quote()
	if p.BuildItemID != 3031 || p.AltItemID != 0 || s.MayhemStyle != "" {
		t.Fatalf("candidates affected advice: %+v %+v", r.baseline, p)
	}
	state.Picked = []int{1225}
	s, p = quote()
	if p.AltItemID != 3124 || !strings.Contains(p.AltReason, "沿用散件") || p.AltGap == nil || s.MayhemStyle != "" {
		t.Fatalf("missing item: %+v", p)
	}
	state.Picked = []int{1022, 1225}
	s, p = quote()
	if s.MayhemStyle != "flurry" || !strings.Contains(p.Rows["mayhem"], "flurry") || p.BuildItemID != 3031 {
		t.Fatal(p, s.MayhemStyle)
	}
	state.Picked = []int{1047, 1225, 1022}
	if s, _ = quote(); s.MayhemStyle != "barrage" {
		t.Fatal(s.MayhemStyle)
	}
	state.Picked = nil
	if s, p = quote(); p.AltItemID != 0 || s.MayhemStyle != "" {
		t.Fatal("removed picks retained")
	}
	state.Picked = []int{1022, 1225}
	r.queue = 450
	if s, p = quote(); p != nil || s.MayhemStyle != "" {
		t.Fatal("not Mayhem")
	}
}

func TestMayhemOneHighlightPerQuality(t *testing.T) {
	g := mayhemGuide{hero: 67, picked: [4]int{1022, 1225}}
	var list []guides.Augment
	// Same mechanism, new pair, three-part formation and a low-tier match.
	for _, pair := range [][2]int{{3016, 1}, {1105, 1}, {1047, 1}, {1081, 8}, {1328, 8}, {1329, 4}, {1048, 4}} {
		list = append(list, guides.Augment{ID: pair[0], Rarity: pair[1], Name: "card", Tier: 1})
	}
	list = append(list, guides.Augment{ID: 3131, Rarity: 4, Name: "low", Tier: 3})
	g.rank(list)
	var linked []int
	for _, a := range g.top {
		if a.Linked {
			linked = append(linked, a.ID)
		}
	}
	if len(linked) != 2 || linked[0] != 1047 || linked[1] != 1328 {
		t.Fatal(g.top)
	}
}

func TestLocalPicksOutliveExpiredRankings(t *testing.T) {
	now := time.Now()
	r := Runner{queue: 2400, champion: "Vayne", gamePatch: "16.24"}
	query := guides.Query{Champion: 67, Mode: "aram-mayhem"}
	state := guides.State{Query: query, Status: "ready", Picked: []int{1022, 1225}}
	for _, base := range []*guides.Guide{nil, {Query: query, Version: "16.24", FetchedAt: now.Add(-7 * time.Hour), Augments: []guides.Augment{{ID: 1047, Name: "stale"}}}} {
		state.Base = base
		r.augments = r.publicAugments(state)
		s := Snapshot{Mode: "hextech_aram", Status: "active"}
		r.projectMayhem(&s, nil, now)
		var b mayhemBrief
		if err := json.Unmarshal([]byte(s.Mayhem), &b); err != nil || len(b.Top) != 0 || len(b.Picked) != 2 || b.Flow != "flurry" || b.Region != "" || b.Version != "" {
			t.Fatal(err, b)
		}
	}
	state.Query.Champion = 3
	if r.publicAugments(state).picked[0] != 0 {
		t.Fatal("picks leaked across champions")
	}
}
