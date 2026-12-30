import { describe, expect, it } from "vitest";
import type { MatchReview, Participant } from "../../bindings/leaguepingo/internal/core/models";
import { analysisCache } from "../../src/analysisCache";
import { recentTeammates } from "../../src/historyInsights";
import { reviewInsights } from "../../src/reviewInsights";
import { match, player } from "./fixtures";

function sample(queueId = 420) {
  const players = Array.from({ length: 10 }, (_, i) => ({
    participantId: i + 1, displayName: "", teamId: i < 5 ? 200 : 100, target: i === 0,
    summary: match(45, queueId, { championId: i % 5 + 1, position: ["TOP","JUNGLE","MIDDLE","BOTTOM","UTILITY"][i % 5],
      gold: 12000 - i * 100, damage: 18000 + i * 200, cs: 200 - i, deaths: 5, win: i < 5 }),
    damageShare: 20 + i, goldShare: 18, participation: 65 - i,
  }));
  const participants = players.map((p, i) => player([], {
    team: i < 5 ? "ally" : "enemy", key: String(i), championId: p.summary.championId, privacyState: "public",
    teamRating: { queueId: 420, label: i < 5 ? "上等马" : "中等马" } as Participant["teamRating"],
  }));
  const review = { result: { gameId: 45, players, partial: false }, participants, selfKey: "0", queueId, scoutQueue: 0,
    liveJudgments: { allySurpriseChampions: [1], allyPushChampions: [2], enemyPushChampions: [1] },
  } as MatchReview;
  return { review, players, participants };
}

describe("review evidence by capture time", () => {
  it("uses the target's actual side even for mirrored champions and shuffled snapshots", () => {
    const { review, participants, players } = sample();
    participants.reverse();
    const data = reviewInsights(review)!;
    expect(data.matchup).toMatchObject({ gold: 500, damage: -1000, cs: 5, participation: 5, opponent: { damageShare: 25 } });
    expect(data.matchup!.points).toHaveLength(3);
    expect(data.teams[0]!.rows[0]).toMatchObject({ key: "0", expected: "上等马", surprise: true, core: false });
    expect(data.teams[0]!.rows[1]!.core).toBe(true);
    expect(data.teams[1]!.rows[0]).toMatchObject({ key: "5", expected: "中等马", surprise: false, core: true });
    players[0]!.summary.win = false;
    expect(reviewInsights(review)!.teams[0]!.rows[0]!.expected).toBe("上等马");
  });

  it("keeps small matchup differences visible without lead or deficit labels", () => {
    const { review, players } = sample();
    const opponent = players[5]!;
    opponent.summary.gold = 11900;
    opponent.summary.damage = 18500;
    opponent.participation = 63;
    expect(reviewInsights(review)!.matchup).toMatchObject({
      gold: 100, damage: -500, participation: 2, points: [],
    });
  });

  it("does not guess when either roster has duplicate champions or keys", () => {
    const { review, participants, players } = sample();
    participants[1]!.championId = 1;
    players[6]!.summary.championId = 1;
    participants[3]!.key = participants[4]!.key;
    const teams = reviewInsights(review)!.teams;
    expect(teams[0]!.rows[0]!.key).toBeUndefined();
    expect(teams[0]!.rows[3]!.key).toBeUndefined();
    expect(teams[1]!.rows[0]).toMatchObject({ expected: null, core: false });
  });

  it("keeps hidden and unrated snapshots distinct and omits absent live evidence", () => {
    const { review, participants } = sample();
    participants[0]!.privacyState = "private";
    participants[1]!.teamRating = null;
    participants[2]!.teamRating!.queueId = 440;
    review.liveJudgments = null;
    const data = reviewInsights(review)!;
    expect(data.hasLive).toBe(false);
    expect(data.teams[0]!.rows.slice(0,3).map(r => r.expected)).toEqual(["隐藏","未评级","未评级"]);
  });

  it.each([450, 2400])("uses personal results without a lane in queue %i", queue => {
    const data = reviewInsights(sample(queue).review)!;
    expect(data.matchup).toBeNull();
    expect(data.self).toMatchObject({ damageShare: 20, goldShare: 18, participation: 65 });
  });

  it("falls back for missing or ambiguous lanes and preserves missing metrics", () => {
    const { review, players } = sample();
    players[5]!.summary.damage = null;
    expect(reviewInsights(review)!.matchup!.damage).toBeNull();
    players[5]!.summary.position = "";
    expect(reviewInsights(review)!.matchup).toBeNull();
    players[5]!.summary.position = players[6]!.summary.position = "TOP";
    expect(reviewInsights(review)!.matchup).toBeNull();
  });

  it("hides comparison for remakes, Arena, partial scores and ambiguous targets", () => {
    const { review, players } = sample();
    expect(reviewInsights(sample(1700).review)).toBeNull();
    players[1]!.target = true;
    expect(reviewInsights(review)).toBeNull();
    players[1]!.target = false;
    Object.assign(players[0]!.summary, { earlyEnd: true, duration: 120 });
    expect(reviewInsights(review)).toBeNull();
    players[0]!.summary.earlyEnd = false;
    players.pop();
    expect(reviewInsights(review)).toBeNull();
  });

  it("uses cached teammate names only on the matching connection", () => {
    const games = [9901,9902].map(id => {
      const peer = { participantId: 2, teamId: 100, championId: 23, displayName: "", target: false };
      const game = match(id, 420, { roster: [{ ...peer, target: true, participantId: 1 }, peer] });
      analysisCache.setDetail("61:player:" + id, { gameId: id, connectionId: 61, partial: true, fetchedAt: "", mapId: 11, teams: null,
        players: [{ ...peer, damageShare: null, goldShare: null, participation: null, displayName: "Friend#A", summary: { ...game, championId: 23 } }] });
      return game;
    });
    expect(recentTeammates(games,61)[0]).toMatchObject({ name: "Friend#A", games: 2 });
    expect(recentTeammates(games,62)).toEqual([]);
  });
});
