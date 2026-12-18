import type { Match } from "../bindings/leaguepingo/internal/core/models";
import { isRemake } from "./matchStats";
import { matchAugmentName } from "./matchMode";

export function hextechMatches(history: Match[]) {
  return history.filter(m => m.queueId === 2400 && !isRemake(m));
}

type AugmentStat = {
  id: number;
  name: string;
  picks: number;
  wins: number;
  losses: number;
  winRate: number | null;
  champions: number[];
};

export function augmentStats(matches: Match[]): AugmentStat[] {
  const map = new Map<number, { id: number; name: string; picks: number; wins: number; losses: number; champs: Map<number, number> }>();
  for (const m of matches) {
    const ids = new Set((m.augmentIds ?? []).filter((id) => id > 0));
    for (const id of ids) {
      let item = map.get(id);
      if (!item) {
        item = { id, name: matchAugmentName(m, id) ?? `#${id}`, picks: 0, wins: 0, losses: 0, champs: new Map() };
        map.set(id, item);
      }
      item.picks++;
      if (m.win === true) item.wins++;
      else if (m.win === false) item.losses++;
      if (m.championId > 0) item.champs.set(m.championId, (item.champs.get(m.championId) ?? 0) + 1);
    }
  }
  return [...map.values()]
    .map((item) => {
      const decided = item.wins + item.losses;
      const champions = [...item.champs.entries()]
        .sort((a, b) => b[1] - a[1] || a[0] - b[0])
        .slice(0, 4)
        .map(([cid]) => cid);
      return {
        id: item.id,
        name: item.name,
        picks: item.picks,
        wins: item.wins,
        losses: item.losses,
        winRate: decided ? (item.wins * 100) / decided : null,
        champions,
      };
    })
    .sort((a, b) => b.picks - a.picks || (b.winRate ?? -1) - (a.winRate ?? -1) || a.name.localeCompare(b.name, "zh-CN"));
}
