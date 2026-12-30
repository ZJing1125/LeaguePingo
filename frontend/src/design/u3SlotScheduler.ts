import { coreBalance } from './coreBalance';
import type { LiveSnapshot } from '../composables/useLiveGame';
import type { CaptionSlotPin, CaptionSlotPrefs } from './captionPreferences';

export type CaptionSlotKind = 'resource' | 'threat' | 'item';

export interface ResourceSlot {
  kind: 'resource';
  factKey: string;
  timer: LiveSnapshot['timers'][number];
}

export interface ThreatSlot {
  kind: 'threat';
  factKey: string;
  repeatedKiller?: number;
  coreId?: number;
  feedback: 'repeated' | 'deaths' | 'core';
  expiresAtMs: number;
}

export interface ItemSlot {
  kind: 'item';
  factKey: string;
  reference: boolean;
  suggestion: LiveSnapshot['buildAdvice']['suggestions'][number];
}

export type ResolvedCaptionSlot = ResourceSlot | ThreatSlot | ItemSlot;
export type CaptionSlotPair = [ResolvedCaptionSlot | undefined, ResolvedCaptionSlot | undefined];

export interface CaptionRowFlags {
  resource: boolean;
  item: boolean;
  threat?: boolean;
}

const MID_PHASE_SEC = 14 * 60;
const LATE_PHASE_SEC = 25 * 60;

function extractCandidates(
  live: LiveSnapshot | null,
  rows: CaptionRowFlags,
  nowMs: number,
  frozenResource?: ResourceSlot,
): Partial<Record<CaptionSlotKind, ResolvedCaptionSlot>> {
  if (!live || live.status !== 'active' || live.modeKind !== 'rift') return {};
  const out: Partial<Record<CaptionSlotKind, ResolvedCaptionSlot>> = {};

  if (rows.resource && live.rulesStatus === 'configured') {
    const eligible = live.timers.filter((t) => ['upcoming', 'respawning', 'alive'].includes(t.state));
    // A more urgent objective can win the next selection, never this hold.
    const timer = frozenResource
      ? eligible.find(t => t.key === frozenResource.timer.key && t.label === frozenResource.timer.label)
      : eligible
        .filter((t) => t.state !== 'alive')
        .sort((a, b) => Number(b.urgent) - Number(a.urgent) || a.remainingSec - b.remainingSec)[0] ??
      eligible.find((t) => t.state === 'alive');
    if (timer && live.timers.filter(t => t.key === timer.key).length === 1) {
      out.resource = { kind: 'resource', factKey: `resource:${timer.key}:${timer.label}`, timer };
    }
  }

  if (rows.threat !== false && live.focus && live.focus.expiresAtMs > nowMs) {
    if (live.focus.repeatedKiller && live.focus.repeatedKiller > 0) {
      out.threat = {
        kind: 'threat',
        factKey: `threat:repeat:${live.focus.repeatedKiller}`,
        repeatedKiller: live.focus.repeatedKiller,
        feedback: 'repeated',
        expiresAtMs: live.focus.expiresAtMs,
      };
    } else if (live.focus.feedback === 'deaths') {
      out.threat = {
        kind: 'threat',
        factKey: 'threat:deaths',
        feedback: 'deaths',
        expiresAtMs: live.focus.expiresAtMs,
      };
    } else {
      const { leader } = coreBalance(live.focus,'opponents');
      if (leader) {
        out.threat = { kind:'threat', feedback:'core', factKey:'core:'+leader,
          coreId:leader, expiresAtMs:live.focus.expiresAtMs };
      }
    }
  }

  if (rows.item && live.buildAdvice.status === 'ready' && live.buildAdvice.suggestions[0]) {
    const suggestion = live.buildAdvice.suggestions[0];
    out.item = {
      kind: 'item',
      factKey: `item:${suggestion.itemId}:${suggestion.name}:${Number(!!live.buildAdvice.reference)}`,
      reference: !!live.buildAdvice.reference,
      suggestion,
    };
  }
  return out;
}

// Choose once at release. Direct risk outranks team-level conversion evidence.
// Swiftplay uses measured urgency only, never ranked minute thresholds.
function autoPriority(live: LiveSnapshot, nowMs: number, threat: ResolvedCaptionSlot | undefined,
  urgent: boolean): CaptionSlotKind[] {
  const focus = live.focus && live.focus.expiresAtMs > nowMs ? live.focus : undefined;
  if (!focus?.role) return ['resource','item','threat'];
  const personal = threat?.kind === 'threat' && threat.feedback !== 'core';
  const phase = live.queueId === 480 ? 'swift' : focus.situation?.phase ??
    (live.gameTimeSec < MID_PHASE_SEC ? 'early' : live.gameTimeSec < LATE_PHASE_SEC ? 'mid' : 'late');
  const team = coreBalance(focus,'allies');
  const solo = team.own && team.count===1;
  const ready = live.playerGold != null && live.buildAdvice.status==='ready' &&
    live.playerGold >= (live.buildAdvice.suggestions[0]?.remainingGold ?? Infinity);
  if (focus.decision?.priority==='resource') return ['resource','threat','item'];
  if (focus.decision?.priority==='threat' && personal && (focus.role==='adc' || !urgent))
    return ['threat', 'item', 'resource'];
  if (focus.decision?.priority==='item' && !personal && !urgent)
    return ['item', 'threat', 'resource'];
  if (solo && personal && !urgent) return ['threat','item','resource'];
  switch (focus.role) {
    case 'adc':
      if (personal) return ['threat','item','resource'];
      if (phase==='late' && threat) return ['item','threat','resource'];
      return urgent ? ['resource','item','threat'] : ['item','resource','threat'];
    case 'jungle':
      return !urgent && ready && phase==='early' ? ['resource','item','threat'] : ['resource','threat','item'];
    case 'mid':
      if (!urgent && phase==='early') return ['threat','item','resource'];
      if (!urgent && phase==='late' && ready) return ['item','threat','resource'];
      return ['resource','threat','item'];
    case 'support':
      return !urgent && (personal || phase==='late') ? ['threat','resource','item'] : ['resource','threat','item'];
    case 'top':
      return phase==='early' || (phase==='swift' && !urgent)
        ? ['threat','item','resource'] : ['resource','threat','item'];
  }
}

function resolvePin(
  pin: CaptionSlotPin,
  candidates: Partial<Record<CaptionSlotKind, ResolvedCaptionSlot>>,
  used: Set<CaptionSlotKind>,
): ResolvedCaptionSlot | undefined {
  if (pin === 'off' || pin === 'auto') return undefined;
  if (used.has(pin)) return undefined;
  const match = candidates[pin];
  if (match) used.add(pin);
  return match;
}

export function scheduleU3CaptionSlots(
  live: LiveSnapshot | null,
  rows: CaptionRowFlags,
  pins: CaptionSlotPrefs,
  nowMs = Date.now(),
): CaptionSlotPair {
  if (!live || live.modeKind !== 'rift') return [undefined, undefined];
  // Backwards-compatible dual-off via legacy rows mask when both pins are auto.
  if (!rows.resource && !rows.item && pins.slot1 === 'auto' && pins.slot2 === 'auto') {
    return [undefined, undefined];
  }
  const candidates = extractCandidates(live, rows, nowMs);
  const used = new Set<CaptionSlotKind>();
  const result: CaptionSlotPair = [undefined, undefined];
  const slotPins: [CaptionSlotPin, CaptionSlotPin] = [pins.slot1, pins.slot2];

  // Pass 1: allocate pinned slots first so a locked slot is never stolen by auto.
  for (let i = 0; i < 2; i++) {
    if (slotPins[i] !== 'auto') {
      result[i] = resolvePin(slotPins[i]!, candidates, used);
    }
  }

  // Pass 2: fill remaining 'auto' slots according to role & phase priority.
  const resourceUrgent = candidates.resource?.kind === 'resource' && !!candidates.resource.timer.urgent;
  const order = autoPriority(live, nowMs, candidates.threat, resourceUrgent);
  for (let i = 0; i < 2; i++) {
    if (slotPins[i] !== 'auto') continue;
    for (const kind of order) {
      if (used.has(kind)) continue;
      const cand = candidates[kind];
      if (!cand) continue;
      used.add(kind);
      result[i] = cand;
      break;
    }
  }
  return result;
}

/**
 * Combat/resident freeze update: may ONLY refresh numbers in-place for the exact
 * same factKey or withdraw an expired/invalidated slot. Never rotates in a new module.
 */
export function refreshFrozenU3CaptionSlots(
  previous: CaptionSlotPair,
  live: LiveSnapshot | null,
  rows: CaptionRowFlags,
  nowMs = Date.now(),
): CaptionSlotPair {
  if (!live || live.modeKind !== 'rift') return [undefined, undefined];
  const timer = previous.find((slot): slot is ResourceSlot => slot?.kind === 'resource');
  const candidates = extractCandidates(live, rows, nowMs, timer);
  return [
    refreshOne(previous[0], candidates, nowMs),
    refreshOne(previous[1], candidates, nowMs),
  ];
}

function refreshOne(
  prior: ResolvedCaptionSlot | undefined,
  candidates: Partial<Record<CaptionSlotKind, ResolvedCaptionSlot>>,
  nowMs: number,
): ResolvedCaptionSlot | undefined {
  if (!prior || (prior.kind === 'threat' && prior.expiresAtMs <= nowMs)) return undefined;
  const next = candidates[prior.kind];
  if (!next || next.factKey !== prior.factKey) return undefined;
  if (prior.kind === 'resource' && next.kind === 'resource') {
    if (next.timer.state !== 'alive' && prior.timer.state !== next.timer.state) return undefined;
  }
  return next;
}
