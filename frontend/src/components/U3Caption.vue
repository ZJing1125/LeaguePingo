<script setup lang="ts">
import { computed, onScopeDispose, watch, shallowRef } from 'vue';
import { listenCaptionPrefs, readCaptionRows, readCaptionSlotPrefs, usePersonalRiskPref } from '../design/captionPreferences';
import {
  refreshFrozenU3CaptionSlots,
  scheduleU3CaptionSlots,
  type CaptionSlotPair,
  type ResolvedCaptionSlot,
} from '../design/u3SlotScheduler';
import { championName } from '../gameAssets';
import { hostBridge } from '../hostBridge';
import { uiText } from '../uiText';
import type { LiveSnapshot } from '../composables/useLiveGame';

const props = defineProps<{ live: LiveSnapshot | null; resident?: number }>();
const copy = uiText.liveHUD;
const rows = props.resident === undefined ? { resource: true, item: true } : readCaptionRows();
const pins = props.resident === undefined ? { slot1: 'auto' as const, slot2: 'auto' as const } : readCaptionSlotPrefs();
const personalRiskPref = usePersonalRiskPref();
const personalRiskAllowed = computed(() => props.resident === undefined ? true : personalRiskPref.value);
const slots = shallowRef<CaptionSlotPair>([undefined, undefined]);
const reserve = shallowRef(false);
const showGold = shallowRef(false);
let frozen = false;
let scope: string | undefined;
let lastClock = 0;

// Without a reliable combat signal only an explicit quick release may add
// content. Even a release without data consumes that opportunity.
watch(
  () => props.live,
  (live) => {
    const key = live && [live.connectionId, live.gameId, live.queueId].join('/');
    const flags = { ...rows, threat: personalRiskAllowed.value };
    if (!frozen) {
      frozen = props.resident !== undefined;
      scope = key ?? undefined;
      lastClock = live?.gameTimeSec ?? 0;
      slots.value = scheduleU3CaptionSlots(live, flags, pins);
      reserve.value = !!slots.value[0];
      showGold.value = live?.playerGold != null;
      return;
    }
    if (!live || scope !== key || !(live.gameTimeSec >= lastClock)) {
      slots.value = [undefined, undefined];
      return;
    }
    lastClock = live.gameTimeSec;
    if (live.playerGold == null) showGold.value = false;
    slots.value = refreshFrozenU3CaptionSlots(slots.value, live, flags);
  },
  { immediate: true },
);

function withdrawDisabled() {
  const allOff = !rows.resource && !rows.item && pins.slot1 === 'auto' && pins.slot2 === 'auto';
  function keep(index: 0 | 1) {
    const slot = slots.value[index];
    const pin = index === 0 ? pins.slot1 : pins.slot2;
    if (!slot || allOff || (pin !== 'auto' && pin !== slot.kind)) return undefined;
    const allowed = slot.kind === 'threat' ? personalRiskAllowed.value : rows[slot.kind];
    return allowed ? slot : undefined;
  }
  slots.value = [keep(0), keep(1)];
}

if (props.resident !== undefined) {
  watch(personalRiskAllowed, withdrawDisabled, { flush: 'sync' });
  onScopeDispose(listenCaptionPrefs((nextRows, nextPins) => {
    Object.assign(rows, nextRows);
    Object.assign(pins, nextPins);
    withdrawDisabled();
  }));
}

let emptySentFor: number | undefined;
watch(
  () => [props.resident, slots.value[0], slots.value[1]] as const,
  ([rev, s0, s1]) => {
    if (rev !== undefined && !s0 && !s1 && emptySentFor !== rev) {
      emptySentFor = rev;
      hostBridge()?.captionEmpty?.(rev);
    }
  },
  { immediate: true },
);

function threatText(slot: Extract<ResolvedCaptionSlot, { kind: 'threat' }>) {
  if (slot.feedback === 'core' && slot.coreId) return championName(slot.coreId);
  return slot.feedback === 'repeated' && slot.repeatedKiller
    ? uiText.quick.repeated(championName(slot.repeatedKiller))
    : uiText.quick.deaths;
}
</script>

<template>
  <section v-if="live && (slots[0] || slots[1])" class="u3-caption lp-surface lp-u3-surface" :aria-label="copy.title">
    <template v-for="(slot, idx) in slots" :key="idx">
      <div
        v-if="slot?.kind === 'resource'"
        :data-slot="idx + 1"
        data-kind="resource"
        :class="{ second: idx === 1 && resident !== undefined && reserve && !slots[0] }"
      >
        <strong>{{ slot.timer.label }}</strong>
        <b>{{ slot.timer.state === 'alive' ? copy.alive : copy.countdown(slot.timer.remainingSec) }}</b>
      </div>
      <div
        v-else-if="slot?.kind === 'threat'"
        :data-slot="idx + 1"
        data-kind="threat"
        class="threat"
        :class="{ second: idx === 1 && resident !== undefined && reserve && !slots[0] }"
      >
        <strong>{{ slot.feedback === 'core' ? uiText.rankedEvidence.enemyCore : uiText.captionPreferences.threat }}</strong>
        <span>{{ threatText(slot) }}</span>
      </div>
      <div
        v-else-if="slot?.kind === 'item'"
        :data-slot="idx + 1"
        data-kind="item"
        class="item"
        :class="{ second: idx === 1 && resident !== undefined && reserve && !slots[0] }"
      >
        <strong>{{ slot.reference ? copy.reference : copy.core }}</strong>
        <span>{{ slot.suggestion.name }}</span>
        <b v-if="showGold && live.playerGold != null">{{ live.playerGold >= slot.suggestion.remainingGold
          ? copy.enough : copy.gap(slot.suggestion.remainingGold - live.playerGold) }}</b>
      </div>
    </template>
  </section>
</template>

<style scoped>
.u3-caption {
  position: fixed; top: var(--lp-u3-caption-top); left: var(--lp-u3-caption-left);
  pointer-events: none; text-shadow: 0 1px 2px #000, 0 0 6px #000;
  font: 500 clamp(13px, 1.15cqw, 20px)/1.75 var(--lp-font-sans);
  color: var(--lp-ink); font-variant-numeric: tabular-nums;
}
.u3-caption div {
  display: flex; align-items: baseline; gap: max(6px, .52cqw); width: fit-content;
  padding: 0 1.25cqw 0 .55cqw;
  border-left: 2px solid var(--lp-ally);
  background: linear-gradient(90deg, #06131796, #06131778 82%, transparent);
}
.u3-caption .threat { border-left-color: var(--lp-enemy); }
.u3-caption .item { border-left-color: var(--lp-gold); }
b {font-family:var(--lp-font-display);font-weight:700;font-variant-numeric:tabular-nums;font-size:1.1em;line-height:1}
.second { margin-top: 1.75em; }
strong { color: var(--lp-ally); }
.threat strong { color: var(--lp-enemy); }
.item strong { color: var(--lp-gold); }
</style>
