import type { Snapshot, MatchTimeline } from '../../../bindings/leaguepingo/internal/core/models';
import type { State as GuideState } from '../../../bindings/leaguepingo/internal/guides/models';
import type { LiveSnapshot } from '../../composables/useLiveGame';
import { championName } from '../../gameAssets';
import { scoutStats } from '../../scoutStats';
import { goldDiffSeries, reviewSummary } from '../../design/workspace';
import { uiText } from '../../uiText';
import type {
  DynamicBuildPlanDTO,
  HextechTriageDTO,
  ObjectiveTimerDTO,
  PersonalCoachDTO,
  PostGameNarrativeDTO,
  SituationAssessmentDTO,
  TacticalRosterDTO,
  TacticalSeatDTO,
  V2AnalysisBundle,
} from '../contracts/analysisEngine';

const v2Copy = () => uiText.v2;

export function buildV2AnalysisBundle(
  snapshot: Snapshot | null,
  live: LiveSnapshot | null,
  guide: GuideState | null,
  timeline: MatchTimeline | null,
): V2AnalysisBundle {
  return {
    situation: adaptSituation(live),
    roster: adaptRoster(snapshot),
    personal: adaptPersonal(snapshot, live),
    build: adaptBuildPlan(live, guide),
    objectives: adaptObjectives(live),
    hextech: adaptHextech(snapshot, guide),
    narrative: adaptNarrative(snapshot, timeline),
  };
}

function adaptSituation(live: LiveSnapshot | null): SituationAssessmentDTO {
  const c = v2Copy().analysis;
  if (!live || live.status !== 'active') {
    return {
      availability: 'warming_up',
      gameTimeSec: 0,
      band: null,
      trend: null,
      primaryReason: c.situationWarming,
      dimensions: [
        { key: 'development', availability: 'warming_up', headline: c.dimWaiting, summary: c.dimDevHint, facts: [] },
        { key: 'combat', availability: 'warming_up', headline: c.dimWaiting, summary: c.dimCombatHint, facts: [] },
        { key: 'objectives', availability: 'unverified_rule', headline: c.dimRulesUnverified, summary: c.dimObjHint, facts: [] },
        { key: 'scaling', availability: 'warming_up', headline: c.dimWaiting, summary: c.dimScaleHint, facts: [] },
        { key: 'structure', availability: 'warming_up', headline: c.dimWaiting, summary: c.dimStructHint, facts: [] },
      ],
    };
  }
  const timerState = live.rulesStatus === 'configured' ? 'verified' : 'unverified_rule';
  const activeTimers = live.timers.filter(t => ['upcoming', 'respawning', 'alive'].includes(t.state));
  return {
    availability: 'warming_up',
    gameTimeSec: live.gameTimeSec,
    band: null,
    trend: null,
    primaryReason: c.liveSamplingActive(Math.floor(live.gameTimeSec / 60)),
    dimensions: [
      { key: 'development', availability: 'warming_up', headline: c.dimSampling, summary: c.dimDevHint, facts: [] },
      { key: 'combat', availability: 'warming_up', headline: c.dimSampling, summary: c.dimCombatHint, facts: [] },
      {
        key: 'objectives',
        availability: timerState,
        headline: timerState === 'verified' ? c.dimObjReady(activeTimers.length) : c.dimRulesUnverified,
        summary: c.dimObjHint,
        facts: activeTimers.slice(0, 3).map(t => ({
          label: t.label,
          allyValue: t.state === 'alive' ? uiText.liveHUD.alive : uiText.liveHUD.countdown(t.remainingSec),
          enemyValue: t.urgent ? c.urgentTag : c.normalTag,
        })),
      },
      { key: 'scaling', availability: 'warming_up', headline: c.dimSampling, summary: c.dimScaleHint, facts: [] },
      { key: 'structure', availability: 'warming_up', headline: c.dimSampling, summary: c.dimStructHint, facts: [] },
    ],
  };
}

function adaptRoster(snapshot: Snapshot | null): TacticalRosterDTO {
  const participants = snapshot?.participants ?? [];
  if (!participants.length) {
    return { availability: 'warming_up', coreResolution: 'opening_only', seats: [] };
  }
  const seats: TacticalSeatDTO[] = participants.map((p, idx) => {
    const stats = scoutStats(p, snapshot?.scoutQueue ?? 0);
    const horse = stats.analysis?.grade ? stats.analysis.grade : null;
    return {
      seatIndex: idx,
      team: p.team === 'enemy' ? 'enemy' : 'ally',
      championId: p.championId ?? 0,
      championName: p.championId ? championName(p.championId).split('·').at(-1) ?? '' : uiText.workspace.waiting,
      isSelf: p.key === snapshot?.selfKey,
      openingHorseTier: p.privacyState === 'private' ? null : horse,
      liveRole: 'neutral',
      winRouteTag: null,
      statusNote: p.privacyState === 'private' ? uiText.workspace.private : (horse ?? uiText.v2.common.pending),
      lastObservedSec: null,
    };
  });
  return { availability: 'verified', coreResolution: 'opening_only', seats };
}

function adaptPersonal(snapshot: Snapshot | null, live: LiveSnapshot | null): PersonalCoachDTO {
  const c = v2Copy().analysis;
  const self = snapshot?.participants?.find(p => p.key === snapshot.selfKey);
  const hero = self?.championId ? championName(self.championId).split('·').at(-1) : '';
  if (!live || live.status !== 'active') {
    return {
      availability: 'warming_up',
      dutyLabel: hero ? c.selfHeroDuty(hero) : c.selfPendingDuty,
      tone: 'steady',
      feedbackLine: c.personalWaiting,
      nextFocusLine: null,
    };
  }
  return {
    availability: 'warming_up',
    dutyLabel: hero ? c.selfHeroDuty(hero) : c.selfPendingDuty,
    tone: 'steady',
    feedbackLine: c.personalLiveActive,
    nextFocusLine: live.buildAdvice?.suggestions?.[0]
      ? c.nextItemFocus(live.buildAdvice.suggestions[0].name)
      : null,
  };
}

function adaptBuildPlan(live: LiveSnapshot | null, guide: GuideState | null): DynamicBuildPlanDTO {
  const advice = live?.buildAdvice;
  if (!live || !advice || advice.status !== 'ready' || !advice.suggestions?.length) {
    return {
      status: advice?.status === 'complete'
        ? 'complete'
        : advice?.status === 'mismatch'
          ? 'version_mismatch'
          : 'warming_up',
      inShopContext: false,
      playerGold: live?.playerGold ?? null,
      recommended: null,
      baselineOriginal: null,
      historyLog: [],
    };
  }
  const first = live.buildAdvice.suggestions[0]!;
  const gold = live.playerGold ?? null;
  const gap = gold != null ? Math.max(0, first.remainingGold - gold) : first.remainingGold;
  return {
    status: 'ready',
    inShopContext: false,
    playerGold: gold,
    recommended: {
      itemId: first.itemId,
      itemName: first.name,
      sourceScope: live.modeKind === 'hextech_aram' ? 'cn_hextech_aram' : 'kr_ranked',
      patchVersion: guide?.query?.patch ?? '',
      totalGold: first.remainingGold + first.ownedCredit,
      ownedComponentIds: [],
      ownedCreditGold: first.ownedCredit,
      remainingGold: gap,
      wastedGoldOnSwitch: 0,
      affordableNow: gold != null && gold >= first.remainingGold,
      rationale: live.buildAdvice.reference ? uiText.liveHUD.reference : uiText.liveHUD.core,
    },
    baselineOriginal: null,
    historyLog: [],
  };
}

function adaptObjectives(live: LiveSnapshot | null): ObjectiveTimerDTO[] {
  if (!live) return [];
  const verified = live.rulesStatus === 'configured';
  return live.timers.map(t => ({
    key: t.key,
    label: t.label,
    rulesStatus: verified ? 'verified' : 'unverified',
    state: (t.state as ObjectiveTimerDTO['state']) || 'upcoming',
    remainingSec: t.remainingSec,
    urgent: t.urgent,
    rolePriorityScore: t.urgent ? 100 : 50,
    mechanismNote: null,
  }));
}

function adaptHextech(snapshot: Snapshot | null, guide: GuideState | null): HextechTriageDTO {
  const isMayhem = snapshot?.queueId === 2400 || guide?.query?.mode === 'mayhem';
  return {
    detectionMode: isMayhem ? 'manual_triage_only' : 'inactive',
    ownedAugmentIds: [],
    currentChoices: [],
  };
}

function adaptNarrative(snapshot: Snapshot | null, timeline: MatchTimeline | null): PostGameNarrativeDTO | null {
  const rev = snapshot?.review;
  const sum = reviewSummary(snapshot);
  if (!rev || !sum || sum.outcome === 'pending') return null;

  const series = goldDiffSeries(timeline, rev.result ?? null, sum.allyTeamId);
  const turningPoints: import('../contracts/analysisEngine').ReviewTurningPointDTO[] = [];
  const c = v2Copy().analysis;
  if (series.peakLead) {
    turningPoints.push({
      gameTimeSec: Math.round(series.peakLead.timeMs / 1000),
      kind: 'objective_swing',
      headline: c.turnPeakLead,
      frozenEvidenceNote: c.turnGoldFact(series.peakLead.diff),
      allyGoldDiff: series.peakLead.diff,
    });
  }
  if (series.peakDeficit) {
    turningPoints.push({
      gameTimeSec: Math.round(series.peakDeficit.timeMs / 1000),
      kind: 'momentum_reversed',
      headline: c.turnPeakDeficit,
      frozenEvidenceNote: c.turnGoldFact(series.peakDeficit.diff),
      allyGoldDiff: series.peakDeficit.diff,
    });
  }

  const highlights: string[] = [];
  if (sum.selfDamagePct != null && sum.selfDamagePct >= 25) {
    highlights.push(c.highlightDamage(sum.selfDamagePct));
  }
  if (sum.selfParticipationPct != null && sum.selfParticipationPct >= 60) {
    highlights.push(c.highlightParticipation(sum.selfParticipationPct));
  }
  if (!highlights.length && sum.selfKda) {
    highlights.push(c.highlightKda(sum.selfKda));
  }

  const expectationVsActual = (rev.participants ?? []).map(p => {
    const teamId = p.team === 'ally' ? sum.allyTeamId : (sum.allyTeamId === 100 ? 200 : 100);
    const actual = teamId && p.championId ? sum.byTeamAndChamp.get(`${teamId}:${p.championId}`) : undefined;
    const kdaStr = actual?.summary
      ? `${actual.summary.kills ?? 0} / ${actual.summary.deaths ?? 0} / ${actual.summary.assists ?? 0}`
      : '—';
    return {
      participantKey: p.key,
      championId: p.championId ?? 0,
      team: (p.team === 'enemy' ? 'enemy' : 'ally') as 'ally' | 'enemy',
      isSelf: p.key === rev.selfKey,
      openingExpectation: p.teamRating?.label || (p.privacyState === 'private' ? uiText.workspace.private : '—'),
      actualOutcomeTag: actual?.summary?.win ? uiText.v2.archive.win : uiText.v2.archive.loss,
      factualMetric: kdaStr,
    };
  });

  return {
    gameId: rev.gameId,
    turningPoints,
    expectationVsActual,
    personalHighlights: highlights,
    personalWatchpoints: [],
  };
}
