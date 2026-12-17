<script setup lang="ts">
import { readCaptionRows } from '../design/captionPreferences';
import { uiText } from '../uiText';
import type { LiveSnapshot } from '../composables/useLiveGame';

import { watch, shallowRef } from 'vue';
import { hostBridge } from '../hostBridge';

const props = defineProps<{ live: LiveSnapshot | null; resident?: number }>();
const copy = uiText.liveHUD;
const rows = props.resident === undefined ? {resource:true,item:true} : readCaptionRows();
type Objective = LiveSnapshot['timers'][number];
type Item = LiveSnapshot['buildAdvice']['suggestions'][number];
const objective = shallowRef<Objective>();
const item = shallowRef<Item>();
const reserve = shallowRef(false);
let scope: string | undefined;
let reference = false;

// Without a reliable combat signal only an explicit quick release may add
// content. Independent slots may update numbers or retire, never rotate.
watch(() => props.live, live => {
  const key = live && [live.connectionId,live.gameId,live.queueId].join('/');
  const frozen = props.resident !== undefined && scope !== undefined;
  const usable = live?.modeKind === 'rift' && (!frozen || scope === key);
  const timers = rows.resource && usable && live.rulesStatus === 'configured' ? live.timers : [];
  const eligible = timers.filter(t => ['upcoming','respawning','alive'].includes(t.state));
  const suggestion = rows.item && usable && live.buildAdvice.status === 'ready' ? live.buildAdvice.suggestions[0] : undefined;
  if (frozen) {
    const previous = objective.value;
    objective.value = previous && eligible.find(t => t.key === previous.key && t.label === previous.label &&
      !(previous.state === 'alive' && t.state !== 'alive'));
    if (!item.value || !suggestion || suggestion.itemId !== item.value.itemId ||
        suggestion.name !== item.value.name || reference !== live?.buildAdvice.reference) item.value = undefined;
    else item.value = suggestion;
  } else {
    scope = key ?? '';
    reference = !!live?.buildAdvice.reference;
    objective.value = eligible.filter(t => t.state !== 'alive')
      .sort((a,b) => Number(b.urgent)-Number(a.urgent) || a.remainingSec-b.remainingSec)[0]
      ?? eligible.find(t => t.state === 'alive');
    item.value = suggestion;
    reserve.value = !!objective.value;
  }
}, { immediate:true });
watch(() => [props.resident,objective.value,item.value], () => {
  if (props.resident !== undefined && !objective.value && !item.value)
    hostBridge()?.captionEmpty?.(props.resident);
}, {immediate:true});
</script>

<template>
  <section v-if="live && (objective || item)" class="u3-caption lp-surface lp-u3-surface" :aria-label="copy.title">
    <div v-if="objective">
      <strong>{{ objective.label }}</strong>
      <b>{{ objective.state === 'alive' ? copy.alive : copy.countdown(objective.remainingSec) }}</b>
    </div>
    <div v-if="item" :class="{ second: resident !== undefined && reserve && !objective }" class="item">
      <strong>{{ live.buildAdvice.reference ? copy.reference : copy.core }}</strong>
      <span>{{ item.name }}</span>
      <b v-if="live.playerGold != null">{{ live.playerGold >= item.remainingGold
        ? copy.enough : copy.gap(item.remainingGold - live.playerGold) }}</b>
    </div>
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
.u3-caption .item { border-left-color: var(--lp-gold); }
.second { margin-top: 1.75em; }
strong { color: var(--lp-ally); }
.item strong { color: var(--lp-gold); }
</style>
