import type { Match } from "../bindings/leaguepingo/internal/core/models";
import { historyRoster } from "./historyMatch";
import { isArena, isRemake } from "./matchStats";
import { completeRiotID } from "./playerHistoryNavigation";
import { uiText } from "./uiText";

export type HistoryResult = "all" | "win" | "loss";

export function filterHistory(matches: Match[], hero: number, result: HistoryResult) {
  if (!hero && result === "all") return matches;
  return matches.filter(m => (!hero || m.championId === hero) &&
    (result === "all" || (!isRemake(m) && !isArena(m) && m.win === (result === "win"))));
}

// History is newest first. An unknown outcome cannot extend a streak.
export function recentStreak(matches: Match[]) {
  let win = false, games = 0;
  for (const match of matches) {
    if (isRemake(match)) continue;
    if (isArena(match) || match.win == null || (games > 0 && win !== match.win)) break;
    win = match.win;
    games++;
  }
  return games >= 2 ? { win, games } : null;
}

export function recentTeammates(matches: Match[], connectionId?: number) {
  const counts = new Map<string, { name: string; games: number; wins: number; outcomes: number }>();
  const seenGames = new Set<number>();
  for (const match of matches) {
    if (isRemake(match) || seenGames.has(match.gameId)) continue;
    const team = historyRoster(match, connectionId)[0];
    if (!team) continue;
    seenGames.add(match.gameId);
    const self = team.peers.find(p => p.target)!;
    const seen = new Set([completeRiotID(self.displayName).toLowerCase()]);
    for (const peer of team.peers) {
      const name = completeRiotID(peer.displayName);
      const key = name.toLowerCase();
      const nick = name.split("#")[0].trim();
      if (peer.target || !name || seen.has(key) || /[*＊]/.test(name) || /^(anonymous|hidden|unknown)$/i.test(nick)
          || uiText.historyFilters.placeholders.some(label => nick.includes(label))) continue;
      seen.add(key);
      const row = counts.get(key) ?? { name, games: 0, wins: 0, outcomes: 0 };
      row.games++;
      if (match.win != null) row.outcomes++;
      if (match.win) row.wins++;
      counts.set(key, row);
    }
  }
  return [...counts.values()].filter(row => row.games >= 2).sort((a, b) => b.games - a.games).slice(0, 5);
}
