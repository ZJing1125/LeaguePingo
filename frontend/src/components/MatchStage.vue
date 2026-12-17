<script setup lang="ts">
import { computed } from 'vue';
import type { Snapshot } from '../../bindings/leaguepingo/internal/core/models';
import type { MatchStage } from '../design/matchWorkspaceContract';
import { useGuide } from '../useGuide';
import { draftPhase,heroInfo,prepItems } from '../design/workspace';
import { championSplash } from '../gameAssets';
import { playerName } from '../presentation';
import { uiText } from '../uiText';
import GameIcon from './GameIcon.vue';

const props = defineProps<{ snapshot:Snapshot|null; stage:MatchStage }>();
defineEmits<{details:[];companion:[]}>();
const copy = uiText.workspace;
const guide = useGuide();
const items = computed(() => prepItems(props.snapshot,guide.value));
const teams = computed(() => {
  const s = props.snapshot;
  if (!s?.connected) return [];
  const review = s.review;
  const people = props.stage === 'review'
    ? review?.connectionId === s.connectionId && (!s.gameId || review.gameId === s.gameId) ? review.participants : null
    : s.participants;
  const sides = props.stage === 'lobby' ? ['ally'] as const : ['ally','enemy'] as const;
  return sides.map(side => ({
    side,
    rows:(people ?? []).filter(p => p.team === side && !(side === 'enemy' && props.stage === 'select' && p.championState !== 'selected')).map(p => {
      const hero = heroInfo(p,s);
      const opponent = side === 'enemy' && props.stage === 'select';
      const visible = p.identityState === 'known';
      if (opponent) hero.role = '';
      return {
        key:p.key, hero,
        name:opponent ? '' : visible ? playerName(p) : copy.hidden,
        self:side === 'ally' && p.key === s.selfKey,
      };
    }).filter(row => side !== 'enemy' || props.stage !== 'select' || row.hero.id),
  }));
});
const artwork = computed(() => championSplash(teams.value[0]?.rows.find(p => p.self)?.hero.id));
</script>

<template>
  <section class="match-stage" :data-stage="stage">
    <header>
      <img v-if="artwork" :src="artwork" alt=""/>
      <small>{{ copy.stage }}</small>
      <h1>{{ snapshot?.connected ? copy.stages[stage] : copy.idle }}</h1>
      <div v-if="stage==='select' && snapshot?.connected" class="phase">
        {{ copy.phases[draftPhase(snapshot)] }}
        <GameIcon v-for="id in snapshot.draftBans" :key="id" :id="id" :size="21"/>
      </div>
      <p v-if="stage==='live' && snapshot?.connected">{{ copy.live }}</p>
      <div class="actions">
        <button @click="$emit('details')">{{ stage==='review' ? copy.review : copy.open }}</button>
        <button v-if="snapshot?.connected && ['select','lobby'].includes(stage)" @click="$emit('companion')">{{ uiText.clientSidebar.label }}</button>
      </div>
    </header>
    <div v-if="items.length" class="build">
      <strong>{{ guide?.reference ? uiText.liveHUD.reference : copy.prepare }}</strong>
      <GameIcon v-for="(id,i) in items" :key="i" :id="id" kind="items" :size="26"/>
    </div>
    <div class="teams">
      <section v-for="{side,rows} in teams" :key="side" :class="side">
        <h2>{{ stage==='select' && side==='enemy' ? copy.opponents : uiText.common[side] }}</h2>
        <article v-for="row in rows" :key="row.key">
          <GameIcon v-if="row.hero.id" :id="row.hero.id" :size="34"/>
          <strong>{{ stage==='lobby' ? row.name : row.hero.label }}</strong>
          <small v-if="row.self">{{ copy.self }}</small>
          <span v-if="stage!=='lobby'">{{ row.name }}</span>
          <em>{{ row.hero.role }}</em>
        </article>
        <p v-if="!rows.length">{{ side==='enemy' ? copy.unknown : copy.empty }}</p>
      </section>
    </div>
  </section>
</template>

<style scoped>
.match-stage {flex:1;min-height:0;overflow:auto;background:var(--lp-bg);color:var(--lp-ink);font:14px/1.4 var(--lp-font-sans)}
header {isolation:isolate;position:relative;overflow:hidden;padding:26px 30px;background:linear-gradient(115deg,var(--lp-ally-soft),var(--lp-solid));border-bottom:1px solid var(--lp-line)}
header img {position:absolute;z-index:-1;right:0;top:0;width:74%;height:100%;object-fit:cover;object-position:50% 32%;mask-image:linear-gradient(90deg,transparent,#000b)}
small,h2 {color:var(--lp-ally);font-size:13px;font-weight:650}
h1 {font-size:clamp(26px,3vw,42px);line-height:1.2;margin:5px 0 10px}
h2 {margin:0 0 10px}
.build {padding:12px 30px;background:var(--lp-solid);color:var(--lp-ally);font-size:12px}
.actions,.phase,article,.build {display:flex;align-items:center;gap:10px}
.phase {gap:4px;min-height:22px}
.actions {margin-top:20px}
button {border:1px solid var(--lp-line-hi);color:var(--lp-ink);background:var(--lp-solid);border-radius:7px;padding:7px 15px;cursor:pointer}
button:first-child {background:var(--lp-ally);color:var(--lp-ally-ink);font-weight:650}
.teams {display:grid;grid-template-columns:repeat(auto-fit,minmax(min(310px,100%),1fr));gap:26px;padding:23px 30px}
.enemy h2 {color:var(--lp-enemy)}
article {height:54px;border-bottom:1px solid var(--lp-line)}
article strong,article span {overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
article span,p,em {color:var(--lp-ink-2);font-size:12px}
em {margin-left:auto;flex:none;font-style:normal}
</style>
