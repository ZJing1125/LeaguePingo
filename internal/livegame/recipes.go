package livegame

import (
	_ "embed"
	"encoding/json"
	"strconv"
	"strings"
)

// Items are public Riot metadata, independent of the older graphics catalog.
//
//go:embed items.json
var itemData []byte

type item struct {
	Name             string `json:"name"`
	Total            int    `json:"total"`
	Purchasable      bool   `json:"purchasable"`
	From             []int  `json:"from"`
	Into             []int  `json:"into"`
	Maps             []int  `json:"maps"`
	RequiredChampion string `json:"requiredChampion,omitempty"`
	RequiredAlly     string `json:"requiredAlly,omitempty"`
	SpecialRecipe    int    `json:"specialRecipe,omitempty"`
}

type itemCatalog struct {
	Version              string         `json:"version"`
	Source               string         `json:"source"`
	SourceSHA256         string         `json:"sourceSha256"`
	ChampionSource       string         `json:"championSource"`
	ChampionSourceSHA256 string         `json:"championSourceSha256"`
	Champions            map[int]string `json:"champions"`
	Items                map[int]item   `json:"items"`
}

var bundledItems = func() itemCatalog {
	var c itemCatalog
	if json.Unmarshal(itemData, &c) != nil {
		return itemCatalog{}
	}
	return c
}()

func patch(v string) string {
	p := strings.Split(v, ".")
	if len(p) < 2 {
		return ""
	}
	major, e1 := strconv.ParseUint(p[0], 10, 16)
	minor, e2 := strconv.ParseUint(p[1], 10, 16)
	if e1 != nil || e2 != nil || major == 0 {
		return ""
	}
	return strconv.FormatUint(major, 10) + "." + strconv.FormatUint(minor, 10)
}

func sameSeason(a, b string) bool {
	x, _, _ := strings.Cut(patch(a), ".")
	y, _, _ := strings.Cut(patch(b), ".")
	return x != "" && x == y
}

// A mask reserves physical inventory slots, so one component cannot discount
// two branches. Keeping all feasible masks avoids greedy recipe mispricing.
func (c itemCatalog) quote(id int, owned []int) (int, uint, bool) {
	if len(owned) > 7 {
		return 0, 0, false
	}
	if c.hasAlternateRecipe(id, owned) {
		return 0, 0, false
	}
	budget := 64
	options, ok := c.recipeOptions(id, owned, map[int]bool{}, &budget)
	if !ok {
		return 0, 0, false
	}
	best := c.Items[id].Total
	var used uint
	for mask, cost := range options {
		// Prefer earlier slots on ties so duplicate components match across routes.
		if cost < best || cost == best && mask < used {
			best, used = cost, mask
		}
	}
	return best, used, true
}

// Some nonstandard components (e.g. Magical Footwear) only list their upgrade
// targets in `into`, absent from the ordinary `from` tree. Until that alternate
// recipe is verified, omit the quote rather than silently charging full price.
func (c itemCatalog) hasAlternateRecipe(target int, owned []int) bool {
	for _, held := range owned {
		if c.includes(target, held, 0) {
			continue
		}
		for _, upgrade := range c.Items[held].Into {
			if c.includes(target, upgrade, 0) {
				return true
			}
		}
	}
	return false
}

func (c itemCatalog) recipeOptions(id int, owned []int, path map[int]bool, budget *int) (map[uint]int, bool) {
	i, ok := c.Items[id]
	if !ok || path[id] || *budget <= 0 || i.Total < 0 || i.Total > 100000 || i.SpecialRecipe != 0 {
		return nil, false
	}
	*budget--
	path[id] = true
	defer delete(path, id)
	options := map[uint]int{0: i.Total}
	for slot, held := range owned {
		if held == id {
			options[1<<slot] = 0
		}
	}
	children := map[uint]int{0: 0}
	total := 0
	for _, component := range i.From {
		next, valid := c.recipeOptions(component, owned, path, budget)
		if !valid {
			return nil, false
		}
		total += c.Items[component].Total
		children = combineRecipes(children, next)
	}
	if total > i.Total {
		return nil, false
	}
	for mask, cost := range children {
		candidate := i.Total - total + cost
		if prior, exists := options[mask]; !exists || candidate < prior {
			options[mask] = candidate
		}
	}
	return options, true
}

func combineRecipes(left, right map[uint]int) map[uint]int {
	out := map[uint]int{}
	for a, x := range left {
		for b, y := range right {
			if a&b != 0 {
				continue
			}
			mask, cost := a|b, x+y
			if prior, exists := out[mask]; !exists || cost < prior {
				out[mask] = cost
			}
		}
	}
	return out
}

// Covers upgrades such as an owned transformed item replacing the guide item.
func (c itemCatalog) includes(held, target int, depth int) bool {
	if held == target {
		return true
	}
	if depth > 12 {
		return false
	}
	if base := c.Items[held].SpecialRecipe; base > 0 && c.includes(base, target, depth+1) {
		return true
	}
	for _, component := range c.Items[held].From {
		if c.includes(component, target, depth+1) {
			return true
		}
	}
	return false
}

var trinketItemIDs = map[int]bool{3340: true, 3363: true, 3364: true, 3330: true, 3513: true}

func (c itemCatalog) regularSlotCount(inv *inventory) int {
	if inv == nil {
		return 0
	}
	if inv.slotsKnown {
		return inv.regularSlots
	}
	count := 0
	for _, id := range inv.items {
		if !trinketItemIDs[id] {
			count++
		}
	}
	return count
}

func (c itemCatalog) isBoots(id int) bool {
	return id == 1001 || c.includes(id, 1001, 0)
}

var (
	// Standard Summoner's Rift unique-group exclusivity sets.
	exclusiveLineRoots = []int{1001, 3070, 3077, 3140}
	exclusiveSets      = [][]int{
		{3036, 3033, 6694, 3071, 3302}, // Armor Pen / Last Whisper
		{3135, 3137, 8010, 3302},       // Magic Pen / Blight
		{3053, 3156, 6673, 3003, 3040}, // Lifeline
	}
)

func (c itemCatalog) sharesExclusivityGroup(a, b int) bool {
	if a == b {
		return false
	}
	for _, root := range exclusiveLineRoots {
		if a != root && b != root && c.includes(a, root, 0) && c.includes(b, root, 0) {
			return true
		}
	}
	for _, group := range exclusiveSets {
		hasA, hasB := false, false
		for _, member := range group {
			hasA = hasA || c.includes(a, member, 0)
			hasB = hasB || c.includes(b, member, 0)
		}
		if hasA && hasB {
			return true
		}
	}
	return false
}

func (c itemCatalog) mutuallyExclusive(id int, owned []int) bool {
	for _, held := range owned {
		if c.sharesExclusivityGroup(id, held) {
			return true
		}
	}
	return false
}

// Name the largest part actually credited by both quotes.
func (c itemCatalog) sharedComponent(slots uint, owned []int) string {
	var best item
	for slot, id := range owned {
		if slots&(1<<slot) != 0 && c.Items[id].Total > best.Total {
			best = c.Items[id]
		}
	}
	return best.Name
}

type defensiveProfile struct {
	Armor bool
	MR    bool
	HP    bool
}

func (d defensiveProfile) any() bool { return d.Armor || d.MR || d.HP }

// Derived strictly from the current patch's recipe tree (armor, MR, HP
// components), never from hardcoded champion conclusions.
var (
	armorComponents = []int{1029, 1031, 2420, 3076, 3082}
	mrComponents    = []int{1033, 1057, 3155, 3211, 4632}
	hpComponents    = []int{1028, 1011}
	physComponents  = []int{1036, 1037, 1038, 2020, 3035, 3077, 3133, 3134, 6670}
	magicComponents = []int{1026, 1052, 1058, 1082, 3108, 3145, 3802, 3916, 4630}
)

func (c itemCatalog) includesAny(id int, comps []int) bool {
	for _, comp := range comps {
		if id != comp && c.includes(id, comp, 0) {
			return true
		}
	}
	return false
}

func (c itemCatalog) defensiveProfile(id int) defensiveProfile {
	return defensiveProfile{
		Armor: c.includesAny(id, armorComponents),
		MR:    c.includesAny(id, mrComponents),
		HP:    c.includesAny(id, hpComponents),
	}
}

func (c itemCatalog) isDefensiveItem(id int) bool {
	return c.defensiveProfile(id).any()
}

const minThreatOffensiveGold = 800

// inferDamageProfile classifies an opponent's observed offensive gear from
// current-patch recipe components without hardcoding champion identities.
// Require at least one mid-tier offensive item (800g) so lagged starter-only
// gear never drives a premature resistance pivot.
func (c itemCatalog) inferDamageProfile(gear [7]int32, gearKnown bool) string {
	if !gearKnown {
		return "unknown"
	}
	physWeight, magicWeight := 0, 0
	for slot := 0; slot < 6; slot++ {
		id := int(gear[slot])
		if id <= 0 || trinketItemIDs[id] || c.isBoots(id) {
			continue
		}
		item, ok := c.Items[id]
		if !ok || item.Total <= 0 {
			continue
		}
		isPhys := c.includesAny(id, physComponents) || containsInt(physComponents, id)
		isMagic := c.includesAny(id, magicComponents) || containsInt(magicComponents, id)
		if isPhys {
			physWeight += item.Total
		}
		if isMagic {
			magicWeight += item.Total
		}
	}
	if max(physWeight, magicWeight) < minThreatOffensiveGold {
		return "unknown"
	}
	if physWeight >= 2*magicWeight {
		return "physical"
	}
	if magicWeight >= 2*physWeight {
		return "magic"
	}
	return "mixed"
}

func containsInt(list []int, target int) bool {
	for _, v := range list {
		if v == target {
			return true
		}
	}
	return false
}
