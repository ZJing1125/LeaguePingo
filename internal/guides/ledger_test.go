package guides

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestSourceLedgerRegionPolicyAndHonestLabeling(t *testing.T) {
	if !slices.Equal(PreferredRegions("ranked"), []string{RegionKR, RegionCN}) {
		t.Fatalf("ranked preferred regions = %v", PreferredRegions("ranked"))
	}
	if !slices.Equal(PreferredRegions("flex"), []string{RegionKR, RegionCN}) {
		t.Fatalf("flex preferred regions = %v", PreferredRegions("flex"))
	}
	if !slices.Equal(PreferredRegions("aram-mayhem"), []string{RegionCN}) {
		t.Fatalf("aram-mayhem preferred regions = %v", PreferredRegions("aram-mayhem"))
	}
	for _, raw := range []string{"", "zh_CN", "zh-cn", "emerald_plus", "na1"} {
		if got := NormalizeRegion(raw); got != RegionUnknown {
			t.Fatalf("NormalizeRegion(%q) = %q, want unknown", raw, got)
		}
	}
	if NormalizeRegion("KR") != RegionKR || NormalizeRegion("cn") != RegionCN || NormalizeRegion("ALL") != RegionGlobal {
		t.Fatal("failed to normalize explicit regions")
	}
}

func TestOPGGMCPLedgerDistinguishesPageQueryAndCoverage(t *testing.T) {
	value, err := decodeCompact(compactFixture)
	if err != nil {
		t.Fatal(err)
	}
	q := Query{Mode: "ranked", Champion: 3, Position: "mid", Patch: "16.21"}
	g, err := normalize(q, value.(map[string]any))
	if err != nil {
		t.Fatal(err)
	}
	l := g.Ledger
	if l == nil {
		t.Fatal("expected source ledger on OP.GG MCP guide")
	}
	if l.Provider != ProviderOPGGMCP || l.Transport != TransportMCPTool || l.LicenseStatus != LicensePublicMCP {
		t.Fatalf("unexpected provider/license: %+v", l)
	}
	if l.ActualRegion != RegionGlobal {
		t.Fatalf("OP.GG MCP without explicit region must be global, got %q", l.ActualRegion)
	}
	if !slices.Contains(l.DegradeReasons, DegradeRegionFallbackGlobal) {
		t.Fatalf("expected region_fallback_global for ranked global data, got %v", l.DegradeReasons)
	}
	if l.BlocksLiveBaseline() {
		t.Fatalf("fresh matching-patch global MCP guide must not hard-block baseline: %v", l.DegradeReasons)
	}
	if l.SourcePageURL != sourceURL(q) || l.QueryParams != q || l.ActualPatch != "16.21" || l.ActualMode != "ranked" || l.ActualPosition != "mid" || l.SampleGames != 10 {
		t.Fatalf("unexpected ledger fields: %+v", l)
	}
	if !slices.Equal(l.Coverage, []string{"builds", "runes", "skills"}) {
		t.Fatalf("unexpected response coverage: %v", l.Coverage)
	}

	// Unknown region in response must never impersonate KR/CN.
	var unknownRegionRoot map[string]any
	_ = json.Unmarshal([]byte(`{"region":"zh_CN","data":{"core_items":[{"ids":[3157],"play":0}],"trends":{"win":[{"version":"16.21"}]}}}`), &unknownRegionRoot)
	g2, err := normalize(q, unknownRegionRoot)
	if err != nil {
		t.Fatal(err)
	}
	if g2.Ledger.ActualRegion != RegionUnknown || !slices.Contains(g2.Ledger.DegradeReasons, DegradeRegionUnknown) || !slices.Contains(g2.Ledger.DegradeReasons, DegradeSampleMissing) {
		t.Fatalf("expected unknown region and sample_missing, got %+v", g2.Ledger)
	}
}

func TestMayhemPageLedgerMarksGlobalAndLicenseReview(t *testing.T) {
	q := Query{Mode: "aram-mayhem", Champion: 3, Position: "mid", Patch: "16.21"}
	o := NewOPgg()
	o.http = &http.Client{Transport: guideTransport(func(r *http.Request) (*http.Response, error) {
		tab, records := "build", buildRecords
		if strings.HasSuffix(r.URL.Path, "/augments") {
			tab, records = "augments", augmentRecords
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(flightFixture(q, tab, records)))), Header: http.Header{}}, nil
	})}
	g, err := o.Fetch(context.Background(), q)
	if err != nil {
		t.Fatal(err)
	}
	l := g.Ledger
	if l == nil {
		t.Fatal("expected ledger on mayhem page guide")
	}
	if l.Provider != ProviderOPGGPage || l.Transport != TransportPublicPage || l.LicenseStatus != LicensePublicPageReview {
		t.Fatalf("unexpected page provenance: %+v", l)
	}
	// /zh-cn/ URL is only a UI locale; it must never be reported as CN server data.
	if l.ActualRegion != RegionGlobal || !slices.Equal(l.PreferredRegions, []string{RegionCN}) {
		t.Fatalf("mayhem must report global actualRegion vs cn preference: %+v", l)
	}
	if l.ActualPosition != "" || l.ActualMode != "aram-mayhem" || l.ActualPatch != "16.21" {
		t.Fatalf("unexpected mayhem ledger scope: %+v", l)
	}
	if !slices.Contains(l.DegradeReasons, DegradeRegionFallbackGlobal) || !slices.Contains(l.DegradeReasons, DegradeSampleMissing) {
		t.Fatalf("expected fallback/sample reasons, got %v", l.DegradeReasons)
	}
}

func TestSourceLedgerDegradationGates(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	expected := Query{Mode: "ranked", Champion: 3, Position: "mid", Patch: "16.24"}
	baseGuide := func() *Guide {
		g := &Guide{
			Query:     expected,
			Version:   "16.24.1",
			FetchedAt: now.Add(-10 * time.Minute),
			SourceURL: sourceURL(expected),
			Builds:    []BuildSection{{Label: "核心装备", Options: []Build{{IDs: []int{3157}, Games: 420}}}},
		}
		g.Ledger = newSourceLedger(g, ProviderOPGGMCP, TransportMCPTool, LicensePublicMCP, RegionKR, "ranked", "mid")
		evaluateLedger(g.Ledger, g, expected, now)
		return g
	}
	clean := baseGuide()
	if clean.Ledger.Degraded || clean.Ledger.BlocksLiveBaseline() {
		t.Fatalf("fresh KR matching-patch guide should not degrade: %+v", clean.Ledger)
	}

	cases := []struct {
		name   string
		mutate func(*Guide)
		reason string
		blocks bool
	}{
		{"patch_mismatch", func(g *Guide) { g.Version = "16.23.1" }, DegradePatchMismatch, false},
		{"patch_missing", func(g *Guide) { g.Version = "" }, DegradePatchMissing, true},
		{"stale", func(g *Guide) { g.FetchedAt = now.Add(-guideCacheFreshness - time.Minute) }, DegradeStale, true},
		{"mode_mismatch", func(g *Guide) { g.Ledger.ActualMode = "aram" }, DegradeModeMismatch, true},
		{"source_missing", func(g *Guide) { g.SourceURL = "" }, DegradeSourceMissing, true},
		{"license_prohibited", func(g *Guide) { g.Ledger.LicenseStatus = LicenseProhibited }, DegradeLicenseProhibited, true},
		{"license_unverified", func(g *Guide) { g.Ledger.LicenseStatus = LicenseUnverified }, DegradeLicenseUnverified, false},
		{"partial_response", func(g *Guide) { g.Notice = "部分读取失败" }, DegradePartialResponse, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := baseGuide()
			tc.mutate(g)
			evaluateLedger(g.Ledger, g, expected, now)
			if !g.Ledger.Degraded || !slices.Contains(g.Ledger.DegradeReasons, tc.reason) {
				t.Fatalf("expected reason %s, got %+v", tc.reason, g.Ledger.DegradeReasons)
			}
			if g.Ledger.BlocksLiveBaseline() != tc.blocks {
				t.Fatalf("BlocksLiveBaseline = %v, want %v (reasons=%v)", g.Ledger.BlocksLiveBaseline(), tc.blocks, g.Ledger.DegradeReasons)
			}
		})
	}
}
