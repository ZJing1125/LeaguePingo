<script setup lang="ts">
import { computed } from 'vue';
import type { Snapshot } from '../../bindings/leaguepingo/internal/core/models';
import type { MatchStage } from '../design/matchWorkspaceContract';
import { useGuide } from '../useGuide';
import { draftPhase, formatKda, heroInfo, prepItems, reviewSummary } from '../design/workspace';
import { championSplash } from '../gameAssets';
import { playerName } from '../presentation';
import { scoutStats } from '../scoutStats';
import { uiText } from '../uiText';
import GameIcon from './GameIcon.vue';
import RatingBadge from './RatingBadge.vue';

const props = defineProps<{ snapshot:Snapshot|null; stage:MatchStage }>();
defineEmits<{details:[];companion:[]}>();
const copy = uiText.workspace;
const guide = useGuide();
const items = computed(() => prepItems(props.snapshot,guide.value));
const review = computed(() => props.stage === 'review' ? reviewSummary(props.snapshot) : null);
const scoutQueue = computed(() => props.stage === 'review'
  ? (props.snapshot?.review?.scoutQueue ?? props.snapshot?.scoutQueue ?? 0)
  : (props.snapshot?.scoutQueue ?? 0));

const teams = computed(() => {
  const s = props.snapshot;
  if (!s?.connected) return [];
  const rev = s.review;
  const people = props.stage === 'review'
    ? rev?.connectionId === s.connectionId && (!s.gameId || rev.gameId === s.gameId) ? rev.participants : null
    : s.participants;
  const sides = props.stage === 'lobby' ? ['ally'] as const : ['ally','enemy'] as const;
  const allyTeamId = review.value?.allyTeamId ?? null;
  const enemyTeamId = allyTeamId === 100 ? 200 : allyTeamId === 200 ? 100 : null;
  return sides.map(side => ({
    side,
    rows:(people ?? []).filter(p => p.team === side && !(side === 'enemy' && props.stage === 'select' && p.championState !== 'selected')).map(p => {
      const hero = heroInfo(p,s);
      const opponent = side === 'enemy' && props.stage === 'select';
      const visible = p.identityState === 'known';
      if (opponent) hero.role = '';
      const stats = visible && !opponent ? scoutStats(p,scoutQueue.value) : null;
      const tid = side === 'ally' ? allyTeamId : enemyTeamId;
      const actualPlayer = props.stage === 'review' && tid && hero.id
        ? review.value?.byTeamAndChamp.get(`${tid}:${hero.id}`) : undefined;
      return {
        key:p.key, hero, stats,
        privateProfile: visible && !opponent && p.privacyState === 'private',
        actualKda: actualPlayer ? formatKda(actualPlayer.summary.kills,actualPlayer.summary.deaths,actualPlayer.summary.assists) : '',
        actualDamagePct: actualPlayer?.damageShare != null ? Math.round(actualPlayer.damageShare * 100) : null,
        name:opponent ? '' : visible ? playerName(p) : copy.hidden,
        self:side === 'ally' && p.key === (props.stage === 'review' && rev?.selfKey ? rev.selfKey : s.selfKey),
      };
    }).filter(row => side !== 'enemy' || props.stage !== 'select' || row.hero.id),
  }));
});
const artwork = computed(() => championSplash(
  teams.value[0]?.rows.find(p => p.self)?.hero.id || review.value?.selfChampionId || 0,
));
const outcomeLabel = computed(() => {
  const o = review.value?.outcome;
  if (o === 'win') return copy.reviewWin;
  if (o === 'loss') return copy.reviewLoss;
  if (o === 'remake') return copy.reviewRemake;
  return '';
});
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
    <section v-if="stage==='review' && snapshot?.connected && review" class="review-summary">
      <div v-if="review.outcome === 'pending'" class="review-pending">{{ copy.reviewWaiting }}</div>
      <template v-else>
        <div class="review-head">
          <span class="outcome" :data-outcome="review.outcome">{{ outcomeLabel }}</span>
          <strong v-if="review.selfKda">{{ copy.reviewSelf }} · {{ review.selfKda }}</strong>
          <span v-if="review.duration" class="meta">{{ review.duration }}</span>
          <span v-if="review.selfDamagePct != null" class="meta">{{ copy.damageShare(review.selfDamagePct) }}</span>
          <span v-if="review.selfParticipationPct != null" class="meta">{{ copy.participation(review.selfParticipationPct) }}</span>
          <span v-if="review.allyObjectives" class="meta obj">{{ copy.objectives(review.allyObjectives.dragons,review.allyObjectives.barons,review.allyObjectives.towers) }}</span>
        </div>
        <div v-if="review.selfItems.length" class="review-items">
          <GameIcon v-for="(id,i) in review.selfItems" :key="i" :id="id" kind="items" :size="24"/>
          <span class="compare-hint">{{ copy.reviewCompare }}</span>
        </div>
      </template>
    </section>
    <div class="teams">
      <section v-for="{side,rows} in teams" :key="side" :class="side">
        <h2>{{ stage==='select' && side==='enemy' ? copy.opponents : uiText.common[side] }}</h2>
        <article v-for="row in rows" :key="row.key" :class="{self:row.self}">
          <GameIcon v-if="row.hero.id" :id="row.hero.id" :size="34"/>
          <div class="identity">
            <div class="title-line">
              <strong>{{ stage==='lobby' ? row.name : row.hero.label }}</strong>
              <small v-if="row.self">{{ copy.self }}</small>
            </div>
            <span v-if="stage!=='lobby' && row.name">{{ row.name }}</span>
          </div>
          <div class="row-right">
            <small v-if="row.privateProfile" class="muted">{{ copy.private }}</small>
            <RatingBadge v-else-if="row.stats?.analysis?.score != null" compact :analysis="row.stats.analysis"
              :rating="row.stats.rating?.queueId === scoutQueue ? row.stats.rating : undefined"/>
            <b v-if="row.actualKda" class="kda">{{ row.actualKda }}</b>
            <em v-else-if="row.hero.role">{{ row.hero.role }}</em>
          </div>
        </article>
        <p v-if="!rows.length">{{ side==='enemy' ? copy.unknown : copy.empty }}</p>
      </section>
    </div>
  </section>
</template>

<style scoped>
.match-stage {flex:1;min-height:0;overflow:auto;background:var(--lp-bg);color:var(--lp-ink);font:14px/1.4 var(--lp-font-sans);font-variant-numeric:tabular-nums}
header {isolation:isolate;position:relative;overflow:hidden;padding:24px 28px;background:linear-gradient(115deg,var(--lp-ally-soft),var(--lp-solid));border-bottom:1px solid var(--lp-line)}
header img {position:absolute;z-index:-1;right:0;top:0;width:74%;height:100%;object-fit:cover;object-position:50% 26%;mask-image:linear-gradient(90deg,transparent,#000b)}
small,h2 {color:var(--lp-ally);font-size:13px;font-weight:650}
h1 {font-size:clamp(24px,2.8vw,38px);line-height:1.2;margin:5px 0 10px}
h2 {margin:0 0 10px}
.build {padding:12px 28px;background:var(--lp-solid);color:var(--lp-ally);font-size:12px;border-bottom:1px solid var(--lp-line)}
.review-summary {padding:14px 28px;background:var(--lp-solid);border-bottom:1px solid var(--lp-line);display:flex;flex-direction:column;gap:8px;font-size:12.5px}
.review-pending {color:var(--lp-ink-2)}
.review-head,.review-items,.title-line,.row-right,.actions,.phase,article,.build {display:flex;align-items:center;gap:9px}
.review-head {flex-wrap:wrap}
.outcome {padding:2px 8px;border-radius:999px;font-size:11.5px;font-weight:750;background:var(--lp-ally-soft);color:var(--lp-ally)}
.outcome[data-outcome="loss"] {background:var(--lp-enemy-soft);color:var(--lp-enemy)}
.outcome[data-outcome="remake"] {background:var(--lp-elev);color:var(--lp-ink-2)}
.meta,.compare-hint,.muted {color:var(--lp-ink-2);font-size:12px}
.obj,.compare-hint {margin-left:auto}
.phase {gap:4px;min-height:22px}
.actions {margin-top:18px}
button {border:1px solid var(--lp-line-hi);color:var(--lp-ink);background:var(--lp-solid);border-radius:7px;padding:7px 15px;cursor:pointer}
button:first-child {background:var(--lp-ally);color:var(--lp-ally-ink);font-weight:650}
.teams {display:grid;grid-template-columns:repeat(auto-fit,minmax(min(310px,100%),1fr));gap:24px;padding:20px 28px}
.enemy h2 {color:var(--lp-enemy)}
article {min-height:54px;padding:6px 8px;border-bottom:1px solid var(--lp-line);border-radius:6px}
article.self {background:var(--lp-ally-soft);box-shadow:inset 3px 0 var(--lp-ally)}
.identity {min-width:0;flex:1}
.title-line strong,.identity span {overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.identity span,p,em {color:var(--lp-ink-2);font-size:12px}
.identity span {display:block;margin-top:1px}
.row-right {margin-left:auto;flex:none;gap:8px}
.kda {font-size:12.5px;color:var(--lp-ink);font-weight:700}
em {font-style:normal}
</style>
