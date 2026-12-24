import type { Match } from "../bindings/leaguepingo/internal/core/models";
import type { Guide } from "../bindings/leaguepingo/internal/guides/models";
import { isRemake } from "./matchStats";
import { matchAugmentName } from "./matchMode";

export function hextechMatches(history: Match[]) {
  return history.filter((m) => m.queueId === 2400 && !isRemake(m));
}

export type AugmentStat = {
  id: number;
  name: string;
  picks: number;
  wins: number;
  losses: number;
  winRate: number | null;
  champions: number[];
};

export type CooccurrenceStat = {
  firstId: number;
  firstName: string;
  secondId: number;
  secondName: string;
  games: number;
  wins: number;
  losses: number;
  winRate: number | null;
  champions: number[];
};

export type HextechChampionStat = {
  championId: number;
  games: number;
  wins: number;
  losses: number;
  winRate: number | null;
};

export type HextechSourceBadge = {
  available: boolean;
  regionKind: "cn" | "global" | "unknown";
  version: string;
  provider: string;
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

// Personal co-occurrence from decided/undecided 2400 matches only.
// Never represents patch-wide or official synergy proof.
export function augmentCooccurrence(matches: Match[], focusId?: number | null): CooccurrenceStat[] {
  const pairs = new Map<
    string,
    { firstId: number; firstName: string; secondId: number; secondName: string; games: number; wins: number; losses: number; champs: Map<number, number> }
  >();
  for (const m of matches) {
    const unique = [...new Set((m.augmentIds ?? []).filter((id) => id > 0))].sort((a, b) => a - b);
    if (unique.length < 2) continue;
    for (let i = 0; i < unique.length; i++) {
      for (let j = i + 1; j < unique.length; j++) {
        const a = unique[i]!;
        const b = unique[j]!;
        if (focusId != null && a !== focusId && b !== focusId) continue;
        const firstId = focusId != null && b === focusId ? b : a;
        const secondId = focusId != null && b === focusId ? a : b;
        const key = `${firstId}:${secondId}`;
        let entry = pairs.get(key);
        if (!entry) {
          entry = {
            firstId,
            firstName: matchAugmentName(m, firstId) ?? `#${firstId}`,
            secondId,
            secondName: matchAugmentName(m, secondId) ?? `#${secondId}`,
            games: 0,
            wins: 0,
            losses: 0,
            champs: new Map(),
          };
          pairs.set(key, entry);
        }
        entry.games++;
        if (m.win === true) entry.wins++;
        else if (m.win === false) entry.losses++;
        if (m.championId > 0) entry.champs.set(m.championId, (entry.champs.get(m.championId) ?? 0) + 1);
      }
    }
  }
  return [...pairs.values()]
    .map((p) => {
      const decided = p.wins + p.losses;
      const champions = [...p.champs.entries()]
        .sort((a, b) => b[1] - a[1] || a[0] - b[0])
        .slice(0, 3)
        .map(([cid]) => cid);
      return {
        firstId: p.firstId,
        firstName: p.firstName,
        secondId: p.secondId,
        secondName: p.secondName,
        games: p.games,
        wins: p.wins,
        losses: p.losses,
        winRate: decided ? (p.wins * 100) / decided : null,
        champions,
      };
    })
    .sort((a, b) => b.games - a.games || (b.winRate ?? -1) - (a.winRate ?? -1) || a.secondName.localeCompare(b.secondName, "zh-CN"));
}

export function hextechChampions(matches: Match[]): HextechChampionStat[] {
  const map = new Map<number, { games: number; wins: number; losses: number }>();
  for (const m of matches) {
    if (m.championId <= 0) continue;
    let entry = map.get(m.championId);
    if (!entry) {
      entry = { games: 0, wins: 0, losses: 0 };
      map.set(m.championId, entry);
    }
    entry.games++;
    if (m.win === true) entry.wins++;
    else if (m.win === false) entry.losses++;
  }
  return [...map.entries()]
    .map(([championId, v]) => {
      const decided = v.wins + v.losses;
      return { championId, games: v.games, wins: v.wins, losses: v.losses, winRate: decided ? (v.wins * 100) / decided : null };
    })
    .sort((a, b) => b.games - a.games || (b.winRate ?? -1) - (a.winRate ?? -1) || a.championId - b.championId);
}

export function formatHextechSource(guide?: Guide | null): HextechSourceBadge {
  if (!guide || guide.query?.mode !== "aram-mayhem" || !guide.augments?.length) {
    return { available: false, regionKind: "unknown", version: "", provider: "" };
  }
  const region = (guide.ledger?.actualRegion ?? "").toLowerCase();
  const regionKind = region === "cn" ? "cn" : region === "global" ? "global" : "unknown";
  return {
    available: true,
    regionKind,
    version: guide.ledger?.actualPatch || guide.version || "",
    provider: guide.ledger?.provider || "OP.GG",
  };
}
