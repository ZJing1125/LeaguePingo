<script setup lang="ts">
import { onMounted, ref, watch } from 'vue';
import { acknowledgeQuick } from '../desktop';
import { gameAsset, quickIconReady } from '../gameAssets';
import { focusGroup } from '../design/focusEntries';
import { uiText } from '../uiText';
import { mayhemBrief } from '../hextechInsights';
import MayhemBrief from './MayhemBrief.vue';
import GameIcon from './GameIcon.vue';

export interface QuickView {
  anchored?: boolean;
  token: number;
  frame: {
    press:number; start:number; end:number; expires:number;
    pushStart?:number; pushEnd?:number; exposureStart?:number; exposureEnd?:number;
    buildItemId?:number; altItemId?:number; buildGap?:number; altGap?:number;
    altReason?:string; altSaving?:number; resource?:string; resourceSeconds?:number;
    phase?:'early'|'mid'|'late';
    rows:Record<string,string>;
  };
}
const props=defineProps<{view:QuickView}>();
const panel=ref<HTMLElement>();
const copy=uiText.quick;
const frame=props.view.frame;
const rows=frame.rows;
const brief=rows.mayhem ? mayhemBrief(rows.mayhem) : undefined;
const situation=uiText.rankedEvidence.situation;
const [state,trend]=rows.situation?.split(':')??[];
const status=state && Object.hasOwn(situation.state,state)
  ? [frame.phase && situation.phase[frame.phase], situation.state[state as keyof typeof situation.state]].filter(Boolean).join(' · ') : '';
const trendLabel=trend && Object.hasOwn(situation.trend,trend) ? situation.trend[trend as keyof typeof situation.trend] : '';
const resource=brief ? '' : frame.resource;
const growth=rows.growth==='scale'||rows.growth==='accelerate'?situation.growth[rows.growth]:'';
const feedback=rows.feedback;
const repeat=feedback?.startsWith('repeat:') ? Number(feedback.slice(7)) : 0;
const personal=feedback && ['clean','steady','deaths','objectiveClean','pushClean','tempoClean','assistClean','surviveClean'].includes(feedback)
  ? String(copy[feedback as keyof typeof copy]) : '';
const headline=(frame.resourceSeconds && resource && rows.decision?.startsWith(resource) ? '' : rows.decision) || growth || personal || trendLabel;
const spikes=new Map(rows.spikes?.split(',').map(pair=>pair.split(':').map(Number) as [number,number]));
const impact=rows.impact?.split(',').map(Number)??[];
const camps=(['allies','opponents'] as const).map((side,index)=>{
  const enemy=index===1;
  const row=rows[side]??'';
  const target=enemy && repeat ? repeat : row ? 0 : impact[index] || 0;
  const {heroes,count}=focusGroup(row,target);
  const title=enemy && repeat ? copy.repeatTitle
    : !row ? copy[side]+copy.active
    : row.startsWith('seed') ? copy[side]
    : enemy ? copy.danger : copy.tempo;
  return {
    side, title,
    keys:[row ? side : '', enemy && repeat ? 'feedback' : '', !row && impact[index] ? 'impact' : ''].filter(Boolean),
    formation:row.startsWith('seed')?copy.seed(row[4]!):row?copy.formation(count):'',
    heroes:heroes.map(hero=>{
      const item=enemy?spikes.get(hero.id):undefined;
      const tag=hero.expected || (row.startsWith('seed') && hero.id!==repeat)?copy.expected:hero.surprise?copy.surprise:hero.self?copy.core:'';
      return {...hero,item,icon:quickIconReady(hero.id),itemIcon:item && quickIconReady(item,'items'),
        name:heroes.length>2?gameAsset('champions',hero.id)?.name||hero.hero:hero.hero,
        badge:[hero.self?copy.me:'',tag].filter(Boolean).join(' · ')};
    }),
  };
}).filter(c=>c.heroes.length);
const purchases=[
  {key:rows.reference?'reference':'build',id:frame.buildItemId,gap:frame.buildGap,title:rows.reference?copy.reference:copy.build},
  {key:'alt',id:frame.altItemId,gap:frame.altGap,title:brief?uiText.hexInsights.alternate:copy.pivot},
].filter(v=>rows[v.key]).map(v=>({...v,icon:v.id && quickIconReady(v.id,'items'),name:gameAsset('items',v.id)?.name || rows[v.key]}));

// Freeze font availability just like sprites. A cold slice can help the next
// press, but must not change metrics after this frame is acknowledged.
onMounted(()=>{
  const el=panel.value!;
  const text=el.textContent || '';
  for(const font of ['400 14px Barlow','500 14px Barlow','700 14px Barlow','700 16px Rajdhani','400 14px "HarmonyOS Sans SC"','700 14px "HarmonyOS Sans SC"']){
    if(!document.fonts.check(font,text)){
      void document.fonts.load(font,text).catch(()=>{});
      el.classList.add(font.includes('HarmonyOS')?'system-cjk':'system-latin');
    }
  }
});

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
  <section ref="panel" class="quick-frame lp-surface lp-u3-surface" :class="{anchored:view.anchored}" :aria-label="copy.title">
    <header v-if="brief"><strong>{{ uiText.mayhemLive.title }}</strong><small v-if="brief.top?.length || brief.risks?.length">{{ brief.origin }}</small></header>
    <header v-else-if="status || headline || resource || (!camps.length && !purchases.length)">
      <b v-if="status" class="status">{{ status }}</b>
      <strong v-if="headline">{{ headline }}</strong>
      <span v-if="resource" class="resource">{{ resource }} <time v-if="frame.resourceSeconds">{{ uiText.liveHUD.countdown(frame.resourceSeconds) }}</time></span>
      <small v-if="!headline && !status && !resource">{{ copy.idle }}</small>
    </header>
    <MayhemBrief v-if="brief" :frozen="brief" compact />
    <div v-else-if="camps.length" class="camps">
      <article v-for="camp in camps" :key="camp.side" :data-fact="camp.side" :class="{withdrawn: !camp.keys.some(k=>view.frame.rows[k])}">
        <h3>{{ camp.title }} <small>{{ camp.formation }}</small></h3>
        <div class="heroes" :class="{many:camp.heroes.length>2}">
          <span v-for="h in camp.heroes" :key="h.id" class="candidate" :class="{threat:h.id===repeat && camp.side==='opponents'}">
            <GameIcon v-if="h.icon" :id="h.id" :size="camp.heroes.length>2 ? 18 : 26"/>
            <i v-else class="portrait-fallback">{{ h.hero[0] }}</i>
            <b>{{ h.name }}</b>
            <small v-if="h.badge" class="badge">{{ h.badge }}</small>
            <span v-if="h.item" class="spike-tag">
              <GameIcon v-if="h.itemIcon" kind="items" :id="h.item" :size="17"/>
              {{ copy.completed(gameAsset('items',h.item)?.name) }}
            </span>
          </span>
        </div>
      </article>
    </div>
    <footer v-if="purchases.length">
      <section v-for="p in purchases" :key="p.key" :data-fact="p.key" :class="{withdrawn: !view.frame.rows[p.key]}">
        <div class="route" :class="{legacy:!p.id}">
          <GameIcon v-if="p.icon" kind="items" :id="p.id" :size="26"/>
          <div><small>{{ p.title }}</small><b>{{ p.name }}</b></div>
          <strong v-if="p.gap!=null">{{ p.gap===0 ? copy.available : copy.missing(p.gap) }}</strong>
          <strong v-else-if="!p.id && p.key!=='alt'">{{ rows.gold }}</strong>
        </div>
        <small v-if="p.key==='alt'">{{ frame.altReason }} <b v-if="frame.altSaving && frame.altSaving>0">{{ copy.save(frame.altSaving) }}</b></small>
      </section>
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
.quick-frame.system-cjk {--lp-font-sans:"Barlow","Microsoft YaHei",sans-serif;--lp-font-display:"Rajdhani",var(--lp-font-sans)}
.quick-frame.system-latin {--lp-font-sans:"Segoe UI","HarmonyOS Sans SC",sans-serif;--lp-font-display:var(--lp-font-sans)}
.quick-frame.system-latin.system-cjk {--lp-font-sans:"Segoe UI","Microsoft YaHei",sans-serif}
.quick-frame.anchored { width: calc(100vw - 40px); }
.quick-frame, .camps, footer {display:grid;gap:10px}
.withdrawn { visibility: hidden; }
header, h3, .route, .heroes, .candidate, .spike-tag, .resource {display:flex;align-items:center;gap:7px;flex-wrap:wrap}
header strong {flex:1 1 8em;overflow-wrap:anywhere;font-size:1.12em}
.status,.resource,.badge {background:var(--lp-ally-soft);color:var(--lp-ally);padding:3px 8px;border-radius:6px}
.resource {margin-left:auto;background:var(--lp-gold-soft);color:var(--lp-gold)}
time,.route strong,footer small b {font:700 1.22em/1 var(--lp-font-display);font-variant-numeric:tabular-nums;white-space:nowrap}
.camps,footer {grid-template-columns:repeat(2,minmax(0,1fr))}
article,footer section {min-width:0;padding:10px 12px;border-radius:8px;background:var(--lp-elev);--tone:var(--lp-ally)}
article {border-top:2px solid var(--tone)}
article:only-child,footer section:only-child {grid-column:1/-1}
[data-fact="opponents"] {--tone:var(--lp-enemy)}
h3 {font-size:1em;margin:0 0 7px;justify-content:space-between;color:var(--tone)}
small {font-size:.88em;color:var(--lp-ink-2);font-weight:500}
.heroes {gap:6px 14px}
.candidate {font-size:1.04em;gap:5px}
.badge {font-size:.8em;color:var(--tone);background:var(--lp-elev);padding:1px 4px}
.portrait-fallback {width:26px;line-height:26px;text-align:center;background:var(--lp-elev);border-radius:5px;font-style:normal}
.spike-tag {color:var(--lp-gold);font-size:.9em;gap:4px}
footer section {--tone:var(--lp-gold);background:var(--lp-gold-soft)}
footer [data-fact="alt"] {--tone:var(--lp-ally);background:var(--lp-ally-soft)}
.route>div {display:grid;overflow-wrap:anywhere;flex:1}
.route small {white-space:nowrap}
.route.legacy > div {flex-basis:100%;display:flex;align-items:baseline;gap:6px}
.route.legacy strong {font-size:1em;margin-left:auto}
.route small,.route strong,footer small b {color:var(--tone)}
footer small b {margin-left:4px}
@media(max-width:779px){
  .quick-frame {gap:6px;padding:9px 10px;font-size:12px}
  .camps,footer {gap:5px}
  article,footer section {padding:5px 7px}
  h3 {margin-bottom:3px}
  header strong {font-size:1em}
  .resource,.status {padding:2px 5px}
  .heroes,.candidate {gap:4px}
  .many .candidate {font-size:11px}
  .many .portrait-fallback {width:18px;line-height:18px}
  .route {gap:4px}
}
@media(max-width:439px){
  header:has(.status + strong + .resource) {row-gap:3px}
  header:has(.status + strong + .resource) strong {order:1;flex-basis:100%;font-size:1.1em}
  .camps,footer {grid-template-columns:1fr}
  .route>div {display:flex;align-items:baseline;gap:6px}
  .route strong {font-size:1.15em}
}
</style>
