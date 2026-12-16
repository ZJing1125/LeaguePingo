/**
 * Cross-Window Single-Source-of-Truth State Contract for LeaguePingo.
 *
 * Drives Desktop Main Window, Client Companion, and U3 In-Game HUD from one
 * canonical session state so hero swaps, privacy degradation, stage notices,
 * U3 dual-slot scheduling, combat freeze, and hold-release safety stay in sync.
 */

export type MatchStage = 'lobby' | 'select' | 'loading' | 'live' | 'review';
export type DraftSubPhase = 'ban' | 'hover' | 'pick' | 'lock' | 'last10';
export type U3ContextMode = 'roam' | 'shop';

export type U3Slot1Preference = 'auto' | 'threat' | 'self' | 'resource';
export type U3Slot2Preference = 'auto' | 'resource' | 'item' | 'matchup';

export interface ChampionPrepProfile {
  championId: number;
  championName: string;
  roleLabel: string;
  runesSummary: string;
  skillOrder: string;
  itemIds: readonly number[];
  last10Checklist: string;
  matchupTip: string;
  u3InitialRole: string;
}

export interface WorkspaceParticipant {
  key: string;
  team: 'ally' | 'enemy';
  displayName: string;
  roleLabel: string;
  championId: number;
  championName: string;
  tierLabel: string;
  winrateLabel: string;
  horseLabel: string;
  privacyHidden: boolean;
  isSelf?: boolean;
  isCore?: boolean;
  isThreat?: boolean;
  isDarkhorse?: boolean;
  draftState?: 'normal' | 'unhovered' | 'bannedHover';
}

export interface U3CaptionSlot {
  label: string;
  text: string;
  pinned: boolean;
  tone: 'ally' | 'enemy' | 'gold' | 'neutral';
}

export interface U3SchedulerState {
  context: U3ContextMode;
  inCombat: boolean;
  pendingContext: U3ContextMode | null;
  slot1Pref: U3Slot1Preference;
  slot2Pref: U3Slot2Preference;
}

export interface U3SignalInputs {
  selfRoleText: string;
  threatText: string;
  resourceText: string;
  itemText: string;
  matchupText: string;
}

export interface QuickViewBadge {
  text: string;
  tone: 'ally' | 'enemy' | 'gold';
}

/** Map raw LCU phase strings to the 5-stage desktop/companion workflow. */
export function mapLcuPhaseToMatchStage(lcuPhase: string): MatchStage {
  switch (lcuPhase) {
    case 'ChampSelect':
      return 'select';
    case 'GameStart':
      return 'loading';
    case 'InProgress':
    case 'Reconnect':
      return 'live';
    case 'WaitingForStats':
    case 'PreEndOfGame':
    case 'EndOfGame':
      return 'review';
    case 'Lobby':
    case 'Matchmaking':
    case 'ReadyCheck':
    default:
      return 'lobby';
  }
}

/** Single-monitor desktop main window sleeps during live matches while U3 leads. */
export function shouldSleepDesktopMain(stage: MatchStage, keepAwakeForMultiMonitor = false): boolean {
  return stage === 'live' && !keepAwakeForMultiMonitor;
}

/** Stage-aware non-intrusive banner for pinned player lookup tabs. */
export function derivePinnedLookupNotice(stage: MatchStage): string {
  switch (stage) {
    case 'lobby':
      return '组队大厅备战中 · 助手未打断当前玩家查询';
    case 'select':
      return '选人正在进行中 · 助手未打断当前玩家查询，客户端伴侣已同步就绪';
    case 'loading':
      return '游戏载入中 · 进入对局后主窗将自动休眠';
    case 'live':
      return '对局进行中 · U3 已在游戏内接管实时辅助';
    case 'review':
      return '上局赛后复盘已就绪 · 随时可切回查看局势演变';
  }
}

/** Avoids duplicating privacy copy like "生涯未公开 · 生涯未公开". */
export function formatParticipantMeta(p: WorkspaceParticipant): string {
  if (p.privacyHidden) {
    return `${p.roleLabel} · 生涯未公开`;
  }
  const parts = [p.roleLabel, p.tierLabel, p.winrateLabel].filter(Boolean);
  return parts.join(' · ');
}

/**
 * Atomically swaps champions between two teammates while preserving player identity,
 * role, and rank, and downgrading champion-specific stats when sample is unknown.
 */
export function swapParticipantChampions(
  participants: readonly WorkspaceParticipant[],
  keyA: string,
  keyB: string,
): WorkspaceParticipant[] {
  const next = participants.map((p) => ({ ...p }));
  const a = next.find((p) => p.key === keyA);
  const b = next.find((p) => p.key === keyB);
  if (!a || !b || a.team !== b.team) return next;

  const prevA = { championId: a.championId, championName: a.championName };
  a.championId = b.championId;
  a.championName = b.championName;
  if (!a.privacyHidden) a.winrateLabel = '本英雄样本不足';

  b.championId = prevA.championId;
  b.championName = prevA.championName;
  if (!b.privacyHidden) b.winrateLabel = '本英雄样本不足';

  return next;
}

/** Resolve unified self prep across Companion, Last-10s, Desktop Stage, and U3. */
export function resolveSelfPrep(
  participants: readonly WorkspaceParticipant[],
  registry: Readonly<Record<number, ChampionPrepProfile>>,
): ChampionPrepProfile | null {
  const self = participants.find((p) => p.isSelf);
  if (!self) return null;
  return registry[self.championId] ?? null;
}

/** Apply context switch (roam <-> shop) respecting combat freeze. */
export function applyU3ContextTransition(
  state: U3SchedulerState,
  nextContext: U3ContextMode,
): U3SchedulerState {
  if (state.inCombat) {
    return {
      ...state,
      pendingContext: nextContext === state.context ? null : nextContext,
    };
  }
  return {
    ...state,
    context: nextContext,
    pendingContext: null,
  };
}

/** Toggle combat freeze; exiting combat applies any buffered context change. */
export function setU3CombatFreeze(state: U3SchedulerState, inCombat: boolean): U3SchedulerState {
  if (inCombat) {
    return { ...state, inCombat: true };
  }
  return {
    ...state,
    inCombat: false,
    context: state.pendingContext ?? state.context,
    pendingContext: null,
  };
}

/** Resolve both independently pinnable U3 C Caption smart slots. */
export function resolveU3CaptionSlots(
  state: U3SchedulerState,
  signals: U3SignalInputs,
): [U3CaptionSlot, U3CaptionSlot] {
  const slot1: U3CaptionSlot = (() => {
    switch (state.slot1Pref) {
      case 'self':
        return { label: '本人', text: signals.selfRoleText, pinned: true, tone: 'ally' };
      case 'resource':
        return { label: '资源', text: signals.resourceText, pinned: true, tone: 'gold' };
      case 'threat':
        return { label: '威胁', text: signals.threatText, pinned: true, tone: 'enemy' };
      case 'auto':
      default:
        return { label: '威胁', text: signals.threatText, pinned: false, tone: 'enemy' };
    }
  })();

  const slot2: U3CaptionSlot = (() => {
    switch (state.slot2Pref) {
      case 'resource':
        return { label: '资源', text: signals.resourceText, pinned: true, tone: 'gold' };
      case 'item':
        return { label: '装备', text: signals.itemText, pinned: true, tone: 'gold' };
      case 'matchup':
        return { label: '对位', text: signals.matchupText, pinned: true, tone: 'neutral' };
      case 'auto':
      default:
        return state.context === 'shop'
          ? { label: '装备', text: signals.itemText, pinned: false, tone: 'gold' }
          : { label: '资源', text: signals.resourceText, pinned: false, tone: 'gold' };
    }
  })();

  return [slot1, slot2];
}

/** Controlled single-badge resolution for U3 Quick View stress states. */
export function resolveQuickViewBadge(p: WorkspaceParticipant): QuickViewBadge | null {
  if (p.isSelf) {
    if (p.isDarkhorse) return { text: '我 · 黑马', tone: 'gold' };
    if (p.isCore) return { text: '我 · 核心', tone: 'ally' };
    return { text: '我', tone: 'ally' };
  }
  if (p.team === 'enemy') {
    if (p.isThreat && p.isCore) return { text: '核心 · 威胁', tone: 'enemy' };
    if (p.isThreat) return { text: '威胁', tone: 'enemy' };
    if (p.isCore && p.isDarkhorse) return { text: '黑马→核心', tone: 'gold' };
    if (p.isDarkhorse) return { text: '黑马', tone: 'gold' };
    if (p.isCore) return { text: '核心', tone: 'enemy' };
    return null;
  }
  if (p.isCore) return { text: '核心', tone: 'ally' };
  if (p.isDarkhorse) return { text: '黑马', tone: 'gold' };
  return null;
}

/**
 * Safe hold-state machine for Quick View.
 * Guarantees any pointerup/pointercancel/blur/visibility loss immediately retracts Quick View.
 */
export function createHoldController() {
  let activeSource: string | null = null;
  return {
    isHeld: () => activeSource !== null,
    activeSource: () => activeSource,
    press(source: string): boolean {
      if (activeSource !== null) return false;
      activeSource = source;
      return true;
    },
    release(source: string): boolean {
      if (activeSource !== source) return false;
      activeSource = null;
      return true;
    },
    forceRelease(): boolean {
      if (activeSource === null) return false;
      activeSource = null;
      return true;
    },
  };
}
