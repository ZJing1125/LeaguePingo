package livegame

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"leaguepingo/frontend/src/assets/game"
	"leaguepingo/internal/core"
	"leaguepingo/internal/guides"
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
	Pivot          BuildPivot         `json:"pivot,omitzero"`
}

type BuildPivot struct {
	ID        int    `json:"itemId"`
	Name      string `json:"name"`
	Remaining int    `json:"remainingGold"`
	Context   string `json:"context"`
}

type BuildItem struct {
	usedSlots   uint
	ID          int    `json:"itemId"`
	Name        string `json:"name"`
	Reason      string `json:"reason"`
	TotalGold   int    `json:"totalGold"`
	OwnedCredit int    `json:"ownedCredit"`
	Remaining   int    `json:"remainingGold"`
	Affordable  *bool  `json:"affordable,omitempty"`
}

type BuildAlternative struct {
	component           string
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
	mayhem    bool
	champion  string
	patch     string
	version   string
	ids       []int
	routes    []buildRoute
	reference bool
	expires   time.Time
}

func (c itemCatalog) evaluateRouteNext(route []int, inv *inventory, champion string, gold *int) (BuildItem, string) {
	return c.routeOnMap(route, inv, champion, gold, 11)
}
func (c itemCatalog) routeOnMap(route []int, inv *inventory, champion string, gold *int, mapID int) (BuildItem, string) {
	held := inv.items
	fullBag := c.regularSlotCount(inv) >= 6
	status := "complete"
	for _, id := range route {
		i, valid := c.Items[id]
		if !valid {
			status = "item-unavailable"
			continue
		}
		// Public routes can name the evolved tear item instead of its shop form.
		if mapID == 12 && !i.Purchasable && i.SpecialRecipe > 0 && slices.Contains(i.Maps, mapID) {
			id = i.SpecialRecipe
			i = c.Items[id]
		}
		if !i.Purchasable || i.Total <= 0 || !slices.Contains(i.Maps, mapID) || i.RequiredAlly != "" || (i.RequiredChampion != "" && !strings.EqualFold(i.RequiredChampion, champion)) {
			return BuildItem{}, "item-unavailable"
		}
		owned := false
		for _, h := range held {
			owned = owned || c.includes(h, id, 0)
		}
		if owned || c.mutuallyExclusive(id, held) {
			continue
		}
		remaining, slots, valid := c.quote(id, held)
		if !valid {
			return BuildItem{}, "recipe-unavailable"
		}
		ownedCredit := i.Total - remaining
		if fullBag && ownedCredit <= 0 {
			return BuildItem{}, "bag-full"
		}
		entry := BuildItem{usedSlots: slots, ID: id, Name: i.Name, Reason: "guide-next-core", TotalGold: i.Total, OwnedCredit: ownedCredit, Remaining: remaining}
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
	mapID := 11
	if b.mayhem {
		mapID = 12
	}
	if (b.mayhem && s.Mode != "hextech_aram") || (!b.mayhem && s.Mode != "rift") {
		return a
	}
	a.CatalogVersion, a.GuideVersion, a.Reference = c.Version, b.version, b.reference
	if !sameSeason(gamePatch, c.Version) {
		a.Status = "version-mismatch"
		return a
	}
	a.Reference = b.mayhem || a.Reference || gamePatch != patch(c.Version) || gamePatch != patch(b.version)
	routes := b.routes
	if len(routes) == 0 && len(b.ids) > 0 {
		routes = []buildRoute{{ids: b.ids}}
	}
	if !sameSeason(b.patch, gamePatch) || len(routes) == 0 || !time.Now().Before(b.expires) {
		a.Status = "baseline-unavailable"
		return a
	}
	if raw.inventory == nil || !strings.EqualFold(raw.inventory.champion, b.champion) {
		a.Status = "inventory-unavailable"
		return a
	}
	primary, status := c.routeOnMap(routes[0].ids, raw.inventory, b.champion, s.Gold, mapID)
	if b.mayhem && (status == "item-unavailable" || status == "recipe-unavailable") {
		for _, route := range routes[1:] {
			next, result := c.routeOnMap(route.ids, raw.inventory, b.champion, s.Gold, mapID)
			if result == "ready" {
				primary, status = next, result
				break
			}
		}
	}
	a.Status = status
	if status != "ready" {
		return a
	}
	a.Suggestions = append(a.Suggestions, primary)
	if b.mayhem {
		return a
	}
	seenAlt := map[int]bool{primary.ID: true}
	for _, altRoute := range routes[1:] {
		alt, altStatus := c.evaluateRouteNext(altRoute.ids, raw.inventory, b.champion, s.Gold)
		if altStatus != "ready" || seenAlt[alt.ID] {
			continue
		}
		seenAlt[alt.ID] = true
		def := c.defensiveProfile(alt.ID)
		shared := primary.usedSlots & alt.usedSlots
		a.Alternatives = append(a.Alternatives, BuildAlternative{
			ID:                  alt.ID,
			Name:                alt.Name,
			Games:               altRoute.games,
			TotalGold:           alt.TotalGold,
			OwnedCredit:         alt.OwnedCredit,
			Remaining:           alt.Remaining,
			DeltaGold:           alt.Remaining - primary.Remaining,
			Affordable:          alt.Affordable,
			ReusesHeldComponent: shared != 0,
			component:           c.sharedComponent(shared, raw.inventory.items),
			Defensive:           def.any(),
			Armor:               def.Armor,
			MR:                  def.MR,
			HP:                  def.HP,
		})
	}
	return a
}

func owner(s core.Snapshot) string {
	return fmt.Sprintf("%d:%s:%d", s.ConnectionID, s.SelfKey, s.GameID)
}

func selfChampion(s core.Snapshot) string {
	if s.SelfKey == "" {
		return ""
	}
	for _, p := range s.Participants {
		if p.Key == s.SelfKey && p.ChampionState != "intent" {
			return bundledItems.Champions[p.ChampionID]
		}
	}
	return ""
}

const minAlternativeRouteGames = 30

func sameRoutes(a, b []buildRoute) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].games != b[i].games || !slices.Equal(a[i].ids, b[i].ids) {
			return false
		}
	}
	return true
}

func routeSeen(routes []buildRoute, ids []int) bool {
	for _, r := range routes {
		if slices.Equal(r.ids, ids) {
			return true
		}
	}
	return false
}

// SetGuide consumes the existing guide publication; it never fetches, selects a
// guide, or accepts a renderer-provided URL. Old scopes/revisions are ignored.
func (r *Runner) SetGuide(state guides.State) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed || r.cancel == nil || state.Scope != r.owner || state.Revision < r.guideRevision {
		return
	}
	r.guideRevision = state.Revision
	top := r.publicAugments(state)
	picksChanged := top.picked != r.augments.picked
	if top != r.augments {
		r.augments = top
		r.quick.Mayhem = ""
		r.latest.Mayhem = ""
		r.latest.MayhemStyle = ""
		r.last = ""
	}
	next := baselineFrom(state, r.queue, r.gamePatch, r.champion)
	changed := picksChanged || next.version != r.baseline.version || next.reference != r.baseline.reference ||
		!next.expires.Equal(r.baseline.expires) || !sameRoutes(next.routes, r.baseline.routes)
	r.baseline = next
	if !changed {
		return
	}
	// Future presses and the live view use the new guide. An existing
	// press keeps its original quote until release or expiry.
	r.quick.Build = QuickBuild{}
	if r.latest.Builds.Status == "ready" {
		r.projectDecision(r.latest)
		if r.latest.Focus != nil {
			f := *r.latest.Focus
			f.Decision = r.quick.Decision
			r.latest.Focus = &f
		}
		r.latest.Builds = BuildAdvice{Status: "baseline-unavailable", Suggestions: []BuildItem{}}
		r.seq++
		r.latest.Seq = r.seq
		r.last = ""
		r.emit("live.snapshot", r.latest)
	}
	r.frameRevision++
}

func baselineFrom(s guides.State, queue int, gamePatch, champion string) baseline {
	g := s.Base
	spec, supported := core.ScoutModeFor(queue)
	if !supported || s.Status == "disabled" || s.Stale || g == nil || champion == "" || !strings.EqualFold(bundledItems.Champions[s.Query.Champion], champion) {
		return baseline{}
	}
	if g.Ledger != nil && g.Ledger.BlocksLiveBaseline() {
		return baseline{}
	}
	if s.Query.Mode != spec.Guide || !sameSeason(s.Query.Patch, gamePatch) || !sameSeason(g.Query.Patch, gamePatch) || !sameSeason(g.Version, gamePatch) {
		return baseline{}
	}
	if g.Query.Champion != s.Query.Champion || g.Query.Mode != s.Query.Mode || g.Query.Position != s.Query.Position || g.Query.Opponent != 0 {
		return baseline{}
	}
	if time.Since(g.FetchedAt) < 0 || time.Since(g.FetchedAt) >= 6*time.Hour {
		return baseline{}
	}
	if g.BuildsStatus != nil && (g.BuildsStatus.State != "ready" || !sameSeason(g.BuildsStatus.Version, gamePatch)) {
		return baseline{}
	}
	for _, section := range g.Builds {
		if section.Label != "核心装备" || len(section.Options) == 0 {
			continue
		}
		primary := section.Options[0]
		if len(primary.IDs) == 0 || len(primary.IDs) > 6 {
			return baseline{}
		}
		routes := []buildRoute{{ids: append([]int{}, primary.IDs...), games: primary.Games}}
		// Mayhem's public core list is ordered but reports no sample counts.
		// Preserve its alternatives as reference only. Ranked still requires samples.
		if queue == 2400 || primary.Games >= minAlternativeRouteGames {
			for _, opt := range section.Options[1:] {
				if len(opt.IDs) == 0 || len(opt.IDs) > 6 || queue != 2400 && (opt.Games < minAlternativeRouteGames || opt.Games*10 < primary.Games) {
					continue
				}
				if routeSeen(routes, opt.IDs) {
					continue
				}
				routes = append(routes, buildRoute{ids: append([]int{}, opt.IDs...), games: opt.Games})
			}
		}
		return baseline{
			mayhem: queue == 2400, champion: champion,
			patch:     gamePatch,
			version:   g.Version,
			ids:       routes[0].ids,
			routes:    routes,
			reference: s.Reference || s.VersionMismatch || g.BuildsStatus != nil && patch(g.BuildsStatus.Version) != gamePatch,
			expires:   g.FetchedAt.Add(6 * time.Hour),
		}
	}
	return baseline{}
}

// QuickBuild holds the entire baseline quote by value. Missing gold never
// means zero gold. A quote does not establish a threat or a reason to pivot.
type QuickBuild struct {
	ItemID, Remaining, OwnedCredit int
	Name                           string
	Reference                      bool
	GoldKnown                      bool
	Gold, Gap                      int
	ExpiresAt                      time.Time
	AltItemID                      int
	AltName                        string
	AltRemaining                   int
	AltOwnedCredit                 int
	AltComponent, AltDefense       string
	AltDeltaGold                   int
	AltThreatChampion              int
	AltDamageType                  string
	AltRole                        string
	AltPhase                       string
	AltReason                      string
	AltLostCredit                  int
}

func parseRepeatThreat(feedback string) int {
	if !strings.HasPrefix(feedback, "repeat:") {
		return 0
	}
	id, err := strconv.Atoi(strings.TrimPrefix(feedback, "repeat:"))
	if err != nil || id <= 0 {
		return 0
	}
	return id
}

// ConfirmedCoreIDs extracts only live-verified core champion IDs from a push:
// focus row, explicitly skipping unverified opening expected ("e") tokens.
func ConfirmedCoreIDs(focus string) []int {
	if !strings.HasPrefix(focus, "push:") {
		return nil
	}
	var out []int
	for _, token := range strings.Split(strings.TrimPrefix(focus, "push:"), ",") {
		if strings.Contains(token, "e") {
			continue
		}
		id, err := strconv.Atoi(strings.TrimRight(token, "sb"))
		if err == nil && id > 0 {
			out = append(out, id)
		}
	}
	return out
}

func combinedThreatDamageProfile(r *roster, champs []int) string {
	var hasPhys, hasMagic bool
	for _, c := range champs {
		switch threatDamageProfile(r, c) {
		case "unknown":
			return "unknown"
		case "physical":
			hasPhys = true
		case "magic":
			hasMagic = true
		case "mixed":
			return "mixed"
		}
	}
	switch {
	case hasPhys && hasMagic:
		return "mixed"
	case hasPhys:
		return "physical"
	case hasMagic:
		return "magic"
	default:
		return "unknown"
	}
}

func threatDamageProfile(r *roster, threatChamp int) string {
	if r == nil || threatChamp <= 0 {
		return "unknown"
	}
	var selfTeam optionalTeam
	for _, s := range r {
		if s.self {
			selfTeam = s.team
			break
		}
	}
	for _, s := range r {
		if s.team != selfTeam && s.champion == threatChamp {
			if profile := bundledItems.inferDamageProfile(s.gear, s.gearKnown); profile != "unknown" {
				return profile
			}
			return championDamage(s.champion)
		}
	}
	return "unknown"
}

// A starting tendency only. The opponent's observed build takes priority.
func championDamage(id int) string {
	if d := game.Champion(id).Damage; d != "" {
		return d
	}
	return "unknown"
}

func altMatchScore(alt BuildAlternative, damageType string) (int, bool) {
	if alt.ID <= 0 || alt.Name == "" || !alt.Defensive || !alt.ReusesHeldComponent ||
		alt.OwnedCredit <= 0 || alt.Remaining < 0 || alt.TotalGold-alt.OwnedCredit != alt.Remaining {
		return 0, false
	}
	switch damageType {
	case "physical":
		if alt.Armor {
			return 100, true
		}
		if alt.HP && !alt.MR {
			return 30, true
		}
		return 0, false
	case "magic":
		if alt.MR {
			return 100, true
		}
		if alt.HP && !alt.Armor {
			return 30, true
		}
		return 0, false
	case "mixed":
		if alt.Armor && alt.MR {
			return 120, true
		}
		if alt.HP {
			return 70, true
		}
		return 50, true
	default:
		// Missing or unclassified gear cannot justify a situational pivot.
		return 0, false
	}
}

// At equal mitigation, a late carry or support can prefer a completed
// alternative now. Never trade away the verified damage match for price.
func selectSituationalAlt(alts []BuildAlternative, damageType string, nowMatters bool, gold int) (BuildAlternative, bool) {
	var best BuildAlternative
	bestScore := -1
	for _, alt := range alts {
		score, ok := altMatchScore(alt, damageType)
		if !ok {
			continue
		}
		if nowMatters && gold >= 0 && alt.Remaining <= gold {
			score++
		}
		better := bestScore < 0 || score > bestScore ||
			(score == bestScore && (alt.OwnedCredit > best.OwnedCredit ||
				(alt.OwnedCredit == best.OwnedCredit && (alt.DeltaGold < best.DeltaGold ||
					(alt.DeltaGold == best.DeltaGold && alt.Games > best.Games)))))
		if better {
			best, bestScore = alt, score
		}
	}
	return best, bestScore >= 0
}

// Called under the runner lock with the guide used by advise. Do not reuse
// a published quote after a guide change, even for the same item.
// Only compare the next available finished item in another published core
// route. The shared equipment pool scores options; it never invents a route.
func (r *Runner) compareMayhem(q *QuickBuild, inv *inventory, gold *int) {
	if inv == nil || !strings.EqualFold(inv.champion, r.champion) || len(r.baseline.routes) < 2 {
		return
	}
	best, _ := r.augments.affinity(q.ItemID)
	for _, route := range r.baseline.routes[1:] {
		alt, status := bundledItems.routeOnMap(route.ids, inv, r.champion, gold, 12)
		if status != "ready" || alt.ID == q.ItemID {
			continue
		}
		item := bundledItems.Items[alt.ID]
		if len(item.From) == 0 || len(item.Into) != 0 || item.SpecialRecipe != 0 {
			continue
		}
		score, label := r.augments.affinity(alt.ID)
		if score <= best {
			continue
		}
		best = score
		q.AltItemID, q.AltName, q.AltReason = alt.ID, alt.Name, "mayhem"
		q.AltRemaining, q.AltOwnedCredit, q.AltDeltaGold = alt.Remaining, alt.OwnedCredit, alt.Remaining-q.Remaining
		q.AltDefense = "契合" + label
		if alt.OwnedCredit > 0 {
			q.AltDefense += " · 沿用散件"
		}
		if r.augments.expires.Before(q.ExpiresAt) {
			q.ExpiresAt = r.augments.expires
		}
	}
}

var affinityLabels = map[string]string{
	"hit": "特效流", "attack": "攻速流", "crit": "暴击流", "spellCrit": "技能暴击", "haste": "急速流", "heal": "治疗增幅", "tank": "坦度", "speed": "移速流", "physical": "物理输出", "magic": "法术输出", "dot": "灼烧流", "spellblade": "咒刃", "guard": "防护", "armor": "护甲", "mr": "魔抗", "mana": "法力成长", "ultimate": "大招流",
}

func (g mayhemGuide) affinity(item int) (int, string) {
	score, label := 0, ""
	for _, id := range g.picked {
		if id == 0 || g.risky(id) {
			continue
		}
		for _, tag := range game.Mechanisms(id) {
			if slices.Contains(game.MayhemEquipment(tag), item) && affinityLabels[tag] != "" {
				score++
				label = affinityLabels[tag]
				break
			}
		}
	}
	return score, label
}

func (r *Runner) prepareBuild(raw Raw, s Snapshot, now time.Time) QuickBuild {
	a := s.Builds
	if (s.Mode != "rift" && !(r.queue == 2400 && s.Mode == "hextech_aram")) || s.Status != "active" || a.Status != "ready" || len(a.Suggestions) != 1 ||
		!now.Before(r.baseline.expires) || a.GuideVersion != r.baseline.version ||
		!sameSeason(r.gamePatch, a.CatalogVersion) || !sameSeason(a.GuideVersion, r.gamePatch) {
		return QuickBuild{}
	}
	item := a.Suggestions[0]
	if item.ID <= 0 || item.Name == "" || item.Reason != "guide-next-core" ||
		item.TotalGold <= 0 || item.Remaining < 0 || item.OwnedCredit < 0 || item.TotalGold-item.OwnedCredit != item.Remaining {
		return QuickBuild{}
	}
	q := QuickBuild{ItemID: item.ID, Name: item.Name, Reference: a.Reference,
		Remaining: item.Remaining, OwnedCredit: item.OwnedCredit, ExpiresAt: r.baseline.expires}
	if s.Gold != nil {
		q.GoldKnown, q.Gold = true, *s.Gold
		q.Gap = max(0, q.Remaining-q.Gold)
	}
	if s.Mode == "hextech_aram" {
		if r.queue == 2400 && r.baseline.mayhem && now.Before(r.augments.expires) && r.augments.picked[0] > 0 {
			r.compareMayhem(&q, raw.inventory, s.Gold)
		}
		return q
	}
	if !bundledItems.isDefensiveItem(item.ID) {
		var threatChamp int
		var dmgType, reason string
		if repeatChamp := parseRepeatThreat(r.quick.Feedback); repeatChamp > 0 {
			threatChamp, reason = repeatChamp, "repeat"
			dmgType = threatDamageProfile(raw.roster, repeatChamp)
		} else if r.quick.Feedback == "deaths" {
			if cores := ConfirmedCoreIDs(r.quick.Focus[1]); len(cores) > 0 {
				threatChamp, reason = cores[0], "coreDeaths"
				dmgType = combinedThreatDamageProfile(raw.roster, cores)
			}
		}
		if reason == "" && (r.queue == 420 || r.queue == 440) {
			if cores, _ := r.recentCoreItems(); len(cores) != 0 {
				threatChamp, reason = cores[0], "coreSpike"
				dmgType = combinedThreatDamageProfile(raw.roster, cores)
			}
		}
		if reason == "" && (r.queue == 420 || r.queue == 440) {
			cores := ConfirmedCoreIDs(r.quick.Focus[1])
			if len(cores) == 1 || len(cores) == 2 {
				dmgType = combinedThreatDamageProfile(raw.roster, cores)
				if dmgType == "physical" || dmgType == "magic" {
					threatChamp = cores[0]
					reason = "soloCore"
					if len(cores) == 2 {
						reason = "dualCore"
					}
				}
			} else if r.quick.Decision.damage != "" && len(cores) == 0 && enemyConcentration(raw.roster) == r.quick.Decision.damage {
				reason, dmgType = "stacked", r.quick.Decision.damage
			}
		}
		if reason != "" {
			role := r.opening.verifiedRole()
			late := r.situation.Phase == "late" && (role == "mid" || role == "adc" || role == "support")
			alt, ok := selectSituationalAlt(a.Alternatives, dmgType, late && q.GoldKnown, q.Gold)
			if ok {
				q.setAlternative(alt, reason)
				q.AltThreatChampion = threatChamp
				q.AltDamageType = dmgType
				q.AltRole = role
				q.AltPhase = r.situation.Phase
			}
		}
		if q.AltItemID == 0 && (r.queue == 420 || r.queue == 440) && (r.situation.Phase == "mid" || r.situation.Phase == "late") {
			q.compareCompletion(a.Alternatives)
		}
	}
	return q
}

// Reserve the high bit for a baseline equipment fact. Only its numbers may
// refresh in place. Reference and non-reference quotes are distinct.
func (q QuickBuild) fact() uint64 {
	if q.ItemID <= 0 || q.ItemID > 1<<31-1 {
		return 0
	}
	key := uint64(1)<<63 | uint64(q.ItemID)
	if q.Reference {
		key |= uint64(1) << 62
	}
	return key
}

// Bind the batch to a single complete frame. Only an explicitly requested
// baseline quote can yield. Never infer coverage from an item ID alone.
func (p *PreparedFrame) slotBatch() slotBatch {
	return slotBatch{generation: p.generation, revision: p.frameRevision, mode: p.Live.Mode, expires: p.ExpiresAt}
}

// schedulePrepared returns both views together. A delayed caller cannot use a
// stale frame or its own assertion of coverage to authorize a swap.
func (r *Runner) schedulePrepared(current core.Snapshot, s *slotScheduler, b slotBatch, outgoing uint64) ([2]slotCandidate, QuickFacts, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	quick, expires, ok := r.quickLocked(current, now)
	if !ok || b.generation != r.generation || b.revision != r.frameRevision || b.mode != r.latest.Mode {
		return [2]slotCandidate{}, QuickFacts{}, false
	}
	b.window.quick = slotQuickEntry{}
	if expires.Before(b.expires) {
		b.expires = expires
	}
	q := quick.Build
	// Withdraw stale equipment facts even when pinned or frozen. Keep the
	// caller's input intact and avoid a copy when no correction is needed.
	copied := false
	for i, c := range b.candidates {
		if c.module != slotBuild || (c.fact == q.fact() && !c.expires.After(q.ExpiresAt)) {
			continue
		}
		if !copied {
			b.candidates = slices.Clone(b.candidates)
			copied = true
		}
		if c.fact != q.fact() {
			b.candidates[i] = slotCandidate{}
		} else {
			b.candidates[i].expires = q.ExpiresAt
		}
	}
	// While down, the latest backend quote alone cannot prove visibility.
	// A frozen quote may differ from the current balance.
	covered := true
	if r.hold.down {
		r.hold.withdraw(now, quick)
		held := r.hold.frame.Facts.Build
		covered = held == q
		quick = r.hold.frame.Facts
	}
	if covered && b.mode == "rift" && outgoing != 0 && outgoing == q.fact() && now.Before(q.ExpiresAt) {
		b.window.quick = slotQuickEntry{b.generation, b.revision, slotBuild, outgoing, q.ExpiresAt}
	}
	return s.update(now, b), quick, true
}

// Compare the same enemy's observed change against their current inventory.
// Component purchases, a removed item or an opening prediction alone do not qualify.
// Show one purchase per champion. Prefer the largest completed investment
// when multiple items appeared between the two inventory snapshots.
func (r *Runner) recentCoreItems() ([]int, string) {
	w := &r.prepared.Recent
	if (r.queue != 420 && r.queue != 440) ||
		w.Start != r.quick.Recent.Start || w.End != r.quick.Recent.End || w.End-w.Start < previewSeconds {
		return nil, ""
	}
	cores := ConfirmedCoreIDs(r.quick.Focus[1])
	var ids []int
	var pairs []string
	for _, g := range w.Opponents.Gear {
		if !g.Known || !slices.Contains(cores, g.ChampionID) {
			continue
		}
		var best int
		for _, id := range g.Added {
			if id == 0 {
				continue
			}
			it := bundledItems.Items[int(id)]
			if it.Purchasable && len(it.From) != 0 && len(it.Into) == 0 && it.SpecialRecipe == 0 &&
				slices.Contains(it.Maps, 11) && !slices.Contains(g.Removed[:], id) {
				if best == 0 || it.Total > bundledItems.Items[best].Total || it.Total == bundledItems.Items[best].Total && int(id) < best {
					best = int(id)
				}
			}
		}
		if best != 0 {
			ids = append(ids, g.ChampionID)
			pairs = append(pairs, strconv.Itoa(g.ChampionID)+":"+strconv.Itoa(best))
		}
	}
	return ids, strings.Join(pairs, ",")
}

func (q *QuickBuild) setAlternative(a BuildAlternative, reason string) {
	q.AltItemID, q.AltName = a.ID, a.Name
	q.AltRemaining, q.AltDeltaGold = a.Remaining, a.DeltaGold
	q.AltOwnedCredit, q.AltComponent = a.OwnedCredit, a.component
	switch {
	case a.Armor && a.MR:
		q.AltDefense = "补双抗"
	case a.Armor:
		q.AltDefense = "补护甲"
	case a.MR:
		q.AltDefense = "补魔抗"
	case a.HP:
		q.AltDefense = "撑血量"
	}
	q.AltLostCredit = max(0, q.OwnedCredit-q.AltOwnedCredit)
	q.AltReason = reason
}

// A timing choice is not a claim about damage. Keep the original route
// and compare only finished mainstream alternatives using the same parts.
func (q *QuickBuild) compareCompletion(alts []BuildAlternative) {
	if !q.GoldKnown || q.Remaining <= q.Gold {
		return
	}
	var best BuildAlternative
	for _, a := range alts {
		it := bundledItems.Items[a.ID]
		if a.Defensive || !a.ReusesHeldComponent || a.OwnedCredit < q.OwnedCredit ||
			a.Remaining > q.Gold || a.Remaining < 0 || a.Games <= best.Games ||
			!it.Purchasable || len(it.From) == 0 || len(it.Into) != 0 || it.SpecialRecipe != 0 ||
			!slices.Contains(it.Maps, 11) {
			continue
		}
		best = a
	}
	if best.ID > 0 {
		q.setAlternative(best, "completeNow")
	}
}
