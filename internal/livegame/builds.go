package livegame

import (
	"slices"
	"strings"
	"time"
)

// BuildAdvice is an explainable baseline quote, not a shop command or a claim
// that the player can buy here/now. Unknown gold omits affordability entirely.
type BuildAdvice struct {
	Status         string             `json:"status"`
	CatalogVersion string             `json:"catalogVersion,omitempty"`
	GuideVersion   string             `json:"guideVersion,omitempty"`
	Reference      bool               `json:"reference"`
	Suggestions    []BuildItem        `json:"suggestions"`
	Alternatives   []BuildAlternative `json:"alternatives,omitempty"`
}

type BuildItem struct {
	ID          int    `json:"itemId"`
	Name        string `json:"name"`
	Reason      string `json:"reason"`
	TotalGold   int    `json:"totalGold"`
	OwnedCredit int    `json:"ownedCredit"`
	Remaining   int    `json:"remainingGold"`
	Affordable  *bool  `json:"affordable,omitempty"`
}

type BuildAlternative struct {
	ID                  int    `json:"itemId"`
	Name                string `json:"name"`
	Games               int    `json:"games"`
	TotalGold           int    `json:"totalGold"`
	OwnedCredit         int    `json:"ownedCredit"`
	Remaining           int    `json:"remainingGold"`
	DeltaGold           int    `json:"deltaGold"`
	Affordable          *bool  `json:"affordable,omitempty"`
	ReusesHeldComponent bool   `json:"reusesHeldComponent"`
	Defensive           bool   `json:"defensive"`
	Armor               bool   `json:"armor,omitempty"`
	MR                  bool   `json:"mr,omitempty"`
	HP                  bool   `json:"hp,omitempty"`
}

type buildRoute struct {
	ids   []int
	games int
}

type baseline struct {
	champion  string
	patch     string
	version   string
	ids       []int
	routes    []buildRoute
	reference bool
	expires   time.Time
}

func (c itemCatalog) evaluateRouteNext(route []int, inv *inventory, champion string, gold *int) (BuildItem, string) {
	held := inv.items
	fullBag := c.regularSlotCount(inv) >= 6
	status := "complete"
	for _, id := range route {
		i, valid := c.Items[id]
		if !valid {
			status = "item-unavailable"
			continue
		}
		if !i.Purchasable || i.Total <= 0 || !slices.Contains(i.Maps, 11) || i.RequiredAlly != "" || (i.RequiredChampion != "" && !strings.EqualFold(i.RequiredChampion, champion)) {
			return BuildItem{}, "item-unavailable"
		}
		owned := false
		for _, h := range held {
			owned = owned || c.includes(h, id, 0)
		}
		if owned || c.mutuallyExclusive(id, held) {
			continue
		}
		remaining, valid := c.quote(id, held)
		if !valid {
			return BuildItem{}, "recipe-unavailable"
		}
		ownedCredit := i.Total - remaining
		if fullBag && ownedCredit <= 0 {
			return BuildItem{}, "bag-full"
		}
		entry := BuildItem{ID: id, Name: i.Name, Reason: "guide-next-core", TotalGold: i.Total, OwnedCredit: ownedCredit, Remaining: remaining}
		if gold != nil {
			affordable := *gold >= remaining
			entry.Affordable = &affordable
		}
		return entry, "ready"
	}
	return BuildItem{}, status
}

func (c itemCatalog) advise(raw Raw, s Snapshot, gamePatch string, b baseline) BuildAdvice {
	a := BuildAdvice{Status: "unsupported", Suggestions: []BuildItem{}}
	// Entertainment mode item variants/prices need their own verified model.
	if s.Mode != "rift" {
		return a
	}
	a.CatalogVersion, a.GuideVersion, a.Reference = c.Version, b.version, b.reference
	if !sameSeason(gamePatch, c.Version) {
		a.Status = "version-mismatch"
		return a
	}
	a.Reference = a.Reference || gamePatch != patch(c.Version)
	routes := b.routes
	if len(routes) == 0 && len(b.ids) > 0 {
		routes = []buildRoute{{ids: b.ids}}
	}
	if b.patch != gamePatch || len(routes) == 0 || !time.Now().Before(b.expires) {
		a.Status = "baseline-unavailable"
		return a
	}
	if raw.inventory == nil || !strings.EqualFold(raw.inventory.champion, b.champion) {
		a.Status = "inventory-unavailable"
		return a
	}
	primary, status := c.evaluateRouteNext(routes[0].ids, raw.inventory, b.champion, s.Gold)
	a.Status = status
	if status != "ready" {
		return a
	}
	a.Suggestions = append(a.Suggestions, primary)
	seenAlt := map[int]bool{primary.ID: true}
	for _, altRoute := range routes[1:] {
		alt, altStatus := c.evaluateRouteNext(altRoute.ids, raw.inventory, b.champion, s.Gold)
		if altStatus != "ready" || seenAlt[alt.ID] {
			continue
		}
		seenAlt[alt.ID] = true
		def := c.defensiveProfile(alt.ID)
		a.Alternatives = append(a.Alternatives, BuildAlternative{
			ID:                  alt.ID,
			Name:                alt.Name,
			Games:               altRoute.games,
			TotalGold:           alt.TotalGold,
			OwnedCredit:         alt.OwnedCredit,
			Remaining:           alt.Remaining,
			DeltaGold:           alt.Remaining - primary.Remaining,
			Affordable:          alt.Affordable,
			ReusesHeldComponent: alt.OwnedCredit > 0 && c.sharesHeldComponent(primary.ID, alt.ID, raw.inventory.items),
			Defensive:           def.any(),
			Armor:               def.Armor,
			MR:                  def.MR,
			HP:                  def.HP,
		})
	}
	return a
}
