import { describe, expect, it } from 'vitest';
import type { Snapshot } from '../../bindings/leaguepingo/internal/core/models';
import type { State as GuideState } from '../../bindings/leaguepingo/internal/guides/models';
import { prepSummary } from '../../src/design/workspace';

function makeSnap(overrides: Partial<Snapshot> = {}, selfOverrides: Record<string, unknown> = {}): Snapshot {
  return {
    connected: true,
    connectionId: 3,
    generation: 1,
    selfKey: 'slot2',
    phase: 'ChampSelect',
    stage: 'preparing',
    gameId: 42,
    queueId: 420,
    scoutQueue: 420,
    region: 'HN1',
    updatedAt: '2026-12-24T10:00:00Z',
    participants: [
      {
        key: 'slot2',
        team: 'ally',
        cellId: 2,
        championId: 103,
        championState: 'selected',
        position: 'middle',
        identityState: 'known',
        displayName: 'Self#1002',
        ...selfOverrides,
      },
    ],
    ...overrides,
  } as unknown as Snapshot;
}

function makeGuide(overrides: Partial<GuideState> = {}, baseOverrides: Record<string, unknown> = {}): GuideState {
  const query = { mode: 'ranked', champion: 103, position: 'mid', opponent: 238, patch: '16.24.1' };
  return {
    revision: 1,
    scope: '3:slot2:42',
    status: 'ready',
    message: '',
    query,
    modeLabel: '单双排',
    reference: false,
    positionExplicit: true,
    stale: false,
    versionMismatch: false,
    matchup: null,
    base: {
      query,
      version: '16.24.1',
      fetchedAt: '2026-12-24T10:00:00Z',
      sourceUrl: '',
      builds: [{ label: '核心装备', options: [{ ids: [6655, 3157, 3089], names: null, games: 200, winRate: 0.54 }] }],
      runes: [8112],
      runeNames: ['电刑'],
      skills: ['Q', 'W', 'E'],
      tips: [],
      ...baseOverrides,
    },
    ...overrides,
  } as unknown as GuideState;
}

describe('prepSummary (R4.03)', () => {
  it('returns verified keystone, skill order, and core items for matching draft scope', () => {
    const res = prepSummary(makeSnap({currentRunes:{primaryStyleId:8100,subStyleId:8200,keystoneId:8112}}), makeGuide());
    expect(res).toEqual({
      verified: true,
      keystoneName: '电刑',
      skillOrder: '主 Q 副 W',
      items: [6655, 3157, 3089],
      reference: false,
    });
  });

  it('stays unverified when rune and skill fields are missing so UI falls back to manual check', () => {
    const res = prepSummary(makeSnap(), makeGuide({}, { runeNames: [], skills: [] }));
    expect(res.verified).toBe(false);
    expect(res.keystoneName).toBe('');
    expect(res.skillOrder).toBe('');
    expect(res.items).toEqual([6655, 3157, 3089]);
  });

  it('withdraws immediately on champion swap, late-second role swap, stale, or degraded ledger', () => {
    // Champion swapped to Caitlyn (51) while guide is still Ahri (103)
    expect(prepSummary(makeSnap({}, { championId: 51 }), makeGuide()).verified).toBe(false);
    // Late-second role swap from mid to top
    expect(prepSummary(makeSnap({}, { position: 'top' }), makeGuide()).verified).toBe(false);
    // Stale or version mismatch
    expect(prepSummary(makeSnap(), makeGuide({ stale: true })).verified).toBe(false);
    expect(prepSummary(makeSnap(), makeGuide({ versionMismatch: true })).verified).toBe(false);
    // Degraded provenance ledger
    expect(prepSummary(makeSnap(), makeGuide({}, { ledger: { degraded: true } })).verified).toBe(false);
  });
});

it('distinguishes an unread page from a different active keystone', () => {
  expect(prepSummary(makeSnap(), makeGuide()).verified).toBe(false);
  expect(prepSummary(makeSnap({currentRunes:{primaryStyleId:8200,subStyleId:8100,keystoneId:8229}}), makeGuide()).mismatch).toBe(true);
});
