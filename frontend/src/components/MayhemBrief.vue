<script setup lang="ts">
import { computed } from 'vue';
import { championName, gameAsset } from '../gameAssets';
import { mayhemBrief } from '../hextechInsights';
import { uiText } from '../uiText';
import AugmentIcon from './AugmentIcon.vue';

const props = defineProps<{ payload?:string; frozen?:ReturnType<typeof mayhemBrief>; compact?:boolean }>();
const data = computed(() => props.frozen ?? (props.payload ? mayhemBrief(props.payload) : null));
const t = uiText.mayhemLive;
</script>

<template>
  <div v-if="data" class="mayhem-brief" :class="{ compact }">
    <div v-if="data.top?.length" class="choices">
      <small v-if="!compact">{{ data.origin }}</small>
      <span v-for="a in data.top" :key="a.id">
        <AugmentIcon :id="a.id" :name="a.name" :size="18" />
        <b>{{ a.name }}</b><em v-if="a.style">{{ a.style }}</em>
      </span>
    </div>
    <div v-if="data.kills || data.takedowns != null" class="pace">
      <small>{{ t.recent }}</small>
      <span v-if="data.takedowns != null">{{ t.participated(data.takedowns) }}</span>
      <span v-if="data.kills">{{ t.kills(data.kills[0],data.kills[1]) }}</span>
    </div>
    <div v-if="data.enemy" class="threat">
      <small>{{ t.threat }}</small><b>{{ (compact && gameAsset('champions',data.enemy)?.name) || championName(data.enemy) }}</b>
      <span v-if="data.streak">{{ t.streak(data.streak) }}</span>
      <span v-if="data.item">{{ t.completed(gameAsset('items',data.item)?.name || String(data.item)) }}</span>
    </div>
  </div>
</template>

<style scoped>
.mayhem-brief {display:grid;gap:8px;padding:14px 30px;color:var(--lp-ink);background:var(--lp-solid);font-size:13px}
.compact {background:none;padding:.5em 0 0;font-size:.94em;gap:.38em}
.mayhem-brief > div,.choices > span {display:flex;align-items:center;gap:.7em;min-width:0}
.choices small {white-space:nowrap}
.choices > span {gap:.28em;flex:1}
.choices b,em,.threat span {overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
small,em {color:var(--lp-ink-2);font-style:normal;flex:none;font-size:.88em}
.threat b {color:var(--lp-enemy)}
@media(max-width:900px) {
  .compact .choices > span {display:grid;grid-template-columns:18px minmax(0,1fr);row-gap:0}
  .compact em {grid-column:2}
}
@media(max-width:540px) {
  .compact > div {gap:5px}
  .compact .choices > span {column-gap:3px}
  .compact .choices b {white-space:normal;overflow:visible;line-height:1.25}
  .compact .threat {font-size:11px;justify-content:space-between}
  .compact .threat b {white-space:nowrap}
}
</style>
