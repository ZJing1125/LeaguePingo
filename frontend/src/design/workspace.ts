import type { Snapshot, Participant } from '../../bindings/leaguepingo/internal/core/models';
import { championName } from '../gameAssets';
import { hostBridge } from '../hostBridge';
import { roleNames } from '../scoutStats';
import { uiText } from '../uiText';
import type { DraftSubPhase } from './matchWorkspaceContract';

export function workspaceEnabled() {
  return !!hostBridge() && new URLSearchParams(location.search).get('workspace') === '1';
}

export function draftPhase(snapshot: Snapshot) {
  const phase = snapshot.draftPhase;
  return phase && Object.hasOwn(uiText.workspace.phases,phase) ? phase as DraftSubPhase : 'unknown';
}

export function allyRows(snapshot: Snapshot) {
  return (snapshot.participants ?? []).filter(p => p.team === 'ally')
    .sort((a,b) => (a.cellId ?? 999) - (b.cellId ?? 999));
}

export function heroInfo(p: Participant, snapshot: Snapshot) {
  const banned = snapshot.phase === 'ChampSelect' && p.championState === 'intent'
    && !!p.championId && snapshot.draftBans?.includes(p.championId);
  const id = banned ? 0 : p.championId || 0;
  const label = banned ? uiText.workspace.banned : id ? championName(id).split('·').at(-1) : uiText.workspace.waiting;
  return { id, label, role: roleNames[p.position?.toUpperCase() ?? ''] || '', banned };
}

// Both windows use the same checked build. Never carry advice across a swap,
// phase exit, stale cache or a guide referring to another game.
export function prepItems(s:Snapshot|null, g:import('../../bindings/leaguepingo/internal/guides/models').State|null) {
  if (!s?.connected || !s.selfKey || !['ChampSelect','GameStart'].includes(s.phase) ||
      !g || g.status !== 'ready' || g.stale || g.versionMismatch ||
      g.scope !== [s.connectionId,s.selfKey,s.gameId || 0].join(':')) return [];
  const self = s.participants?.find(p=>p.team==='ally' && p.key === s.selfKey);
  if (!self || !g.query.champion || g.query.champion !== heroInfo(self,s).id) return [];
  const guide = g.matchup ?? g.base;
  if (!guide || guide.query.champion !== g.query.champion ||
      (guide.buildsStatus && guide.buildsStatus.state !== 'ready')) return [];
  return guide.builds?.find(b=>b.label===uiText.guidePanel.coreItems)?.options?.[0]?.ids?.slice(0,4) ?? [];
}
