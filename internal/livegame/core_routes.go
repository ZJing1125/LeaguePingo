package livegame

import "encoding/json"

// One verified conversion per independent fight. Keep the snapshot comparable
// for same-second corrections, and never send blank seats or raw event IDs.
type CoreRoute struct {
	ChampionID int `json:"championId"`
	Structures int `json:"structures"`
	Objectives int `json:"objectives"`
	AfterEpic  int `json:"afterEpic,omitempty"` // subset of Structures, never an extra win
}

type CoreRoutes [10]CoreRoute

func (routes CoreRoutes) MarshalJSON() ([]byte, error) {
	n := 0
	for n < len(routes) && routes[n].ChampionID != 0 {
		n++
	}
	return json.Marshal(routes[:n])
}

// This records order and shared participation, not who caused the push.
// Both targets were independently admitted by creditFight. A correction to
// either leg removes this detail without discarding a surviving conversion.
func (e coreEvidence) advancedAfterEpic(seat int) bool {
	resource, building := e.fallback, e.target
	if isCoreObjective(building.kind) {
		resource, building = building, resource
	}
	return isCoreObjective(resource.kind) && mapCategory(building.kind) == "structure" &&
		resource.id != building.id && resource.at < building.at &&
		resource.participants&building.participants&(1<<seat) != 0
}

func (c *contributionWindows) routes() CoreRoutes {
	var routes CoreRoutes
	n := 0
	for seat, wins := range c.ledger.wins {
		if c.rotation.visible&(1<<seat) == 0 || len(wins) < 2 {
			continue
		}
		route := CoreRoute{ChampionID: c.lastSample.seats[seat].champion}
		for _, e := range wins {
			switch {
			case e.advancedAfterEpic(seat):
				route.Structures++
				route.AfterEpic++
			case mapCategory(e.target.kind) == "structure":
				route.Structures++
			case isCoreObjective(e.target.kind):
				route.Objectives++
			}
		}
		// An incomplete projection cannot explain all visible cores. Retain
		// the original time range alone until every route can be accounted for.
		if route.ChampionID <= 0 || route.Structures+route.Objectives != len(wins) {
			return CoreRoutes{}
		}
		// Opposing players can pick the same champion in Swiftplay.
		// The wire key has no team, so retain just the time window on a tie.
		for _, prev := range routes[:n] {
			if prev.ChampionID == route.ChampionID {
				return CoreRoutes{}
			}
		}
		routes[n] = route
		n++
	}
	return routes
}
