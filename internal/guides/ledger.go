package guides

import (
	"slices"
	"strings"
	"time"
)

const (
	RegionKR      = "kr"
	RegionCN      = "cn"
	RegionGlobal  = "global"
	RegionUnknown = "unknown"

	ProviderOPGGMCP  = "opgg-mcp"
	ProviderOPGGPage = "opgg-page"
	ProviderUnknown  = "unknown"

	TransportMCPTool    = "mcp-tool"
	TransportPublicPage = "public-page"
	TransportUnknown    = "unknown"

	LicensePublicMCP          = "public-mcp"
	LicensePublicPageReview   = "public-page-review-required"
	LicenseUnverified         = "unverified"
	LicenseProhibited         = "prohibited"

	DegradeSourceMissing        = "source_missing"
	DegradeLicenseProhibited    = "license_prohibited"
	DegradeLicenseUnverified    = "license_unverified"
	DegradeModeMismatch         = "mode_mismatch"
	DegradePatchMissing         = "patch_missing"
	DegradePatchMismatch        = "patch_mismatch"
	DegradeStale                = "stale"
	DegradeRegionUnknown        = "region_unknown"
	DegradeRegionFallbackGlobal = "region_fallback_global"
	DegradeSampleMissing        = "sample_missing"
	DegradePartialResponse      = "partial_response"
)

// SourceLedger records the verified provenance of a guide response, keeping
// reference page URL, query parameters, and actual response coverage distinct.
type SourceLedger struct {
	Provider         string    `json:"provider"`
	Transport        string    `json:"transport"`
	SourcePageURL    string    `json:"sourcePageUrl,omitempty"`
	QueryParams      Query     `json:"queryParams"`
	PreferredRegions []string  `json:"preferredRegions,omitempty"`
	ActualRegion     string    `json:"actualRegion"`
	ActualPatch      string    `json:"actualPatch,omitempty"`
	ActualMode       string    `json:"actualMode,omitempty"`
	ActualPosition   string    `json:"actualPosition,omitempty"`
	SampleGames      int       `json:"sampleGames"`
	Coverage         []string  `json:"coverage,omitempty"`
	LicenseStatus    string    `json:"licenseStatus"`
	FetchedAt        time.Time `json:"fetchedAt"`
	Degraded         bool      `json:"degraded"`
	DegradeReasons   []string  `json:"degradeReasons,omitempty"`
}

// PreferredRegions returns the product's server priority for a guide mode:
// Summoner's Rift prefers KR with CN supplement; Hextech ARAM prefers CN.
func PreferredRegions(mode string) []string {
	switch mode {
	case "ranked", "flex":
		return []string{RegionKR, RegionCN}
	case "aram-mayhem":
		return []string{RegionCN}
	default:
		return []string{RegionGlobal}
	}
}

// NormalizeRegion accepts only explicit region identifiers. Display locales
// like zh_CN / zh-cn are never promoted to server regions.
func NormalizeRegion(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case RegionKR:
		return RegionKR
	case RegionCN:
		return RegionCN
	case RegionGlobal, "all", "world":
		return RegionGlobal
	default:
		return RegionUnknown
	}
}

// BlocksLiveBaseline reports whether the ledger contains a hard integrity,
// version, freshness, queue/mode, or license failure that must disable live
// build derivation.
func (l *SourceLedger) BlocksLiveBaseline() bool {
	if l == nil {
		return false
	}
	for _, r := range l.DegradeReasons {
		switch r {
		case DegradeSourceMissing, DegradeLicenseProhibited, DegradeModeMismatch,
			DegradePatchMissing, DegradePatchMismatch, DegradeStale:
			return true
		}
	}
	return false
}

func guideCoverage(g *Guide) []string {
	if g == nil {
		return nil
	}
	cov := make([]string, 0, 5)
	if len(g.Builds) > 0 {
		cov = append(cov, "builds")
	}
	if len(g.Runes) > 0 {
		cov = append(cov, "runes")
	}
	if len(g.Skills) > 0 {
		cov = append(cov, "skills")
	}
	if len(g.Tips) > 0 {
		cov = append(cov, "tips")
	}
	if len(g.Augments) > 0 {
		cov = append(cov, "augments")
	}
	return cov
}

func guideSampleGames(g *Guide) int {
	if g == nil {
		return 0
	}
	best := 0
	for _, sec := range g.Builds {
		total := 0
		for _, opt := range sec.Options {
			if opt.Games > 0 {
				total += opt.Games
			}
		}
		if sec.Label == "核心装备" && total > 0 {
			return total
		}
		if total > best {
			best = total
		}
	}
	for _, aug := range g.Augments {
		if aug.Games > best {
			best = aug.Games
		}
	}
	return best
}

func newSourceLedger(g *Guide, provider, transport, license, actualRegion, actualMode, actualPosition string) *SourceLedger {
	if g == nil {
		return nil
	}
	pos := actualPosition
	if noLane(g.Query.Mode) {
		pos = ""
	}
	l := &SourceLedger{
		Provider:         provider,
		Transport:        transport,
		SourcePageURL:    g.SourceURL,
		QueryParams:      g.Query,
		PreferredRegions: PreferredRegions(g.Query.Mode),
		ActualRegion:     NormalizeRegion(actualRegion),
		ActualPatch:      patch(g.Version),
		ActualMode:       strings.TrimSpace(actualMode),
		ActualPosition:   pos,
		SampleGames:      guideSampleGames(g),
		Coverage:         guideCoverage(g),
		LicenseStatus:    license,
		FetchedAt:        g.FetchedAt,
	}
	evaluateLedger(l, g, g.Query, time.Now().UTC())
	return l
}

// evaluateLedger refreshes degradation flags on a guide's ledger against the
// active query and current clock, without mutating claimed region/provider.
func evaluateLedger(l *SourceLedger, g *Guide, expected Query, now time.Time) {
	if l == nil || g == nil {
		return
	}
	l.ActualRegion = NormalizeRegion(l.ActualRegion)
	l.ActualPatch = patch(g.Version)
	l.SampleGames = guideSampleGames(g)
	l.Coverage = guideCoverage(g)
	l.FetchedAt = g.FetchedAt
	if len(l.PreferredRegions) == 0 {
		l.PreferredRegions = PreferredRegions(expected.Mode)
	}
	reasons := make([]string, 0, 6)
	add := func(code string) {
		if !slices.Contains(reasons, code) {
			reasons = append(reasons, code)
		}
	}
	if strings.TrimSpace(g.SourceURL) == "" || l.Provider == "" || l.Provider == ProviderUnknown {
		add(DegradeSourceMissing)
	}
	switch l.LicenseStatus {
	case LicenseProhibited:
		add(DegradeLicenseProhibited)
	case "", LicenseUnverified:
		add(DegradeLicenseUnverified)
	}
	if expected.Mode != "" && ((l.ActualMode != "" && l.ActualMode != expected.Mode) || (g.Query.Mode != "" && g.Query.Mode != expected.Mode)) {
		add(DegradeModeMismatch)
	}
	if expected.Patch != "" {
		if l.ActualPatch == "" {
			add(DegradePatchMissing)
		} else if l.ActualPatch != expected.Patch {
			add(DegradePatchMismatch)
		}
	}
	if g.FetchedAt.IsZero() || now.Sub(g.FetchedAt) > guideCacheFreshness || g.FetchedAt.After(now.Add(time.Minute)) {
		add(DegradeStale)
	}
	if l.ActualRegion == RegionUnknown {
		add(DegradeRegionUnknown)
	} else if l.ActualRegion == RegionGlobal && !slices.Contains(l.PreferredRegions, RegionGlobal) {
		add(DegradeRegionFallbackGlobal)
	}
	if l.SampleGames <= 0 {
		add(DegradeSampleMissing)
	}
	if g.Notice != "" ||
		(g.BuildsStatus != nil && g.BuildsStatus.State != "ready") ||
		(g.AugmentsStatus != nil && g.AugmentsStatus.State != "ready") {
		add(DegradePartialResponse)
	}
	l.DegradeReasons = reasons
	l.Degraded = len(reasons) > 0
}

func ensureGuideLedger(g *Guide, expected Query, now time.Time) *SourceLedger {
	if g == nil {
		return nil
	}
	if g.Ledger == nil {
		provider, transport, license, region := ProviderUnknown, TransportUnknown, LicenseUnverified, RegionUnknown
		if strings.HasPrefix(g.SourceURL, "https://op.gg/") {
			if pageMode(g.Query.Mode) {
				provider, transport, license, region = ProviderOPGGPage, TransportPublicPage, LicensePublicPageReview, RegionGlobal
			} else {
				provider, transport, license, region = ProviderOPGGMCP, TransportMCPTool, LicensePublicMCP, RegionGlobal
			}
		}
		g.Ledger = newSourceLedger(g, provider, transport, license, region, g.Query.Mode, g.Query.Position)
	}
	evaluateLedger(g.Ledger, g, expected, now)
	return g.Ledger
}
