import { ref } from 'vue';

// Read once when a new resident caption is mounted. Storage events must not
// add or reorder rows while the player is fighting.
const key = 'leaguepingo.caption.rows.v1';
const pinsKey = 'leaguepingo.caption.pins.v1';
const riskKey = 'leaguepingo.caption.risk.v1';

export type CaptionSlotPin = 'auto' | 'resource' | 'threat' | 'item' | 'off';
export interface CaptionSlotPrefs {
  slot1: CaptionSlotPin;
  slot2: CaptionSlotPin;
}

const VALID_PINS = new Set<string>(['auto', 'resource', 'threat', 'item', 'off']);

export function readCaptionRows() {
  try {
    const mask = localStorage.getItem(key);
    if (mask && /^[01]{2}$/.test(mask)) return { resource: mask[0] === '1', item: mask[1] === '1' };
  } catch { /* Restricted storage uses the candidate defaults. */ }
  return { resource: true, item: true };
}

export function saveCaptionRows(value: ReturnType<typeof readCaptionRows>) {
  localStorage.setItem(key, String(Number(value.resource)) + Number(value.item));
}

export function readPersonalRiskPref(): boolean {
  try {
    const raw = localStorage.getItem(riskKey);
    if (raw === '0' || raw === '1') return raw === '1';
  } catch { /* Restricted storage keeps default enabled. */ }
  return true;
}

const sharedPersonalRisk = ref<boolean>(readPersonalRiskPref());
let riskListening = false;

export function savePersonalRiskPref(enabled: boolean) {
  sharedPersonalRisk.value = !!enabled;
  try {
    localStorage.setItem(riskKey, enabled ? '1' : '0');
  } catch { /* Restricted storage keeps in-memory state active. */ }
}

// Independent of matchup coaching: disabling champion tips must never silence
// personal survival / repeated-killer risk reminders (P1-01).
export function usePersonalRiskPref() {
  if (!riskListening && typeof window !== 'undefined') {
    riskListening = true;
    window.addEventListener('storage', (event) => {
      if (event.key === riskKey) sharedPersonalRisk.value = readPersonalRiskPref();
    });
  }
  return sharedPersonalRisk;
}

export function readCaptionSlotPrefs(): CaptionSlotPrefs {
  try {
    const raw = localStorage.getItem(pinsKey);
    if (raw) {
      const [s1, s2] = raw.split(',');
      if (s1 && s2 && VALID_PINS.has(s1) && VALID_PINS.has(s2)) {
        return { slot1: s1 as CaptionSlotPin, slot2: s2 as CaptionSlotPin };
      }
    }
  } catch { /* Restricted storage uses auto defaults. */ }
  return { slot1: 'auto', slot2: 'auto' };
}

export function saveCaptionSlotPrefs(prefs: CaptionSlotPrefs) {
  localStorage.setItem(pinsKey, `${prefs.slot1},${prefs.slot2}`);
}
