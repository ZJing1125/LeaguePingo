<script setup lang="ts">
import { computed } from 'vue';
import type { Snapshot } from '../../bindings/leaguepingo/internal/core/models';
import { allyRows, draftPhase, heroInfo, prepItems } from '../design/workspace';
import { championSplash } from '../gameAssets';
import { playerName } from '../presentation';
import { scoutStats } from '../scoutStats';
import { uiText } from '../uiText';
import { useGuide } from '../useGuide';
import GameIcon from './GameIcon.vue';
import RatingBadge from './RatingBadge.vue';

const props = defineProps<{ snapshot: Snapshot }>();
defineEmits<{ guide: []; details: [] }>();
const copy = uiText.workspace;
const phase = computed(() => draftPhase(props.snapshot));
const rows = computed(() => allyRows(props.snapshot).map(p => ({
  p, hero:heroInfo(p,props.snapshot), stats:scoutStats(p,props.snapshot.scoutQueue),
  hidden:p.identityState !== 'known', self:p.key === props.snapshot.selfKey,
})));
const me = computed(() => rows.value.find(row => row.self));
const guide = useGuide();
const items = computed(() => prepItems(props.snapshot,guide.value));
</script>

<template>
  <section class="draft lp-surface" :data-phase="phase">
    <header><strong>{{ copy.phases[phase] }}</strong>
      <div v-if="snapshot.draftBans?.length" class="bans" :aria-label="copy.bans">
        <GameIcon v-for="id in snapshot.draftBans" :key="id" :id="id" :size="17"/>
      </div>
    </header>
    <div class="slices">
      <article v-for="{p,hero,stats,hidden,self} in rows" :key="p.key" :class="{self}">
        <img v-if="championSplash(hero.id)" :src="championSplash(hero.id)" alt=""/>
        <GameIcon v-if="hero.id" :id="hero.id" :size="35"/><i v-else aria-hidden="true"></i>
        <div class="who">
          <strong :class="{blocked:hero.banned}">{{ hero.label }}</strong>
          <small v-if="self">{{ copy.self }}</small>
          <span>{{ [hero.role, hidden ? copy.hidden : playerName(p)].filter(Boolean).join(' · ') }}</span>
        </div>
        <template v-if="!hidden">
          <small v-if="p.privacyState === 'private'">{{ copy.private }}</small>
          <RatingBadge v-else-if="stats.analysis?.score != null" compact :analysis="stats.analysis"
            :rating="stats.rating?.queueId === snapshot.scoutQueue ? stats.rating : undefined"/>
        </template>
      </article>
      <p v-if="!rows.length">{{ copy.empty }}</p>
    </div>
    <footer>
      <strong>{{ me?.hero.id ? me.hero.label : copy.prepare }}<template v-if="items.length && guide?.reference"> · {{ uiText.liveHUD.reference }}</template></strong>
      <button @click="$emit('details')">{{ copy.details }}</button>
      <div class="items">
        <template v-if="items.length && phase !== 'last10'"><GameIcon v-for="(id,i) in items" :key="i" kind="items" :id="id" :size="23"/></template>
        <span v-else>{{ phase === 'last10' ? copy.check : me?.hero.id ? me.hero.role || copy.check : copy.guidePending }}</span>
      </div>
      <button :disabled="!me?.hero.id" @click="$emit('guide')">{{ copy.guide }}</button>
    </footer>
  </section>
</template>

<style scoped>
.draft {display:grid;grid-template-rows:44px minmax(0,1fr) 76px;flex:1;min-height:0;overflow:auto;background:var(--lp-bg);color:var(--lp-ink);font:12px/1.45 var(--lp-font-sans)}
header,article,.bans,.items {display:flex;align-items:center}
header {padding:0 13px;justify-content:space-between;background:var(--lp-ally-soft);color:var(--lp-ally)}
.bans,.items {gap:3px}
.slices {min-height:0;overflow:auto;overscroll-behavior:contain}
article {isolation:isolate;position:relative;overflow:hidden;gap:10px;height:clamp(62px,20%,96px);padding:0 14px;border-bottom:1px solid var(--lp-line)}
article.self {box-shadow:inset 3px 0 var(--lp-ally)}
article img {position:absolute;inset:0;width:100%;height:100%;object-fit:cover;object-position:50% 32%;z-index:-1;opacity:.42;mask-image:linear-gradient(90deg,#0003,#0005 45%,black)}
article i {width:35px;height:35px;border:1px dashed var(--lp-line-hi);border-radius:50%}
.who {min-width:0;flex:1;text-shadow:0 1px 4px #000}
.who strong {font-size:14px}
.who span {display:block;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;color:var(--lp-ink-2);margin-top:3px}
.who small {color:var(--lp-ally);margin-left:6px}
.blocked {color:var(--lp-enemy)}
footer {display:grid;grid-template-columns:1fr auto;align-items:center;padding:6px 14px;border-top:1px solid var(--lp-line-hi);background:var(--lp-solid)}
footer strong {color:var(--lp-ally)}
footer button {border:0;background:transparent;color:var(--lp-ink-2);font:inherit;cursor:pointer}
footer button:hover {color:var(--lp-ally)}
footer button:disabled {opacity:.45}
[data-phase="last10"] article:not(.self) {opacity:.6}
[data-phase="last10"] footer {background:var(--lp-ally-soft)}
@media(max-height:380px){.draft{grid-template-rows:44px 130px 76px}}
</style>
