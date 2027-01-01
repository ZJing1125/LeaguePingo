<script setup lang="ts">
import { uiText } from "../uiText";
import{computed}from'vue';
import type{Match}from'../../bindings/leaguepingo/internal/core/models';
import{overviewData,heroRows,roleLabels}from'../analysisData';
import{decimal,percent}from'../presentation';
import{championName}from'../gameAssets';
import GameIcon from'./GameIcon.vue';
import RoleIcon from'./RoleIcon.vue';
defineEmits<{hero:[id:number]}>();
const props=defineProps<{activeHero?:number;matches:Match[];scope:string;inline?:boolean}>();
const data=computed(()=>overviewData(props.matches)),heroes=computed(()=>heroRows(props.matches).slice(0,3));
const rate=computed(()=>data.value.arenaOnly?data.value.arena?.firstPlaceRate:data.value.winRate);
const results=computed(()=>data.value.arenaOnly?data.value.arena?.placementGames:data.value.outcomeGames);
const circumference=2*Math.PI*36;
</script>
<template><section class="overview-performance" :class="{ inline }" :aria-label="uiText.overviewPerformance.label"><header v-if="!inline"><h2>{{ uiText.overviewPerformance.title }}</h2><span>{{scope}}</span></header><div class="performance-body" :style="!inline && !data.rolesApplicable ? {gridTemplateColumns:'repeat(2,minmax(0,1fr))'} : undefined"><div class="performance-results"><div class="result-ring"><svg viewBox="0 0 84 84" aria-hidden="true"><circle cx="42" cy="42" r="36" class="ring-track" :class="{'ring-unknown':!results}"/><circle v-if="results" cx="42" cy="42" r="36" class="ring-wins" :stroke-dasharray="`${(rate??0)*circumference/100} ${circumference}`"/></svg><strong class="analysis-sample-win">{{percent(rate)}}</strong></div><div><span>{{data.arenaOnly ? uiText.arena.firstRate + ' · ' + uiText.arena.samples(data.arena?.placementGames ?? 0) : data.outcomeGames?uiText.overviewPerformance.sample(data.outcomeGames, data.wins, data.losses):uiText.overviewPerformance.pendingParticipation}}</span><p class="average-kda">{{data.average.map(n=>n==null?'—':n.toFixed(1)).join(' / ')}}</p><strong><b class="analysis-sample-kda">{{decimal(data.kda)}}</b> <small>KDA</small></strong><small v-if="data.arenaOnly" :title="uiText.arena.topHalfHint(data.arena?.topHalfGames ?? 0)">{{ uiText.arena.average(decimal(data.arena?.averagePlace)) }} · {{ uiText.arena.topHalf }} {{ percent(data.arena?.topHalfRate) }}</small><small v-else-if="data.participationGames" :title="uiText.overviewPerformance.participationHint(data.participationGames)">{{ uiText.overviewPerformance.participation(percent(data.participation)) }}</small><small v-if="inline" class="analysis-scope">{{scope}}</small></div></div><div class="performance-heroes"><h3 v-if="!inline">{{ uiText.overviewPerformance.champions }}</h3><button type="button" v-for="hero in heroes" :key="hero.id" class="hero-option" :class="{active:activeHero===hero.id}" :aria-pressed="activeHero===hero.id" @click="$emit('hero',hero.id)"><GameIcon :id="hero.id" :size="inline ? 22 : 27"/><span><b :title="championName(hero.id)">{{championName(hero.id).split('·')[0]}}</b><small>{{ hero.arenaOnly ? uiText.arena.average(decimal(hero.arena?.averagePlace)) : uiText.overviewPerformance.championStats(hero.wins, hero.losses, decimal(hero.kda)) }}</small></span><strong>{{ hero.arenaOnly ? uiText.arena.first(percent(hero.arena?.firstPlaceRate)) : percent(hero.winRate) }}</strong></button><p v-if="!heroes.length" class="performance-empty">{{ uiText.overviewPerformance.preparing }}</p></div><div v-if="data.rolesApplicable" class="performance-roles"><h3>{{ uiText.overviewPerformance.positions }}<small>{{ uiText.overviewPerformance.knownPositions(data.knownPositions) }}</small></h3><div class="role-columns"><div v-for="role in data.positions" :key="role.role" :title="uiText.overviewPerformance.roleSample(roleLabels[role.role], role.count, data.knownPositions)"><span>{{data.knownPositions?`${Math.round(role.count*100/data.knownPositions)}%`:'—'}}</span><i><b :style="{height:`${data.knownPositions?role.count*100/data.knownPositions:0}%`}"/></i><RoleIcon :role="role.role" :style="inline ? 'width:14px;height:14px' : 'width:17px;height:17px'"/></div></div></div></div></section></template>
<style scoped>
.hero-option { width:100%; text-align:left; font:inherit; color:inherit; background:none; padding:0; border:0; }
.hero-option { cursor:pointer; }
.hero-option:hover, .hero-option.active { background:color-mix(in srgb,var(--accent) 10%,transparent); }
.hero-option.active { box-shadow:inset 3px 0 var(--accent); color:var(--accent); }

/* Scope inside :where and retain original specificity with :is; child boundaries use :deep. */
:where(.overview-performance):is(.players-workspace .analysis-layout:not(.compact) .history-column>.overview-performance){flex:none;margin-bottom:10px;}
:where(.overview-performance):is(.analysis-overview>.overview-performance){border:0;border-top:1px solid var(--border);border-radius:0;}
</style>
<style scoped>.overview-performance{container-type:inline-size;border:1px solid var(--border);background:var(--panel);border-radius:8px;min-width:0;overflow:hidden;font-variant-numeric:tabular-nums;}.overview-performance>header{display:flex;justify-content:space-between;align-items:center;gap:12px;padding:10px 14px;border-bottom:1px solid var(--border);min-height:40px;}.overview-performance h2{font-size:14px;margin:0;}.overview-performance header>span{font-size:11px;color:var(--muted);}.performance-body{display:grid;grid-template-columns:minmax(205px,1fr) minmax(170px,1fr) minmax(145px,.8fr);gap:20px;padding:14px;}.performance-results{display:flex;gap:12px;align-items:center;}.result-ring{position:relative;width:84px;height:84px;flex:none;}.result-ring svg{width:100%;height:100%;transform:rotate(-90deg);}.result-ring circle{fill:none;stroke-width:6;}.ring-track{stroke:var(--loss);opacity:.7;}.result-ring .ring-unknown{stroke:var(--border);}.result-ring .ring-wins{stroke:var(--win);}.result-ring>strong{position:absolute;inset:0;display:grid;place-items:center;font-size:19px;font-weight:600;}.performance-results>div+div{min-width:0;}.performance-results>div+div>span{font-size:11px;color:var(--muted);line-height:1.5;}.performance-results p{font-size:12px;margin:8px 0 5px;}.performance-results>div+div>strong{font-size:21px;display:block;white-space:nowrap;}.performance-results strong small{font-size:11px;color:var(--muted);font-weight:400;}.performance-results>div+div>small{display:block;font-size:11px;color:var(--muted);margin-top:5px;}.performance-body h3{font-size:11px;color:var(--muted);font-weight:400;margin:0 0 10px;}.performance-heroes>button{display:flex;gap:8px;align-items:center;margin-top:7px;}.performance-heroes>button>.game-icon{flex:none;}.performance-heroes>button>span:not(.game-icon){min-width:0;flex:1;}.performance-heroes b{display:block;font-size:13px;font-weight:500;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;}.performance-heroes small{font-size:11px;color:var(--muted);display:block;margin-top:2px;white-space:nowrap;}.performance-heroes strong{font-size:13px;font-weight:500;}.performance-roles h3{display:flex;justify-content:space-between;gap:4px;}.performance-roles h3 small{font-size:11px;}.role-columns{display:flex;justify-content:space-between;gap:8px;}.role-columns>div{display:flex;align-items:center;flex-direction:column;gap:6px;flex:1;}.role-columns span{font-size:11px;color:var(--muted);}.role-columns i{height:54px;width:15px;background:var(--raised);display:flex;flex-direction:column;justify-content:flex-end;}.role-columns i b{background:var(--win);display:block;width:100%;}.performance-empty{font-size:12px;color:var(--muted);}@container(max-width:540px){.performance-body{grid-template-columns:minmax(190px,1fr) minmax(160px,1fr);gap:14px;}.performance-roles{grid-column:1/-1;display:flex;align-items:center;gap:14px;}.performance-roles h3{width:84px;flex:none;display:block;margin:0;}.performance-roles h3 small{display:block;margin-top:4px;}.role-columns{flex:1;}.role-columns>div{flex-direction:column;gap:4px;}.role-columns i{height:38px;width:12px;}.result-ring{width:76px;height:76px;}}
.overview-performance.inline{border:0;background:transparent;border-radius:0;width:100%;container-type:normal;}
.overview-performance.inline .performance-body{display:flex;align-items:center;gap:18px;padding:0;flex-wrap:wrap;}
.overview-performance.inline .performance-results{gap:10px;flex:none;}
.overview-performance.inline .result-ring{width:58px;height:58px;}
.overview-performance.inline .result-ring>strong{font-size:14px;}
.overview-performance.inline .performance-results>div+div>span{font-size:11px;line-height:1.3;display:block;}
.overview-performance.inline .performance-results p{font-size:11px;margin:2px 0;}
.overview-performance.inline .performance-results>div+div>strong{font-size:15px;line-height:1.2;}
.overview-performance.inline .performance-results>div+div>small{margin-top:2px;font-size:11px;}
.overview-performance.inline .performance-heroes{display:flex;flex-direction:column;gap:4px;padding-left:16px;border-left:1px solid var(--border);min-width:178px;flex:1 1 178px;max-width:240px;}
.overview-performance.inline .performance-heroes>button{margin-top:0;gap:7px;}
.overview-performance.inline .performance-heroes b{font-size:12px;line-height:1.2;}
.overview-performance.inline .performance-heroes small{font-size:10px;margin-top:0;line-height:1.2;}
.overview-performance.inline .performance-heroes strong{font-size:12px;}
.overview-performance.inline .performance-roles{padding-left:16px;border-left:1px solid var(--border);flex:none;width:154px;}
.overview-performance.inline .performance-roles h3{font-size:10px;margin:0 0 3px;}
.overview-performance.inline .performance-roles h3 small{font-size:10px;}
.overview-performance.inline .role-columns{gap:6px;}
.overview-performance.inline .role-columns>div{gap:3px;}
.overview-performance.inline .role-columns span{font-size:10px;}
.overview-performance.inline .role-columns i{height:30px;width:10px;}

.analysis-sample-win,.average-kda {font-family:var(--lp-font-display);font-weight:700;font-variant-numeric:tabular-nums}
</style>
