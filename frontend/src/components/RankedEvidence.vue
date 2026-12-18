<script setup lang="ts">
import type { LiveSnapshot, GapFact } from '../composables/useLiveGame';
import { clock } from '../analysisData';
import { championName } from '../gameAssets';
import { entries } from '../design/focusEntries';
import { uiText } from '../uiText';

defineProps<{focus:NonNullable<LiveSnapshot['focus']>}>();
const copy=uiText.rankedEvidence;
const quick=uiText.quick;
const sides=['allies','opponents'] as const;
const time=(sec:number)=>clock(sec*1000);
const signed=(value:number)=>value>0?'+'+value:String(value);
function gap(fact:GapFact) {
  if (!fact.known) return copy.unknown;
  return fact.comparable ? copy.change(signed(fact.start),signed(fact.end)) : signed(fact.end);
}
</script>
<template>
  <details class="ranked-evidence">
    <summary>{{ copy.title }} · {{ copy.range(time(focus.start),time(focus.end)) }}
      <span>{{ focus.role ? copy.roles[focus.role] : '' }} {{ focus.feedback ? quick[focus.feedback] : '' }}</span>
    </summary>
    <p v-if="focus.push"><small>{{ copy.pushRange(time(focus.push.start),time(focus.push.end)) }}</small></p>
    <template v-for="side in sides" :key="side">
      <p v-if="focus[side]">
        <strong>{{ quick[side] }} · {{ focus[side]!.startsWith('seed') ? quick.seed(focus[side]![4]!) : quick.push }}</strong>
        <span v-for="hero in entries(focus[side]!)" :key="hero.id">{{ hero.hero }} {{ hero.self ? quick.me : '' }} {{ hero.surprise ? quick.surprise : '' }}
          <small v-if="focus.push?.continuing?.split(',').includes(String(hero.id))">{{ copy.continuing }}</small>
        </span>
      </p>
    </template>
    <p v-if="focus.activityTrend && focus.deathTrend">{{ copy.activity(copy.trend[focus.activityTrend],copy.trend[focus.deathTrend]) }}</p>
    <p v-if="focus.repeatedKiller">{{ copy.range(time(focus.exposureStart!),time(focus.exposureEnd!)) }} · {{ copy.repeated(championName(focus.repeatedKiller)) }}</p>
    <template v-if="focus.evidence">
      <dl>
        <div><dt>{{ copy.levels }}</dt><dd>{{ gap(focus.evidence.levels) }}</dd></div>
        <div><dt>{{ copy.kills }}</dt><dd>{{ gap(focus.evidence.kills) }}</dd></div>
        <div><dt>{{ copy.resource }}</dt><dd>{{ focus.evidence.resource ? time(focus.evidence.resourceAt!)+' '+copy.events[focus.evidence.resource] : copy.unknown }}</dd></div>
        <div><dt>{{ copy.structure }}</dt><dd>{{ focus.evidence.structure ? time(focus.evidence.structureAt!)+' '+copy.events[focus.evidence.structure] : copy.unknown }}</dd></div>
        <div><dt>{{ copy.scaling }}</dt><dd>{{ copy.unverified }}</dd></div>
      </dl>
      <small>{{ copy.perspective }}</small>
    </template>
  </details>
</template>
<style scoped>
.ranked-evidence{margin:12px 20px;padding:12px 16px;border:1px solid var(--lp-line);border-radius:12px;background:var(--lp-elev)}
summary{cursor:pointer;font-weight:600}
summary:focus-visible{outline:2px solid var(--lp-brand);outline-offset:4px}
span{display:inline-block;margin-inline-start:12px;color:var(--lp-brand)}
dl{display:grid;grid-template-columns:repeat(auto-fit,minmax(135px,1fr));gap:12px}
small,dt{color:var(--lp-ink-2)}
dd{margin:4px 0 0;font-weight:600}
</style>
