package livegame

import (
	"slices"
	"strings"
	"time"
)

// BuildAdvice is an explainable baseline quote, not a shop command or a claim
// that the player can buy here/now. Unknown gold omits affordability entirely.
type BuildAdvice struct {
	Status         string      `json:"status"`
	CatalogVersion string      `json:"catalogVersion,omitempty"`
	GuideVersion   string      `json:"guideVersion,omitempty"`
	Reference      bool        `json:"reference"`
	Suggestions    []BuildItem `json:"suggestions"`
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

type baseline struct {
	champion  string
	patch     string
	version   string
	ids       []int
	reference bool
	expires   time.Time
}

func (c itemCatalog) advise(raw Raw, s Snapshot, gamePatch string, b baseline) BuildAdvice {
	a := BuildAdvice{Status: "unsupported", Suggestions: []BuildItem{}}
	// Entertainment mode item variants/prices need their own verified model.
	if s.Mode != "rift" {
		return a
	}
	a.CatalogVersion, a.GuideVersion, a.Reference = c.Version, b.version, b.reference
	if gamePatch == "" || gamePatch != patch(c.Version) {
		a.Status = "version-mismatch"
		return a
	}
	if b.patch != gamePatch || len(b.ids) == 0 || !time.Now().Before(b.expires) {
		a.Status = "baseline-unavailable"
		return a
	}
	if raw.inventory == nil || !strings.EqualFold(raw.inventory.champion, b.champion) {
		a.Status = "inventory-unavailable"
		return a
	}
	a.Status = "complete"
	for _, id := range b.ids {
		i, valid := c.Items[id]
		if !valid || !i.Purchasable || i.Total <= 0 || !slices.Contains(i.Maps, 11) || i.RequiredAlly != "" || i.RequiredChampion != "" && !strings.EqualFold(i.RequiredChampion, b.champion) {
			a.Status = "item-unavailable"
			return a
		}
		owned := false
		for _, held := range raw.inventory.items {
			owned = owned || c.includes(held, id, 0)
		}
		if owned {
			continue
		}
		remaining, valid := c.quote(id, raw.inventory.items)
		if !valid {
			a.Status = "recipe-unavailable"
			return a
		}
		entry := BuildItem{ID: id, Name: i.Name, Reason: "guide-next-core", TotalGold: i.Total, OwnedCredit: i.Total - remaining, Remaining: remaining}
		if s.Gold != nil {
			affordable := *s.Gold >= remaining
			entry.Affordable = &affordable
		}
		a.Status = "ready"
		a.Suggestions = append(a.Suggestions, entry)
		return a // One core baseline; threat-based second suggestion is separate.
	}
	return a
}
