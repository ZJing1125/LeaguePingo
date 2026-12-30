import type { MatchPlayer, MatchReview, Participant } from "../bindings/leaguepingo/internal/core/models";
import { hasFullScoreboard, historyPosition } from "./historyMatch";
import { matchMode } from "./matchMode";
import { isArena, isRemake } from "./matchStats";
import { scoutStats } from "./scoutStats";
import { uiText } from "./uiText";

const copy = uiText.reviewInsights;
function only<T>(rows: T[]) {
  return rows.length === 1 ? rows[0] : undefined;
}
function expectation(p: Participant, queue: number) {
  if (p.identityState !== "known" || p.privacyState === "private") return copy.hidden;
  const { rating, analysis } = scoutStats(p, queue);
  if (analysis && (analysis.score == null || analysis.scoredGames < 5)) return copy.unrated;
  if (rating?.queueId === queue && rating.label) return rating.label;
  return analysis && (analysis.version === 2 || analysis.version >= 4) && analysis.grade || copy.unrated;
}

function difference(a?: number | null, b?: number | null) {
  return a == null || b == null ? null : a - b;
}

function matchup(self: MatchPlayer, players: MatchPlayer[]) {
  const m = self.summary;
  const role = historyPosition(m);
  if (!matchMode(m).roles || !role) return null;
  const lane = players.filter(p => historyPosition(p.summary) === role);
  const opponent = only(lane.filter(p => p.teamId !== self.teamId));
  if (!opponent || lane.length !== 2) return null;
  const other = opponent.summary;
  const gold = difference(m.gold, other.gold);
  const damage = difference(m.damage, other.damage);
  const cs = matchMode(m).cs ? difference(m.cs, other.cs) : null;
  const participation = difference(self.participation ?? m.participation, opponent.participation ?? other.participation);
  const deaths = difference(m.deaths, other.deaths);
  const points = [
    gold != null && Math.abs(gold) >= 300 && (gold > 0 ? copy.goldLead : copy.goldBehind),
    damage != null && Math.abs(damage) >= 1000 && (damage > 0 ? copy.damageLead : copy.damageBehind),
    participation != null && Math.abs(participation) >= 5 && (participation > 0 ? copy.participationLead : copy.participationBehind),
    deaths != null && deaths > 0 && copy.moreDeaths,
  ].filter(Boolean);
  return { opponent, role, gold, damage, cs, participation, points };
}

export function reviewInsights(review: MatchReview) {
  const detail = review.result;
  if (!detail || matchMode(review).arena || !hasFullScoreboard(detail)) return null;
  const players = detail.players!;
  const self = only(players.filter(p => p.target));
  if (!self || players.some(p => isArena(p.summary) || isRemake(p.summary))) return null;

  const captured = review.participants ?? [];
  const live = review.liveJudgments;
  const teams = (["ally", "enemy"] as const).map(side => {
    const allies = side === "ally";
    const team = players.filter(p => (p.teamId === self.teamId) === allies);
    const cores = allies ? live?.allyPushChampions : live?.enemyPushChampions;
    const rows = team.map(player => {
      const id = player.summary.championId;
      // Both sides of the join must be unique. A live tag also identifies only a team + champion.
      const unique = id > 0 && team.filter(p => p.summary.championId === id).length === 1;
      const seat = unique ? only(captured.filter(p => p.team === side && p.championId === id)) : undefined;
      const snapshot = seat?.key ? only(captured.filter(p => p.key === seat.key)) : undefined;
      return {
        player,
        key: snapshot ? snapshot.key : undefined,
        expected: snapshot ? expectation(snapshot, review.scoutQueue || review.queueId) : null,
        core: unique && !!cores?.includes(id),
        surprise: unique && allies && !!live?.allySurpriseChampions?.includes(id),
      };
    });
    return { side, rows };
  });
  return { self, matchup: matchup(self, players), teams, hasLive: !!live };
}
