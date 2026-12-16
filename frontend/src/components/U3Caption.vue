<script setup lang="ts">
import { computed } from 'vue';
import { uiText } from '../uiText';
import type { LiveSnapshot } from '../composables/useLiveGame';

const props = defineProps<{ live: LiveSnapshot }>();
const copy = uiText.liveHUD;
const objective = computed(() => {
  const { modeKind, rulesStatus, timers } = props.live;
  if (modeKind !== 'rift' || rulesStatus !== 'configured') return;
  // Select one countdown without reordering the shared snapshot.
  return timers.filter(t => ['upcoming', 'respawning'].includes(t.state))
    .sort((a, b) => Number(b.urgent) - Number(a.urgent) || a.remainingSec - b.remainingSec)[0]
    ?? timers.find(t => t.state === 'alive');
});
const item = computed(() => props.live.modeKind === 'rift' && props.live.buildAdvice.status === 'ready'
  ? props.live.buildAdvice.suggestions[0] : undefined);
</script>

<template>
  <section v-if="objective || item" class="u3-caption lp-surface lp-u3-surface" :aria-label="copy.title">
    <div v-if="objective">
      <strong>{{ objective.label }}</strong>
      <b>{{ objective.state === 'alive' ? copy.alive : copy.countdown(objective.remainingSec) }}</b>
    </div>
    <div v-if="item" class="item">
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
  background: linear-gradient(90deg, #06131796, #06131778 82%, transparent);
}
strong { color: var(--lp-ally); }
.item strong { color: var(--lp-gold); }
</style>
