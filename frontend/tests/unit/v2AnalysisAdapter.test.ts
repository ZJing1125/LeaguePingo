import { describe, expect, it } from 'vitest';
import type { MatchTimeline, Snapshot } from '../../bindings/leaguepingo/internal/core/models';
import type { LiveSnapshot } from '../../src/composables/useLiveGame';
import { buildV2AnalysisBundle } from '../../src/v2/store/analysisAdapter';

describe('buildV2AnalysisBundle', () => {
  it('degrades honestly to warming_up when disconnected or before live sampling', () => {
    const bundle = buildV2AnalysisBundle(null, null, null, null);
    expect(bundle.situation.availability).toBe('warming_up');
    expect(bundle.situation.band).toBeNull();
    expect(bundle.situation.dimensions).toHaveLength(5);
    expect(bundle.build.status).toBe('warming_up');
    expect(bundle.objectives).toHaveLength(0);
    expect(bundle.narrative).toBeNull();
  });

  it('surfaces verified objective timers when live rules are configured', () => {
    const live = {
      status: 'active',
      gameTimeSec: 1120,
      rulesStatus: 'configured',
      timers: [
        {
          key: 'baron',
          label: '纳什男爵',
          state: 'upcoming',
          remainingSec: 80,
          urgent: true,
        },
      ],
      recommendation: null,
    } as unknown as LiveSnapshot;

    const bundle = buildV2AnalysisBundle(null, live, null, null);
    const objDim = bundle.situation.dimensions.find(d => d.key === 'objectives');
    expect(objDim?.availability).toBe('verified');
    expect(objDim?.facts).toHaveLength(1);
    expect(bundle.objectives).toHaveLength(1);
    expect(bundle.objectives[0]?.urgent).toBe(true);
  });

  it('builds factual post-game narrative highlights when review data is present', () => {
    const snapshot = {
      connected: true,
      connectionId: 1,
      gameId: 9001,
      phase: 'EndOfGame',
      selfKey: 'p1',
      participants: [],
      review: {
        connectionId: 1,
        gameId: 9001,
        selfKey: 'p1',
        participants: [
          {
            key: 'p1',
            team: 'ally',
            championId: 103,
            displayName: 'Self#1',
            privacyState: 'public',
            teamRating: { label: '上等马' },
          },
        ],
        result: {
          partial: false,
          players: [
            {
              participantId: 1,
              teamId: 100,
              target: true,
              damageShare: 0.31,
              participation: 0.68,
              summary: {
                championId: 103,
                win: true,
                earlyEnd: false,
                kills: 9,
                deaths: 2,
                assists: 8,
                duration: 1620,
                items: [3157, 3020],
              },
            },
          ],
          teams: [{ teamId: 100, dragons: 3, barons: 1, towers: 8 }],
        },
      },
    } as unknown as Snapshot;

    const timeline = { frames: [], events: [], partial: false } as unknown as MatchTimeline;
    const bundle = buildV2AnalysisBundle(snapshot, null, null, timeline);
    expect(bundle.narrative).not.toBeNull();
    expect(bundle.narrative?.personalHighlights.length).toBeGreaterThanOrEqual(2);
    expect(bundle.narrative?.expectationVsActual[0]?.openingExpectation).toBe('上等马');
  });
});
