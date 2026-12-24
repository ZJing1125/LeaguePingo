import { describe, expect, it } from 'vitest';
import type { MatchDetail, MatchPlayer, MatchTimeline, Participant } from '../../bindings/leaguepingo/internal/core/models';
import {
  buildExpectationContrasts,
  buildPersonalHighlights,
  buildTeamComparison,
  buildTimelineMilestones,
} from '../../src/design/reviewProgression';
import { goldDiffSeries } from '../../src/design/workspace';

function makePlayer(id: number, teamId: number, overrides: Partial<MatchPlayer> = {}): MatchPlayer {
  return {
    participantId: id,
    displayName: `Player ${id}`,
    teamId,
    target: id === 3,
    damageShare: id === 3 ? 0.34 : 0.165,
    goldShare: 0.2,
    participation: id === 3 ? 0.78 : 0.55,
    summary: {
      gameId: 42,
      playedAt: null,
      queueId: 420,
      championId: id * 10,
      win: teamId === 100,
      kills: id === 3 ? 9 : 3,
      deaths: id === 3 ? 1 : 4,
      assists: id === 3 ? 10 : 5,
      gold: id === 3 ? 14500 : 11000,
      damage: id === 3 ? 32000 : 16000,
      duration: 1800,
      items: [6655, 3157, 3089],
    },
    ...overrides,
  } as unknown as MatchPlayer;
}

function makeDetail(players?: MatchPlayer[]): MatchDetail {
  return {
    connectionId: 3,
    gameId: 42,
    partial: false,
    fetchedAt: '2026-12-24T10:30:00Z',
    mapId: 11,
    players: players ?? [
      makePlayer(1, 100), makePlayer(2, 100), makePlayer(3, 100), makePlayer(4, 100), makePlayer(5, 100),
      makePlayer(6, 200), makePlayer(7, 200), makePlayer(8, 200), makePlayer(9, 200), makePlayer(10, 200),
    ],
    teams: [
      { teamId: 100, dragons: 3, barons: 1, towers: 8, inhibitors: 2, heralds: 1, hordes: 4 },
      { teamId: 200, dragons: 1, barons: 0, towers: 3, inhibitors: 0, heralds: 0, hordes: 2 },
    ],
  } as unknown as MatchDetail;
}

describe('reviewProgression (R4.05)', () => {
  it('computes symmetric 5v5 team comparison and degrades to null on incomplete teams', () => {
    const cmp = buildTeamComparison(makeDetail(), 100);
    expect(cmp).toEqual({
      allyKills: 21,
      enemyKills: 15,
      allyGold: 58500,
      enemyGold: 55000,
      allyDamage: 96000,
      enemyDamage: 80000,
      allyDragons: 3,
      enemyDragons: 1,
      allyBarons: 1,
      enemyBarons: 0,
      allyTowers: 8,
      enemyTowers: 3,
    });
    // Incomplete team (only 4 allies) must return null totals instead of inflating/faking
    const partialCmp = buildTeamComparison(makeDetail([makePlayer(1, 100), makePlayer(2, 100), makePlayer(3, 100), makePlayer(4, 100)]), 100);
    expect(partialCmp?.allyKills).toBeNull();
    expect(partialCmp?.allyGold).toBeNull();
  });

  it('extracts verifiable personal positive and watch highlights without fabricating causes', () => {
    const good = buildPersonalHighlights(makeDetail(), 100, null);
    expect(good.some(h => h.kind === 'positive' && h.text.includes('34%'))).toBe(true);
    expect(good.some(h => h.kind === 'positive' && h.text.includes('78%'))).toBe(true);
    expect(good.some(h => h.kind === 'positive' && h.text.includes('1 次'))).toBe(true);

    // Counterexample: high deaths + low participation triggers watch items instead of positive praise
    const roughPlayers = [
      makePlayer(1, 100), makePlayer(2, 100),
      makePlayer(3, 100, {
        damageShare: 0.14,
        participation: 0.28,
        summary: { ...makePlayer(3, 100).summary, kills: 1, deaths: 9, assists: 2, duration: 1500 },
      }),
      makePlayer(4, 100), makePlayer(5, 100),
    ];
    const rough = buildPersonalHighlights(makeDetail(roughPlayers), 100, null);
    expect(rough.some(h => h.kind === 'watch' && h.text.includes('28%'))).toBe(true);
    expect(rough.some(h => h.kind === 'watch' && h.text.includes('9 次'))).toBe(true);
    expect(rough.some(h => h.kind === 'positive')).toBe(false);
  });

  it('distinguishes delivered pre-game core vs darkhorse and stays neutral when pre-game scores are missing', () => {
    const detail = makeDetail();
    const byKey = new Map<string, MatchPlayer>();
    for (const p of detail.players ?? []) byKey.set(`${p.teamId}:${p.summary.championId}`, p);

    const makePart = (idx: number, score: number | null): Participant => ({
      key: `slot${idx}`,
      team: 'ally',
      championId: idx * 10,
      identityState: score == null ? 'unavailable' : 'known',
      privacyState: 'public',
      scout: score == null ? undefined : {
        queues: [{ queueId: 420, analysis: { score, tier: 1, label: '上等马' } }],
      },
    } as unknown as Participant);

    // Slot 3 has lowest pre-game score (60 vs 85) but highest actual damage (34%) -> darkhorse
    const darkhorseMap = buildExpectationContrasts(
      [makePart(1, 85), makePart(2, 75), makePart(3, 60), makePart(4, 70), makePart(5, 68)],
      byKey, 100, 420,
    );
    expect(darkhorseMap.get('slot3')?.tag).toBe('darkhorse');

    // Slot 3 had top pre-game score (86) and top actual damage (34%) -> delivered
    const deliveredMap = buildExpectationContrasts(
      [makePart(1, 78), makePart(2, 75), makePart(3, 86), makePart(4, 70), makePart(5, 68)],
      byKey, 100, 420,
    );
    expect(deliveredMap.get('slot3')?.tag).toBe('delivered');

    // Missing pre-game scores (< 3 rated) -> stays 'none'
    const missingMap = buildExpectationContrasts(
      [makePart(1, null), makePart(2, null), makePart(3, null), makePart(4, 70), makePart(5, 68)],
      byKey, 100, 420,
    );
    expect(missingMap.get('slot3')?.tag).toBe('none');
  });

  it('extracts objective, first-tower, inhibitor, and gold-flip milestones sorted by time', () => {
    const detail = makeDetail();
    const timeline: MatchTimeline = {
      connectionId: 3,
      gameId: 42,
      partial: false,
      fetchedAt: '2026-12-24T10:30:00Z',
      frames: [
        { timestamp: 600000, players: [1,2,3,4,5,6,7,8,9,10].map(id => ({ participantId: id, gold: id <= 5 ? 3000 : 3300, cs: 80, level: 8 })) },
        { timestamp: 1200000, players: [1,2,3,4,5,6,7,8,9,10].map(id => ({ participantId: id, gold: id <= 5 ? 7500 : 7100, cs: 160, level: 13 })) },
      ],
      events: [
        { timestamp: 840000, type: 'BUILDING_KILL', participantId: 0, killerId: 3, victimId: 0, teamId: 200, itemId: 0, beforeId: 0, afterId: 0, skillSlot: 0, monster: '', building: 'TOWER_BUILDING' },
        { timestamp: 1260000, type: 'ELITE_MONSTER_KILL', participantId: 0, killerId: 2, victimId: 0, teamId: 100, itemId: 0, beforeId: 0, afterId: 0, skillSlot: 0, monster: 'BARON_NASHOR', building: '' },
        { timestamp: 1500000, type: 'BUILDING_KILL', participantId: 0, killerId: 3, victimId: 0, teamId: 200, itemId: 0, beforeId: 0, afterId: 0, skillSlot: 0, monster: '', building: 'INHIBITOR_BUILDING' },
      ],
    };
    const series = goldDiffSeries(timeline, detail, 100);
    const milestones = buildTimelineMilestones(timeline, detail, 100, series);
    expect(milestones.map(m => m.category)).toEqual(['structure', 'swing', 'objective', 'structure']);
    expect(milestones[0]!.label).toContain('一血塔');
    expect(milestones[1]!.label).toContain('反超');
    expect(milestones[2]!.label).toContain('大龙');
    expect(milestones[3]!.label).toContain('高地水晶');
  });
});
