<script setup lang="ts">
import { useRuneApply } from '../composables/useRuneApply';
import { recordVisibleResponse } from "../responseMetrics";
import { uiText } from "../uiText";
import { computed, ref, watch } from 'vue';
import * as Service from "../apiClient";
import type { Snapshot } from '../../bindings/leaguepingo/internal/core/models';
import { useGuide, acceptGuide } from '../useGuide';
import { maxMatchupTipCount, resolveMatchupCoachingMode, saveMatchupCoachingPrefs, useMatchupCoachingPrefs } from '../design/matchupCoachingPolicy';
import { championName, gameAsset } from '../gameAssets';
import { errorMessage } from '../presentation';
import GameIcon from './GameIcon.vue';
import RuneIcon from './RuneIcon.vue';
import MayhemAugments from './MayhemAugments.vue';
import { canRecordMayhem } from '../hextechInsights';
import ExperimentalBadge from './ExperimentalBadge.vue';
const props=defineProps<{snapshot:Snapshot|null;mayhem?:string;compact?:boolean;summary?:boolean;gameTimeSec?:number|null;openingGateConfirmed?:boolean}>();
const state=useGuide(),error=ref(''),busy=ref(false),expanded=ref(false),showDetail=ref(false);
const condensed=computed(()=>!!props.summary||(!props.compact&&!showDetail.value));
const self=computed(()=>props.snapshot?.participants?.find(p=>p.key===props.snapshot?.selfKey));
const teachingExpanded=ref(false);
const swiftLobby=computed(()=>props.snapshot?.queueId===480 &&
  ['Lobby','Matchmaking','ReadyCheck'].includes(props.snapshot.phase));
const relevant=computed(()=>(!swiftLobby.value || (state.value?.reference && state.value.query.position===self.value?.position)) && state.value?.query.champion===self.value?.championId&&state.value?.scope===`${props.snapshot?.connectionId}:${props.snapshot?.selfKey||''}:${props.snapshot?.gameId||0}`);
const current=computed(()=>relevant.value?state.value:null);
const guide=computed(()=>current.value?.matchup??current.value?.base);
const { target: runeTarget, busy: runeBusy, label: runeLabel, failure: runeFailure, apply: applyRunes } =
  useRuneApply(() => props.snapshot, () => guide.value);
watch(() => guide.value?.responseId, id => {
 if (!id) return;
 recordVisibleResponse(null,performance.now(),() => shown.value && guide.value?.responseId===id,id);
}, {flush:"post"});
const enemies=computed(()=>props.snapshot?.participants?.filter(p=>p.team==='enemy'&&p.championId)||[]);
const sections=computed(()=>guide.value?.builds?.filter(s=>!condensed.value||s.label===uiText.guidePanel.coreItems)||[]);
const coachingPrefs=useMatchupCoachingPrefs();
// Explicit consent belongs to this phase and matchup. Closing coaching does
// not collapse the player's equipment guide or silently reopen detailed tips.
watch([
  () => props.snapshot?.connectionId, () => props.snapshot?.gameId, () => self.value?.championId,
], () => { showDetail.value=false; });
watch([
  () => props.snapshot?.phase, () => props.snapshot?.queueId, () => current.value?.scope,
  () => self.value?.championId, () => current.value?.query.position,
  () => current.value?.query.opponent, () => current.value?.query.mode,
  () => !!guide.value,
], () => {
  teachingExpanded.value=false;
});
watch([() => coachingPrefs.value.enabled, () => coachingPrefs.value.inGameHints], () => {
  teachingExpanded.value=false;
}, { flush: 'sync' });
function toggleGuide() {
  showDetail.value=!showDetail.value;
  teachingExpanded.value=showDetail.value && coachingMode.value==='brief';
}
const coachingMode=computed(()=>resolveMatchupCoachingMode({
  prefs: coachingPrefs.value,
  phase: props.snapshot?.phase || '',
  gameTimeSec: props.gameTimeSec ?? null,
  movementLockedConfirmed: props.openingGateConfirmed === true,
  userExpanded: teachingExpanded.value,
}));
const tips=computed(()=>{
  const raw=guide.value?.tips || [];
  if (!raw.length) return [];
  if (current.value?.query.mode === 'arena') return raw.slice(0, condensed.value ? 2 : undefined);
  const limit=maxMatchupTipCount(coachingMode.value, props.snapshot?.phase || '');
  return limit > 0 ? raw.slice(0, limit) : [];
});
function toggleCoaching(){
  saveMatchupCoachingPrefs({ ...coachingPrefs.value, enabled: !coachingPrefs.value.enabled });
}
const shown=computed(()=>current.value?.status!=='disabled'&&(!props.summary||!!guide.value||canRecordMayhem(current.value))&&!!self.value?.championId&&
  (swiftLobby.value ? self.value.championState==='intent' && !!self.value.position :
    ['ChampSelect','GameStart','InProgress','Reconnect'].includes(props.snapshot?.phase||'') &&
    !(props.snapshot?.queueId===480 && props.snapshot.phase==='ChampSelect')));
async function select(position:string,opponent:number,retry=false){if(busy.value)return;error.value='';busy.value=true;try{acceptGuide(await Service.SelectGuide(position,opponent,retry));}catch(e){error.value=errorMessage(e);}finally{busy.value=false;}}
const guideRegion = computed(() => {
  const l = guide.value?.ledger;
  if (!l) return "";
  const label = uiText.guidePanel.regions[(l.actualRegion || "unknown").toLowerCase()] ?? uiText.guidePanel.regions.unknown;
  return l.degraded ? `${label}·${uiText.guidePanel.degradedRegion}` : label;
});
function missingBuildIcon(ids:number[]|null,section:string){return (ids||[]).some(id=>!gameAsset(section===uiText.common.spells?'spells':'items',id));}
function changePosition(event:Event){void select((event.target as HTMLSelectElement).value,0);}
function changeOpponent(event:Event){void select(current.value?.query.position||'',Number((event.target as HTMLSelectElement).value));}
</script>
<template>
 <section v-if="shown" class="guide-panel" :class="{compact,summary,brief:condensed}" :aria-label="uiText.guidePanel.liveTitle">
  <header class="guide-heading"><div><h2>{{summary?uiText.clientSidebar.guide:uiText.common.guide}} <small>{{current?.modeLabel}}</small> <ExperimentalBadge :feature="uiText.guidePanel.label"/></h2><p>{{championName(self?.championId||0)}}<template v-if="current?.query.opponent"> <span>{{ uiText.guidePanel.versus }}</span> {{championName(current.query.opponent)}}</template></p></div><span v-if="current?.status==='loading'" class="guide-loading" role="status">{{ uiText.common.preparing }}</span><button v-if="!compact&&!summary&&guide" class="text-button" :aria-expanded="showDetail" @click="toggleGuide">{{showDetail?uiText.guidePanel.collapse:uiText.guidePanel.expand}}</button></header>
  <div v-if="!summary && current && !['idle','unsupported'].includes(current.status)" class="guide-filters">
   <label v-if="!swiftLobby && ['ranked','flex'].includes(current.query.mode)">{{ uiText.guidePanel.currentRole }}<select :aria-label="uiText.guidePanel.guideRole" :disabled="busy" :value="current.positionExplicit?current.query.position:''" @change="changePosition"><option value="">{{ uiText.guidePanel.chooseRole }}</option><option value="top">{{ uiText.common.top }}</option><option value="jungle">{{ uiText.common.jungle }}</option><option value="mid">{{ uiText.common.middle }}</option><option value="adc">{{ uiText.common.bottom }}</option><option value="support">{{ uiText.app.automationShort }}</option></select></label>
   <label v-if="current.query.mode==='ranked'&&!current.reference&&current.query.position">{{ uiText.guidePanel.opponent }}<select :aria-label="uiText.guidePanel.opponentLabel" :value="current.query.opponent" :disabled="busy" @change="changeOpponent"><option :value="0">{{ uiText.guidePanel.genericOpponent }}</option><option v-for="p in enemies" :key="p.key" :value="p.championId">{{championName(p.championId||0)}}</option></select></label>
   <button class="text-button" :disabled="busy||current.status==='loading'" @click="select(current.query.position,current.query.opponent,true)">{{ uiText.guidePanel.refresh }}</button>
  </div>
  <p v-if="error||current?.message" class="guide-status" role="status">{{error||current?.message}}</p>
  <p v-if="current?.reference" class="guide-status">{{ swiftLobby ? uiText.guidePanel.swiftReference : uiText.guidePanel.rankedReference }}</p>
  <p v-if="current?.stale||current?.versionMismatch" class="guide-status">{{current.versionMismatch?uiText.guidePanel.versionMismatch:uiText.guidePanel.cached}}</p>
   <MayhemAugments v-if="current && (canRecordMayhem(current) || (current.query.mode==='arena' && current.base?.augments?.length))" :key="`${current.scope}:${current.query.champion}`" :state="current" :payload="mayhem" :compact="compact" :summary="summary"/>
  <div v-if="guide" class="guide-content">
   <p v-if="guide?.augmentsStatus && guide.augmentsStatus.state!=='ready'" role="status">{{uiText.guidePanel.partStatus(uiText.guidePanel.augments,guide.augmentsStatus.state)}}</p>
   <p v-if="guide?.buildsStatus && guide.buildsStatus.state!=='ready'" role="status">{{uiText.guidePanel.partStatus(uiText.guidePanel.build,guide.buildsStatus.state)}}</p>
   <p v-if="guide.referenceNote" class="guide-status">{{guide.referenceNote}}</p>
   <p v-if="guide.notice && current?.message!==guide.notice" class="guide-status">{{guide.notice}}</p>
   <div class="guide-builds"><section v-for="section in sections" :key="section.label"><h3>{{section.label}}</h3><div v-for="(build,n) in (section.options||[]).slice(0,expanded&&!condensed?3:1)" :key="n" class="guide-build-row"><span class="guide-build-choice"><span class="guide-item-icons"><GameIcon v-for="(id,i) in build.ids" :key="i" :id="id" :kind="section.label===uiText.common.spells?'spells':'items'" :size="compact||summary?26:32" :title="build.names?.[i]||''"/></span><small v-if="missingBuildIcon(build.ids,section.label)" class="guide-build-names">{{(build.ids||[]).map((id,i)=>build.names?.[i]||`#${id}`).join(' · ')}}</small></span><span v-if="!summary" class="guide-build-rate"><b>{{build.winRate==null?'—':`${build.winRate.toFixed(1)}%`}}</b><small>{{build.games?uiText.common.gamesNative(build.games.toLocaleString()):uiText.guidePanel.noSample}}</small></span></div></section></div>
   <section v-if="guide.runes?.length" class="guide-runes"><h3>{{ uiText.common.runes }} <button v-if="runeTarget" type="button" class="apply-runes" :title="uiText.runeApply.hint" :disabled="runeBusy" aria-live="polite" @click="applyRunes">{{ runeLabel }}</button></h3>
   <span v-if="runeFailure" role="status" class="rune-failure">{{ runeFailure }}</span>
   <div><RuneIcon v-for="(id,i) in guide.runes" :key="i" :id="id" :size="26" :title="guide.runeNames?.[i]||''"/></div><p v-if="!condensed">{{guide.runeNames?.join(' · ')}}</p></section>
   <section v-if="guide.skills?.length&&!condensed"><h3>{{ uiText.guidePanel.skillOrder }}</h3><ol class="guide-skills"><li v-for="(skill,i) in guide.skills" :key="i"><small>{{i+1}}</small><b>{{skill}}</b></li></ol></section>
   <section v-if="tips.length" class="guide-tips" :class="{detailed:current?.query.mode!=='arena' && coachingMode==='detailed'}">
    <h3>{{current?.query.mode==='arena'?uiText.guidePanel.partners:uiText.guidePanel.matchup}} <small>{{current?.query.mode==='arena'?uiText.guidePanel.arenaSource:uiText.guidePanel.riftReference}}</small></h3>
    <div v-if="current?.query.mode!=='arena'" class="teaching-actions">
     <button class="text-button" type="button" :aria-expanded="teachingExpanded" @click="teachingExpanded=!teachingExpanded">{{ teachingExpanded ? uiText.guidePanel.coachingCollapse : uiText.guidePanel.coachingExpand }}</button>
     <button class="text-button" type="button" @click="toggleCoaching">{{ uiText.guidePanel.coachingDisable }}</button>
    </div>
    <div v-for="tip in tips" :key="tip.label"><h4>{{tip.label}}</h4><p>{{tip.text}}</p></div>
   </section>
   <p v-else-if="current?.query.mode!=='arena' && guide.tips?.length && coachingMode==='hidden'" class="guide-status">{{ uiText.guidePanel.coachingInGameHidden }} <button class="text-button" type="button" @click="teachingExpanded=true">{{ uiText.guidePanel.coachingViewNow }}</button> <button class="text-button" type="button" @click="toggleCoaching">{{ uiText.guidePanel.coachingDisable }}</button></p>
   <p v-else-if="current?.query.mode!=='arena' && guide.tips?.length && !coachingPrefs.enabled" class="guide-status">{{ uiText.guidePanel.coachingMuted }} <button class="text-button" type="button" @click="toggleCoaching">{{ uiText.guidePanel.coachingEnable }}</button></p>
   <button v-if="!condensed" class="text-button guide-more" @click="expanded=!expanded">{{expanded?uiText.guidePanel.collapseAlternatives:uiText.guidePanel.expandAlternatives}}</button>
   <footer><span>{{ uiText.guidePanel.attribution(`${guideRegion ? `${guideRegion} · ` : ''}${guide.version?`${['aram-mayhem','arena','urf','nexus-blitz'].includes(current?.query.mode||'')?uiText.guidePanel.sourceVersion:uiText.common.version} ${guide.version}`:uiText.guidePanel.noVersion}`, new Date(guide.fetchedAt).toLocaleString()) }}</span><a v-if="!summary" :href="guide.sourceUrl" target="_blank" rel="noopener noreferrer">{{ uiText.guidePanel.sourceLink }}</a></footer>
  </div>
  <p v-if="current?.sourceUrl && !guide" class="guide-status"><a :href="current.sourceUrl" target="_blank" rel="noopener noreferrer">{{ uiText.guidePanel.championLink }}</a></p>
  <p v-else-if="!current" class="guide-status">{{ uiText.guidePanel.syncing }}</p>
 </section>
</template>
<style scoped>
.guide-runes h3 { display:flex; align-items:center; gap:10px; }
.apply-runes { padding:3px 9px; border:1px solid currentColor; border-radius:5px; background:transparent; color:var(--accent); cursor:pointer; font:inherit; font-size:12px; }
.apply-runes:disabled { opacity:.65; cursor:wait; }
.rune-failure { display:block; margin-bottom:6px; color:var(--text); font-size:12px; }

/* Scope inside :where and retain original specificity with :is; child boundaries use :deep. */
:where(.guide-panel):is(.overlay-shell .guide-panel) {
 --panel: #1a2427;
 --surface-2: #253531;
 --input-bg: #141c20;
 --button-bg: #253531;
 --button-text: #e5eadb;
 --hover: #30463c;
}
</style>
<style scoped>
.guide-panel{min-width:0;border:1px solid var(--border);border-radius:7px;background:var(--panel);margin:12px 0;color:var(--text);font-size:13px;}.guide-heading{display:flex;align-items:flex-start;justify-content:space-between;gap:12px;padding:14px 16px;border-bottom:1px solid var(--border);}.guide-heading h2{font-size:15px;margin:0 0 5px;}.guide-heading h2 small{font-size:12px;color:var(--muted);font-weight:400;margin-left:8px;}.guide-heading p{font-size:13px;margin:0;line-height:1.6;}.guide-heading p span{color:var(--muted);margin:0 5px;}.guide-loading,.guide-status{font-size:12px;color:var(--muted);line-height:1.7;}.guide-loading{white-space:nowrap;}.guide-status{padding:0 16px;}.guide-filters{display:flex;gap:12px;align-items:flex-end;flex-wrap:wrap;padding:12px 16px 0;}.guide-filters label{display:grid;gap:5px;color:var(--muted);font-size:12px;min-width:0;}.guide-filters select{max-width:100%;min-height:30px;font-size:12px;}.guide-content{padding:14px 16px;min-width:0;}.guide-content h3{font-size:13px;margin:0 0 10px;}.guide-content h3 small{font-size:11px;color:var(--muted);font-weight:400;}.guide-builds{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:20px 24px;}.guide-build-row{display:flex;align-items:center;justify-content:space-between;gap:8px;margin-bottom:8px;}.guide-build-choice{display:grid;gap:6px;min-width:0;flex:1;}.guide-build-names{font-size:12px;line-height:1.6;color:var(--muted);overflow-wrap:anywhere;}.guide-item-icons{display:flex;flex-wrap:wrap;gap:4px;}.guide-build-rate{display:grid;text-align:right;font-size:12px;font-variant-numeric:tabular-nums;flex:none;}.guide-build-rate small{font-size:11px;color:var(--muted);margin-top:3px;}.guide-content>section{margin-top:20px;}.guide-runes>div{display:flex;flex-wrap:wrap;gap:6px;}.guide-runes p{color:var(--muted);font-size:12px;line-height:1.7;}.guide-skills{display:flex;flex-wrap:wrap;list-style:none;padding:0;margin:0;gap:4px;}.guide-skills li{display:grid;text-align:center;gap:4px;}.guide-skills small{font-size:11px;color:var(--muted);}.guide-skills b{padding:5px 7px;border:1px solid var(--border);background:var(--surface-2);border-radius:3px;font-size:12px;}.guide-tips h4{font-size:12px;margin:14px 0 5px;}.guide-tips p{font-size:13px;line-height:1.85;white-space:pre-line;overflow-wrap:anywhere;margin:0;}.guide-more{margin-top:14px;}.guide-content footer{display:flex;justify-content:space-between;flex-wrap:wrap;gap:8px;border-top:1px solid var(--border);padding-top:12px;margin-top:16px;font-size:11px;color:var(--muted);line-height:1.6;}.guide-panel a{color:var(--accent);}.compact{margin:8px;}.compact .guide-heading,.compact .guide-content{padding:12px;}.compact .guide-filters{padding:10px 12px 0;}.compact .guide-filters label{width:100%;}.compact .guide-builds{grid-template-columns:1fr;gap:12px;}.compact .guide-heading p{font-size:12px;}.brief .guide-heading{padding:10px 12px;}.brief .guide-content{padding:12px;display:flex;flex-wrap:wrap;gap:12px 20px;}.brief .guide-builds{display:block;}.brief .guide-content>section{margin:0;}.brief .guide-tips{flex:1;min-width:200px;}.teaching-actions{display:flex;flex-wrap:wrap;align-items:center;gap:4px 12px;margin-bottom:6px;}
.brief .guide-tips:not(.detailed) h4,.brief .guide-tips h3{display:none;}
.brief .guide-tips:not(.detailed) p{font-size:12px;line-height:1.6;max-height:3.2em;overflow:hidden;}.brief footer{width:100%;margin:0;padding-top:8px;}@media(max-width:600px){.guide-builds{grid-template-columns:1fr;}}
</style>
