import { describe, expect, it } from 'vitest';
import type { Participant } from "../../bindings/leaguepingo/internal/core/models";
import { draftComp, fillPool, smiteCheck } from '../../src/draftComp';
import profiles from '../../src/assets/game/champion-profiles.json';
import catalog from '../../src/assets/game/catalog.json';

const picks = (...ids: number[]) => ids.map(championId => ({ team: 'ally', championId, championState: 'selected' }));
const intent = (championId: number) => ({ team: 'ally', championId, championState: 'intent' });

describe('draft composition', () => {
  it('covers the bundled 16.24 roster', () => {
    expect(Object.keys(profiles)).toEqual(Object.keys(catalog.champions));
    for (const p of Object.values(profiles)) {
      expect(['magic', 'physical', 'mixed']).toContain(p.damage);
      expect(['tank', 'bruiser', 'none']).toContain(p.frontline);
    }
  });
  it('shows both gaps for ranged AD and counts a juggernaut as frontline', () => {
    expect(draftComp(picks(22, 51, 222, 202))?.gaps).toEqual(['physical', 'frontline']);
    expect(draftComp(picks(22, 51, 222, 122))?.gaps).toEqual(['physical']);
  });
  it('distinguishes hard and soft supports, AP fighters and assassins', () => {
    expect(draftComp(picks(84, 105, 887, 40))?.gaps).toEqual(['magic', 'frontline']);
    expect(draftComp(picks(84, 105, 887, 89))?.gaps).toEqual(['magic']);
    expect(draftComp(picks(84, 105, 887, 82))?.gaps).toEqual(['magic']);
    for (const id of [84, 105, 887, 82]) expect(draftComp(picks(22, 51, 122, id))).toBeNull();
  });
  it('allows one mixed pick but not two and keeps a balanced team quiet', () => {
    expect(draftComp(picks(22, 51, 122, 145))?.gaps).toEqual(['physical']);
    expect(draftComp(picks(22, 51, 122, 145, 110))).toBeNull();
    expect(draftComp(picks(22, 51, 99, 111))).toBeNull();
    expect(draftComp(picks(22, 51, 99, 40))?.gaps).toEqual(['frontline']);
  });
  it('withdraws a gap when the fourth intent is banned or replaced', () => {
    const team = [...picks(22, 51, 122), intent(202)];
    expect(draftComp(team)).toEqual({ count: 4, includesIntent: true, gaps: ['physical'] });
    expect(draftComp(team, [202])).toBeNull();
    expect(draftComp([...team.slice(0, 3), intent(99)])).toBeNull();
  });
  it('ignores opponents, empty slots, unknown champions and unconfirmed states', () => {
    const three = picks(22, 51, 122);
    expect(draftComp(three)).toBeNull();
    expect(draftComp([...three, ...picks(0, -1, 99999), { ...intent(202), team: 'enemy' },
      { ...intent(222), championState: '' }])).toBeNull();
    expect(draftComp([...three, ...picks(202), intent(99999)])).toEqual({
      count: 4, includesIntent: false, gaps: ['physical'],
    });
  });
});

it('only suggests familiar available role picks and withdraws on lock', () => {
  const self = {key:'self',position:'mid',history:[{queueId:420,position:'MIDDLE',championId:103},{queueId:420,position:'TOP',championId:1}]} as Participant;
  const team = picks(51,119,222,67) as Participant[];
  expect(fillPool(self, team, [])).toEqual([103]);
  expect(fillPool(self, team, [103])).toEqual([]);
  expect(fillPool(self, [...team,{...team[0]!,team:'enemy',championId:103}], [])).toEqual([]);
  expect(fillPool({...self,championState:'selected'}, team, [])).toEqual([]);
});

it('needs two known spells and a real assignment for smite', () => {
  const p = {position:'jungle',spell1Id:4,spell2Id:14} as Participant;
  expect(smiteCheck(p)).toBe('missing');
  expect(smiteCheck({...p,spell2Id:11})).toBe('');
  expect(smiteCheck({...p,position:'middle',spell2Id:11})).toBe('extra');
  expect(smiteCheck({...p,spell1Id:0})).toBe('');
});
