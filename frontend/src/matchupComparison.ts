import type { Participant } from "../bindings/leaguepingo/internal/core/models";
import { scoutMode } from "./scoutStats";

export type StandardPosition = "TOP" | "JUNGLE" | "MIDDLE" | "BOTTOM" | "UTILITY";
export const STANDARD_POSITIONS: readonly StandardPosition[] = ["TOP", "JUNGLE", "MIDDLE", "BOTTOM", "UTILITY"];

// Tunable Scheme B parameters calibrated to the 60-player CN live quantile sample
// (v0.2.0-dev.g6080fbf3, 2026-11-28: ranked P10 ~38–40, pooled/mode P80–P90 ~82–86).
export const HIDDEN_SCORE_BOUNDS: readonly [number, number] = [38, 84];
export const TEAM_EDGE_THRESHOLD = 8;
export const LANE_EDGE_THRESHOLD = 8;
export const PREASSIGNED_LANE_QUEUES = new Set<number>([420, 440, 400]);

export type TeamVerdict = "ally" | "even" | "enemy" | "uncertain" | "pending";
export type LaneVerdict = "ally" | "even" | "enemy" | "ally-hidden" | "enemy-hidden" | "both-hidden" | "pending";

export interface TeamStanding {
  rated: number;
  hidden: number;
  unrated: number;
  mean: number | null;
  minAvg: number;
  maxAvg: number;
}

export interface LaneMatchup {
  position: StandardPosition;
  ally?: Participant;
  enemy?: Participant;
  allyScore: number | null;
  enemyScore: number | null;
  allyTier: string;
  enemyTier: string;
  allyOffRole: boolean;
  enemyOffRole: boolean;
  allyInferred: boolean;
  enemyInferred: boolean;
  delta: number | null;
  verdict: LaneVerdict;
}

export interface MatchupComparison {
  available: boolean;
  laneMode: boolean;
  ally: TeamStanding;
  enemy: TeamStanding;
  delta: number | null;
  minDelta: number;
  maxDelta: number;
  verdict: TeamVerdict;
  lanes: LaneMatchup[];
  strongLanes: StandardPosition[];
  weakLanes: StandardPosition[];
  hiddenLanes: StandardPosition[];
}

const POSITION_ALIASES: Record<string, StandardPosition> = {
  TOP: "TOP",
  JUNGLE: "JUNGLE",
  MIDDLE: "MIDDLE",
  MID: "MIDDLE",
  BOTTOM: "BOTTOM",
  ADC: "BOTTOM",
  UTILITY: "UTILITY",
  SUPPORT: "UTILITY",
};

export function normalizePosition(raw?: string): StandardPosition | "" {
  return POSITION_ALIASES[(raw ?? "").trim().toUpperCase()] ?? "";
}

function playerQueueScore(player: Participant, queueId: number): number | null {
  if (player.identityState !== "known" || !player.scout) return null;
  const q = player.scout.queues?.find(item => item.queueId === queueId);
  const a = q?.analysis;
  if (!a || a.state !== "ready" || a.scoredGames < 5 || a.score == null || !Number.isFinite(a.score)) return null;
  return a.score;
}

function playerQueueTier(player: Participant | undefined, queueId: number, score: number | null): string {
  if (!player || score == null) return "";
  if (player.teamRating && player.teamRating.queueId === queueId && player.teamRating.place > 0) {
    return player.teamRating.label;
  }
  const q = player.scout?.queues?.find(item => item.queueId === queueId);
  return q?.analysis?.grade ?? "";
}

function isOffRole(player: Participant | undefined, queueId: number, pos: StandardPosition, score: number | null): boolean {
  if (!player || score == null || player.identityState !== "known") return false;
  const q = player.scout?.queues?.find(item => item.queueId === queueId);
  if (!q) return false;
  const totalPosGames = (q.positions ?? []).reduce((sum, item) => sum + item.games, 0);
  if (totalPosGames < 5) return false;
  const currentPosGames = (q.positions ?? []).find(item => item.position === pos)?.games ?? 0;
  return currentPosGames === 0;
}

function computeTeamStanding(team: Participant[], queueId: number, bounds: readonly [number, number]): TeamStanding {
  let sum = 0, rated = 0, hidden = 0, unrated = 0;
  for (const p of team) {
    if (p.identityState !== "known") {
      hidden++;
      continue;
    }
    const sc = playerQueueScore(p, queueId);
    if (sc != null) {
      sum += sc;
      rated++;
    } else {
      unrated++;
    }
  }
  const slots = Math.max(5, team.length);
  const unknown = Math.max(0, slots - rated);
  const [low, high] = bounds;
  return {
    rated,
    hidden,
    unrated,
    mean: rated > 0 ? Math.round((sum / rated) * 10) / 10 : null,
    minAvg: Math.round(((sum + unknown * low) / slots) * 10) / 10,
    maxAvg: Math.round(((sum + unknown * high) / slots) * 10) / 10,
  };
}

function assignTeamLanes(team: Participant[]): Map<StandardPosition, { player: Participant; inferred: boolean }> {
  const assigned = new Map<StandardPosition, { player: Participant; inferred: boolean }>();
  const duplicates = new Set<StandardPosition>();
  const unassigned: Participant[] = [];

  for (const p of team) {
    const pos = normalizePosition(p.position);
    if (!pos) {
      unassigned.push(p);
      continue;
    }
    if (assigned.has(pos)) {
      duplicates.add(pos);
    } else {
      assigned.set(pos, { player: p, inferred: false });
    }
  }
  for (const dup of duplicates) {
    assigned.delete(dup);
  }
  // Deduction fallback: only when a 5-player team has 4 distinct known roles and
  // exactly 1 unassigned player (e.g. a streamer-mode player with stripped role).
  if (team.length === 5 && duplicates.size === 0 && assigned.size === 4 && unassigned.length === 1) {
    const missing = STANDARD_POSITIONS.find(pos => !assigned.has(pos));
    if (missing) {
      assigned.set(missing, { player: unassigned[0]!, inferred: true });
    }
  }
  return assigned;
}

export function buildMatchupComparison(
  players: Participant[],
  queueId: number,
  bounds: readonly [number, number] = HIDDEN_SCORE_BOUNDS,
): MatchupComparison | null {
  const mode = scoutMode(queueId);
  if (!mode || ("arena" in mode && mode.arena)) return null;
  const allies = players.filter(p => p.team === "ally");
  const enemies = players.filter(p => p.team === "enemy");
  if (!allies.length || !enemies.length) return null;

  const ally = computeTeamStanding(allies, queueId, bounds);
  const enemy = computeTeamStanding(enemies, queueId, bounds);
  const minDelta = Math.round((ally.minAvg - enemy.maxAvg) * 10) / 10;
  const maxDelta = Math.round((ally.maxAvg - enemy.minAvg) * 10) / 10;
  const delta = ally.mean != null && enemy.mean != null ? Math.round((ally.mean - enemy.mean) * 10) / 10 : null;

  let verdict: TeamVerdict = "pending";
  if (ally.rated >= 3 && enemy.rated >= 3) {
    const fullVisibility = ally.rated === 5 && enemy.rated === 5 && allies.length === 5 && enemies.length === 5;
    if (minDelta >= TEAM_EDGE_THRESHOLD) {
      verdict = "ally";
    } else if (maxDelta <= -TEAM_EDGE_THRESHOLD) {
      verdict = "enemy";
    } else if (fullVisibility) {
      verdict = "even";
    } else if (Math.abs(delta ?? 0) < TEAM_EDGE_THRESHOLD && ally.hidden === 0 && enemy.hidden === 0) {
      verdict = "even";
    } else {
      verdict = "uncertain";
    }
  }

  const laneMode = PREASSIGNED_LANE_QUEUES.has(queueId);
  const lanes: LaneMatchup[] = [];
  const strongLanes: StandardPosition[] = [];
  const weakLanes: StandardPosition[] = [];
  const hiddenLanes: StandardPosition[] = [];

  if (laneMode) {
    const allyMap = assignTeamLanes(allies);
    const enemyMap = assignTeamLanes(enemies);
    for (const pos of STANDARD_POSITIONS) {
      const aSlot = allyMap.get(pos);
      const eSlot = enemyMap.get(pos);
      const aHidden = !!aSlot && aSlot.player.identityState !== "known";
      const eHidden = !!eSlot && eSlot.player.identityState !== "known";
      const aScore = aSlot ? playerQueueScore(aSlot.player, queueId) : null;
      const eScore = eSlot ? playerQueueScore(eSlot.player, queueId) : null;
      let laneVerdict: LaneVerdict = "pending";
      let laneDelta: number | null = null;

      if (aHidden && eHidden) {
        laneVerdict = "both-hidden";
        hiddenLanes.push(pos);
      } else if (eHidden) {
        laneVerdict = "enemy-hidden";
        hiddenLanes.push(pos);
      } else if (aHidden) {
        laneVerdict = "ally-hidden";
        hiddenLanes.push(pos);
      } else if (aScore != null && eScore != null) {
        laneDelta = Math.round((aScore - eScore) * 10) / 10;
        if (laneDelta >= LANE_EDGE_THRESHOLD) {
          laneVerdict = "ally";
          strongLanes.push(pos);
        } else if (laneDelta <= -LANE_EDGE_THRESHOLD) {
          laneVerdict = "enemy";
          weakLanes.push(pos);
        } else {
          laneVerdict = "even";
        }
      }

      lanes.push({
        position: pos,
        ally: aSlot?.player,
        enemy: eSlot?.player,
        allyScore: aScore,
        enemyScore: eScore,
        allyTier: playerQueueTier(aSlot?.player, queueId, aScore),
        enemyTier: playerQueueTier(eSlot?.player, queueId, eScore),
        allyOffRole: isOffRole(aSlot?.player, queueId, pos, aScore),
        enemyOffRole: isOffRole(eSlot?.player, queueId, pos, eScore),
        allyInferred: !!aSlot?.inferred,
        enemyInferred: !!eSlot?.inferred,
        delta: laneDelta,
        verdict: laneVerdict,
      });
    }
  }

  return {
    available: ally.rated > 0 || enemy.rated > 0 || ally.hidden > 0 || enemy.hidden > 0,
    laneMode,
    ally,
    enemy,
    delta,
    minDelta,
    maxDelta,
    verdict,
    lanes,
    strongLanes,
    weakLanes,
    hiddenLanes,
  };
}
