import { describe, expect, it } from 'vitest';
import {
  DESKTOP_BREAKPOINTS,
  FORMAL_HOTKEY_POLICY,
  U3_GEOMETRY,
  resolveDesktopRailMode,
} from '../../src/design/tokens';
import {
  applyU3ContextTransition,
  createHoldController,
  derivePinnedLookupNotice,
  formatParticipantMeta,
  mapLcuPhaseToMatchStage,
  resolveQuickViewBadge,
  resolveSelfPrep,
  resolveU3CaptionSlots,
  setU3CombatFreeze,
  shouldSleepDesktopMain,
  swapParticipantChampions,
  type ChampionPrepProfile,
  type U3SchedulerState,
  type WorkspaceParticipant,
} from '../../src/design/matchWorkspaceContract';
import { formatKda, goldDiffSeries, reviewSummary } from '../../src/design/workspace';
import type { MatchDetail, MatchTimeline, Snapshot } from '../../bindings/leaguepingo/internal/core/models';

const PREP_REGISTRY: Record<number, ChampionPrepProfile> = {
  103: {
    championId: 103,
    championName: '阿狸',
    roleLabel: '中单',
    runesSummary: '电刑 · 终极猎人',
    skillOrder: '主 Q 副 W',
    itemIds: [6655, 3020, 4645, 3157],
    last10Checklist: '点燃/闪现 · 终极猎人 · 多兰戒',
    matchupTip: '保留魅惑反手',
    u3InitialRole: '节奏核心',
  },
  51: {
    championId: 51,
    championName: '凯特琳',
    roleLabel: '下路',
    runesSummary: '迅捷步法 · 致命一击',
    skillOrder: '主 Q 副 W',
    itemIds: [6676, 3031, 3094, 3157],
    last10Checklist: '治疗/闪现 · 迅捷步法 · 多兰之刃',
    matchupTip: '抢二压塔镀层',
    u3InitialRole: '主要输出',
  },
};

const BASE_ROSTER: WorkspaceParticipant[] = [
  {
    key: 'self-mid',
    team: 'ally',
    displayName: '云上拾星',
    roleLabel: '中单',
    championId: 103,
    championName: '阿狸',
    tierLabel: '翡翠 I',
    winrateLabel: '69% (16场)',
    horseLabel: '上等马',
    privacyHidden: false,
    isSelf: true,
  },
  {
    key: 'ally-bot',
    team: 'ally',
    displayName: '晴日放映室',
    roleLabel: '下路',
    championId: 51,
    championName: '凯特琳',
    tierLabel: '钻石 III',
    winrateLabel: '72% (25场)',
    horseLabel: '千里马',
    privacyHidden: false,
    isCore: true,
  },
  {
    key: 'ally-sup',
    team: 'ally',
    displayName: '未知玩家',
    roleLabel: '辅助',
    championId: 412,
    championName: '锤石',
    tierLabel: '',
    winrateLabel: '',
    horseLabel: '未评级',
    privacyHidden: true,
  },
];

describe('design tokens & invariants', () => {
  it('locks U3 HUD geometry and forbids backdrop-filter', () => {
    expect(U3_GEOMETRY.captionTopPercent).toBe(19);
    expect(U3_GEOMETRY.captionLeftPercent).toBe(1.4);
    expect(U3_GEOMETRY.quickViewWidthCqw).toBe(58);
    expect(U3_GEOMETRY.allowBackdropBlur).toBe(false);
  });

  it('collapses desktop rail progressively for 880x620 small windows', () => {
    expect(resolveDesktopRailMode(1280)).toBe('full');
    expect(resolveDesktopRailMode(880)).toBe('compact');
    expect(resolveDesktopRailMode(640)).toBe('minimal');
    expect(DESKTOP_BREAKPOINTS.compactRailWidthPx).toBeLessThanOrEqual(70);
  });

  it('does not default formal hold hotkey to Space and warns on Space conflict', () => {
    expect(FORMAL_HOTKEY_POLICY.defaultHoldKey).not.toBe('Space');
    expect(FORMAL_HOTKEY_POLICY.conflictMessage('Space')).toContain('视角回中');
    expect(FORMAL_HOTKEY_POLICY.conflictMessage('Backquote')).toBeNull();
  });
});

describe('cross-window match workspace contract', () => {
  it('syncs self champion prep atomically after hero swap without corrupting identity', () => {
    const swapped = swapParticipantChampions(BASE_ROSTER, 'self-mid', 'ally-bot');
    const self = swapped.find((p) => p.isSelf)!;
    expect(self.displayName).toBe('云上拾星');
    expect(self.championId).toBe(51);
    expect(self.championName).toBe('凯特琳');
    expect(self.winrateLabel).toBe('本英雄样本不足');

    const prep = resolveSelfPrep(swapped, PREP_REGISTRY);
    expect(prep?.championName).toBe('凯特琳');
    expect(prep?.last10Checklist).toContain('多兰之刃');
    expect(prep?.u3InitialRole).toBe('主要输出');
  });

  it('formats hidden privacy profiles without duplicate copy', () => {
    const meta = formatParticipantMeta(BASE_ROSTER[2]);
    expect(meta).toBe('辅助 · 生涯未公开');
    expect(meta).not.toContain('生涯未公开 · 生涯未公开');
  });

  it('derives stage-aware lookup notices and single-monitor sleep state', () => {
    expect(mapLcuPhaseToMatchStage('ChampSelect')).toBe('select');
    expect(mapLcuPhaseToMatchStage('InProgress')).toBe('live');
    expect(mapLcuPhaseToMatchStage('EndOfGame')).toBe('review');

    expect(shouldSleepDesktopMain('live', false)).toBe(true);
    expect(shouldSleepDesktopMain('live', true)).toBe(false);
    expect(shouldSleepDesktopMain('review', false)).toBe(false);

    expect(derivePinnedLookupNotice('review')).toContain('赛后复盘');
    expect(derivePinnedLookupNotice('review')).not.toContain('选人正在进行中');
  });

  it('supports independent pinning for both U3 smart slots and combat freeze buffering', () => {
    const signals = {
      selfRoleText: '阿狸 · 节奏核心',
      threatText: '劫两件套成型',
      resourceText: '大龙 00:48',
      itemText: '中娅沙漏 · 差 600 金',
      matchupText: '留魅惑反手',
    };

    let scheduler: U3SchedulerState = {
      context: 'roam',
      inCombat: false,
      pendingContext: null,
      slot1Pref: 'auto',
      slot2Pref: 'auto',
    };

    // Default roam -> Threat + Resource
    expect(resolveU3CaptionSlots(scheduler, signals).map((s) => s.label)).toEqual(['威胁', '资源']);

    // Combat freeze defers shop switch until combat ends
    scheduler = setU3CombatFreeze(scheduler, true);
    scheduler = applyU3ContextTransition(scheduler, 'shop');
    expect(scheduler.context).toBe('roam');
    expect(scheduler.pendingContext).toBe('shop');
    expect(resolveU3CaptionSlots(scheduler, signals)[1].label).toBe('资源');

    scheduler = setU3CombatFreeze(scheduler, false);
    expect(scheduler.context).toBe('shop');
    expect(resolveU3CaptionSlots(scheduler, signals)[1].label).toBe('装备');

    // Independent pinning on both slots overrides auto scheduling
    scheduler = { ...scheduler, slot1Pref: 'self', slot2Pref: 'resource' };
    const [s1, s2] = resolveU3CaptionSlots(scheduler, signals);
    expect(s1).toMatchObject({ label: '本人', pinned: true });
    expect(s2).toMatchObject({ label: '资源', pinned: true });
  });

  it('merges overlapping U3 Quick View stress badges without crowding', () => {
    expect(resolveQuickViewBadge({ ...BASE_ROSTER[0], isDarkhorse: true })?.text).toBe('我 · 黑马');
    expect(resolveQuickViewBadge({ ...BASE_ROSTER[0], isCore: true })?.text).toBe('我 · 核心');
    expect(
      resolveQuickViewBadge({
        ...BASE_ROSTER[1],
        team: 'enemy',
        isCore: true,
        isThreat: true,
      })?.text,
    ).toBe('核心 · 威胁');
    expect(
      resolveQuickViewBadge({
        ...BASE_ROSTER[1],
        team: 'enemy',
        isCore: true,
        isDarkhorse: true,
      })?.text,
    ).toBe('黑马→核心');
  });

  it('guarantees Quick View release on normal release or abnormal blur/pointercancel', () => {
    const hold = createHoldController();
    expect(hold.press('ptr:1')).toBe(true);
    expect(hold.isHeld()).toBe(true);
    // Unrelated key release cannot corrupt active pointer hold
    expect(hold.release('Backquote')).toBe(false);
    expect(hold.isHeld()).toBe(true);
    // Abnormal blur / pointercancel force-releases immediately
    expect(hold.forceRelease()).toBe(true);
    expect(hold.isHeld()).toBe(false);
  });

  it('extracts factual post-game review summary and rejects mismatched game scope', () => {
    expect(formatKda(8, 4, 11)).toBe('8 / 4 / 11');
    expect(formatKda(null, 4, 11)).toBe('');

    const snap = {
      connected: true,
      connectionId: 3,
      gameId: 42,
      review: {
        connectionId: 3,
        gameId: 42,
        selfKey: 'slot2',
        scoutQueue: 420,
        state: 'ready',
        participants: [{ key: 'slot2', team: 'ally', championId: 103 }],
        result: {
          players: [{
            participantId: 3,
            displayName: '云上拾星',
            teamId: 100,
            target: true,
            damageShare: 31.2,
            participation: 78.4,
            summary: { championId: 103, win: true, earlyEnd: false, kills: 8, deaths: 4, assists: 11, duration: 1938, items: [6655, 3157, 0] },
          }],
          teams: [{ teamId: 100, dragons: 2, barons: 1, towers: 7 }],
        },
      },
    } as unknown as Snapshot;

    const sum = reviewSummary(snap);
    expect(sum).not.toBeNull();
    expect(sum?.outcome).toBe('win');
    expect(sum?.duration).toBe('32:18');
    expect(sum?.selfKda).toBe('8 / 4 / 11');
    expect(sum?.selfDamagePct).toBe(31);
    expect(sum?.selfParticipationPct).toBe(78);
    expect(sum?.selfItems).toEqual([6655, 3157]);
    expect(sum?.allyObjectives).toEqual({ dragons: 2, barons: 1, towers: 7 });

    const player = snap.review!.result!.players![0]!;
    Object.assign(player.summary, { earlyEnd:true, win:false, duration:300 });
    expect(reviewSummary(snap)?.outcome).toBe('remake');
    for (const duration of [301,600,null]) {
      Object.assign(player.summary,{duration});
      expect(reviewSummary(snap)?.outcome).toBe('loss');
    }
    player.target = false;
    expect(reviewSummary(snap)?.outcome).toBe('pending');
    // Mismatched gameId must not leak old review into a new game
    expect(reviewSummary({ ...snap, gameId: 99 } as Snapshot)).toBeNull();
  });

  it('computes signed ally gold diff series with peak lead and deficit from real 5v5 frames', () => {
    const players = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10].map((id) => ({
      participantId: id,
      teamId: id <= 5 ? 100 : 200,
    }));
    const detail = { players, partial: false } as unknown as MatchDetail;
    const framePlayers = (allyEach: number, enemyEach: number) =>
      players.map((p) => ({ participantId: p.participantId, gold: p.teamId === 100 ? allyEach : enemyEach }));
    const tl = {
      frames: [
        { timestamp: 0, players: framePlayers(500, 500) },
        { timestamp: 600000, players: framePlayers(2400, 2160) },
        { timestamp: 1200000, players: framePlayers(4000, 4360) },
      ],
    } as unknown as MatchTimeline;
    const s = goldDiffSeries(tl, detail, 100);
    expect(s.points).toEqual([
      { timeMs: 0, diff: 0 },
      { timeMs: 600000, diff: 1200 },
      { timeMs: 1200000, diff: -1800 },
    ]);
    expect(s.peakLead).toEqual({ timeMs: 600000, diff: 1200 });
    expect(s.peakDeficit).toEqual({ timeMs: 1200000, diff: -1800 });
    expect(s.maxAbs).toBe(1800);

    // Partial (<5v5) detail must NOT fabricate team gold totals.
    const partial = { players: players.slice(0, 2), partial: true } as unknown as MatchDetail;
    expect(goldDiffSeries(tl, partial, 100).points).toEqual([]);
  });
});

import { focusGroup } from '../../src/design/focusEntries';

it('merges the repeated killer without promoting a threat or an opening candidate',()=>{
  const same=focusGroup('push:136,238b,51e',238);
  expect(same.heroes.map(h=>h.id)).toEqual([238,136,51]);
  expect(same.heroes[0]?.surprise).toBe(true);
  expect(same.count).toBe(2);
  expect(focusGroup('push:136',238).count).toBe(1);
  expect(focusGroup('seed3:136',238).count).toBe(0);
  expect(focusGroup('').heroes).toEqual([]);
});
