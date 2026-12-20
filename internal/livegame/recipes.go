package livegame

// A mask reserves physical inventory slots, so one component cannot discount
// two branches. Keeping all feasible masks avoids greedy recipe mispricing.
func (c itemCatalog) quote(id int, owned []int) (int, bool) {
	if len(owned) > 7 {
		return 0, false
	}
	for _, id := range owned {
		if _, ok := c.Items[id]; !ok {
			return 0, false
		}
	}
	if c.hasAlternateRecipe(id, owned) {
		return 0, false
	}
	budget := 64
	options, ok := c.recipeOptions(id, owned, map[int]bool{}, &budget)
	if !ok {
		return 0, false
	}
	best := c.Items[id].Total
	for _, cost := range options {
		best = min(best, cost)
	}
	return best, true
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

func (c itemCatalog) regularItemCount(owned []int) int {
	count := 0
	for _, id := range owned {
		if item, ok := c.Items[id]; ok && item.Total > 0 {
			count++
		}
	}
	return count
}

func (c itemCatalog) isBoots(id int) bool {
	return id == 1001 || c.includes(id, 1001, 0)
}

func (c itemCatalog) hasCompletedBoots(owned []int) bool {
	for _, held := range owned {
		if held != 1001 && c.isBoots(held) {
			return true
		}
	}
	return false
}

func (c itemCatalog) sharesHeldComponent(a, b int, owned []int) bool {
	for _, held := range owned {
		if held == a || held == b {
			continue
		}
		if c.includes(a, held, 0) && c.includes(b, held, 0) {
			return true
		}
	}
	return false
}

// Derived strictly from the current patch's recipe tree (armor, MR, HP, or
// stasis/spellshield components), never from hardcoded champion conclusions.
var defensiveComponents = []int{1028, 1011, 1029, 1031, 1033, 1057, 3076, 3082, 3155, 3191, 3211, 4632}

func (c itemCatalog) isDefensiveItem(id int) bool {
	for _, comp := range defensiveComponents {
		if id != comp && c.includes(id, comp, 0) {
			return true
		}
	}
	return false
}
