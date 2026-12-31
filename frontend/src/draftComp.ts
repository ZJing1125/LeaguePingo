import { normalizePosition } from './matchupComparison';
import { matchMode } from './matchMode';
import { isRemake } from './matchStats';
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

export function smiteCheck(self?: Participant) {
  const role = normalizePosition(self?.position);
  if (!role || !self?.spell1Id || !self.spell2Id || self.spell1Id < 0 || self.spell2Id < 0) return '';
  const equipped = self.spell1Id === 11 || self.spell2Id === 11;
  return role === 'JUNGLE' ? (equipped ? '' : 'missing') : (equipped ? 'extra' : '');
}

export function fillPool(self: Participant | undefined, players: readonly Participant[], bans: number[]) {
  if (!self || self.championState === 'selected') return [];
  const gaps = draftComp(players.filter(p => p.key !== self.key), bans)?.gaps;
  if (!gaps) return [];
  const taken = new Set([...bans, ...players.filter(p => p.championState === 'selected').map(p => p.championId)]);
  const role = normalizePosition(self.position);
  const weights = new Map<number, number>();
  for (const m of self.history ?? []) {
    if (isRemake(m) || (role && (!matchMode(m).roles || normalizePosition(m.position) !== role))) continue;
    weights.set(m.championId, (weights.get(m.championId) ?? 0) + 1);
  }
  for (const m of self.profile?.masteries ?? []) {
    if ((role && !weights.has(m.championId)) || !(m.level >= 4 || m.points >= 12000)) continue;
    weights.set(m.championId, (weights.get(m.championId) ?? 0) + 2);
  }
  return [...weights].filter(([id]) => {
    const p = byId[id];
    return p && !taken.has(id) && gaps.some(g => g === 'frontline' ? p.frontline !== 'none' :
      p.damage === (g === 'physical' ? 'magic' : 'physical'));
  }).sort((a,b) => b[1]-a[1]).slice(0,3).map(([id]) => id);
}
