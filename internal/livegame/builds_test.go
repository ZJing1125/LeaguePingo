package livegame

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"leaguepingo/internal/core"
	"leaguepingo/internal/guides"
)

var fixturePatch = patch(bundledItems.Version)

func TestBundledItemProvenanceAndRecipeQuotes(t *testing.T) {
	c := bundledItems
	base := "https://ddragon.leagueoflegends.com/cdn/" + c.Version + "/data/"
	if c.Version != "16.24.1" || c.Source != base+"zh_CN/item.json" ||
		c.SourceSHA256 != "aa5ee972edc2e097fd6457ebfdffaba5bb82d407fc9339f53362b3386dec5f7a" || len(c.Items) < 800 {
		t.Fatal("missing public item provenance")
	}
	if c.Champions[62] != "MonkeyKing" || c.Champions[20] != "Nunu" || c.Champions[31] != "Chogath" ||
		c.ChampionSource != base+"en_US/champion.json" ||
		c.ChampionSourceSHA256 != "c47e02b044da40345fe32c66333c1784fc0c6a7ac95e114a70ef732f3ee9f540" {
		t.Fatal("OP.GG slug confused with Riot champion key")
	}
	for _, tc := range []struct {
		id    int
		owned []int
		want  int
	}{
		{3006, nil, 1100},
		{3006, []int{1001, 1042}, 550}, // Missing the second dagger.
		{3006, []int{1001, 1042, 1042}, 300},
		{3006, []int{3006}, 0},
		{3031, []int{1038, 1037, 1018}, 725},
	} {
		got, valid := c.quote(tc.id, tc.owned)
		if !valid || got != tc.want {
			t.Fatalf("quote %d/%v: got %d/%v want %d", tc.id, tc.owned, got, valid, tc.want)
		}
	}
}

func TestRecipesDoNotDoubleSpendNestedComponents(t *testing.T) {
	c := itemCatalog{Items: map[int]item{
		1: {Total: 100}, 2: {Total: 400, From: []int{1}},
		3: {Total: 500, From: []int{1, 1}}, 4: {Total: 1200, From: []int{2, 3}},
	}}
	for _, tc := range []struct {
		owned []int
		cost  int
	}{
		{[]int{1}, 1100}, {[]int{1, 1}, 1000}, {[]int{2, 1}, 700}, {[]int{2, 3}, 300},
	} {
		if got, ok := c.quote(4, tc.owned); !ok || got != tc.cost {
			t.Fatalf("%v -> %d/%v", tc.owned, got, ok)
		}
	}
	for _, mutate := range []func(){
		func() { c.Items[3] = item{Total: 100, From: []int{1, 1}} },
		func() { c.Items[3] = item{Total: 500, From: []int{4}} },
		func() { c.Items[3] = item{Total: 500, From: []int{999}} },
		func() { c.Items[3] = item{Total: 500, SpecialRecipe: 1} },
	} {
		mutate()
		if _, ok := c.quote(4, nil); ok {
			t.Fatal("quoted an inconsistent/unsupported recipe")
		}
	}
	if _, ok := bundledItems.quote(3006, []int{999999}); ok {
		t.Fatal("unknown inventory counted as empty")
	}
}

func TestSpecialTransformsAndAlternateRecipes(t *testing.T) {
	for _, pair := range [][2]int{{3042, 3004}, {3040, 3003}, {3121, 3119}, {3869, 3865}} {
		if !bundledItems.includes(pair[0], pair[1], 0) {
			t.Fatalf("missed transformed item %v", pair)
		}
	}
	_, s := guideFixture()
	s.Base.Builds[0].Options[0].IDs = []int{3004, 3031}
	b := baselineFrom(s, 420, fixturePatch, "Ahri")
	raw := Raw{inventory: &inventory{champion: "Ahri", items: []int{3042, 1038}}}
	advice := bundledItems.advise(raw, Snapshot{Mode: "rift"}, fixturePatch, b)
	if advice.Status != "ready" || advice.Suggestions[0].ID != 3031 {
		t.Fatal("suggested already transformed Manamune", advice)
	}
	if _, ok := bundledItems.quote(3006, []int{2422, 1042}); ok {
		t.Fatal("unverified alternate boots recipe quoted as ordinary boots")
	}
	if got, ok := bundledItems.quote(3031, []int{2422, 1038}); !ok || got != 2200 {
		t.Fatal("unrelated alternate item blocked core quote")
	}
}

func guideFixture() (core.Snapshot, guides.State) {
	s := core.Snapshot{Connected: true, ConnectionID: 1, SelfKey: "synthetic-self", GameID: 10, QueueID: 420, Phase: "InProgress", GameVersion: fixturePatch + ".999.1", Participants: []core.Participant{{Key: "synthetic-self", ChampionID: 103, ChampionState: "selected"}}}
	q := guides.Query{Mode: "ranked", Champion: 103, Position: "mid", Patch: fixturePatch}
	g := &guides.Guide{Query: q, Version: fixturePatch, FetchedAt: time.Now(), Builds: []guides.BuildSection{{Label: "核心装备", Options: []guides.Build{{IDs: []int{3006, 3031}}}}}}
	return s, guides.State{Scope: owner(s), Revision: 2, Status: "ready", Query: q, Base: g}
}

func TestBaselineRejectsWrongChampionModePatchAndOldData(t *testing.T) {
	_, state := guideFixture()
	if b := baselineFrom(state, 420, fixturePatch, "Ahri"); !reflect.DeepEqual(b.ids, []int{3006, 3031}) {
		t.Fatal("valid guide rejected")
	}
	for _, change := range []func(*guides.State){
		func(s *guides.State) { s.Stale = true }, func(s *guides.State) { s.VersionMismatch = true },
		func(s *guides.State) { s.Status = "disabled" }, func(s *guides.State) { s.Query.Mode = "aram" },
		func(s *guides.State) { s.Query.Champion = 1 }, func(s *guides.State) { s.Base.Version = "16.22" },
		func(s *guides.State) { s.Base.Query.Patch = "16.22" }, func(s *guides.State) { s.Base.Query.Position = "top" },
		func(s *guides.State) { s.Base.Query.Opponent = 1 }, func(s *guides.State) { s.Base.FetchedAt = time.Now().Add(-7 * time.Hour) },
		func(s *guides.State) {
			s.Base.BuildsStatus = &guides.GuidePart{State: "pending", Version: fixturePatch}
		},
		func(s *guides.State) {
			s.Base.Ledger = &guides.SourceLedger{Degraded: true, DegradeReasons: []string{guides.DegradeLicenseProhibited}}
		},
		func(s *guides.State) {
			s.Base.Ledger = &guides.SourceLedger{Degraded: true, DegradeReasons: []string{guides.DegradeModeMismatch}}
		},
		func(s *guides.State) {
			s.Base.Ledger = &guides.SourceLedger{Degraded: true, DegradeReasons: []string{guides.DegradeSourceMissing}}
		},
	} {
		_, s := guideFixture()
		change(&s)
		if len(baselineFrom(s, 420, fixturePatch, "Ahri").ids) > 0 {
			t.Fatal("accepted stale or foreign baseline")
		}
	}
	b := baselineFrom(state, 420, fixturePatch, "Ahri")
	state.Base.Builds[0].Options[0].IDs[0] = 999
	if b.ids[0] != 3006 {
		t.Fatal("baseline aliases mutable guide")
	}
}

func TestBuildAdviceOwnedUpgradeGoldAndModeIsolation(t *testing.T) {
	_, state := guideFixture()
	b := baselineFrom(state, 420, fixturePatch, "Ahri")
	raw := Raw{inventory: &inventory{champion: "Ahri", items: []int{3172, 1038}}} // Upgraded berserker boots.
	gold := 2200
	s := Snapshot{Mode: "rift", Gold: &gold}
	a := bundledItems.advise(raw, s, fixturePatch, b)
	if a.Status != "ready" || len(a.Suggestions) != 1 || a.Suggestions[0].ID != 3031 || a.Suggestions[0].Remaining != 2200 || a.Suggestions[0].Affordable == nil || !*a.Suggestions[0].Affordable {
		t.Fatalf("bad advice %+v", a)
	}
	s.Gold = nil
	if bundledItems.advise(raw, s, fixturePatch, b).Suggestions[0].Affordable != nil {
		t.Fatal("missing gold treated as zero")
	}
	for _, mode := range []string{"aram", "hextech_aram", "other"} {
		s.Mode = mode
		if a := bundledItems.advise(raw, s, fixturePatch, b); a.Status != "unsupported" || len(a.Suggestions) > 0 {
			t.Fatal("rift quote escaped into entertainment mode")
		}
	}
	s.Mode = "rift"
	if a := bundledItems.advise(raw, s, "16.23", b); a.Status != "version-mismatch" || len(a.Suggestions) > 0 {
		t.Fatal("future patch quoted with old catalog")
	}
	raw.inventory = nil
	if a := bundledItems.advise(raw, s, fixturePatch, b); a.Status != "inventory-unavailable" {
		t.Fatal(a)
	}
}

func TestBuildAdviceCompleteUnknownAndExpired(t *testing.T) {
	_, state := guideFixture()
	b := baselineFrom(state, 420, fixturePatch, "Ahri")
	raw := Raw{inventory: &inventory{champion: "Ahri", items: []int{3172, 3031}}}
	s := Snapshot{Mode: "rift"}
	if a := bundledItems.advise(raw, s, fixturePatch, b); a.Status != "complete" || len(a.Suggestions) != 0 {
		t.Fatal(a)
	}
	raw.inventory.items = []int{999999}
	if a := bundledItems.advise(raw, s, fixturePatch, b); a.Status != "recipe-unavailable" || len(a.Suggestions) != 0 {
		t.Fatal(a)
	}
	raw.inventory.champion = "Annie"
	if a := bundledItems.advise(raw, s, fixturePatch, b); a.Status != "inventory-unavailable" {
		t.Fatal(a)
	}
	b.expires = time.Now().Add(-time.Second)
	if a := bundledItems.advise(raw, s, fixturePatch, b); a.Status != "baseline-unavailable" {
		t.Fatal(a)
	}
}

type feedReader struct{ reads chan Raw }

func (f *feedReader) Read(ctx context.Context) (Raw, error) {
	select {
	case r := <-f.reads:
		return r, nil
	case <-ctx.Done():
		return Raw{}, ctx.Err()
	}
}

func TestRunnerUsesNewestGuideAndClearsAcrossAccounts(t *testing.T) {
	updates := make(chan Snapshot, 8)
	f := &feedReader{make(chan Raw)}
	r := NewRunner(context.Background(), f, func(_ string, v any) { updates <- v.(Snapshot) })
	defer r.Close()
	s, state := guideFixture()
	r.Observe(s)
	if got := <-updates; got.Status != "loading" {
		t.Fatal("missing cleared loading state")
	}
	r.SetGuide(state)
	old := state
	old.Revision--
	old.Base = nil
	r.SetGuide(old)
	tm := 100.0
	gold := 350.0
	raw := Raw{inventory: &inventory{champion: "Ahri", items: []int{1001, 1042}}}
	raw.Game.Time = &tm
	raw.Game.Mode = "CLASSIC"
	raw.Game.MapNumber = 11
	raw.Active.Gold = &gold
	f.reads <- raw
	select {
	case result := <-updates:
		if result.Builds.Status != "ready" {
			t.Fatal(result.Builds)
		}
	case <-time.After(time.Second):
		t.Fatal("no live advice")
	}
	copy := r.Snapshot()
	copy.Builds.Suggestions[0].ID = 999
	*copy.Builds.Suggestions[0].Affordable = true
	if got := r.Snapshot().Builds.Suggestions[0]; got.ID != 3006 || *got.Affordable {
		t.Fatal("bootstrap mutates retained snapshot")
	}
	// Current engine state can advance before the queued Observe callback runs.
	for _, advance := range []func(*core.Snapshot){
		func(s *core.Snapshot) { s.SelfKey = "synthetic-new" },
		func(s *core.Snapshot) { s.GameID++ },
		func(s *core.Snapshot) { s.ConnectionID++ },
		func(s *core.Snapshot) { s.GameVersion = "16.23.1" },
		func(s *core.Snapshot) { s.QueueID = 450 },
		func(s *core.Snapshot) { s.Phase = "EndOfGame" },
	} {
		current := s
		advance(&current)
		if got := r.SnapshotFor(current); len(got.Builds.Suggestions) != 0 || got.Gold != nil {
			t.Fatal("bootstrap paired newer engine state with old live data")
		}
	}
	if got := r.SnapshotFor(s); got.Builds.Status != "ready" {
		t.Fatal("matching bootstrap lost valid advice")
	}
	s.SelfKey = "synthetic-other"
	r.Observe(s)
	if got := r.Snapshot(); got.Status != "loading" || len(got.Builds.Suggestions) > 0 {
		t.Fatal("old advice survived account switch")
	}
	<-updates
	r.SetGuide(state)
	f.reads <- raw
	select {
	case result := <-updates:
		if result.Builds.Status != "baseline-unavailable" {
			t.Fatal("old account guide reused", result.Builds)
		}
	case <-time.After(time.Second):
		t.Fatal("no new account snapshot")
	}
	r.Observe(core.Snapshot{})
	if got := r.Snapshot(); got.Status != "idle" || len(got.Builds.Suggestions) > 0 {
		t.Fatal("leaked prior purchase advice")
	}
}

func TestLegacyInventoryAndMissingArrayAreDistinct(t *testing.T) {
	const body = `{"activePlayer":{"summonerName":"synthetic-legacy"},"allPlayers":[{"summonerName":"synthetic-legacy","rawChampionName":"game_character_displayname_Nunu","items":[]}],"gameData":{"gameTime":0,"mapNumber":11,"gameMode":"CLASSIC"}}`
	raw, err := decode(strings.NewReader(body))
	if err != nil || raw.inventory == nil || len(raw.inventory.items) != 0 {
		t.Fatal("explicit empty inventory lost")
	}
	for _, bad := range []string{strings.Replace(body, `,"items":[]`, "", 1), strings.Replace(body, `"items":[]`, `"items":null`, 1), strings.Replace(body, `"items":[]`, `"items":[{"itemID":1001,"slot":0,"count":1},{"itemID":1042,"slot":0,"count":1}]`, 1)} {
		r, err := decode(strings.NewReader(bad))
		if err != nil || r.inventory != nil {
			t.Fatal("missing/ambiguous slots treated as empty")
		}
	}
}

func BenchmarkBuildAdvice(b *testing.B) {
	_, s := guideFixture()
	base := baselineFrom(s, 420, fixturePatch, "Ahri")
	raw := Raw{inventory: &inventory{champion: "Ahri", items: []int{1001, 1042, 1042, 3364, 2003}}}
	gold := 900
	snap := Snapshot{Mode: "rift", Gold: &gold}
	b.ReportAllocs()
	for b.Loop() {
		bundledItems.advise(raw, snap, fixturePatch, base)
	}
}

func TestActiveInventoryJoinDoesNotRetainIdentities(t *testing.T) {
	const body = `{"activePlayer":{"riotId":"synthetic-private#1","currentGold":0},"allPlayers":[{"riotId":"synthetic-private#2","rawChampionName":"game_character_displayname_Annie","items":[]},{"riotId":"synthetic-private#1","rawChampionName":"game_character_displayname_Ahri","items":[{"itemID":1036,"slot":0,"count":1}]}],"gameData":{"gameTime":100,"mapNumber":11,"gameMode":"CLASSIC"}}`
	raw, err := decode(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if raw.inventory == nil || raw.inventory.champion != "Ahri" || !reflect.DeepEqual(raw.inventory.items, []int{1036}) {
		t.Fatal("wrong active inventory")
	}
	data, _ := json.Marshal(raw)
	if strings.Contains(string(data), "private") || strings.Contains(string(data), "Ahri") {
		t.Fatal("identity retained in raw projection")
	}
	for _, bad := range []string{
		strings.Replace(body, `"synthetic-private#2"`, `"synthetic-private#1"`, 1),
		strings.Replace(body, `"slot":0,`, "", 1), strings.Replace(body, `"count":1`, `"count":0`, 1),
		strings.Replace(body, `"itemID":1036`, `"itemID":0`, 1), strings.Replace(body, `"slot":0`, `"slot":7`, 1),
		strings.Replace(body, `"rawChampionName":"game_character_displayname_Ahri",`, "", 1),
	} {
		r, err := decode(strings.NewReader(bad))
		if err != nil || r.inventory != nil {
			t.Fatal("ambiguous/missing inventory did not degrade")
		}
	}
	if _, err := decode(strings.NewReader(strings.Replace(body, `"gameTime":100`, `"gameTime":1e100`, 1))); err == nil {
		t.Fatal("accepted overflowing clock")
	}
}
