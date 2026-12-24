<script setup lang="ts">
import { computed, watch, shallowRef } from 'vue';
import { readCaptionRows, readCaptionSlotPrefs } from '../design/captionPreferences';
import { useMatchupCoachingPrefs } from '../design/matchupCoachingPolicy';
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
const coachingPrefs = useMatchupCoachingPrefs();
const inGameHintsAllowed = computed(() => coachingPrefs.value.enabled && coachingPrefs.value.inGameHints);
const slots = shallowRef<CaptionSlotPair>([undefined, undefined]);
const reserve = shallowRef(false);
let scope: string | undefined;

function applyHintGate(pair: CaptionSlotPair, allowed: boolean): CaptionSlotPair {
  if (allowed) return pair;
  return [
    pair[0]?.kind === 'threat' ? undefined : pair[0],
    pair[1]?.kind === 'threat' ? undefined : pair[1],
  ];
}

// Without a reliable combat signal only an explicit quick release may add
// content. Independent slots may update numbers or retire, never rotate.
watch(
  () => props.live,
  (live) => {
    const key = live && [live.connectionId, live.gameId, live.queueId].join('/');
    const frozen = props.resident !== undefined && scope !== undefined;
    const usable = live?.modeKind === 'rift' && (!frozen || scope === key);
    if (!usable) {
      slots.value = [undefined, undefined];
      return;
    }
    if (frozen) {
      slots.value = applyHintGate(refreshFrozenU3CaptionSlots(slots.value, live, rows), inGameHintsAllowed.value);
    } else {
      scope = key ?? '';
      const next = applyHintGate(scheduleU3CaptionSlots(live, rows, pins), inGameHintsAllowed.value);
      slots.value = next;
      reserve.value = !!next[0];
    }
  },
  { immediate: true },
);

// Disabling coaching or in-game hints withdraws active threat hints immediately;
// re-enabling while frozen never pops a new slot mid-combat (R2.03 + R2.05).
watch(inGameHintsAllowed, (allowed) => {
  if (!allowed) {
    slots.value = applyHintGate(slots.value, false);
  }
});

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
        <strong>{{ uiText.captionPreferences.threat }}</strong>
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
        <b v-if="live.playerGold != null">{{ live.playerGold >= slot.suggestion.remainingGold
          ? copy.enough : copy.gap(slot.suggestion.remainingGold - live.playerGold) }}</b>
      </div>
    </template>
  </section>
</template>

<style scoped>
.u3-caption {
  position: fixed; top: var(--lp-u3-caption-top); left: var(--lp-u3-caption-left);
  pointer-events: none; text-shadow: 0 1px 2px #000, 0 0 6px #000;
  font: 550 clamp(13px, 1.15cqw, 20px)/1.75 var(--lp-font-sans);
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
.second { margin-top: 1.75em; }
strong { color: var(--lp-ally); }
.threat strong { color: var(--lp-enemy); }
.item strong { color: var(--lp-gold); }
</style>
