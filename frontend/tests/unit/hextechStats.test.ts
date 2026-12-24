import { describe, expect, it } from 'vitest';
import type { Match } from '../../bindings/leaguepingo/internal/core/models';
import type { Guide } from '../../bindings/leaguepingo/internal/guides/models';
import { augmentCooccurrence, augmentStats, formatHextechSource, hextechChampions, hextechMatches } from '../../src/hextechStats';
import { sampleStats } from '../../src/matchStats';

describe('R5.01 Hextech Mayhem independent data layers', () => {
  it('keeps uncertain picks separate from decided games, discards non-2400 and remakes', () => {
    const game = { queueId: 2400, championId: 103, augmentIds: [7, 7], win: true, duration: 900 };
    const matches = hextechMatches([
      game,
      { ...game, win: false },
      { ...game, queueId: 420 },
      { ...game, queueId: 440 },
      { ...game, queueId: 450 },
      { ...game, earlyEnd: true, duration: 300 },
      { ...game, win: null, augmentIds: [7, 8] },
    ] as unknown as Match[]);
    expect(matches).toHaveLength(3);
    expect(sampleStats(matches).winRate).toBe(50);
    const [first, second] = augmentStats(matches);
    expect(first).toMatchObject({ id: 7, picks: 3, wins: 1, losses: 1, winRate: 50 });
    expect(second).toMatchObject({ id: 8, picks: 1, winRate: null });
  });

  it('computes personal co-occurrence pairs with per-match dedup and null winRate for undecided games', () => {
    const matches = hextechMatches([
      { queueId: 2400, championId: 103, augmentIds: [10, 10, 20, 30], win: true, duration: 900 },
      { queueId: 2400, championId: 103, augmentIds: [20, 10], win: false, duration: 850 },
      { queueId: 2400, championId: 222, augmentIds: [10, 40], win: null, duration: 800 },
    ] as unknown as Match[]);

    const allPairs = augmentCooccurrence(matches);
    expect(allPairs[0]).toMatchObject({ firstId: 10, secondId: 20, games: 2, wins: 1, losses: 1, winRate: 50 });
    const undecidedPair = allPairs.find((p) => p.secondId === 40);
    expect(undecidedPair).toMatchObject({ firstId: 10, secondId: 40, games: 1, wins: 0, losses: 0, winRate: null });

    // Filtered by partner focusId = 20 returns 10 and 30 as partners
    const for20 = augmentCooccurrence(matches, 20);
    expect(for20.map((p) => [p.firstId, p.secondId, p.games])).toEqual([
      [20, 10, 2],
      [20, 30, 1],
    ]);

    const heroes = hextechChampions(matches);
    expect(heroes).toEqual([
      { championId: 103, games: 2, wins: 1, losses: 1, winRate: 50 },
      { championId: 222, games: 1, wins: 0, losses: 0, winRate: null },
    ]);
  });

  it('reports honest source region and explicit unavailable state when version data is missing', () => {
    expect(formatHextechSource(null)).toEqual({ available: false, regionKind: 'unknown', version: '', provider: '' });

    const riftGuide = { query: { mode: 'ranked' }, version: '16.24', augments: [{ id: 1 }] } as unknown as Guide;
    expect(formatHextechSource(riftGuide).available).toBe(false);

    const globalMayhem = {
      query: { mode: 'aram-mayhem', champion: 103 },
      version: '16.24',
      augments: [{ id: 1, name: 'Test', description: 'Effect', tier: 1, rarity: 8 }],
      ledger: { provider: 'OP.GG', actualRegion: 'global', actualPatch: '16.24' },
    } as unknown as Guide;
    expect(formatHextechSource(globalMayhem)).toEqual({
      available: true,
      regionKind: 'global',
      version: '16.24',
      provider: 'OP.GG',
    });
  });
});
