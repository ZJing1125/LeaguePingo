<script setup lang="ts">
import { computed } from 'vue';
import { championName, gameAsset } from '../gameAssets';
import { mayhemBrief } from '../hextechInsights';
import { uiText } from '../uiText';
import AugmentIcon from './AugmentIcon.vue';

const props = defineProps<{ payload:string; compact?:boolean }>();
const data = computed(() => mayhemBrief(props.payload));
const t = uiText.mayhemLive;
</script>

<template>
  <div v-if="data" class="mayhem-brief" :class="{ compact }">
    <div v-if="data.top?.length" class="choices">
      <small>{{ data.origin }}</small>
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
      <small>{{ t.threat }}</small><b>{{ championName(data.enemy) }}</b>
      <span v-if="data.streak">{{ t.streak(data.streak) }}</span>
      <span v-if="data.item">{{ t.completed(gameAsset('items',data.item)?.name || String(data.item)) }}</span>
    </div>
  </div>
</template>

<style scoped>
.mayhem-brief {display:grid;gap:8px;padding:14px 30px;color:var(--lp-ink);background:var(--lp-solid);font-size:13px}
.compact {background:none;padding:.5em 0 0;font-size:.94em;gap:.38em}
.mayhem-brief > div,.choices span {display:flex;align-items:center;gap:.7em;min-width:0}
.choices small {white-space:nowrap}
.choices span {gap:.28em;flex:1}
.choices b,em,.threat span {overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
small,em {color:var(--lp-ink-2);font-style:normal;flex:none;font-size:.88em}
.threat b {color:var(--lp-enemy)}
@container (max-width:620px) { .compact .choices span {display:grid;grid-template-columns:18px 1fr} .compact em {grid-column:2} }
</style>
