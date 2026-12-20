import { ref } from 'vue';

const STORAGE_KEY = 'leaguepingo.coaching.prefs.v1';
const OPENING_MOVEMENT_LOCK_MAX_SEC = 15;

export interface MatchupCoachingPrefs {
  enabled: boolean;
  inGameHints: boolean;
}

export type MatchupCoachingMode = 'off' | 'hidden' | 'brief' | 'detailed';

export interface MatchupCoachingInput {
  prefs: MatchupCoachingPrefs;
  phase: string;
  gameTimeSec?: number | null;
  movementLockedConfirmed?: boolean;
  userExpanded?: boolean;
}

export function defaultMatchupCoachingPrefs(): MatchupCoachingPrefs {
  return { enabled: true, inGameHints: true };
}

export function readMatchupCoachingPrefs(): MatchupCoachingPrefs {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (raw && /^[01]{2}$/.test(raw)) {
      return { enabled: raw[0] === '1', inGameHints: raw[1] === '1' };
    }
  } catch { /* Restricted storage uses safe defaults. */ }
  return defaultMatchupCoachingPrefs();
}

const sharedPrefs = ref<MatchupCoachingPrefs>(readMatchupCoachingPrefs());
let listening = false;

function ensureStorageSync() {
  if (listening || typeof window === 'undefined') return;
  listening = true;
  window.addEventListener('storage', (event) => {
    if (event.key === STORAGE_KEY) {
      sharedPrefs.value = readMatchupCoachingPrefs();
    }
  });
}

export function saveMatchupCoachingPrefs(next: MatchupCoachingPrefs) {
  const normalized: MatchupCoachingPrefs = {
    enabled: !!next.enabled,
    inGameHints: !!next.inGameHints,
  };
  sharedPrefs.value = normalized;
  try {
    localStorage.setItem(STORAGE_KEY, String(Number(normalized.enabled)) + Number(normalized.inGameHints));
  } catch { /* Restricted storage keeps in-memory toggle active immediately. */ }
}

export function useMatchupCoachingPrefs() {
  ensureStorageSync();
  return sharedPrefs;
}

function isInGamePhase(phase: string): boolean {
  return phase === 'InProgress' || phase === 'Reconnect';
}

/**
 * Pure R2.05 coaching visibility gate:
 * - Turning off stops immediately in-game and out-of-game.
 * - Never auto-expands detailed coaching without a verified opening movement-locked signal.
 * - After lane start, retains only concise key hints unless actively expanded.
 * - Never infers champion proficiency or mastery to auto-toggle tips.
 */
export function resolveMatchupCoachingMode(input: MatchupCoachingInput): MatchupCoachingMode {
  if (!input.prefs.enabled) return 'off';
  const inGame = isInGamePhase(input.phase);
  if (!inGame) {
    return input.userExpanded ? 'detailed' : 'brief';
  }
  if (input.userExpanded) {
    return 'detailed';
  }
  if (!input.prefs.inGameHints) {
    return 'hidden';
  }
  if (
    input.movementLockedConfirmed === true &&
    typeof input.gameTimeSec === 'number' &&
    Number.isFinite(input.gameTimeSec) &&
    input.gameTimeSec >= 0 &&
    input.gameTimeSec < OPENING_MOVEMENT_LOCK_MAX_SEC
  ) {
    return 'detailed';
  }
  return 'brief';
}

export function maxMatchupTipCount(mode: MatchupCoachingMode, phase: string): number {
  if (mode === 'off' || mode === 'hidden') return 0;
  if (mode === 'detailed') return Number.POSITIVE_INFINITY;
  return isInGamePhase(phase) ? 1 : 2;
}
