package source

import (
	"encoding/json"
	"errors"
	"regexp"
	"strconv"

	"leaguepingo/internal/core"
)

// Only called in the explicit test after game, region and target validation.
func auditContributionFields(raw []byte, source string, players int, counts map[string]int) error {
	invalid := errors.New("invalid audit detail")
	if source == "sgp" {
		var envelope struct{ JSON json.RawMessage }
		if json.Unmarshal(raw, &envelope) != nil {
			return invalid
		}
		raw = envelope.JSON
	} else if source != "lcu" {
		return invalid
	}
	var game struct{ Participants []map[string]json.RawMessage }
	if json.Unmarshal(raw, &game) != nil || players <= 0 || len(game.Participants) != players {
		return invalid
	}
	for _, p := range game.Participants {
		if source == "lcu" {
			nested := p["stats"]
			p = nil
			if nested != nil && json.Unmarshal(nested, &p) != nil {
				return invalid
			}
		}
		for key, metric := range contributionMetrics {
			field := p[key]
			var v int
			switch {
			case field == nil:
				counts[metric+"_missing"]++
			case string(field) == "null":
				counts[metric+"_null"]++
			case json.Unmarshal(field, &v) != nil || v < 0:
				counts[metric+"_invalid"]++
			default:
				counts[metric+"_present"]++
				if v == 0 {
					counts[metric+"_zero"]++
				}
			}
		}
	}
	return nil
}

var contributionMetrics = map[string]string{
	"totalDamageDealtToChampions": "champion_damage", "totalDamageTaken": "received_damage",
	"totalHeal": "heal", "totalHealsOnTeammates": "ally_heal", "totalDamageShieldedOnTeammates": "shield",
	"timeCCingOthers": "cc", "totalTimeCrowdControlDealt": "total_cc", "damageSelfMitigated": "mitigated",
	"damageDealtToTurrets": "turret_damage", "damageDealtToObjectives": "objective_damage",
	"turretKills": "turret_kills", "inhibitorKills": "inhibitor_kills",
}

var auditVersion = regexp.MustCompile(`^([0-9]{1,2})\.([0-9]{1,2})(?:\.[0-9]{1,10}){0,3}$`)

func auditScope(c map[string]int, d core.MatchDetail) {
	for _, p := range d.Players {
		if !p.Target {
			continue
		}
		switch p.Summary.QueueID {
		case 420:
			c["queue_420"] = 1
		case 440:
			c["queue_440"] = 1
		default:
			c["queue_other"] = 1
		}
		parts := auditVersion.FindStringSubmatch(p.Summary.GameVersion)
		if parts == nil {
			c["patch_unknown"] = 1
			return
		}
		c["patch_major"], _ = strconv.Atoi(parts[1])
		c["patch_minor"], _ = strconv.Atoi(parts[2])
		return
	}
}

func auditEventCoverage(c map[string]int, e core.TimelineEvent) {
	switch e.Type {
	case "CHAMPION_KILL", "BUILDING_KILL", "ELITE_MONSTER_KILL":
		a := e.Attribution()
		if a.Owner == "" {
			return
		}
		c[e.Type+"_position_"+a.Position]++
		c[e.Type+"_assists_"+a.Assists]++
		c[e.Type+"_owner_"+a.Owner]++
		if e.Type == "BUILDING_KILL" && e.Building == "TOWER_BUILDING" {
			c["tower_events"]++
			if a.TowerLane != "" {
				c["tower_lane_known"]++
			}
			if a.Usable() && (a.TowerLane == "TOP_LANE" || a.TowerLane == "BOT_LANE") {
				c["side_tower_attributed"]++
				if a.Assists == "empty" {
					c["side_tower_empty_assists"]++
				}
			}
		}
		if a.Usable() {
			c[e.Type+"_spatial_attribution"]++
		}
	}
}
