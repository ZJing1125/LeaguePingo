import runeTrees from '../assets/game/analysis/runes.json';
import type { Snapshot, Participant, MatchDetail, MatchPlayer, MatchTimeline } from '../../bindings/leaguepingo/internal/core/models';
import { isRemake } from '../matchStats';
import { teamGold } from '../analysisData';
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

export function enemySelectedRows(snapshot: Snapshot) {
  return (snapshot.participants ?? [])
    .filter(p => p.team === 'enemy' && p.championState === 'selected' && (p.championId || 0) > 0)
    .sort((a,b) => (a.cellId ?? 999) - (b.cellId ?? 999));
}

export function draftBansBySide(snapshot: Snapshot | null | undefined) {
  const s = snapshot as (Snapshot & { draftAllyBans?: number[]; draftEnemyBans?: number[] }) | null | undefined;
  const ally = (s?.draftAllyBans ?? []).filter((id): id is number => id > 0);
  const enemy = (s?.draftEnemyBans ?? []).filter((id): id is number => id > 0);
  const combined = (s?.draftBans ?? []).filter((id): id is number => id > 0);
  return { ally, enemy, combined, separated: ally.length > 0 || enemy.length > 0 };
}

export function heroInfo(p: Participant, snapshot: Snapshot) {
  const banned = snapshot.phase === 'ChampSelect' && p.championState === 'intent'
    && !!p.championId && snapshot.draftBans?.includes(p.championId);
  const id = banned ? 0 : p.championId || 0;
  const label = banned ? uiText.workspace.banned : id ? championName(id).split('·').at(-1) : uiText.workspace.waiting;
  const position = p.position?.toLowerCase() ?? '';
  const roles = uiText.rankedEvidence.roles;
  const role = Object.hasOwn(roles, position) ? roles[position as keyof typeof roles] : roleNames[position.toUpperCase()] ?? '';
  return { id, label, role, banned };
}

export interface DraftPrepSummary {
  mismatch?: boolean;
  verified: boolean;
  keystoneName: string;
  skillOrder: string;
  items: number[];
  reference: boolean;
}

function normalizePos(pos: string | null | undefined): string {
  const p = (pos ?? '').trim().toLowerCase();
  if (p === 'middle') return 'mid';
  if (p === 'bottom') return 'adc';
  if (p === 'utility') return 'support';
  return p;
}

// Both the prep summary and the explicit rune action follow the current hero and role.
export function draftGuide(
  s: Snapshot | null,
  g: import('../../bindings/leaguepingo/internal/guides/models').State | null,
) {
  if (!s?.connected || !s.selfKey || !['ChampSelect', 'GameStart'].includes(s.phase) ||
      !g || g.scope !== [s.connectionId, s.selfKey, s.gameId || 0].join(':')) return null;
  const self = s.participants?.find(p => p.team === 'ally' && p.key === s.selfKey);
  if (!self) return null;
  const hero = heroInfo(self, s);
  if (!hero.id || !g.query.champion || g.query.champion !== hero.id) return null;
  const selfPos = normalizePos(self.position);
  const queryPos = normalizePos(g.query.position);
  if (selfPos && queryPos && selfPos !== queryPos) return null;
  const guide = g.matchup ?? g.base;
  if (!guide || guide.query.champion !== g.query.champion) return null;
  return guide;
}

export function prepSummary(
  s: Snapshot | null,
  g: import('../../bindings/leaguepingo/internal/guides/models').State | null,
): DraftPrepSummary {
  const empty: DraftPrepSummary = { verified: false, keystoneName: '', skillOrder: '', items: [], reference: false };
  const guide = draftGuide(s, g);
  if (!guide || !g || g.status !== 'ready' || g.stale || g.versionMismatch || guide.ledger?.degraded) return empty;
  const buildsReady = !guide.buildsStatus || guide.buildsStatus.state === 'ready';
  const items = buildsReady
    ? (guide.builds?.find(b => b.label === uiText.guidePanel.coreItems)?.options?.[0]?.ids?.slice(0, 4) ?? [])
    : [];
  const keystoneName = (guide.runeNames?.[0] ?? '').trim();
  const rawSkills = (guide.skills ?? []).map(k => k.trim().toUpperCase()).filter(k => ['Q', 'W', 'E'].includes(k));
  const skillOrder = rawSkills.length >= 2 ? uiText.workspace.prepSkillOrder(rawSkills[0]!, rawSkills[1]!) : '';
  const key = guide.runes?.[0];
  const tree = runeTrees.find(t => t.slots[0]?.runes.some(r => r.id === key));
  const active = s?.phase === 'ChampSelect' && s.currentRunes;
  const comparable = !!(tree && active && active.primaryStyleId && active.keystoneId);
  const verified = !!(comparable && active && active.primaryStyleId === tree?.id && active.keystoneId === key);
  return { verified, ...(comparable && !verified ? { mismatch: true } : {}), keystoneName, skillOrder, items, reference: !!g.reference };
}

// Both windows use the same checked build. Never carry advice across a swap,
// phase exit, stale cache or a guide referring to another game.
export function prepItems(s:Snapshot|null, g:import('../../bindings/leaguepingo/internal/guides/models').State|null) {
  return prepSummary(s, g).items;
}

export interface ReviewActualSummary {
  outcome: 'win' | 'loss' | 'remake' | 'pending';
  duration: string;
  allyTeamId: number | null;
  selfKda: string;
  selfChampionId: number;
  selfDamagePct: number | null;
  selfParticipationPct: number | null;
  selfItems: number[];
  allyObjectives: { dragons: number; barons: number; towers: number } | null;
  byTeamAndChamp: Map<string, MatchPlayer>;
}

export function formatKda(k: number | null | undefined, d: number | null | undefined, a: number | null | undefined) {
  if (k == null || d == null || a == null) return '';
  return `${k} / ${d} / ${a}`;
}

// Go core.ParseMatchDetail emits damageShare/goldShare/participation on a
// 0..100 percentage scale (teamShare = value * 100 / total). Never multiply by 100 again.
export function normalizePercent(value: number | null | undefined): number | null {
  if (value == null || !Number.isFinite(value) || value < 0 || value > 100) return null;
  return Math.round(value);
}

export function reviewSummary(snapshot: Snapshot | null): ReviewActualSummary | null {
  const review = snapshot?.review;
  if (!snapshot?.connected || !review || review.connectionId !== snapshot.connectionId) return null;
  if (snapshot.gameId && review.gameId !== snapshot.gameId) return null;
  const players = review.result?.players ?? [];
  const byTeamAndChamp = new Map<string, MatchPlayer>();
  for (const player of players) {
    if (player.teamId && player.summary?.championId) {
      byTeamAndChamp.set(`${player.teamId}:${player.summary.championId}`, player);
    }
  }
  const selfPart = review.participants?.find(p => p.team === 'ally' && p.key === review.selfKey);
  const targets = players.filter(p => p.target);
  const selfPlayer = targets.length === 1 ? targets[0] : undefined;
  if (!selfPlayer?.summary) {
    return {
      outcome: 'pending', duration: '', allyTeamId: null, selfKda: '', selfChampionId: selfPart?.championId ?? 0,
      selfDamagePct: null, selfParticipationPct: null, selfItems: [], allyObjectives: null, byTeamAndChamp,
    };
  }
  const sum = selfPlayer.summary;
  const outcome = isRemake(sum) ? 'remake' : sum.win === true ? 'win' : sum.win === false ? 'loss' : 'pending';
  const dur = sum.duration && sum.duration > 0
    ? `${Math.floor(sum.duration / 60)}:${String(sum.duration % 60).padStart(2, '0')}` : '';
  const allyTeam = review.result?.teams?.find(t => t.teamId === selfPlayer.teamId);
  const allyObjectives = allyTeam && allyTeam.dragons != null && allyTeam.barons != null && allyTeam.towers != null
    ? { dragons: allyTeam.dragons, barons: allyTeam.barons, towers: allyTeam.towers } : null;
  return {
    outcome,
    duration: dur,
    allyTeamId: selfPlayer.teamId || null,
    selfKda: formatKda(sum.kills, sum.deaths, sum.assists),
    selfChampionId: sum.championId || selfPart?.championId || 0,
    selfDamagePct: normalizePercent(selfPlayer.damageShare),
    selfParticipationPct: normalizePercent(selfPlayer.participation),
    selfItems: (sum.items ?? []).filter((id): id is number => typeof id === 'number' && id > 0).slice(0, 6),
    allyObjectives,
    byTeamAndChamp,
  };
}

export interface GoldDiffPoint {
  timeMs: number;
  diff: number;
}

export interface GoldDiffSeries {
  points: GoldDiffPoint[];
  maxAbs: number;
  maxTimeMs: number;
  peakLead: GoldDiffPoint | null;
  peakDeficit: GoldDiffPoint | null;
}

export function goldDiffSeries(
  timeline: MatchTimeline | null,
  detail: MatchDetail | null,
  allyTeamId: number | null,
): GoldDiffSeries {
  const frames = timeline?.frames ?? [];
  const ally = allyTeamId === 200 ? 200 : 100;
  const enemy = ally === 100 ? 200 : 100;
  const points: GoldDiffPoint[] = [];
  if (detail) {
    for (const frame of frames) {
      const a = teamGold(frame, detail, ally);
      const b = teamGold(frame, detail, enemy);
      if (a != null && b != null) points.push({ timeMs: frame.timestamp, diff: a - b });
    }
  }
  let peakLead: GoldDiffPoint | null = null;
  let peakDeficit: GoldDiffPoint | null = null;
  let maxAbs = 1000;
  for (const pt of points) {
    if (Math.abs(pt.diff) > maxAbs) maxAbs = Math.abs(pt.diff);
    if (pt.diff > 0 && (!peakLead || pt.diff > peakLead.diff)) peakLead = pt;
    if (pt.diff < 0 && (!peakDeficit || pt.diff < peakDeficit.diff)) peakDeficit = pt;
  }
  const maxTimeMs = points.at(-1)?.timeMs ?? frames.at(-1)?.timestamp ?? 0;
  return { points, maxAbs, maxTimeMs, peakLead, peakDeficit };
}
