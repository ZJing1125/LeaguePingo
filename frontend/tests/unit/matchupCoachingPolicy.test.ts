import { describe, expect, it, beforeEach } from 'vitest';
import {
  defaultMatchupCoachingPrefs,
  maxMatchupTipCount,
  readMatchupCoachingPrefs,
  resolveMatchupCoachingMode,
  saveMatchupCoachingPrefs,
  useCoachingDraft,
} from '../../src/design/matchupCoachingPolicy';

function installMockStorage() {
  const store = new Map<string, string>();
  Object.defineProperty(globalThis, 'localStorage', {
    configurable: true,
    value: {
      getItem: (k: string) => (store.has(k) ? store.get(k)! : null),
      setItem: (k: string, v: string) => { store.set(k, String(v)); },
      removeItem: (k: string) => { store.delete(k); },
      clear: () => { store.clear(); },
    },
  });
}

describe('R2.05 matchup coaching policy', () => {
  beforeEach(() => {
    installMockStorage();
    localStorage.clear();
    saveMatchupCoachingPrefs(defaultMatchupCoachingPrefs());
  });

  it('merges a remote toggle without losing the unsaved hints edit', () => {
    const { draft, commit } = useCoachingDraft();
    draft.value.inGameHints = false;
    saveMatchupCoachingPrefs({ enabled: false, inGameHints: true });
    expect(draft.value).toEqual({ enabled: false, inGameHints: false });
    commit();
    expect(readMatchupCoachingPrefs()).toEqual(draft.value);
  });

  it('preserves queued remote changes on unrelated saves and partial edits', () => {
    const { draft, commit } = useCoachingDraft();
    localStorage.setItem('leaguepingo.coaching.prefs.v1', '01');
    commit();
    expect(readMatchupCoachingPrefs().enabled).toBe(false);
    draft.value.inGameHints = false;
    commit();
    expect(readMatchupCoachingPrefs()).toEqual({ enabled: false, inGameHints: false });
  });

  it('never auto-expands in-game without a confirmed opening movement-locked signal', () => {
    const mode = resolveMatchupCoachingMode({
      prefs: { enabled: true, inGameHints: true },
      phase: 'InProgress',
      gameTimeSec: 5,
      movementLockedConfirmed: false,
      userExpanded: false,
    });
    expect(mode).toBe('brief');
    expect(maxMatchupTipCount(mode, 'InProgress')).toBe(1);
  });

  it('allows detailed view only during verified opening movement-locked window or active user expansion', () => {
    const opening = resolveMatchupCoachingMode({
      prefs: { enabled: true, inGameHints: true },
      phase: 'InProgress',
      gameTimeSec: 10,
      movementLockedConfirmed: true,
      userExpanded: false,
    });
    expect(opening).toBe('detailed');

    const laneStarted = resolveMatchupCoachingMode({
      prefs: { enabled: true, inGameHints: true },
      phase: 'InProgress',
      gameTimeSec: 90,
      movementLockedConfirmed: true,
      userExpanded: false,
    });
    expect(laneStarted).toBe('brief');
    expect(maxMatchupTipCount(laneStarted, 'InProgress')).toBe(1);

    const activeView = resolveMatchupCoachingMode({
      prefs: { enabled: true, inGameHints: true },
      phase: 'InProgress',
      gameTimeSec: 600,
      movementLockedConfirmed: false,
      userExpanded: true,
    });
    expect(activeView).toBe('detailed');
  });

  it('stops immediately both in-game and out-of-game when master switch is disabled', () => {
    for (const phase of ['ChampSelect', 'GameStart', 'InProgress', 'Reconnect']) {
      const mode = resolveMatchupCoachingMode({
        prefs: { enabled: false, inGameHints: true },
        phase,
        gameTimeSec: 5,
        movementLockedConfirmed: true,
        userExpanded: true,
      });
      expect(mode).toBe('off');
      expect(maxMatchupTipCount(mode, phase)).toBe(0);
    }
  });

  it('hides in-game hints when inGameHints is disabled while keeping pre-game brief', () => {
    const inGame = resolveMatchupCoachingMode({
      prefs: { enabled: true, inGameHints: false },
      phase: 'InProgress',
      gameTimeSec: 5,
      movementLockedConfirmed: true,
      userExpanded: false,
    });
    expect(inGame).toBe('hidden');
    expect(maxMatchupTipCount(inGame, 'InProgress')).toBe(0);

    const preGame = resolveMatchupCoachingMode({
      prefs: { enabled: true, inGameHints: false },
      phase: 'ChampSelect',
      userExpanded: false,
    });
    expect(preGame).toBe('brief');
    expect(maxMatchupTipCount(preGame, 'ChampSelect')).toBe(2);
  });

  it('treats GameStart as in-game even before the live clock arrives', () => {
    const prefs = { enabled: true, inGameHints: false };
    expect(resolveMatchupCoachingMode({ prefs, phase: 'GameStart' })).toBe('hidden');
    expect(maxMatchupTipCount('brief', 'GameStart')).toBe(1);
  });

  it('persists preferences for new games and falls back safely on invalid storage', () => {
    saveMatchupCoachingPrefs({ enabled: false, inGameHints: false });
    expect(readMatchupCoachingPrefs()).toEqual({ enabled: false, inGameHints: false });

    localStorage.setItem('leaguepingo.coaching.prefs.v1', 'corrupt');
    expect(readMatchupCoachingPrefs()).toEqual({ enabled: true, inGameHints: true });
  });
});
