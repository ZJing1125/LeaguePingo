package livegame

import (
	"cmp"
	"encoding/json"
	"iter"
	"math/bits"
	"slices"
	"strconv"
	"strings"
)

// Anonymous map-event evidence. Structures require explicit participation,
// objectives require a unique final hitter and may also carry verified assists.
type conversionEvent struct {
	kind         string
	id           int
	at           float64
	participants uint16
}

func projectPushes(events []wireEvent, aliases map[string]uint16) []conversionEvent {
	var out []conversionEvent
	for _, e := range events {
		if e.Name != "TurretKilled" && e.Name != "InhibKilled" {
			continue
		}
		var actor string
		var assists []string
		if e.ID == nil || e.Time <= 0 || json.Unmarshal(e.Killer, &actor) != nil ||
			len(e.Assists) > 4096 || json.Unmarshal(e.Assists, &assists) != nil || assists == nil || len(assists) > 4 {
			continue
		}
		mask := aliases[actor]
		if bits.OnesCount16(mask) != 1 {
			continue
		}
		for _, name := range assists {
			a := aliases[name]
			if bits.OnesCount16(a) != 1 || mask&a != 0 || (mask < 32) != (a < 32) {
				mask = 0
				break
			}
			mask |= a
		}
		if mask != 0 {
			out = append(out, conversionEvent{id: *e.ID, at: e.Time, participants: mask, kind: e.Name})
		}
	}
	slices.SortFunc(out, func(a, b conversionEvent) int { return cmp.Or(cmp.Compare(a.at, b.at), cmp.Compare(a.id, b.id)) })
	return out
}

// Epic objectives include KillerName and optional Assisters. Keep the
// uniquely matched killer even if an assister is unmapped (e.g. -2 in CN
// 16.24 feeds), and OR-in only unique same-team assisters.
func projectObjectives(events []wireEvent, aliases map[string]uint16) []conversionEvent {
	var out []conversionEvent
	for _, e := range events {
		if mapCategory(e.Name) != "resource" || e.ID == nil || *e.ID < 0 || e.Time <= 0 || len(e.Killer) > 512 {
			continue
		}
		var actor string
		if json.Unmarshal(e.Killer, &actor) != nil || actor == "" {
			continue
		}
		killer := aliases[actor]
		if bits.OnesCount16(killer) != 1 {
			continue
		}
		mask := killer
		if len(e.Assists) > 0 && len(e.Assists) <= 4096 {
			var assists []string
			if json.Unmarshal(e.Assists, &assists) == nil {
				for _, name := range assists {
					a := aliases[name]
					if bits.OnesCount16(a) == 1 && (killer < 32) == (a < 32) {
						mask |= a
					}
				}
			}
		}
		out = append(out, conversionEvent{kind: e.Name, id: *e.ID, at: e.Time, participants: mask})
	}
	slices.SortFunc(out, func(a, b conversionEvent) int { return cmp.Or(cmp.Compare(a.at, b.at), cmp.Compare(a.id, b.id)) })
	return out
}

// Major epic objectives that count as match-closing conversions in coreLedger.
// Void Grubs (HordeKill / VoidGrubKill) fire three times in 20s and are excluded.
func isCoreObjective(kind string) bool {
	switch kind {
	case "DragonKill", "BaronKill", "HeraldKill", "AtakhanKill":
		return true
	default:
		return false
	}
}

// A quiet gap is a conservative separation heuristic, never a verified
// combat flag. Merge chains across both windows before assigning any credit.
const (
	quietSeconds               = 30
	objectiveConversionSeconds = 60
)

type conversionProof struct {
	target conversionEvent
	kills  []killRecord
}

type pressureState struct {
	proofs [10]conversionProof
	paired uint16 // provisional only, subject to episode deduplication
}

func (c *contributionWindows) updatePressure(raw Raw, start, end float64) {
	defer c.rememberEvents(raw, end)
	c.latest.objectivePushes = 0
	oldLinked := c.linked
	c.linked = linkedProofs{}
	var previousLinks linkedProofs
	old, priorResources := c.pressure, c.objectives
	c.pressure, c.objectives = pressureState{}, pressureState{}
	if !c.latest.recentKills.killsVerified() || len(raw.kills) == 0 {
		return
	}
	var prior, priorObjectives [10]conversionProof
	for group, nextAt := range fights(raw.kills) {
		n := len(group)
		first, last := group[0], group[n-1]
		if n < 2 || last.at+quietSeconds > end {
			continue
		}
		uncertain, ok := c.fightUncertain(first.at, last.at, start, quietSeconds)
		if !ok {
			continue
		}
		fight := conversionFight{group: group, nextAt: nextAt, eligible: eligibleSeats(group, uncertain)}
		if last.at+quietSeconds <= start {
			if last.at+quietSeconds > c.previousStart {
				fight.credit(raw.pushes, start, quietSeconds, &prior)
				fight.credit(raw.objectives, start, objectiveConversionSeconds, &priorObjectives)
				previousLinks.capture(&fight, raw.objectives, &prior)
			}
			if last.at+objectiveConversionSeconds > start {
				objUncertain, objOK := c.fightUncertain(first.at, last.at, start, objectiveConversionSeconds)
				if objOK {
					objFight := conversionFight{group: group, nextAt: nextAt, eligible: eligibleSeats(group, objUncertain)}
					c.creditDiagnostic(&objFight, raw.objectives, end, objectiveConversionSeconds, &c.objectives.proofs)
				}
			}
		} else {
			c.creditDiagnostic(&fight, raw.pushes, end, quietSeconds, &c.pressure.proofs)
			c.creditDiagnostic(&fight, raw.objectives, end, objectiveConversionSeconds, &c.objectives.proofs)
			c.linked.capture(&fight, raw.objectives, &c.pressure.proofs)
		}
	}
	c.rejectReused(&c.pressure)
	c.rejectReused(&c.objectives)
	c.pressure.recheck(&prior, &old)
	c.objectives.recheck(&priorObjectives, &priorResources)
	// Retain the latest complete combination independently of later
	// standalone credits. Each leg must survive revision and reuse checks.
	c.rejectReused(&c.linked.resources)
	c.rejectReused(&c.linked.structures)
	c.linked.resources.recheck(&previousLinks.resources.proofs, &oldLinked.resources)
	c.linked.structures.recheck(&previousLinks.structures.proofs, &oldLinked.structures)
	c.latest.objectivePushes = c.pressure.paired & c.objectives.paired & c.linked.resources.paired & c.linked.structures.paired
}

func (c *contributionWindows) fightUncertain(firstAt, lastAt, start, horizon float64) (uint16, bool) {
	uncertain := resolvedUncertainAssists(c.latest.previousKills, c.latest.recentKills)
	if firstAt > start {
		return uncertain, true
	}
	if !c.latest.previousKills.killsVerified() || lastAt+horizon <= c.previousStart {
		return 0, false
	}
	if firstAt <= c.previousStart && !c.priorKills.killsVerified() {
		return 0, false
	}
	if lastAt+horizon <= start {
		uncertain = c.latest.previousKills.uncertainAssists
		if firstAt <= c.previousStart {
			uncertain = mergedUncertainAssists(c.priorKills, c.latest.previousKills)
		}
		return uncertain, true
	}
	uncertain = mergedUncertainAssists(c.latest.previousKills, c.latest.recentKills)
	if firstAt <= c.previousStart {
		uncertain |= c.priorKills.uncertainAssists
	}
	return uncertain, true
}

func (c *contributionWindows) creditDiagnostic(fight *conversionFight, targets []conversionEvent, end, maxGap float64, dst *[10]conversionProof) {
	var one [10]conversionProof
	fight.credit(targets, end, maxGap, &one)
	oneState := pressureState{proofs: one}
	c.rejectReused(&oneState)
	for i, p := range oneState.proofs {
		if len(p.kills) > 0 {
			dst[i] = p
		}
	}
}

type linkedProofs struct{ resources, structures pressureState }

func (l *linkedProofs) capture(f *conversionFight, resources []conversionEvent, pushes *[10]conversionProof) {
	if len(f.evidence) == 0 || len(resources) == 0 {
		return
	}
	last := f.group[len(f.group)-1].at
	for i, push := range pushes {
		if push.target.at <= last || !slices.Equal(push.kills, f.group) {
			continue
		}
		for _, e := range resources {
			if e.at > last && e.at < push.target.at && e.participants&(1<<i) != 0 {
				l.resources.proofs[i] = conversionProof{target: e, kills: f.evidence}
				l.structures.proofs[i] = push
			}
		}
	}
}

func (s *pressureState) recheck(prior *[10]conversionProof, old *pressureState) {
	for i, p := range s.proofs {
		prev := prior[i]
		// Identical KDA totals do not guarantee identical participants or timing.
		if len(p.kills) == 0 || len(prev.kills) == 0 || prev.target.id == p.target.id || prev.kills[len(prev.kills)-1].id == p.kills[0].id {
			continue
		}
		if prev.target == old.proofs[i].target && slices.Equal(prev.kills, old.proofs[i].kills) {
			s.paired |= 1 << i
		}
	}
}

type conversionFight struct {
	group, evidence []killRecord
	nextAt          float64 // first kill of the following encounter, or zero
	eligible        uint16
}

// Two distinct victims, three contributing teammates, net-winning fight
// (strictly more kills than deaths for that side), and personal involvement
// in at least two takedowns. Seats with uncertain assist counters are excluded
// from assist credit and eligibility without invalidating unaffected seats.
func eligibleSeats(group []killRecord, uncertainAssists uint16) uint16 {
	// Time proximity alone cannot tie an unrelated solo kill to a duo.
	// Merge overlapping teammate sets, including a later connecting assist.
	var components [10]struct {
		players, victims uint16
		kills            int
	}
	var once, twice uint16
	var sideKills [2]int
	for _, e := range group {
		if e.executed {
			continue
		}
		if e.killer == 0 || e.killer&e.participants == 0 || e.participants >= 1<<10 {
			return 0
		}
		if e.killer < 32 {
			sideKills[0]++
		} else {
			sideKills[1]++
		}
		players := e.participants &^ (uncertainAssists &^ e.killer)
		victims := e.victim
		kills := 1
		twice |= once & players
		once |= players
		for i := range components {
			part := &components[i]
			if part.players&players != 0 {
				players |= part.players
				victims |= part.victims
				kills += part.kills
				part.players, part.victims, part.kills = 0, 0, 0
			}
		}
		part := &components[bits.TrailingZeros16(players)]
		part.players, part.victims, part.kills = players, victims, kills
	}
	var eligible uint16
	for _, part := range components {
		if bits.OnesCount16(part.players) < 3 || bits.OnesCount16(part.victims) < 2 {
			continue
		}
		side := 0
		if part.players >= 32 {
			side = 1
		}
		// The group must win without borrowing unrelated allied kills.
		// Without coordinates we cannot safely exclude opposing kills.
		if part.kills <= sideKills[1-side] {
			continue
		}
		eligible |= part.players & twice
	}
	return eligible &^ uncertainAssists
}

// Both outcomes share a single anonymous fight record, never the whole feed.
func (f *conversionFight) credit(targets []conversionEvent, end, maxGap float64, dst *[10]conversionProof) {
	if f.eligible == 0 || len(targets) == 0 {
		return
	}
	last := f.group[len(f.group)-1]
	for _, p := range targets {
		if p.at <= last.at || p.at > min(end, last.at+maxGap) || f.nextAt > 0 && p.at >= f.nextAt {
			continue
		}
		for i := range dst {
			if f.eligible&p.participants&(1<<i) != 0 {
				if f.evidence == nil {
					f.evidence = slices.Clone(f.group)
				}
				dst[i] = conversionProof{target: p, kills: f.evidence}
			}
		}
	}
}

// IDs are game-local and shared by kills, buildings and objectives. Keep
// only a bounded set for this continuous segment. Never evict an old ID
// to let a truncated or retimed feed extend a candidate's streak.
const sealedEventLimit = 2048

func (c *contributionWindows) rememberEvents(raw Raw, end float64) {
	remember := func(id int) {
		if id < 0 || len(c.sealedEvents) >= sealedEventLimit {
			return
		}
		if c.sealedEvents == nil {
			c.sealedEvents = make(map[int]struct{})
		}
		c.sealedEvents[id] = struct{}{}
	}
	// Seal only kill groups past the 60s objective conversion horizon so a
	// cross-boundary dragon/baron up to 60s after a fight can still close once.
	for group := range fights(raw.kills) {
		n := len(group)
		if group[n-1].at+objectiveConversionSeconds <= end {
			for _, k := range group {
				remember(k.id)
			}
		}
	}
	for _, e := range raw.pushes {
		if e.at+quietSeconds <= end {
			remember(e.id)
		}
	}
	for _, e := range raw.objectives {
		if e.at+objectiveConversionSeconds <= end {
			remember(e.id)
		}
	}
	for _, step := range c.progress.current {
		if step.resource.kind != "" {
			remember(step.resource.id)
			remember(step.building.id)
		}
	}
	for _, state := range []*pressureState{&c.pressure, &c.objectives, &c.linked.resources, &c.linked.structures} {
		for _, p := range state.proofs {
			if len(p.kills) == 0 {
				continue
			}
			remember(p.target.id)
			for _, k := range p.kills {
				remember(k.id)
			}
		}
	}
}

// Rechecking the old interval is allowed. A current proof must be fresh
// in its entirety, including non-leading kills and the credited target.
func (c *contributionWindows) rejectReused(state *pressureState) {
	for i, p := range state.proofs {
		if len(p.kills) == 0 {
			continue
		}
		if _, used := c.sealedEvents[p.target.id]; used || len(c.sealedEvents) >= sealedEventLimit {
			state.proofs[i] = conversionProof{}
			continue
		}
		for _, k := range p.kills {
			if _, used := c.sealedEvents[k.id]; used {
				state.proofs[i] = conversionProof{}
				break
			}
		}
	}
}

// A 60s objective window can overlap the next encounter. Only attribute
// targets strictly before its first kill, including on later corrections.
func fights(events []killRecord) iter.Seq2[[]killRecord, float64] {
	return func(yield func([]killRecord, float64) bool) {
		kills := slices.Clone(events)
		slices.SortFunc(kills, func(a, b killRecord) int { return cmp.Or(cmp.Compare(a.at, b.at), cmp.Compare(a.id, b.id)) })
		for len(kills) > 0 {
			n := 1
			for n < len(kills) && kills[n].at-kills[n-1].at <= quietSeconds {
				n++
			}
			var nextAt float64
			if n < len(kills) {
				nextAt = kills[n].at
			}
			if !yield(kills[:n:n], nextAt) {
				return
			}
			kills = kills[n:]
		}
	}
}

// Two non-overlapping observation windows, one attribution per seat per
// window. This is evidence of repeated map play, never bonus fight credit.
type mapStep struct {
	resource, building conversionEvent
}

type mapProgress struct {
	prior, current [10]mapStep
}

// Exclude every possible overlap with a kill-to-objective or kill-to-tower
// conversion. Require a complete observed lookback even after reconnect.
func (s mapStep) separate(kills []killRecord) bool {
	for _, k := range kills {
		if k.at >= s.resource.at-objectiveConversionSeconds && k.at <= s.building.at {
			return false
		}
	}
	return true
}

func (c *contributionWindows) observeMapProgress(raw Raw, start, end float64) {
	p := &c.progress
	p.prior, p.current = p.current, [10]mapStep{}
	if !c.latest.recentKills.killsVerified() || len(c.sealedEvents) >= sealedEventLimit {
		return
	}
	anchor := start
	if !c.latest.previousKills.killsVerified() {
		p.prior = [10]mapStep{}
	} else {
		start = c.previousStart
	}
	// The events have already been sorted by the anonymous projection.
	var recent [10]conversionEvent
	first := max(anchor, start+objectiveConversionSeconds)
	k, j, last := 0, 0, -1.0
	for _, b := range raw.pushes {
		if b.at <= first || b.at > end || b.id < 0 || mapCategory(b.kind) != "structure" {
			continue
		}
		if _, seen := c.sealedEvents[b.id]; seen {
			continue
		}
		for ; k < len(raw.kills) && raw.kills[k].at <= b.at; k++ {
			last = raw.kills[k].at
		}
		for ; j < len(raw.objectives) && raw.objectives[j].at < b.at; j++ {
			r := raw.objectives[j]
			if _, seen := c.sealedEvents[r.id]; seen || r.at <= first || r.id < 0 || !isCoreObjective(r.kind) {
				continue
			}
			for i := range recent {
				if r.participants&(1<<i) != 0 {
					recent[i] = r
				}
			}
		}
		for i, r := range recent {
			if b.participants&(1<<i) != 0 && r.kind != "" && r.id != b.id &&
				r.at > last+objectiveConversionSeconds && b.at-r.at <= quietSeconds {
				p.current[i] = mapStep{r, b}
			}
		}
	}
	p.recheck(raw)
}

func (s mapStep) valid(raw Raw) bool {
	if s.resource.kind == "" {
		return false
	}
	// Reject ID reuse across categories, even if one record still matches.
	var resource, building bool
	for _, list := range [][]conversionEvent{raw.objectives, raw.pushes} {
		for _, e := range list {
			if e.id == s.resource.id || e.id == s.building.id {
				switch {
				case e == s.resource && !resource:
					resource = true
				case e == s.building && !building:
					building = true
				default:
					return false
				}
			}
		}
	}
	for _, k := range raw.kills {
		if k.id == s.resource.id || k.id == s.building.id {
			return false
		}
	}
	return resource && building && s.separate(raw.kills)
}

// Retractions are sticky within the closed window, including same-second
// corrections. A missing link cannot be replaced while showing this pair.
func (p *mapProgress) recheck(raw Raw) {
	for _, steps := range []*[10]mapStep{&p.prior, &p.current} {
		for i, s := range steps {
			if s.resource.kind != "" && !s.valid(raw) {
				steps[i] = mapStep{}
			}
		}
	}
}

type progressSummary struct {
	Start     int    `json:"start"`
	End       int    `json:"end"`
	Allies    string `json:"allies,omitempty"`
	Opponents string `json:"opponents,omitempty"`
}

func (c *contributionWindows) mapSummary(now int) progressSummary {
	s := &c.latest.Summary
	if !s.HasPrevious || s.Previous.End != s.Recent.Start || now <= s.Recent.End || now-s.Recent.End > previewSeconds {
		return progressSummary{}
	}
	var allies, opponents []string
	var seen [10]int
	for i, current := range c.progress.current {
		previous := c.progress.prior[i]
		if previous.resource.kind == "" || current.resource.kind == "" ||
			current.resource.at-previous.building.at <= objectiveConversionSeconds {
			continue
		}
		player := c.previous.Seats[i]
		if player.ChampionID <= 0 || player.ChampionID > 9999 || slices.Contains(seen[:i], player.ChampionID) {
			return progressSummary{}
		}
		seen[i] = player.ChampionID
		if player.Allied {
			allies = append(allies, strconv.Itoa(player.ChampionID))
		} else {
			opponents = append(opponents, strconv.Itoa(player.ChampionID))
		}
	}
	if len(allies)+len(opponents) == 0 {
		return progressSummary{}
	}
	return progressSummary{s.Previous.Start, s.Recent.End, strings.Join(allies, ","), strings.Join(opponents, ",")}
}
