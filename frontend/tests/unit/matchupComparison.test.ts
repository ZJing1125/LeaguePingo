import { describe, expect, it } from "vitest";
import { HistoryState, IdentityState, type Participant, type ScoutPosition } from "../../bindings/leaguepingo/internal/core/models";
import { buildMatchupComparison, STANDARD_POSITIONS, type StandardPosition } from "../../src/matchupComparison";

function makePlayer(
  team: "ally" | "enemy",
  index: number,
  opts: {
    score?: number | null;
    tier?: string;
    position?: string;
    hidden?: boolean;
    queueId?: number;
    positions?: ScoutPosition[];
  } = {},
): Participant {
  const queueId = opts.queueId ?? 420;
  const hidden = !!opts.hidden;
  const score = opts.score === undefined ? 60 : opts.score;
  const tier = opts.tier ?? "中等马";
  return {
    connectionId: 1,
    key: `${team}-${index}`,
    puuid: hidden ? "" : `puuid-${team}-${index}`,
    displayName: hidden ? "身份暂不可用" : `${team}${index}`,
    team,
    position: opts.position ?? STANDARD_POSITIONS[index] ?? "",
    championId: 64,
    championState: "selected",
    identityState: hidden ? IdentityState.IdentityUnavailable : IdentityState.IdentityKnown,
    privacyState: "public",
    historyState: HistoryState.HistoryReady,
    history: [],
    historyMeta: { returned: 0, parsed: 0, excluded: 0, fetchedAt: null, scope: "" },
    cached: false,
    stale: false,
    stats: { games: 0, wins: 0, losses: 0, outcomeGames: 0, kdaGames: 0, winRate: null, kda: null },
    teamRating: !hidden && score != null ? { queueId, place: index + 1, rated: 5, label: tier, reason: "" } : undefined,
    scout: !hidden && score != null ? {
      state: "ready",
      complete: true,
      complete12: true,
      complete30: true,
      read: 20,
      pagesRead: 1,
      fetchedAt: "2026-11-28T00:00:00Z",
      champions: [],
      queues: [{
        queueId,
        positions: opts.positions ?? [{ position: opts.position ?? STANDARD_POSITIONS[index] ?? "TOP", games: 10 }],
        season: { games: 20, wins: 10, losses: 10, outcomeGames: 20, kdaGames: 20, winRate: 50, kda: 3 },
        twelve: { games: 0, wins: 0, losses: 0, outcomeGames: 0, kdaGames: 0, winRate: null, kda: null },
        month: { games: 20, wins: 10, losses: 10, outcomeGames: 20, kdaGames: 20, winRate: 50, kda: 3 },
        analysis: {
          version: 5,
          state: "ready",
          grade: tier,
          score,
          games: 20,
          scoredGames: 20,
          comparedGames: 20,
          basis: "comparative",
          provisional: false,
          confidence: "high",
          metrics: [],
        },
      }],
    } : undefined,
  };
}

describe("Scheme B team and lane matchup comparison", () => {
  it("evaluates full 5v5 pre-assigned lanes and identifies strong/weak lanes", () => {
    const allyScores = [82, 74, 60, 50, 62];
    const enemyScores = [54, 60, 62, 70, 58];
    const players: Participant[] = [
      ...allyScores.map((score, i) => makePlayer("ally", i, { score })),
      ...enemyScores.map((score, i) => makePlayer("enemy", i, { score })),
    ];
    const res = buildMatchupComparison(players, 420);
    expect(res).not.toBeNull();
    expect(res!.laneMode).toBe(true);
    expect(res!.strongLanes).toEqual(["TOP", "JUNGLE"]);
    expect(res!.weakLanes).toEqual(["BOTTOM"]);
    expect(res!.ally.mean).toBeCloseTo(65.6, 1);
    expect(res!.enemy.mean).toBeCloseTo(60.8, 1);
    expect(res!.verdict).toBe("even");
  });

  it("deduces single streamer-mode player's missing lane and prevents artificial team inflation", () => {
    const allies = [66, 66, 66, 66, 66].map((score, i) => makePlayer("ally", i, { score }));
    // Enemy has 4 visible strong players (avg 71.2) on TOP/MIDDLE/BOTTOM/UTILITY and 1 streamer-mode player with empty position (JUNGLE).
    const enemies: Participant[] = [
      makePlayer("enemy", 0, { score: 72, position: "TOP" }),
      makePlayer("enemy", 1, { hidden: true, score: null, position: "" }),
      makePlayer("enemy", 2, { score: 71, position: "MIDDLE" }),
      makePlayer("enemy", 3, { score: 72, position: "BOTTOM" }),
      makePlayer("enemy", 4, { score: 70, position: "UTILITY" }),
    ];
    const res = buildMatchupComparison([...allies, ...enemies], 420);
    expect(res).not.toBeNull();
    const jg = res!.lanes.find(l => l.position === "JUNGLE")!;
    expect(jg.verdict).toBe("enemy-hidden");
    expect(jg.enemyInferred).toBe(true);
    expect(res!.hiddenLanes).toEqual(["JUNGLE"]);
    // Enemy visible mean is 71.3 vs ally 66.0, yet Scheme B bounds [30, 90] yield enemy [63.0, 75.0],
    // so enemy is NOT inflated to a false "enemy advantage" verdict.
    expect(res!.verdict).toBe("uncertain");
  });

  it("still declares a clear team advantage when the visible gap overcomes worst-case hidden bounds", () => {
    const allies = [86, 84, 82, 80, 83].map((score, i) => makePlayer("ally", i, { score }));
    const enemies: Participant[] = [
      makePlayer("enemy", 0, { score: 45, position: "TOP" }),
      makePlayer("enemy", 1, { hidden: true, score: null, position: "" }),
      makePlayer("enemy", 2, { score: 44, position: "MIDDLE" }),
      makePlayer("enemy", 3, { score: 46, position: "BOTTOM" }),
      makePlayer("enemy", 4, { score: 45, position: "UTILITY" }),
    ];
    const res = buildMatchupComparison([...allies, ...enemies], 420);
    expect(res!.verdict).toBe("ally");
  });

  it("refuses to guess lanes when two or more players on a team lack positions", () => {
    const allies = [65, 65, 65, 65, 65].map((score, i) => makePlayer("ally", i, { score }));
    const enemies = [
      makePlayer("enemy", 0, { score: 60, position: "TOP" }),
      makePlayer("enemy", 1, { hidden: true, score: null, position: "" }),
      makePlayer("enemy", 2, { hidden: true, score: null, position: "" }),
      makePlayer("enemy", 3, { score: 60, position: "BOTTOM" }),
      makePlayer("enemy", 4, { score: 60, position: "UTILITY" }),
    ];
    const res = buildMatchupComparison([...allies, ...enemies], 420);
    expect(res!.lanes.find(l => l.position === "JUNGLE")!.verdict).toBe("pending");
    expect(res!.lanes.find(l => l.position === "MIDDLE")!.verdict).toBe("pending");
  });

  it("skips lane matchups for blind/quick Rift (430/490) and ARAM/Mayhem (450/2400), and returns null for Arena", () => {
    for (const q of [430, 490, 450, 2400]) {
      const players = [
        ...[75, 75, 75, 75, 75].map((score, i) => makePlayer("ally", i, { score, queueId: q })),
        ...[55, 55, 55, 55, 55].map((score, i) => makePlayer("enemy", i, { score, queueId: q })),
      ];
      const res = buildMatchupComparison(players, q);
      expect(res).not.toBeNull();
      expect(res!.laneMode).toBe(false);
      expect(res!.lanes).toHaveLength(0);
      expect(res!.verdict).toBe("ally");
    }
    expect(buildMatchupComparison([makePlayer("ally", 0, { queueId: 1700 }), makePlayer("enemy", 0, { queueId: 1700 })], 1700)).toBeNull();
  });

  it("marks off-role when a player has >=5 position games in queue and 0 on current role", () => {
    const pos: StandardPosition = "TOP";
    const ally = makePlayer("ally", 0, {
      score: 70,
      position: pos,
      positions: [{ position: "MIDDLE", games: 8 }],
    });
    const restAllies = [1, 2, 3, 4].map(i => makePlayer("ally", i, { score: 60 }));
    const enemies = [0, 1, 2, 3, 4].map(i => makePlayer("enemy", i, { score: 60 }));
    const res = buildMatchupComparison([ally, ...restAllies, ...enemies], 420);
    expect(res!.lanes[0]!.allyOffRole).toBe(true);
    expect(res!.lanes[0]!.enemyOffRole).toBe(false);
  });
});
