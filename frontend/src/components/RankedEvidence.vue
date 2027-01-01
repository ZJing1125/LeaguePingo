<script setup lang="ts">
import { computed } from 'vue';
import GameIcon from './GameIcon.vue';
import { coreBalance } from '../design/coreBalance';
import { desktopGap } from '../design/gapText';
import type { LiveSnapshot } from '../composables/useLiveGame';
import { clock } from '../analysisData';
import { championName } from '../gameAssets';
import { completedItems, entries } from '../design/focusEntries';
import { uiText } from '../uiText';

const props=defineProps<{focus:NonNullable<LiveSnapshot['focus']>}>();
const copy=uiText.rankedEvidence;
const quick=uiText.quick;
function impactNames(raw:string):[string,string] {
  const [a,b]=raw.split(',').map(Number);
  return [a ? championName(a) : '',b ? championName(b) : ''];
}
const items=computed(()=>completedItems(props.focus.spikes));
const sides=['allies','opponents'] as const;
const teams=computed(()=>({
  allies:coreBalance(props.focus,'allies'), opponents:coreBalance(props.focus,'opponents'),
}));
const time=(sec:number)=>clock(sec*1000);
const axisList=(raw:string)=>raw.split(',').map(k=>copy.situation.axes[k]??k).join(' · ');
function participants(ids:string) {
  return ids.split(',').map(id=>championName(Number(id))).join('、');
}
function conversion(id:number) {
  const route=props.focus.push?.routes?.find(r=>r.championId===id);
  return route ? copy.conversion(route.structures,route.objectives,route.afterEpic) : '';
}
function event(name:keyof typeof copy.events,sec:number,side?:keyof typeof copy.side) {
  return time(sec)+' '+(side ? copy.side[side] : copy.unresolved)+' · '+copy.events[name];
}
</script>
<template>
  <details class="ranked-evidence" open>
    <summary>
      <b>{{ copy.title }} · {{ copy.range(time(focus.start),time(focus.end)) }}</b>
      <span v-if="focus.role || focus.feedback" class="self-pill">{{ focus.role ? copy.roles[focus.role] : '' }} {{ focus.feedback ? quick[focus.feedback] : '' }}</span>
    </summary>
    <div class="focus-rows">
      <p v-if="focus.decision?.headline || focus.situation?.growth" class="headline">
        <strong>{{ focus.decision?.headline || (focus.situation?.growth && copy.situation.growth[focus.situation.growth]) }}</strong>
      </p>
      <p v-if="focus.situation && focus.situation.state" class="situation-row" :class="focus.situation.state">
        <span v-if="focus.situation.phase" class="sit-phase">{{ copy.situation.phase[focus.situation.phase] }}</span>
        <strong class="sit-state">{{ copy.situation.state[focus.situation.state] }}</strong>
        <em v-if="focus.situation.trend" class="sit-trend" :class="focus.situation.trend">{{ copy.situation.trend[focus.situation.trend] }}</em>
        <em v-if="focus.situation.reversal" class="sit-reversal">{{ copy.situation.reversal }}</em>
        <span v-if="focus.situation.strengths" class="sit-edge">{{ copy.situation.strengths }}：{{ axisList(focus.situation.strengths) }}</span>
        <span v-if="focus.situation.shortfalls" class="sit-gap">{{ copy.situation.shortfalls }}：{{ axisList(focus.situation.shortfalls) }}</span>
      </p>
      <p v-if="focus.push" class="push-meta"><small>{{ copy.pushRange(time(focus.push.start),time(focus.push.end)) }}</small></p>
      <div class="camps">
        <template v-for="side in sides" :key="side">
          <section :title="side==='allies'?focus.decision?.allies:focus.decision?.enemies" v-if="focus[side] || focus.progress?.[side] || (side==='opponents' && focus.repeatedKiller)">
            <p v-if="focus[side]" class="camp-row" :class="side">
              <strong>{{ focus[side]!.startsWith('seed') ? quick[side]+' · '+quick.seed(focus[side]![4]!) : side==='allies'?quick.tempo:quick.danger }}</strong>
              <small v-if="teams[side].count">{{ copy.coreCount(teams[side].count) }}</small>
              <span v-for="hero in entries(focus[side]!)" :key="hero.id" class="hero-tag">
                <GameIcon :id="hero.id" :size="24"/>{{ hero.hero }}
                <em v-if="hero.self" class="tag-me">{{ quick.me }}</em>
                <em v-if="hero.expected" class="tag-expected">{{ quick.expected }}</em>
                <em v-if="hero.surprise" class="tag-surprise">{{ quick.surprise }}</em>
                <small v-if="side==='opponents' && items.has(hero.id)">{{ quick.completed(items.get(hero.id)) }}</small>
                <small v-if="!hero.expected && focus.push?.routes" class="conversion">{{ conversion(hero.id) }}</small>
                <small v-if="teams[side].count>1 && teams[side].leader===hero.id">{{ copy.conversionLead }}</small>
                <small v-if="focus.push?.continuing?.split(',').includes(String(hero.id))">{{ copy.continuing }}</small>
              </span>
            </p>
            <p v-if="focus.progress?.[side]" class="camp-row" :class="side">
              <strong>{{ quick[side] }} · {{ participants(focus.progress[side]!) }}</strong>
              <small>{{ copy.progress(time(focus.progress.start),time(focus.progress.end)) }}</small>
            </p>
          <p v-if="side==='opponents' && focus.repeatedKiller" class="risk-row"><strong>{{ copy.personalRisk }}</strong> · {{ copy.range(time(focus.exposureStart!),time(focus.exposureEnd!)) }} · {{ copy.repeated(championName(focus.repeatedKiller)) }}</p>
          </section>
        </template>
      </div>
      <p v-if="focus.decision?.personal && focus.decision.personal!==focus.decision.headline">{{ focus.decision.personal }}</p>
      <p v-if="focus.decision?.resources && focus.decision.resources!==focus.decision.headline">{{ focus.decision.resources }}</p>
      <p v-if="focus.impact">{{ copy.impact(...impactNames(focus.impact)) }}</p>
      <p v-if="focus.signals?.allyRisk" class="risk-row">{{ copy.recentRisk(copy.side.allies,championName(focus.signals.allyRisk)) }}</p>
      <p v-if="focus.signals?.enemyRisk" class="risk-row">{{ copy.recentRisk(copy.side.opponents,championName(focus.signals.enemyRisk)) }}</p>
      <p v-if="focus.activityTrend && focus.deathTrend" class="activity-row">{{ copy.activity(copy.trend[focus.activityTrend],copy.trend[focus.deathTrend]) }}</p>

    </div>
    <template v-if="focus.evidence">
      <dl>
        <div><dt>{{ copy.levels }}</dt><dd>{{ desktopGap(focus.evidence.levels) }}</dd></div>
        <div><dt>{{ copy.kills }}</dt><dd>{{ desktopGap(focus.evidence.kills) }}</dd></div>
        <div><dt>{{ copy.resource }}</dt><dd>{{ focus.evidence.resource ? event(focus.evidence.resource,focus.evidence.resourceAt!,focus.evidence.resourceSide) : copy.unknown }}</dd></div>
        <div><dt>{{ copy.structure }}</dt><dd>{{ focus.evidence.structure ? event(focus.evidence.structure,focus.evidence.structureAt!,focus.evidence.structureSide) : copy.unknown }}</dd></div>
        <div><dt>{{ copy.spread }}</dt><dd>{{ focus.evidence.spread ? copy.sides(focus.evidence.spread.allies,focus.evidence.spread.opponents) : copy.unknown }}</dd></div>
        <div>
          <dt>{{ focus.situation?.meta ? copy.patchLabel : copy.gearLabel }}</dt>
          <dd v-if="focus.signals?.gearKnown || focus.situation?.meta">
            <span v-if="focus.signals?.gearKnown">{{ copy.gearChange(focus.signals.allyDelta,focus.signals.enemyDelta) }}</span>
            <span v-if="focus.situation?.meta">{{ focus.signals?.gearKnown ? ' · ' : '' }}{{ focus.situation.patchPairs
              ? copy.patchHint(focus.situation.patchPairs,focus.situation.priorPatch) : '' }}{{ copy.patchMeta[focus.situation.meta] }}</span>
          </dd>
          <dd v-else>{{ copy.unknown }}</dd>
        </div>
      </dl>
      <small class="footnote">{{ copy.perspective }}</small>
    </template>
  </details>
</template>
<style scoped>
.ranked-evidence{margin:14px 30px 10px;padding:14px 18px;border:1px solid var(--lp-line);border-radius:12px;background:var(--lp-solid);box-shadow:var(--lp-rim)}
summary{display:flex;align-items:center;flex-wrap:wrap;gap:10px;cursor:pointer;font-weight:600;color:var(--lp-ink);list-style:none}
summary::-webkit-details-marker{display:none}
summary:focus-visible{outline:2px solid var(--lp-brand);outline-offset:4px;border-radius:6px}
.self-pill{display:inline-flex;align-items:center;padding:2px 9px;border-radius:999px;background:var(--lp-brand-soft);color:var(--lp-brand);font-size:12px;font-weight:600}
.focus-rows{display:flex;flex-direction:column;gap:6px;margin-top:10px}
.focus-rows p{margin:0;display:flex;align-items:center;flex-wrap:wrap;gap:8px;font-size:12.5px}
.situation-row{padding:6px 10px;border-radius:8px;background:var(--lp-bg);border:1px solid var(--lp-line)}
.sit-phase{font-size:11px;padding:1px 6px;border-radius:4px;background:var(--lp-elev);color:var(--lp-ink-2);font-weight:600}
.sit-state{color:var(--lp-ink);font-weight:700}
.situation-row.strongLead .sit-state,.situation-row.lead .sit-state,.situation-row.ahead .sit-state{color:var(--lp-ally)}
.situation-row.strongDeficit .sit-state,.situation-row.deficit .sit-state,.situation-row.behind .sit-state{color:var(--lp-enemy)}
.sit-trend{font-style:normal;font-size:11.5px;color:var(--lp-ink-2)}
.sit-trend.improving{color:var(--lp-ally)}
.sit-trend.worsening{color:var(--lp-enemy)}
.sit-reversal{font-style:normal;font-size:11px;padding:1px 6px;border-radius:4px;background:var(--lp-gold-soft);color:var(--lp-gold);font-weight:600}
.sit-edge{font-size:12px;color:var(--lp-ally)}
.sit-gap{font-size:12px;color:var(--lp-enemy)}
.camp-row.allies strong{color:var(--lp-ally)}
.camp-row.opponents strong{color:var(--lp-enemy)}
.hero-tag{display:inline-flex;max-width:100%;flex-wrap:wrap;align-items:center;gap:5px;padding:2px 8px;border-radius:6px;background:var(--lp-elev);color:var(--lp-ink);font-weight:600}
.conversion{font-variant-numeric:tabular-nums;color:var(--lp-ink-2)}
.hero-tag em{font-style:normal;font-size:11px;padding:0 5px;border-radius:4px}
.tag-me{background:var(--lp-brand-soft);color:var(--lp-brand)}
.tag-expected{background:var(--lp-bg);color:var(--lp-ink-2);border:1px solid var(--lp-line)}
.tag-surprise{background:var(--lp-gold-soft);color:var(--lp-gold)}
.risk-row{padding:6px 10px;border-radius:8px;background:var(--lp-enemy-soft);color:var(--lp-enemy)}
.activity-row{color:var(--lp-ink-2)}
dl{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:8px;margin:12px 0 8px}
dl>div{padding:8px 10px;border-radius:8px;background:var(--lp-bg);border:1px solid var(--lp-line)}
small,dt{color:var(--lp-ink-2);font-size:11.5px}
dd{margin:3px 0 0;font:600 14px var(--lp-font-display);font-variant-numeric:tabular-nums;color:var(--lp-ink)}
.footnote{display:block;font-size:11px;color:var(--lp-muted)}
@media (max-width: 820px){.ranked-evidence{margin:12px 16px 8px;padding:12px 14px}}
.ranked-evidence {overflow-wrap:anywhere}
.camp-row {row-gap:5px}
.camps {display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,260px),1fr));gap:10px}
.camps section {padding:10px;border:1px solid var(--lp-line);border-radius:8px;background:var(--lp-bg)}
.camps section p+p {margin-top:6px}
.focus-rows .headline {font-size:15px}
@media(max-width:720px){dl{grid-template-columns:repeat(2,minmax(0,1fr))}}
</style>
