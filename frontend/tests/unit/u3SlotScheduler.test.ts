import { describe, expect, it } from 'vitest';
import type { LiveSnapshot } from '../../src/composables/useLiveGame';
import {
  refreshFrozenU3CaptionSlots,
  scheduleU3CaptionSlots,
} from '../../src/design/u3SlotScheduler';

const NOW = 1_700_000_000_000;

function makeLive(overrides: Partial<LiveSnapshot> = {}): LiveSnapshot {
  return {
    connectionId: 1,
    gameId: 42,
    queueId: 420,
    seq: 10,
    capturedAtMs: NOW,
    status: 'active',
    modeKind: 'rift',
    gameTimeSec: 960, // 16:00 mid-game
    playerGold: 850,
    rulesStatus: 'configured',
    timers: [
      { key: 'dragon', label: '小龙', state: 'upcoming', remainingSec: 26, urgent: true },
    ],
    buildAdvice: {
      status: 'ready',
      reference: false,
      suggestions: [{ itemId: 3089, name: '灭世者的死亡之帽', remainingGold: 1200, ownedCredit: 2400 }],
    },
    focus: {
      generation: 1,
      start: 840,
      end: 960,
      expiresAtMs: NOW + 15_000,
      role: 'mid',
      repeatedKiller: 238, // Zed
    },
    ...overrides,
  };
}

const ALL_ROWS = { resource: true, item: true };
const AUTO_PINS = { slot1: 'auto' as const, slot2: 'auto' as const };

describe('R2.02 U3 dual-slot scheduling', () => {
  it('compares all five roles at the exact same game timestamp and facts', () => {
    const roles = ['mid', 'jungle', 'support', 'top', 'adc'] as const;
    const byRole = Object.fromEntries(
      roles.map((role) => {
        const live = makeLive({
          focus: { generation: 1, start: 840, end: 960, expiresAtMs: NOW + 15_000, role, repeatedKiller: 238 },
        });
        return [role, scheduleU3CaptionSlots(live, ALL_ROWS, AUTO_PINS, NOW).map((s) => s?.kind)];
      }),
    );

    // ADC facing verified threat prioritizes survival ('threat') first over resource.
    expect(byRole.adc).toEqual(['threat', 'item']);
    // Jungle, Mid, Support, and mid/late Top prioritize resource contesting while coexisting with threat.
    expect(byRole.jungle).toEqual(['resource', 'threat']);
    expect(byRole.mid).toEqual(['resource', 'threat']);
    expect(byRole.support).toEqual(['resource', 'threat']);
    expect(byRole.top).toEqual(['resource', 'threat']);

    // Early laning Top (<14m) prioritizes threat & item over cross-map resource.
    const earlyTop = makeLive({
      gameTimeSec: 600,
      focus: { generation: 1, start: 480, end: 600, expiresAtMs: NOW + 15_000, role: 'top', repeatedKiller: 238 },
    });
    expect(scheduleU3CaptionSlots(earlyTop, ALL_ROWS, AUTO_PINS, NOW).map((s) => s?.kind)).toEqual(['threat', 'item']);
  });

  it('separates a team finisher from personal danger and retires on a tie', () => {
    const live=makeLive();
    live.focus={...live.focus!,repeatedKiller:undefined,opponents:'push:238b,7,99e',
      push:{start:100,end:800,routes:[
        {championId:238,structures:2,objectives:1},{championId:7,structures:1,objectives:1},
      ]}};
    const initial=scheduleU3CaptionSlots(live, ALL_ROWS, AUTO_PINS, NOW);
    expect(initial[1]).toMatchObject({feedback:'core',coreId:238});
    live.focus.repeatedKiller=7;
    expect(scheduleU3CaptionSlots(live, ALL_ROWS, AUTO_PINS, NOW)[1])
      .toMatchObject({feedback:'repeated',repeatedKiller:7});
    expect(refreshFrozenU3CaptionSlots(initial,live,ALL_ROWS,NOW)[1]).toBeUndefined();
    live.focus.repeatedKiller=undefined;
    live.focus.push!.routes![1]!.objectives++;
    expect(scheduleU3CaptionSlots(live,ALL_ROWS,AUTO_PINS,NOW)[1]?.kind).toBe('item');
    expect(refreshFrozenU3CaptionSlots(initial,live,ALL_ROWS,NOW)[1]).toBeUndefined();
  });

  it('differentiates roles, phase and sole verified carry on nonurgent timers', () => {
    const live=makeLive({gameTimeSec:700,playerGold:1600});
    live.timers[0]!.urgent=false;
    const kinds=(role:'mid'|'support'|'jungle')=>{
      live.focus={...live.focus!,role};
      return scheduleU3CaptionSlots(live,ALL_ROWS,AUTO_PINS,NOW).map(s=>s?.kind);
    };
    expect(kinds('jungle')).toEqual(['resource','item']);
    expect(kinds('mid')).toEqual(['threat','item']);
    expect(kinds('support')).toEqual(['threat','resource']);
    live.gameTimeSec=1500;
    expect(kinds('mid')).toEqual(['item','threat']);
    live.queueId=480;
    expect(kinds('mid')).toEqual(['resource','threat']);
    live.focus={...live.focus!,allies:'push:103s,7e',push:{start:100,end:600,
      routes:[{championId:103,structures:1,objectives:1}]}};
    expect(kinds('mid')).toEqual(['threat','item']);
  });

  it('never guesses when role is unknown and keeps conservative default order', () => {
    const unknownRole = makeLive({
      focus: { generation: 1, start: 840, end: 960, expiresAtMs: NOW + 15_000, repeatedKiller: 238 },
    });
    expect(scheduleU3CaptionSlots(unknownRole, ALL_ROWS, AUTO_PINS, NOW).map((s) => s?.kind)).toEqual([
      'resource',
      'item',
    ]);
  });

  it('keeps a locked/pinned slot empty when its candidate is missing or expired (never stolen)', () => {
    const expiredThreat = makeLive({
      focus: { generation: 1, start: 840, end: 960, expiresAtMs: NOW - 1, role: 'adc', repeatedKiller: 238 },
    });
    const slots = scheduleU3CaptionSlots(
      expiredThreat,
      ALL_ROWS,
      { slot1: 'threat', slot2: 'auto' },
      NOW,
    );
    expect(slots[0]).toBeUndefined();
    expect(slots[1]?.kind).toBe('resource'); // urgent resource fills auto slot 2 without stealing slot 1
  });

  it('supports single-off, dual-off, and independent re-enable', () => {
    const live = makeLive();
    expect(
      scheduleU3CaptionSlots(live, ALL_ROWS, { slot1: 'off', slot2: 'auto' }, NOW).map((s) => s?.kind),
    ).toEqual([undefined, 'resource']);
    expect(
      scheduleU3CaptionSlots(live, ALL_ROWS, { slot1: 'auto', slot2: 'off' }, NOW).map((s) => s?.kind),
    ).toEqual(['resource', undefined]);
    expect(
      scheduleU3CaptionSlots(live, ALL_ROWS, { slot1: 'off', slot2: 'off' }, NOW),
    ).toEqual([undefined, undefined]);
    // Re-enabling slot1 as pinned threat and slot2 as pinned resource works independently
    expect(
      scheduleU3CaptionSlots(live, ALL_ROWS, { slot1: 'threat', slot2: 'resource' }, NOW).map((s) => s?.kind),
    ).toEqual(['threat', 'resource']);
  });

  it('freezes during resident display: refreshes numbers in place and withdraws expired facts without rotating', () => {
    const live = makeLive();
    const initial = scheduleU3CaptionSlots(live, ALL_ROWS, AUTO_PINS, NOW);
    expect(initial.map((s) => s?.kind)).toEqual(['resource', 'threat']);

    // Timer ticks down in-place, threat still valid
    const ticked = refreshFrozenU3CaptionSlots(
      initial,
      makeLive({ timers: [{ key: 'dragon', label: '小龙', state: 'upcoming', remainingSec: 18, urgent: true }] }),
      ALL_ROWS,
      NOW + 8_000,
    );
    expect(ticked[0]?.kind === 'resource' && ticked[0].timer.remainingSec).toBe(18);
    expect(ticked[1]?.kind).toBe('threat');

    // Threat expires -> slot 2 withdraws to undefined, MUST NOT rotate in 'item'
    const expired = refreshFrozenU3CaptionSlots(ticked, live, ALL_ROWS, NOW + 20_000);
    expect(expired[0]?.kind).toBe('resource');
    expect(expired[1]).toBeUndefined();
  });

  it('excludes disabled risk before automatic selection but leaves a pinned threat empty', () => {
    const rows = { ...ALL_ROWS, threat: false };
    const live = makeLive();
    expect(scheduleU3CaptionSlots(live, rows, AUTO_PINS, NOW).map(s => s?.kind))
      .toEqual(['resource', 'item']);
    expect(scheduleU3CaptionSlots(live, rows, { slot1: 'threat', slot2: 'auto' }, NOW)
      .map(s => s?.kind)).toEqual([undefined, 'resource']);
    const expired = makeLive({ gameTimeSec: 600, focus: { ...live.focus!, role: 'top', expiresAtMs: NOW } });
    expect(scheduleU3CaptionSlots(expired, ALL_ROWS, AUTO_PINS, NOW).map(s => s?.kind))
      .toEqual(['resource', 'item']);
  });

  it('keeps the original resource across a priority change and rejects ambiguous or new cycles', () => {
    const live = makeLive();
    const original = scheduleU3CaptionSlots(live, ALL_ROWS, AUTO_PINS, NOW);
    const dragon = { ...live.timers[0]!, remainingSec: 24 };
    const other = { ...dragon, key: 'baron', label: '大龙', remainingSec: 10 };
    const refresh = (timers: LiveSnapshot['timers']) =>
      refreshFrozenU3CaptionSlots(original, makeLive({ timers }), ALL_ROWS, NOW + 2000)[0];
    expect(refresh([other, dragon])).toMatchObject({ timer: dragon });
    expect(refresh([other])).toBeUndefined();
    expect(refresh([dragon, dragon])).toBeUndefined();
    expect(refresh([{ ...dragon, state: 'respawning' }])).toBeUndefined();
    expect(refresh([{ ...dragon, state: 'alive' }])).toMatchObject({ timer: { state: 'alive' } });
  });

  it('does not revive a threat after a gap even if the new evidence names the same champion', () => {
    const live = makeLive();
    const original = scheduleU3CaptionSlots(live, ALL_ROWS, AUTO_PINS, NOW);
    const newEvidence = makeLive({ focus: { ...live.focus!, expiresAtMs: NOW + 30_000 } });
    expect(refreshFrozenU3CaptionSlots(original, newEvidence, ALL_ROWS, NOW + 15_000)[1]).toBeUndefined();
    expect(refreshFrozenU3CaptionSlots(original, makeLive({ status: 'offline' }), ALL_ROWS, NOW))
      .toEqual([undefined, undefined]);
  });

  it('does not show unverified resource timers when rulesStatus is not configured', () => {
    const unverified = makeLive({ rulesStatus: 'unverified' });
    const slots = scheduleU3CaptionSlots(unverified, ALL_ROWS, AUTO_PINS, NOW);
    expect(slots.map((s) => s?.kind)).toEqual(['threat', 'item']);
  });

  it('distinguishes configured empty/retired timers from active countdowns and withdraws on retirement', () => {
    // Configured but all timers retired (e.g. Herald retired into Baron) -> no resource slot.
    const retired = makeLive({
      timers: [{ key: 'herald', label: '峡谷先锋', state: 'retired', remainingSec: 0, urgent: false }],
    });
    expect(scheduleU3CaptionSlots(retired, ALL_ROWS, AUTO_PINS, NOW).map((s) => s?.kind)).toEqual(['threat', 'item']);

    // Configured with empty timers (e.g. post-4th-dragon halted by StopAfterKills) -> no resource slot.
    const empty = makeLive({ timers: [] });
    expect(scheduleU3CaptionSlots(empty, ALL_ROWS, AUTO_PINS, NOW).map((s) => s?.kind)).toEqual(['threat', 'item']);

    // Active resource retires during frozen display -> withdraws immediately without rotating in another slot.
    const initial = scheduleU3CaptionSlots(makeLive(), ALL_ROWS, AUTO_PINS, NOW);
    expect(initial[0]?.kind).toBe('resource');
    const afterRetire = refreshFrozenU3CaptionSlots(
      initial,
      makeLive({ timers: [{ key: 'dragon', label: '小龙', state: 'retired', remainingSec: 0, urgent: false }] }),
      ALL_ROWS,
      NOW + 5_000,
    );
    expect(afterRetire[0]).toBeUndefined();
    expect(afterRetire[1]?.kind).toBe('threat');
  });
});

it('uses current personal item priority but never replaces a frozen second slot',()=>{
  const live=makeLive({timers:[]});
  live.focus!.role='mid';
  live.focus!.repeatedKiller=undefined;
  live.focus!.opponents='push:238';
  live.focus!.decision={priority:'item'};
  const slots=scheduleU3CaptionSlots(live,ALL_ROWS,AUTO_PINS,NOW);
  expect(slots[0]?.kind).toBe('item');
  live.focus!.feedback='deaths';
  live.focus!.decision={priority:'threat'};
  expect(scheduleU3CaptionSlots(live,ALL_ROWS,AUTO_PINS,NOW)[0]?.kind).toBe('threat');
  expect(refreshFrozenU3CaptionSlots(slots,live,ALL_ROWS,NOW)[0]?.kind).toBe('item');
  expect(scheduleU3CaptionSlots(live,ALL_ROWS,AUTO_PINS,NOW+16000)[0]?.kind).toBe('item');
});

it('prioritizes Go preparation windows without overriding ADC survival, pins or frozen slots',()=>{
  const live=makeLive({gameTimeSec:600});
  live.timers[0]!.urgent=false;
  live.timers[0]!.remainingSec=60;
  const first=()=>scheduleU3CaptionSlots(live,ALL_ROWS,AUTO_PINS,NOW);
  const original=first();
  expect(original[0]?.kind).toBe('threat');
  for(const role of ['mid','support','jungle'] as const){
    live.focus!.role=role;
    live.focus!.decision={priority:'resource'};
    expect(first()[0]?.kind).toBe('resource');
  }
  expect(refreshFrozenU3CaptionSlots(original,live,ALL_ROWS,NOW)[0]?.kind).toBe('threat');
  expect(scheduleU3CaptionSlots(live,ALL_ROWS,{slot1:'item',slot2:'auto'},NOW)[0]?.kind).toBe('item');
  live.focus!.role='adc';
  live.focus!.decision={priority:'threat'};
  live.timers[0]!.urgent=true;
  expect(first()[0]?.kind).toBe('threat');
  live.timers=[];
  expect(first().some(s=>s?.kind==='resource')).toBe(false);
});
