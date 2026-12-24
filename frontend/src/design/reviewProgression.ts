import type {
  MatchDetail,
  MatchPlayer,
  MatchTimeline,
  Participant,
} from '../../bindings/leaguepingo/internal/core/models';
import { scoutStats } from '../scoutStats';
import { uiText } from '../uiText';
import type { GoldDiffSeries } from './workspace';

export interface TeamComparison {
  allyKills: number | null;
  enemyKills: number | null;
  allyGold: number | null;
  enemyGold: number | null;
  allyDamage: number | null;
  enemyDamage: number | null;
  allyDragons: number | null;
  enemyDragons: number | null;
  allyBarons: number | null;
  enemyBarons: number | null;
  allyTowers: number | null;
  enemyTowers: number | null;
}

export interface ReviewHighlight {
  kind: 'positive' | 'watch';
  text: string;
}

export interface ReviewTimelineMilestone {
  timeMs: number;
  side: 'ally' | 'enemy' | 'neutral';
  category: 'objective' | 'structure' | 'swing';
  label: string;
}

export interface ExpectationContrast {
  key: string;
  championId: number;
  preScore: number | null;
  actualDamagePct: number | null;
  actualParticipationPct: number | null;
  tag: 'delivered' | 'darkhorse' | 'none';
}

function sumField(players: MatchPlayer[], pick: (p: MatchPlayer) => number | null | undefined): number | null {
  if (players.length !== 5) return null;
  let total = 0;
  for (const p of players) {
    const v = pick(p);
    if (v == null || !Number.isFinite(v)) return null;
    total += v;
  }
  return total;
}

export function buildTeamComparison(detail: MatchDetail | null | undefined, allyTeamId: number | null): TeamComparison | null {
  if (!detail || !allyTeamId) return null;
  const enemyTeamId = allyTeamId === 100 ? 200 : 100;
  const players = detail.players ?? [];
  const allies = players.filter(p => p.teamId === allyTeamId);
  const enemies = players.filter(p => p.teamId === enemyTeamId);
  const allyTeam = detail.teams?.find(t => t.teamId === allyTeamId);
  const enemyTeam = detail.teams?.find(t => t.teamId === enemyTeamId);
  return {
    allyKills: sumField(allies, p => p.summary?.kills),
    enemyKills: sumField(enemies, p => p.summary?.kills),
    allyGold: sumField(allies, p => p.summary?.gold),
    enemyGold: sumField(enemies, p => p.summary?.gold),
    allyDamage: sumField(allies, p => p.summary?.damage),
    enemyDamage: sumField(enemies, p => p.summary?.damage),
    allyDragons: allyTeam?.dragons ?? null,
    enemyDragons: enemyTeam?.dragons ?? null,
    allyBarons: allyTeam?.barons ?? null,
    enemyBarons: enemyTeam?.barons ?? null,
    allyTowers: allyTeam?.towers ?? null,
    enemyTowers: enemyTeam?.towers ?? null,
  };
}

export function buildPersonalHighlights(
  detail: MatchDetail | null | undefined,
  allyTeamId: number | null,
  goldSeries?: GoldDiffSeries | null,
): ReviewHighlight[] {
  if (!detail || !allyTeamId) return [];
  const copy = uiText.workspace;
  const players = detail.players ?? [];
  const allies = players.filter(p => p.teamId === allyTeamId);
  const targets = allies.filter(p => p.target);
  if (targets.length !== 1) return [];
  const self = targets[0]!;
  const sum = self.summary;
  if (!sum) return [];

  const list: ReviewHighlight[] = [];
  if (self.damageShare != null) {
    const pct = Math.round(self.damageShare * 100);
    const higher = allies.filter(p => p !== self && (p.damageShare ?? -1) > self.damageShare!).length;
    if (higher === 0 && allies.length === 5 && pct >= 22) {
      list.push({ kind: 'positive', text: copy.reviewHighlightTopDamage(pct) });
    } else if (pct >= 25) {
      list.push({ kind: 'positive', text: copy.reviewHighlightStrongDamage(pct) });
    }
  }
  if (self.participation != null) {
    const pct = Math.round(self.participation * 100);
    if (pct >= 65) list.push({ kind: 'positive', text: copy.reviewHighlightHighKP(pct) });
    else if (pct > 0 && pct <= 35 && (sum.duration ?? 0) >= 900) {
      list.push({ kind: 'watch', text: copy.reviewWatchLowKP(pct) });
    }
  }
  if (sum.deaths != null && sum.kills != null && sum.assists != null) {
    if (sum.deaths === 0 && sum.kills + sum.assists > 0) {
      list.push({ kind: 'positive', text: copy.reviewHighlightZeroDeath });
    } else if (sum.deaths <= 2 && (sum.duration ?? 0) >= 900) {
      list.push({ kind: 'positive', text: copy.reviewHighlightLowDeath(sum.deaths) });
    } else if (sum.deaths >= 7) {
      list.push({ kind: 'watch', text: copy.reviewWatchHighDeath(sum.deaths) });
    }
  }
  if (goldSeries?.peakLead && goldSeries.peakDeficit && goldSeries.peakLead.diff >= 2000 && goldSeries.peakDeficit.diff <= -2000) {
    list.push({ kind: 'watch', text: copy.reviewWatchSwing });
  }
  return list.slice(0, 4);
}

export function buildExpectationContrasts(
  participants: Participant[] | null | undefined,
  byTeamAndChamp: Map<string, MatchPlayer>,
  allyTeamId: number | null,
  scoutQueue: number,
): Map<string, ExpectationContrast> {
  const result = new Map<string, ExpectationContrast>();
  if (!allyTeamId || !participants?.length) return result;
  const allies = participants.filter(p => p.team === 'ally');
  const scored: Array<{ key: string; champId: number; preScore: number | null; dmgPct: number | null; kpPct: number | null }> = [];
  for (const p of allies) {
    const champId = p.championId || 0;
    const actual = champId ? byTeamAndChamp.get(`${allyTeamId}:${champId}`) : undefined;
    const stats = p.identityState === 'known' && p.privacyState !== 'private' ? scoutStats(p, scoutQueue) : null;
    const preScore = stats?.analysis?.score ?? null;
    const dmgPct = actual?.damageShare != null ? Math.round(actual.damageShare * 100) : null;
    const kpPct = actual?.participation != null ? Math.round(actual.participation * 100) : null;
    scored.push({ key: p.key, champId, preScore, dmgPct, kpPct });
  }
  const knownScores = scored.filter(s => s.preScore != null).map(s => s.preScore!);
  const topPre = knownScores.length >= 3 ? Math.max(...knownScores) : null;
  const knownDmg = scored.filter(s => s.dmgPct != null).map(s => s.dmgPct!);
  const topDmg = knownDmg.length >= 4 ? Math.max(...knownDmg) : null;

  for (const s of scored) {
    let tag: ExpectationContrast['tag'] = 'none';
    if (topPre != null && topDmg != null && s.preScore != null && s.dmgPct != null) {
      const strongActual = s.dmgPct === topDmg && s.dmgPct >= 24;
      if (strongActual && s.preScore >= topPre - 3) tag = 'delivered';
      else if (strongActual && s.preScore <= topPre - 8) tag = 'darkhorse';
    }
    result.set(s.key, {
      key: s.key,
      championId: s.champId,
      preScore: s.preScore,
      actualDamagePct: s.dmgPct,
      actualParticipationPct: s.kpPct,
      tag,
    });
  }
  return result;
}

export function buildTimelineMilestones(
  timeline: MatchTimeline | null,
  detail: MatchDetail | null | undefined,
  allyTeamId: number | null,
  goldSeries: GoldDiffSeries,
): ReviewTimelineMilestone[] {
  if (!timeline || !allyTeamId) return [];
  const copy = uiText.workspace;
  const playerTeam = new Map<number, number>();
  for (const p of detail?.players ?? []) {
    if (p.participantId && p.teamId) playerTeam.set(p.participantId, p.teamId);
  }
  const milestones: ReviewTimelineMilestone[] = [];
  let firstTowerSeen = false;

  for (const ev of timeline.events ?? []) {
    const t = ev.timestamp ?? 0;
    if (ev.type === 'ELITE_MONSTER_KILL' && ev.monster) {
      const team = ev.teamId || playerTeam.get(ev.killerId) || 0;
      const side: ReviewTimelineMilestone['side'] = team === allyTeamId ? 'ally' : team ? 'enemy' : 'neutral';
      const monsterLabel = copy.reviewMonsters[ev.monster as keyof typeof copy.reviewMonsters];
      if (monsterLabel) {
        milestones.push({
          timeMs: t,
          side,
          category: 'objective',
          label: `${side === 'ally' ? uiText.common.ally : side === 'enemy' ? uiText.common.enemy : ''}${side === 'neutral' ? '' : '拿下'}${monsterLabel}`,
        });
      }
    } else if (ev.type === 'BUILDING_KILL' && ev.building) {
      // In Riot timeline, teamId on BUILDING_KILL is the destroyed building's owner team.
      const killerTeam = playerTeam.get(ev.killerId) || (ev.teamId === 100 ? 200 : ev.teamId === 200 ? 100 : 0);
      const side: ReviewTimelineMilestone['side'] = killerTeam === allyTeamId ? 'ally' : killerTeam ? 'enemy' : 'neutral';
      if (ev.building === 'INHIBITOR_BUILDING') {
        milestones.push({
          timeMs: t,
          side,
          category: 'structure',
          label: side === 'ally' ? copy.reviewAllyInhib : side === 'enemy' ? copy.reviewEnemyInhib : copy.reviewInhib,
        });
      } else if (ev.building === 'TOWER_BUILDING' && !firstTowerSeen) {
        firstTowerSeen = true;
        milestones.push({
          timeMs: t,
          side,
          category: 'structure',
          label: side === 'ally' ? copy.reviewAllyFirstTower : side === 'enemy' ? copy.reviewEnemyFirstTower : copy.reviewFirstTower,
        });
      }
    }
  }

  // Detect major gold lead reversal (> 1500g swing across zero line) from real timeline frames.
  const pts = goldSeries.points;
  for (let i = 1; i < pts.length; i++) {
    const prev = pts[i - 1]!;
    const cur = pts[i]!;
    if ((prev.diff <= -1000 && cur.diff >= 500) || (prev.diff < 0 && cur.diff >= 1500)) {
      milestones.push({ timeMs: cur.timeMs, side: 'ally', category: 'swing', label: copy.reviewGoldFlipAlly });
      break;
    }
    if ((prev.diff >= 1000 && cur.diff <= -500) || (prev.diff > 0 && cur.diff <= -1500)) {
      milestones.push({ timeMs: cur.timeMs, side: 'enemy', category: 'swing', label: copy.reviewGoldFlipEnemy });
      break;
    }
  }

  milestones.sort((a, b) => a.timeMs - b.timeMs);
  return milestones.slice(0, 12);
}
