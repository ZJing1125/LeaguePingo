<script setup lang="ts">
import { computed } from 'vue';
import { championName, gameAsset } from '../gameAssets';
import { mayhemBrief } from '../hextechInsights';
import { uiText } from '../uiText';
import AugmentIcon from './AugmentIcon.vue';

const props = defineProps<{ payload?:string; frozen?:ReturnType<typeof mayhemBrief>; compact?:boolean }>();
const data = computed(() => props.frozen ?? (props.payload ? mayhemBrief(props.payload) : null));
const t = uiText.mayhemLive;
const labels=uiText.mayhemAugments;
const groups=computed(()=>[8,4,1,0].map((rarity,i)=>({
  label:[labels.prismatic,labels.gold,labels.silver,t.guide][i],
  cards:data.value?.top?.filter(a=>(a.rarity||0)===rarity)??[]
})).filter(g=>g.cards.length));
const short=(name:string)=>props.compact && name.length>6 ? name.slice(0,3)+name.slice(-3):name;
</script>

<template>
  <div v-if="data" class="mayhem-brief" :class="{ compact }">
    <small v-if="!compact && groups.length">{{ data.origin }}</small>
    <div v-if="data.picked.length" class="picked">
      <small>{{ labels.picked }}</small>
      <AugmentIcon v-for="a in data.picked" :key="a.id" :id="a.id" :name="a.name" :size="18"/>
      <b v-if="data.flow" class="flow-badge">{{ data.flow }}</b>
    </div>
    <div v-for="g in groups" :key="g.label" class="choices">
      <small>{{ g.label }}</small>
      <span v-for="a in g.cards" :key="a.id" :class="{linked:a.linked}" :title="a.name">
        <AugmentIcon :id="a.id" :name="a.name" :size="17" />
        <b>{{ short(a.name) }}</b><em v-if="!compact && a.style">{{ a.style }}</em>
      </span>
    </div>
    <div v-if="data.risks?.length" class="risks">
      <small>{{ uiText.hexInsights.limited }}</small>
      <b v-for="a in data.risks" :key="a.id">{{ short(a.name) }}</b>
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
.choices small {width:4em}
.choices > span {gap:.28em;flex:1;flex-wrap:wrap}
.choices b {font-weight:600}
.linked,.picked b {color:var(--lp-brand);background:var(--lp-brand-soft);border-radius:4px}
.flow-badge{border-radius:5px;padding:1px 6px;letter-spacing:.04em}
.linked b {border-bottom:2px solid currentColor}
small,em {color:var(--lp-ink-2);font-style:normal;flex:none;font-size:.88em}
.threat b,.risks small {color:var(--lp-enemy)}
.compact .choices small {width:2.3em}
.compact .choices > span {flex-wrap:nowrap;white-space:nowrap}
.compact .choices b {font-size:clamp(11px,1.4vw,14px)}
@media(max-width:779px){
 .compact > div,.compact .choices>span{gap:3px}
 .compact .threat,.compact .pace {font-size:11px;justify-content:space-between}
 .compact .choices {font-size:11px}
 .compact {gap:4px;padding:0}
}
</style>
