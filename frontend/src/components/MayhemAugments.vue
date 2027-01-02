<script setup lang="ts">
import index from "../assets/game/mayhem-search.json";
import AugmentIcon from "./AugmentIcon.vue";
import { explain, guideOrigin, matchesCard, localRarity, localChoice, mayhemBrief } from "../hextechInsights";
import { nextTick, watch } from "vue";
import { recordVisibleResponse } from "../responseMetrics";
import { uiText } from "../uiText";
import { computed, ref } from 'vue';
import type { Augment, State } from '../../bindings/leaguepingo/internal/guides/models';
import * as Service from "../apiClient";
import { acceptGuide } from '../useGuide';
import { errorMessage } from '../presentation';
const props = defineProps<{ state: State; payload?:string; compact?: boolean; summary?: boolean }>();
const arena = computed(() => props.state.query.mode === 'arena');
const search = ref(''), rarity = ref(0), expanded = ref(false), busy = ref(false), error = ref('');
const augments = computed(() => {
 const {base,query,stale,status}=props.state;
 if (!arena.value && (stale || status==="failed" || !base || base.query.champion!==query.champion ||
   base.query.mode!==query.mode || (base.augmentsStatus && base.augmentsStatus.state!=="ready"))) return [];
 return base?.augments ?? [];
});
const localOnly=computed(()=>!arena.value && !augments.value.length);
const directory=computed<Augment[]>(()=>{
 if(arena.value)return augments.value;
 const ids=new Set(augments.value.map(a=>a.id));
 const extras=Object.keys(index).map(Number).filter(id=>!ids.has(id))
   .map(id=>({...localChoice(id),tier:-1,description:"",rarity:localRarity(id),performance:null,popularity:null}));
 return [...augments.value.map(a=>a.rarity ? a : {...a,rarity:localRarity(a.id)}),...extras];
});
const selected = computed(() => props.state.candidates || []);
const compared = computed(() => selected.value.map(id => directory.value.find(a => a.id === id)).filter((a): a is Augment => !!a));
const t=uiText.mayhemAugments;
const picked=computed(()=>(props.state.picked??[]).map(id=>augments.value.find(a=>a.id===id)??localChoice(id)));
const items=computed(()=>{
 const b=props.payload && mayhemBrief(props.payload);
 return b && b.hero===props.state.query.champion ? b.items : undefined;
});
async function pick(id:number, add:boolean) {
 if(busy.value)return;
 busy.value=true;error.value="";
 try{
   acceptGuide(await Service.GuidePickedAugments(props.state.scope,props.state.query.champion,id,add));
   if(add)search.value="";
 }catch(e){error.value=errorMessage(e)}finally{busy.value=false}
}
function hint(a: Augment) {
 const {query} = props.state;
 return query.mode === "aram-mayhem"
   ? explain(a, query.champion, picked.value, items.value) : "";
}
const matches = computed(() => directory.value.filter(a => (localOnly.value || a.tier>=0 || search.value.trim()) &&  (!rarity.value || a.rarity === rarity.value) && !picked.value.some(p=>p.id===a.id) && matchesCard(a,search.value)));
const visible = computed(() => expanded.value || search.value.trim() ? matches.value : matches.value.slice(0, 6));
function quality(a: Augment) { return ({ 1: uiText.mayhemAugments.silver, 4: uiText.mayhemAugments.gold, 8: uiText.mayhemAugments.prismatic } as Record<number, string>)[a.rarity] || uiText.mayhemAugments.unknownQuality; }
function tier(a: Augment) { return a.tier<0?t.local:arena.value ? uiText.mayhemAugments.recommended : a.tier === 0 ? uiText.mayhemAugments.overpowered : uiText.mayhemAugments.tier(a.tier); }
const comparison = ref<HTMLElement>();
async function choose(id?: number) {
 if (busy.value) return;
 const ids = id == null ? [] : selected.value.includes(id) ? selected.value.filter(a => a !== id) : [...selected.value, id];
 if (ids.length > 3) return;
 busy.value = true; error.value = '';
 const adding = ids.length > selected.value.length;
 try {
   acceptGuide(await Service.GuideCandidates(props.state.scope, props.state.query.champion, ids));
   if (adding && !arena.value) {
     await nextTick();
     comparison.value?.querySelector<HTMLElement>(".compare-augment:last-child .confirm")
       ?.scrollIntoView({block:"nearest", behavior:"instant"});
   }
 }
 catch (e) { error.value = errorMessage(e); }
 finally { busy.value = false; }
}
watch(augments, rows => {
 if (!rows.length) return;
 const current = rows;
 recordVisibleResponse("guide-render", performance.now(), () => augments.value === current);
}, { immediate: true });
</script>
<template>
 <section class="mayhem-augments" :class="{ compact, summary }" :aria-label="arena ? uiText.mayhemAugments.arenaTitle : uiText.mayhemAugments.mayhemTitle">
  <small v-if="!arena && augments.length" class="augment-footnote">{{ guideOrigin(state.base?.ledger?.actualRegion,state.base?.augmentsStatus?.version || state.base?.version) }}</small>
  <div class="augment-heading"><h3>{{ uiText.mayhemAugments.heading }}<small>{{ t.count(localOnly ? directory.length : augments.length) }}</small></h3><span v-if="localOnly">{{ t.localOnly }}</span><span v-else>OP.GG {{ arena ? uiText.mayhemAugments.recommended : uiText.mayhemAugments.tiers }}</span></div>
  <p class="augment-help">{{ uiText.mayhemAugments.help }}</p>
  <div v-if="!arena" class="recorded">
    <strong>{{ t.picked }} {{ picked.length }}/4</strong>
    <button v-for="a in picked" :key="a.id" :disabled="busy" :aria-label="t.undo(a.name)" @click="pick(a.id,false)">
      <AugmentIcon :id="a.id" :name="a.name"/> {{ a.name }} ×
    </button>
  </div>
  <div class="augment-filters">
   <input v-model="search" type="search" :aria-label="uiText.mayhemAugments.searchLabel" :placeholder="arena?t.searchPlaceholder:t.searchFast" />
   <div class="rarities" role="group" :aria-label="t.qualityFilter">
     <button v-for="r in [0,1,4,8]" :key="r" :aria-pressed="rarity===r" @click="rarity=r">{{ r===0?t.all:r===1?t.silver:r===4?t.gold:t.prismatic }}</button>
   </div>
  </div>
  <p v-if="error" class="augment-error" role="status">{{ error }}</p>
  <div ref="comparison" v-if="compared.length" class="augment-comparison" :aria-label="uiText.mayhemAugments.comparison">
   <div class="compare-heading"><strong>{{ uiText.mayhemAugments.candidates(compared.length) }}</strong><button class="secondary" :disabled="busy" @click="choose()">{{ uiText.common.clear }}</button></div>
   <div class="compare-grid"><article v-for="a in compared" :key="a.id" class="compare-augment">
    <div><b><AugmentIcon v-if="!arena" :id="a.id" :name="a.name"/> {{ a.name }}</b><span>{{ tier(a) }} · {{ quality(a) }}</span></div>
    <div class="actions">
    <button v-if="!arena" class="secondary confirm" :disabled="busy||picked.length>=4" @click="pick(a.id,true)">{{ t.confirm }}</button>
    <button class="secondary" :disabled="busy" :aria-label="uiText.mayhemAugments.remove(a.name)" @click="choose(a.id)">{{ uiText.matchBuild.removed }}</button>
    </div>
    <small v-if="hint(a)" class="insight">{{ hint(a) }}</small>
    <p v-if="arena">{{ a.description }}</p>
    <details v-else-if="a.description"><summary>{{ t.effect }}</summary><p>{{ a.description }}</p></details>
    <small v-if="arena">{{ uiText.mayhemAugments.rates(a.winRate == null ? '—' : `${a.winRate.toFixed(2)}%`, a.games ? uiText.common.gamesNative(a.games.toLocaleString()) : uiText.guidePanel.noSample) }}</small>
    <small v-else-if="a.tier>=0">{{ uiText.mayhemAugments.scores(a.performance == null ? '—' : a.performance.toFixed(1), a.popularity == null ? '—' : a.popularity.toFixed(2)) }}</small>
   </article></div>
  </div>
  <p v-if="!localOnly && state.base?.augmentsOmitted" class="augment-footnote">{{ uiText.mayhemAugments.unavailableItems(state.base.augmentsOmitted) }}</p>
  <div class="augment-list" :aria-label="uiText.mayhemAugments.listLabel">
   <div v-for="a in visible" :key="a.id" class="augment-row" :class="{ chosen: selected.includes(a.id) }">
    <label class="option"><input class="augment-check" type="checkbox" :aria-label="uiText.mayhemAugments.compare(a.name)" :checked="selected.includes(a.id)" :disabled="busy || (!selected.includes(a.id) && selected.length >= 3)" @change="choose(a.id)" />
    <span class="augment-tier">{{ tier(a) }}</span>
    <span class="augment-body"><span><b><AugmentIcon v-if="!arena" :id="a.id" :name="a.name"/> {{ a.name }}</b><small>{{ quality(a) }}</small></span><span v-if="hint(a)" class="insight">{{ hint(a) }}</span><span class="augment-desc">{{ a.description }}</span><small v-if="arena">{{ uiText.mayhemAugments.rates(a.winRate == null ? '—' : `${a.winRate.toFixed(2)}%`, a.games ? uiText.common.gamesNative(a.games.toLocaleString()) : uiText.guidePanel.noSample) }}</small></span>
    </label>
    <button v-if="!arena" class="record" :disabled="busy||picked.length>=4" @click="pick(a.id,true)">{{ t.record }}</button>
   </div>
  </div>
  <p v-if="!matches.length" class="augment-help">{{ uiText.mayhemAugments.empty }}</p>
  <button v-if="matches.length > 6 && !search.trim()" class="secondary augment-more" :aria-expanded="expanded" @click="expanded = !expanded">{{ expanded ? uiText.mayhemAugments.collapse : uiText.mayhemAugments.expand(matches.length) }}</button>
  <p v-if="arena" class="augment-footnote">{{ uiText.mayhemAugments.arenaHelp }}</p>
  <p v-else class="augment-footnote">{{ uiText.mayhemAugments.mayhemHelp }}</p>
 </section>
</template>
<style scoped>
.recorded,.rarities,.option,.recorded button {display:flex;align-items:center;gap:6px}
.recorded,.augment-filters{flex-wrap:wrap;margin-bottom:8px}
.option{min-width:0;align-items:flex-start;flex:1;cursor:pointer}
.recorded button,.rarities button,.record{border:1px solid var(--border);padding:4px 6px;background:var(--panel);color:var(--text);font-size:12px;border-radius:5px;cursor:pointer}
.rarities button[aria-pressed=true],.recorded button,.record{color:var(--accent);border-color:currentColor}
.record{flex:none}
.augment-filters input[type=search]{min-width:145px}
.augment-list .augment-row{cursor:default}
.compare-augment .actions{display:flex;flex-wrap:wrap;gap:6px}
.compare-augment .confirm{color:var(--accent);border-color:currentColor;scroll-margin-block:64px}
.compare-augment summary{color:var(--muted);font-size:12px;cursor:pointer;margin:5px 0}
.compare-augment b{overflow-wrap:anywhere}

.mayhem-augments .insight{display:block;color:var(--accent);font-size:12px;margin-top:5px;line-height:1.5}
.mayhem-augments{width:100%;min-width:0;font-size:13px;color:var(--text)}
.augment-heading,.compare-heading{display:flex;align-items:center;justify-content:space-between;gap:8px}
.augment-heading h3{margin:0;font-size:14px}.augment-heading small,.augment-heading>span{font-size:11px;color:var(--muted);font-weight:400}
.augment-help,.augment-footnote{font-size:12px;line-height:1.65;color:var(--muted);margin:8px 0 12px}
.augment-filters{display:flex;gap:8px;margin-bottom:12px}.augment-filters input{flex:1;width:0;min-width:0}.augment-filters select{max-width:110px}.augment-filters input,.augment-filters select{font:inherit;font-size:12px;min-height:32px;border:1px solid var(--border);border-radius:5px;color:var(--text);background:var(--input-bg);padding:6px 8px}.augment-filters input::placeholder{color:var(--muted)}
.augment-list{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));column-gap:24px}.compact .augment-list{grid-template-columns:1fr}
.augment-row{display:flex;align-items:flex-start;gap:9px;padding:10px 0;border-top:1px solid var(--border);cursor:pointer;min-width:0}
.mayhem-augments.compact{width:auto}
.compact .augment-row{gap:6px}
.augment-row input{flex:none;width:14px;height:14px;margin:3px 0 0;accent-color:var(--accent)}
.augment-tier{flex:none;width:32px;padding-top:2px;font-size:12px;font-weight:700;color:var(--accent);font-variant-numeric:tabular-nums}
.augment-body{min-width:0;flex:1}.augment-body>span:first-child{display:flex;gap:8px;align-items:baseline;justify-content:space-between}.augment-body b{font-weight:600;overflow-wrap:anywhere}.augment-body small{font-size:11px;white-space:nowrap;color:var(--muted)}
.augment-desc{display:block;margin-top:5px;font-size:12px;line-height:1.65;color:var(--muted);white-space:pre-line;overflow-wrap:anywhere}
.chosen .augment-body b{color:var(--accent)}.augment-comparison{padding:12px;border:1px solid var(--border);margin:14px 0;border-radius:4px;background:var(--surface-2)}
.compare-heading{font-size:12px}.compare-heading button,.compare-augment button,.augment-more{font-size:12px;min-height:28px;border:1px solid var(--border);border-radius:5px;padding:4px 9px;color:var(--button-text);background:var(--button-bg);cursor:pointer}.mayhem-augments button:disabled{cursor:default;opacity:.7}.mayhem-augments :is(button,input,select):focus-visible{outline:2px solid var(--accent);outline-offset:2px}
.compare-grid{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:14px;margin-top:12px}.compare-augment{min-width:0}.compare-augment>div:first-child{display:grid;gap:5px}.compare-augment>div:first-child>span{color:var(--accent);font-size:12px}.compare-augment p{line-height:1.75;white-space:pre-line;overflow-wrap:anywhere;font-size:12px}.compare-augment small{display:block;color:var(--muted);font-size:11px;line-height:1.7;font-variant-numeric:tabular-nums}.compare-augment button{margin-top:8px}
.augment-more{margin-top:8px}.augment-footnote{margin:12px 0 0;font-size:11px}.augment-error{color:var(--enemy);font-size:12px}.compact .compare-grid{grid-template-columns:1fr}.compact .compare-augment+.compare-augment{border-top:1px solid var(--border);padding-top:10px}
@media(max-width:600px){.augment-list{grid-template-columns:1fr}.compare-grid{grid-template-columns:1fr}}
</style>
