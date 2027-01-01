<script setup lang="ts">
import { useRuneApply } from '../composables/useRuneApply';
import { matchMode } from '../matchMode';
import { RefreshCurrentRunes } from '../apiClient';
import { computed, watch } from 'vue';
import type { Snapshot } from '../../bindings/leaguepingo/internal/core/models';
import { allyRows, draftBansBySide, draftGuide, draftPhase, enemySelectedRows, heroInfo, prepSummary } from '../design/workspace';
import { draftComp, fillPool, smiteCheck } from '../draftComp';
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
  intent:p.championState === 'intent' && !heroInfo(p,props.snapshot).banned && (p.championId || 0) > 0,
})));
const me = computed(() => rows.value.find(row => row.self));
const bans = computed(() => draftBansBySide(props.snapshot));
const composition = computed(() => {
  const { combined, ally, enemy } = bans.value;
  return draftComp(props.snapshot.participants ?? [], [...combined, ...ally, ...enemy]);
});
const pool = computed(() => props.snapshot.phase === 'ChampSelect' ? fillPool(me.value?.p, props.snapshot.participants ?? [],
  [...bans.value.combined, ...bans.value.ally, ...bans.value.enemy]) : []);
const smite = computed(() => matchMode(props.snapshot).roles && smiteCheck(me.value?.p));
const resistance = computed(() => {
  const gaps = draftComp(enemySelectedRows(props.snapshot).map(p => ({...p, team:'ally'})))?.gaps;
  return gaps?.includes('physical') ? copy.armorHint : gaps?.includes('magic') ? copy.resistHint : '';
});
watch(phase, value => {
  if (value === 'last10') void RefreshCurrentRunes().catch(() => {});
}, { immediate:true });
const enemyPicks = computed(() => enemySelectedRows(props.snapshot).map(p => ({
  key: p.key, id: p.championId || 0, label: heroInfo(p, props.snapshot).label,
})));
const guide = useGuide();
const prep = computed(() => prepSummary(props.snapshot, guide.value));
const { target: runeTarget, busy: runeBusy, label: runeLabel, failure: runeFailure, apply: applyRunes } =
  useRuneApply(() => props.snapshot, () => draftGuide(props.snapshot, guide.value));
const items = computed(() => prep.value.items);
const last10Line = computed(() => {
  if (smite.value) return [copy.smite[smite.value], resistance.value].filter(Boolean).join(' · ');
  if (resistance.value) return [resistance.value, prep.value.keystoneName].filter(Boolean).join(' · ');
  const parts = [prep.value.keystoneName, prep.value.skillOrder].filter(Boolean);
  return parts.length ? parts.join(' · ') : copy.check;
});
</script>

<template>
  <section class="draft lp-surface" :data-phase="phase">
    <header><strong>{{ copy.phases[phase] }}</strong>
      <div v-if="bans.separated" class="bans" :aria-label="copy.bans">
        <span v-if="bans.ally.length" class="ban-group ally" :aria-label="copy.allyBans"><GameIcon v-for="id in bans.ally" :key="`a-${id}`" :id="id" :size="16"/></span>
        <i v-if="bans.ally.length && bans.enemy.length" class="ban-sep" aria-hidden="true"></i>
        <span v-if="bans.enemy.length" class="ban-group enemy" :aria-label="copy.enemyBans"><GameIcon v-for="id in bans.enemy" :key="`e-${id}`" :id="id" :size="16"/></span>
      </div>
      <div v-else-if="bans.combined.length" class="bans" :aria-label="copy.bans">
        <GameIcon v-for="id in bans.combined" :key="id" :id="id" :size="17"/>
      </div>
    </header>
    <div class="slices">
      <div v-if="composition" class="composition" :title="copy.compositionHint(composition.count, composition.includesIntent)">
        <span>{{ copy.composition }}</span>
        <strong>{{ composition.gaps.map(gap => copy.compositionGaps[gap]).join(' · ') }}</strong>
      </div>
      <div v-if="pool.length" class="enemy-picks fill">
        <span>{{ copy.fillPool }}</span>
        <div class="enemy-icons"><GameIcon v-for="id in pool" :key="id" :id="id" :size="22"/></div>
      </div>
      <article v-for="{p,hero,stats,hidden,self,intent} in rows" :key="p.key" :class="{self}">
        <img v-if="championSplash(hero.id)" :src="championSplash(hero.id)" alt=""/>
        <GameIcon v-if="hero.id" :id="hero.id" :size="35"/><i v-else aria-hidden="true"></i>
        <div class="who">
          <strong :class="{blocked:hero.banned}">{{ hero.label }}</strong>
          <small v-if="self">{{ copy.self }}</small>
          <em v-if="intent" class="intent-tag">{{ copy.prepIntent }}</em>
          <span>{{ [hero.role, hidden ? copy.hidden : playerName(p)].filter(Boolean).join(' · ') }}</span>
        </div>
        <template v-if="!hidden">
          <small v-if="p.privacyState === 'private'">{{ copy.private }}</small>
          <RatingBadge v-else-if="stats.analysis?.score != null" compact :analysis="stats.analysis"
            :rating="stats.rating?.queueId === snapshot.scoutQueue ? stats.rating : undefined"/>
        </template>
      </article>
      <div v-if="enemyPicks.length" class="enemy-picks" :aria-label="copy.enemyPicks">
        <span>{{ copy.enemyPicks }}</span>
        <div class="enemy-icons">
          <GameIcon v-for="e in enemyPicks" :key="e.key" :id="e.id" :size="22" :title="e.label"/>
        </div>
      </div>
      <p v-if="!rows.length">{{ copy.empty }}</p>
    </div>
    <footer>
      <div class="foot-title">
        <strong>{{ me?.hero.id ? me.hero.label : copy.prepare }}<template v-if="items.length && prep.reference"> · {{ uiText.liveHUD.reference }}</template></strong>
        <span v-if="phase === 'last10'" class="prep-badge" :class="prep.verified ? 'verified' : 'manual'">{{ prep.verified ? copy.prepVerified : prep.mismatch ? copy.prepMismatch : copy.prepManual }}</span>
        <button v-if="runeTarget" type="button" class="apply-runes" :title="uiText.runeApply.hint" :disabled="runeBusy" aria-live="polite" @click="applyRunes">{{ runeLabel }}</button>
      </div>
      <button @click="$emit('details')">{{ copy.details }}</button>
      <div class="items">
        <strong v-if="phase === 'last10' && smite" class="rune-failure" :title="runeFailure || last10Line">{{ last10Line }}</strong>
        <span v-else-if="runeFailure" class="rune-failure" role="status">{{ runeFailure }}</span>
        <template v-else-if="items.length && phase !== 'last10'"><GameIcon v-for="(id,i) in items" :key="i" kind="items" :id="id" :size="23"/></template>
        <span v-else class="prep-note">{{ phase === 'last10' ? last10Line : me?.hero.id ? me.hero.role || copy.check : copy.guidePending }}</span>
      </div>
      <button :disabled="!me?.hero.id" @click="$emit('guide')">{{ copy.guide }}</button>
    </footer>
  </section>
</template>

<style scoped>
.draft {display:grid;grid-template-rows:44px minmax(0,1fr) 76px;flex:1;min-height:0;overflow:hidden;background:var(--lp-bg);color:var(--lp-ink);font:12px/1.45 var(--lp-font-sans)}
header,article,.bans,.items {display:flex;align-items:center}
header {padding:0 13px;justify-content:space-between;background:var(--lp-ally-soft);color:var(--lp-ally)}
.bans,.items {gap:3px;min-width:0}
.ban-group {display:inline-flex;align-items:center;gap:2px}
.ban-group.ally :deep(.game-icon) {box-shadow:0 0 0 1px rgb(116 235 198 / 55%);border-radius:3px}
.ban-group.enemy :deep(.game-icon) {box-shadow:0 0 0 1px rgb(255 142 122 / 60%);border-radius:3px}
.ban-sep {width:1px;height:14px;background:var(--lp-line-hi);margin:0 2px;flex:none}
.composition,.enemy-picks {flex:none;display:flex;align-items:center;justify-content:space-between;gap:8px;padding:7px 14px;border-bottom:1px solid var(--lp-line);background:rgb(255 142 122 / 6%);color:var(--lp-enemy);font-size:11px;font-weight:600}
.composition {background:var(--lp-gold-soft);color:var(--lp-gold);white-space:nowrap}
.enemy-icons {display:flex;align-items:center;gap:4px}
.enemy-picks.fill {color:var(--lp-ally);background:var(--lp-ally-soft)}
.slices {display:flex;flex-direction:column;min-height:0;overflow:auto;overscroll-behavior:contain}
article {isolation:isolate;position:relative;overflow:hidden;gap:10px;flex:1;min-height:62px;max-height:96px;padding:0 14px;border-bottom:1px solid var(--lp-line)}
article.self {box-shadow:inset 3px 0 var(--lp-ally)}
article img {position:absolute;inset:0;width:100%;height:100%;object-fit:cover;object-position:50% 32%;z-index:-1;opacity:.42;mask-image:linear-gradient(90deg,#0003,#0005 45%,black)}
article i {width:35px;height:35px;border:1px dashed var(--lp-line-hi);border-radius:50%}
.who {min-width:0;flex:1;text-shadow:0 1px 4px #000}
.who strong {font-size:14px}
.who span {display:block;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;color:var(--lp-ink-2);margin-top:3px}
.who small {color:var(--lp-ally);margin-left:6px}
.intent-tag {font-style:normal;font-size:10px;padding:0 5px;border-radius:4px;margin-left:5px;background:var(--lp-elev);color:var(--lp-ink-2);border:1px solid var(--lp-line)}
.blocked {color:var(--lp-enemy)}
footer {display:grid;grid-template-columns:minmax(0,1fr) auto;grid-template-rows:1fr 1fr;align-items:center;gap:2px 4px;padding:6px 10px;border-top:1px solid var(--lp-line-hi);background:var(--lp-solid)}
.foot-title {display:flex;align-items:center;gap:6px;min-width:0}
footer strong {color:var(--lp-ally);overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.prep-badge {flex:none;font-size:10px;font-weight:600;padding:0 5px;border-radius:4px}
.prep-badge.verified {background:var(--lp-brand-soft);color:var(--lp-brand)}
.prep-badge.manual {background:var(--lp-gold-soft);color:var(--lp-gold)}
.prep-note {overflow:hidden;text-overflow:ellipsis;white-space:nowrap;color:var(--lp-ink-2)}
footer button {border:0;background:transparent;color:var(--lp-ink-2);font:inherit;cursor:pointer}
footer .apply-runes {flex:none;margin-left:auto;padding:4px 7px;border-radius:5px;background:var(--lp-brand-soft);color:var(--lp-brand);font-weight:650}
.rune-failure {font-size:11px;line-height:1.3;color:var(--lp-ink)}
footer button:hover {color:var(--lp-ally)}
footer button:disabled {opacity:.45}
[data-phase="last10"] article:not(.self) {opacity:.55}
[data-phase="last10"] footer {background:var(--lp-ally-soft)}
header strong, footer button {white-space:nowrap}
footer .rune-failure {white-space:normal;overflow-wrap:anywhere}
@media(max-height:540px){
  article {min-height:48px;padding-inline:10px}
  .composition,.enemy-picks {padding:4px 10px}
  .who span {margin-top:0}
}
</style>
