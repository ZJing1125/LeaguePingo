import profiles from './assets/game/champion-profiles.json';
import type { Participant } from '../bindings/leaguepingo/internal/core/models';

type PickSlot = Pick<Participant, 'team' | 'championId' | 'championState'>;
type Gap = 'physical' | 'magic' | 'frontline';
type Profile = { damage: string; frontline: string };
const byId: Partial<Record<number, Profile>> = profiles;

// 16.24 damage inclinations follow livegame.championDamage. Frontline means
// sustained presence, not simply being melee or having an engage skill.
export function draftComp(players: readonly PickSlot[], bans: readonly number[] = []) {
  const known: Profile[] = [];
  let includesIntent = false;
  for (const { team, championId: id, championState } of players) {
    if (team !== 'ally' || !id || id <= 0) continue;
    const intent = championState === 'intent';
    if (intent ? bans.includes(id) : championState !== 'selected') continue;
    const profile = byId[id];
    if (!profile) continue;
    known.push(profile);
    includesIntent ||= intent;
  }
  if (known.length < 4) return null;

  const gaps: Gap[] = [];
  if (known.filter(p => p.damage === 'mixed').length <= 1) {
    if (!known.some(p => p.damage === 'magic')) gaps.push('physical');
    if (!known.some(p => p.damage === 'physical')) gaps.push('magic');
  }
  if (known.every(p => p.frontline === 'none')) gaps.push('frontline');
  return gaps.length ? { gaps, count: known.length, includesIntent } : null;
}
