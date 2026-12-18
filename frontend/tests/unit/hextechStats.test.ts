import { expect, it } from 'vitest';
import type { Match } from '../../bindings/leaguepingo/internal/core/models';
import { hextechMatches, augmentStats } from '../../src/hextechStats';
import { sampleStats } from '../../src/matchStats';

it('keeps uncertain picks separate from decided games and discards remakes', () => {
  const game = { queueId: 2400, championId: 103, augmentIds: [7, 7], win: true, duration: 900 };
  const matches = hextechMatches([
    game, {...game, win:false}, {...game, queueId:420},
    {...game, earlyEnd:true, duration:300}, {...game, win:null, augmentIds:[7,8]},
  ] as unknown as Match[]);
  expect(matches).toHaveLength(3);
  expect(sampleStats(matches).winRate).toBe(50);
  const [first,second] = augmentStats(matches);
  expect(first).toMatchObject({id:7,picks:3,wins:1,losses:1,winRate:50});
  expect(second).toMatchObject({id:8,picks:1,winRate:null});
});
