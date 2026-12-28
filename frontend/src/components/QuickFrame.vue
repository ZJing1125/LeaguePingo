<script setup lang="ts">
import { computed, onBeforeUpdate, ref, watch } from 'vue';
import { acknowledgeQuick } from '../desktop';
import { championName, quickIconReady } from '../gameAssets';
import { quickGap } from '../design/gapText';
import { completedItems, entries } from '../design/focusEntries';
import { uiText } from '../uiText';
import GameIcon from './GameIcon.vue';

export interface QuickView {
  anchored?: boolean;
  token: number;
  frame: {
    press:number; start:number; end:number; expires:number;
    pushStart?:number; pushEnd?:number; exposureStart?:number; exposureEnd?:number;
    rows:Record<string,string>;
  };
}
const props=defineProps<{view:QuickView}>();
const panel=ref<HTMLElement>();
const copy=uiText.quick;
const order=['allies','opponents','kills','levels','feedback','self','share','build','reference','gold','alt'] as const;
// Keep the original grid tracks when a dependent fact is withdrawn.
const initial={...props.view.frame.rows};
const present=order.filter(key=>initial[key]!==undefined);
const dense=present.length>6;
const crowded=[initial.allies,initial.opponents].some(v=>v && v.split(',').length>2);
const portraitSize=crowded ? 16 : 20;
const portraits=new Set([initial.allies,initial.opponents]
  .flatMap(value=>entries(value??'')).map(entry=>entry.id).filter(quickIconReady));
const items=completedItems(initial.spikes);
const manyOpponents=items.size>1 || entries(initial.opponents??'').length>2;
function formation(row:string) {
  if (row.startsWith('seed')) return copy.seed(row[4]!);
  return copy.formation(entries(row).filter(entry=>!entry.expected).length);
}
const initialSpan=props.view.frame.pushStart!=null && props.view.frame.pushEnd!=null;
const initialExposure=props.view.frame.exposureStart!=null && props.view.frame.exposureEnd!=null;
const situation=uiText.rankedEvidence.situation;
const impact=computed(()=>{
  const [a,b]=(props.view.frame.rows.impact??'').split(',').map(Number);
  return a || b ? uiText.rankedEvidence.impact(a ? championName(a) : '',b ? championName(b) : '') : '';
});
const headline=computed(()=>{
  const [state,trend]=props.view.frame.rows.situation?.split(':') ?? [];
  if (!state || !Object.hasOwn(situation.state,state)) return copy.title;
  const label=situation.state[state as keyof typeof situation.state];
  return trend && Object.hasOwn(situation.trend,trend)
    ? label+' · '+situation.trend[trend as keyof typeof situation.trend] : label;
});
const threatId=computed(()=>{
  const value=props.view.frame.rows.feedback;
  return value && /^repeat:[1-9]\d{0,3}$/.test(value) ? Number(value.slice(7)) : 0;
});
function feedback(value:string) {
  if (/^repeat:[1-9]\d{0,3}$/.test(value)) {
    const base = copy.repeated(championName(Number(value.slice(7))));
    const { exposureStart, exposureEnd } = props.view.frame;
    return exposureStart != null && exposureEnd != null && exposureEnd > exposureStart
      ? `${base} (${clock(exposureStart)}–${clock(exposureEnd)})`
      : base;
  }
  switch (value) {
    case 'clean': case 'steady': case 'deaths': case 'objectiveClean':
    case 'pushClean': case 'tempoClean': case 'assistClean': case 'surviveClean': return copy[value];
    default: return '';
  }
}
// A long threat or build may span several lines. Preserve the original
// height even when only the exposure time is withdrawn.
onBeforeUpdate(() => {
  const header=panel.value?.querySelector<HTMLElement>('header');
  if (header && initial.situation && !props.view.frame.rows.situation && !header.style.height) {
    header.style.boxSizing='border-box';
    header.style.height=header.getBoundingClientRect().height+'px';
  }
  const footer=panel.value?.querySelector<HTMLElement>('footer');
  if (footer && (props.view.frame.pushStart==null || !impact.value) && !footer.style.height) {
    footer.style.height=footer.getBoundingClientRect().height+'px';
  }
  for (const row of Array.from(panel.value?.querySelectorAll<HTMLElement>('[data-fact]') ?? [])) {
    const key = row.dataset.fact;
    if (key==='opponents' && initial.spikes && !props.view.frame.rows.spikes) {
      for (const badge of Array.from(row.querySelectorAll<HTMLElement>('.candidate.equipped'))) {
        badge.style.boxSizing='border-box';
        badge.style.width=badge.getBoundingClientRect().width+'px';
      }
      row.style.height=row.getBoundingClientRect().height+'px';
    }
    if (key==='opponents' && !props.view.frame.rows.feedback) {
      const badge=row.querySelector<HTMLElement>('.candidate.threat');
      if (badge) {
        // Keep line breaks and neighbours fixed after the threat label retires.
        badge.style.boxSizing='border-box';
        badge.style.width=badge.getBoundingClientRect().width+'px';
        badge.style.paddingInline='2px 4px';
        row.style.height=row.getBoundingClientRect().height+'px';
      }
    }
    const shorter = key==='feedback' && initialExposure && props.view.frame.exposureStart==null;
    if (key && (!props.view.frame.rows[key] || shorter) && !row.style.height) {
      row.style.height = row.getBoundingClientRect().height + 'px';
    }
  }
});
const clock=(seconds:number)=>Math.floor(seconds/60)+':'+String(seconds%60).padStart(2,'0');

// Run after Vue commits the whole packet. Superseded callbacks must not
// authorize a different press, even if the original window never appeared.
watch(()=>props.view, (view,_,cancel)=>{
  const id=requestAnimationFrame(()=>{
    const box=panel.value?.getBoundingClientRect();
    if (props.view!==view || Date.now()>=view.frame.expires || !box || !box.width || !box.height ||
        box.top<0 || box.left<0 || box.bottom>window.innerHeight || box.right>window.innerWidth) return;
    acknowledgeQuick(view.token);
  });
  cancel(()=>cancelAnimationFrame(id));
},{immediate:true,flush:'post'});
</script>

<template>
  <section ref="panel" :class="{anchored:view.anchored,dense,crowded}" class="quick-frame lp-surface lp-u3-surface" :aria-label="copy.title">
    <header><strong>{{ headline }}</strong><time>{{ clock(view.frame.start) }} – {{ clock(view.frame.end) }}</time></header>
    <dl>
      <div v-for="key in present" :key="key" :data-fact="key" :class="{withdrawn: !view.frame.rows[key], caution:key==='feedback' && (initial.feedback==='deaths'||initial.feedback?.startsWith('repeat:'))}">
        <template v-if="key==='allies' || key==='opponents'">
          <dt>{{ copy[key] }} · {{ formation(initial[key]!) }}</dt>
          <dd class="candidates">
            <span v-for="entry in entries(view.frame.rows[key]??'')" :key="entry.id" class="candidate" :class="{me:entry.self, expected:entry.expected, equipped:key==='opponents' && items.has(entry.id) && view.frame.rows.spikes, threat:key==='opponents' && entry.id===threatId}">
              <GameIcon v-if="portraits.has(entry.id)" :id="entry.id" :size="portraitSize"/>
              <span v-else class="portrait-fallback" aria-hidden="true" :data-initial="entry.hero.slice(0,1)" :style="{width:portraitSize+'px',height:portraitSize+'px'}"></span>
              <small v-if="entry.self">{{ copy.me }}</small>{{ entry.hero }}<i v-if="entry.expected" class="expected-tag">{{ copy.expected }}</i><b v-if="entry.surprise">{{ copy.surprise }}</b><em v-if="key==='opponents' && entry.id===threatId" class="threat-tag">{{ copy.threat }}</em>
              <i v-if="key==='opponents' && view.frame.rows.spikes && items.has(entry.id)" class="spike-tag">
                {{ copy.completed(manyOpponents ? undefined : items.get(entry.id)) }}
              </i>
            </span>
          </dd>
        </template>
        <template v-else-if="(key==='kills'||key==='levels') && initial[key]?.startsWith('gap:')">
          <dt>{{ uiText.rankedEvidence[key] }}</dt>
          <dd>{{ view.frame.rows[key] ? quickGap(view.frame.rows[key]!) : '' }}</dd>
        </template>
        <template v-else>
          <dt>{{ copy[key] }}</dt><dd>{{ key==='feedback'?feedback(view.frame.rows[key]??''):view.frame.rows[key] }}</dd>
        </template>
      </div>
    </dl>
    <footer v-if="initial.impact || initialSpan">
      <span v-if="impact">{{ impact }}</span>
      <span v-if="initialSpan && view.frame.pushStart!=null && view.frame.pushEnd!=null">
        {{ impact ? ' · ' : '' }}{{ clock(view.frame.pushStart) }}–{{ clock(view.frame.pushEnd) }} · {{ initial.impact ? copy.shortEvidence : copy.evidence }}
      </span>
    </footer>
  </section>
</template>

<style scoped>
.quick-frame {
  position: fixed; top: 50%; left: 50%; transform: translate(-50%, -50%);
  width: clamp(min(360px, 94vw), var(--lp-u3-quick-width), 94vw);
  box-sizing: border-box; pointer-events: none;
  padding: clamp(12px, 1.3cqw, 24px) clamp(14px, 1.55cqw, 28px);
  background: linear-gradient(135deg, #0f232af8, #0a131cf8 48%, #141923f8);
  border: 1px solid rgb(168 200 196 / 28%); border-radius: max(8px, .78cqw);
  box-shadow: var(--lp-rim), 0 1.3cqw 4.2cqw rgb(0 0 0 / 62%);
  color: var(--lp-ink); font: clamp(14px, 1.25cqw, 20px)/1.4 var(--lp-font-sans);
  font-variant-numeric: tabular-nums;
}
.quick-frame.anchored { width: calc(100vw - 40px); }
header, dl div { display: flex; align-items: baseline; justify-content: space-between; gap: 12px; }
header { padding-bottom: .65em; border-bottom: 1px solid var(--lp-line-hi); }
header strong { font-size: 1.12em; }
time { color: var(--lp-ally); font-family: var(--lp-font-mono); }
dl { margin: .35em 0 0; }
dl div { padding: .37em 0; align-items: center; min-height: 2.2em; box-sizing: border-box; }
.withdrawn { visibility: hidden; }
dt { color: var(--lp-ink-2); font-size: .92em; flex-shrink: 0; }
dd { margin: 0; font-weight: 650; text-align: right; overflow-wrap: anywhere; }
[data-fact="share"] dd, [data-fact="self"] dd { color: var(--lp-ally); }
[data-fact="build"] dd, [data-fact="reference"] dd, [data-fact="gold"] dd { color: var(--lp-gold); }
[data-fact="alt"] dd { color: var(--lp-ally); }
footer {color:var(--lp-ink-2);font-size:.85em;text-align:right}
.dense dl div {padding-block:.16em;min-height:1.8em}
.candidates {display:flex;flex-wrap:wrap;gap:3px 8px;justify-content:flex-end}
.candidate {display:inline-flex;align-items:center;gap:4px;max-width:100%}
.portrait-fallback {display:inline-grid;place-items:center;flex:none;border-radius:2px;background:var(--lp-ally-soft);font-size:.8em;line-height:1}
.portrait-fallback::before {content:attr(data-initial)}
.candidate.me {padding:0 4px 0 2px;border-radius:5px;background:var(--lp-ally-soft);box-shadow:inset 0 0 0 1px rgb(116 235 198 / 32%)}
.candidate.threat {padding:0 4px 0 2px;border-radius:5px;background:var(--lp-enemy-soft);box-shadow:inset 0 0 0 1px rgb(255 142 122 / 38%)}
.candidates small,.candidates b,.candidates .threat-tag,.candidates .expected-tag {font-size:.82em;padding:0 4px;border-radius:4px;background:var(--lp-ally-soft);font-style:normal;font-weight:700}
.candidates b {color:var(--lp-gold);background:var(--lp-gold-soft)}
.candidates .expected-tag {color:var(--lp-ink-2);background:rgb(255 255 255 / 10%);font-weight:600}
.spike-tag {font-size:.85em;color:var(--lp-gold);font-weight:600;font-style:normal}
.candidates .threat-tag {color:var(--lp-enemy);background:var(--lp-enemy-soft)}
[data-fact="allies"] dd,[data-fact="feedback"] dd {color:var(--lp-ally)}
[data-fact="opponents"] dd,.caution dd {color:var(--lp-enemy)}
@media(max-height:380px) {
  .dense {font-size:12px;line-height:1.28;padding:6px 10px}
  .dense header {padding-bottom:.3em}
  .dense dl {margin-top:.2em;display:grid;grid-template-columns:1fr 1fr;column-gap:10px}
  .dense dl div {grid-column:1/-1;min-height:1.35em;padding-block:.05em;gap:6px}
  .dense dl :is([data-fact="self"],[data-fact="share"],[data-fact="kills"],[data-fact="levels"]) {grid-column:auto}
  .dense .candidates {gap:2px 5px}
  .dense footer {font-size:.8em;line-height:1.25}
}
@media(max-width:440px) {
  dl div {gap:8px}
}
[data-fact="feedback"].caution dd {color:var(--lp-ink)}
@media(max-width:540px) {
 .crowded .candidates {gap:2px 6px;font-size:12px}
 .crowded .candidates span {white-space:nowrap}
 .dense dl {display:grid;grid-template-columns:1fr 1fr;column-gap:10px;font-size:12px}
 .dense dl div {grid-column:1/-1;gap:4px}
 .dense dl :is([data-fact="self"],[data-fact="share"],[data-fact="kills"],[data-fact="levels"]) {grid-column:auto}
}
</style>
