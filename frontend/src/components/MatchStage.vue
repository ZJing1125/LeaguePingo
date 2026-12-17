<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue';
import type { MatchTimeline, Snapshot } from '../../bindings/leaguepingo/internal/core/models';
import type { MatchStage } from '../design/matchWorkspaceContract';
import { acquireTimeline, analysisCache } from '../analysisCache';
import { clock } from '../analysisData';
import * as Service from '../apiClient';
import { useGuide } from '../useGuide';
import { draftPhase, formatKda, goldDiffSeries, heroInfo, prepItems, reviewSummary } from '../design/workspace';
import { championSplash } from '../gameAssets';
import { errorMessage, percent, playerName, queueName } from '../presentation';
import { sampleStats } from '../matchStats';
import { scoutStats } from '../scoutStats';
import { uiText } from '../uiText';
import GameIcon from './GameIcon.vue';
import RatingBadge from './RatingBadge.vue';

const props = defineProps<{ snapshot:Snapshot|null; stage:MatchStage }>();
defineEmits<{details:[];companion:[]}>();
const copy = uiText.workspace;
const guide = useGuide();
const items = computed(() => prepItems(props.snapshot,guide.value));
const stageOrder: MatchStage[] = ['lobby', 'select', 'loading', 'live', 'review'];
const stageIndex = computed(() => stageOrder.indexOf(props.stage));
const queueLabel = computed(() => {
  const q = props.stage === 'review' ? (props.snapshot?.review?.queueId ?? props.snapshot?.queueId ?? 0) : (props.snapshot?.queueId ?? 0);
  return q > 0 ? queueName(q) : '';
});
const review = computed(() => props.stage === 'review' ? reviewSummary(props.snapshot) : null);
const scoutQueue = computed(() => props.stage === 'review'
  ? (props.snapshot?.review?.scoutQueue ?? props.snapshot?.scoutQueue ?? 0)
  : (props.snapshot?.scoutQueue ?? 0));

const timeline = ref<MatchTimeline | null>(null);
const timelineBusy = ref(false);
const timelineError = ref('');
const selectedIdx = ref(0);
let timelineRevision = 0;
let releaseTimeline: (() => void) | undefined;

const reviewKey = computed(() => {
  const rev = props.snapshot?.review;
  if (props.stage !== 'review' || !props.snapshot?.connected || !rev || !rev.result) return '';
  if (rev.connectionId !== props.snapshot.connectionId) return '';
  if (props.snapshot.gameId && rev.gameId !== props.snapshot.gameId) return '';
  const selfKey = rev.selfKey || props.snapshot.selfKey;
  return selfKey && rev.gameId ? `${rev.connectionId}:${selfKey}:${rev.gameId}` : '';
});

watch(reviewKey, (key) => {
  timelineRevision++;
  releaseTimeline?.();
  releaseTimeline = undefined;
  timelineBusy.value = false;
  timelineError.value = '';
  timeline.value = key ? analysisCache.timeline(key) : null;
  selectedIdx.value = 0;
}, { immediate: true });

onBeforeUnmount(() => {
  timelineRevision++;
  releaseTimeline?.();
});

async function loadGoldCurve() {
  const key = reviewKey.value;
  const rev = props.snapshot?.review;
  if (!key || !rev || timelineBusy.value) return;
  const selfKey = rev.selfKey || props.snapshot?.selfKey || '';
  if (!selfKey) return;
  const current = ++timelineRevision;
  timelineBusy.value = true;
  timelineError.value = '';
  try {
    const task = acquireTimeline(key, () => Service.MatchTimeline(selfKey, rev.connectionId, rev.gameId));
    releaseTimeline = task.release;
    const result = await task.promise;
    if (current !== timelineRevision) return;
    timeline.value = result;
    selectedIdx.value = Math.max(0, goldSeries.value.points.length - 1);
  } catch (err) {
    if (current === timelineRevision) timelineError.value = errorMessage(err);
  } finally {
    if (current === timelineRevision) timelineBusy.value = false;
  }
}

const goldSeries = computed(() => goldDiffSeries(
  timeline.value,
  props.snapshot?.review?.result ?? null,
  review.value?.allyTeamId ?? null,
));
const chartX = (t: number) => goldSeries.value.maxTimeMs ? (t / goldSeries.value.maxTimeMs) * 510 + 15 : 15;
const chartY = (v: number) => 46 - (v / goldSeries.value.maxAbs) * 34;
const chartPolyline = computed(() => goldSeries.value.points.map(p => `${chartX(p.timeMs).toFixed(1)},${chartY(p.diff).toFixed(1)}`).join(' '));
const activePoint = computed(() => {
  const pts = goldSeries.value.points;
  return pts.length ? pts[Math.min(selectedIdx.value, pts.length - 1)] : null;
});
const signedGold = (v: number) => `${v > 0 ? '+' : ''}${v.toLocaleString()}`;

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
      const recent = visible && !opponent && p.privacyState !== 'private' && p.history?.length ? sampleStats(p.history) : null;
      const recentHeroId = visible && !opponent ? (p.history?.[0]?.championId || p.scout?.champions?.[0]?.championId || 0) : 0;
      const tid = side === 'ally' ? allyTeamId : enemyTeamId;
      const actualPlayer = props.stage === 'review' && tid && hero.id
        ? review.value?.byTeamAndChamp.get(`${tid}:${hero.id}`) : undefined;
      return {
        key:p.key, hero, stats,
        splash: hero.id ? championSplash(hero.id) : '',
        recentHeroId,
        recentWinRate: recent?.outcomeGames ? percent(recent.winRate) : '',
        privateProfile: visible && !opponent && p.privacyState === 'private',
        actualKda: actualPlayer ? formatKda(actualPlayer.summary.kills,actualPlayer.summary.deaths,actualPlayer.summary.assists) : '',
        actualDamagePct: actualPlayer?.damageShare != null ? Math.round(actualPlayer.damageShare * 100) : null,
        name:opponent ? '' : visible ? playerName(p) : copy.hidden,
        self:side === 'ally' && p.key === (props.stage === 'review' && rev?.selfKey ? rev.selfKey : s.selfKey),
      };
    }).filter(row => side !== 'enemy' || props.stage !== 'select' || row.hero.id),
  }));
});
const artwork = computed(() => {
  const selfRow = teams.value[0]?.rows.find(p => p.self);
  return championSplash(selfRow?.hero.id || review.value?.selfChampionId || selfRow?.recentHeroId || 0);
});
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
      <div class="stage-top">
        <small>{{ copy.stage }}</small>
        <span v-if="snapshot?.connected && queueLabel" class="queue-pill">{{ queueLabel }}</span>
        <ol v-if="snapshot?.connected" class="stage-steps" :aria-label="copy.stage">
          <li v-for="(step, idx) in stageOrder" :key="step" :class="{ active: step === stage, passed: idx < stageIndex }">
            {{ copy.stages[step] }}
          </li>
        </ol>
      </div>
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
        <div class="review-items">
          <GameIcon v-for="(id,i) in review.selfItems" :key="i" :id="id" kind="items" :size="24"/>
          <span class="compare-hint">{{ copy.reviewCompare }}</span>
          <button v-if="reviewKey && !timeline" class="load-curve" :disabled="timelineBusy" @click="loadGoldCurve">
            {{ timelineBusy ? copy.loadingGoldCurve : copy.loadGoldCurve }}
          </button>
        </div>
        <p v-if="timelineError" class="curve-error" role="status">{{ timelineError }}</p>
        <div v-if="timeline" class="gold-curve">
          <div class="curve-head">
            <strong>{{ copy.goldCurveTitle }}</strong>
            <span v-if="goldSeries.peakLead" class="meta lead">{{ copy.goldPeakLead(clock(goldSeries.peakLead.timeMs), signedGold(goldSeries.peakLead.diff)) }}</span>
            <span v-if="goldSeries.peakDeficit" class="meta deficit">{{ copy.goldPeakDeficit(clock(goldSeries.peakDeficit.timeMs), signedGold(goldSeries.peakDeficit.diff)) }}</span>
            <b v-if="activePoint" :class="activePoint.diff < 0 ? 'deficit' : 'lead'">{{ clock(activePoint.timeMs) }} · {{ signedGold(activePoint.diff) }}</b>
          </div>
          <svg v-if="goldSeries.points.length > 1" viewBox="0 0 540 92" role="img" :aria-label="copy.goldCurveTitle">
            <line class="zero-line" x1="15" x2="525" y1="46" y2="46"/>
            <polyline :points="chartPolyline"/>
            <circle v-if="activePoint" :cx="chartX(activePoint.timeMs)" :cy="chartY(activePoint.diff)" r="4"/>
          </svg>
          <input v-if="goldSeries.points.length > 1" v-model.number="selectedIdx" type="range" :min="0" :max="goldSeries.points.length - 1" :aria-label="copy.goldCurveTitle"/>
          <p v-else class="meta">{{ copy.goldCurveEmpty }}</p>
        </div>
      </template>
    </section>
    <div class="teams">
      <section v-for="{side,rows} in teams" :key="side" :class="side">
        <h2>{{ stage==='select' && side==='enemy' ? copy.opponents : uiText.common[side] }}</h2>
        <article v-for="row in rows" :key="row.key" :class="{self:row.self, 'has-art': !!row.splash}">
          <img v-if="row.splash" class="row-art" :src="row.splash" alt="" />
          <GameIcon v-if="row.hero.id || (stage==='lobby' && row.recentHeroId)" :id="row.hero.id || row.recentHeroId" :size="34"/>
          <div class="identity">
            <div class="title-line">
              <strong>{{ stage==='lobby' ? row.name : row.hero.label }}</strong>
              <small v-if="row.self">{{ copy.self }}</small>
            </div>
            <span v-if="stage!=='lobby' && row.name">{{ row.name }}</span>
          </div>
          <div class="row-right">
            <small v-if="row.privateProfile" class="muted">{{ copy.private }}</small>
            <template v-else>
              <span v-if="row.recentWinRate && stage==='lobby'" class="recent-wr">{{ row.recentWinRate }}</span>
              <RatingBadge v-if="row.stats?.analysis?.score != null" compact :analysis="row.stats.analysis"
                :rating="row.stats.rating?.queueId === scoutQueue ? row.stats.rating : undefined"/>
            </template>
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
.match-stage {flex:1;min-height:0;overflow:auto;background:var(--lp-bg);color:var(--lp-ink);font:13.5px/1.45 var(--lp-font-sans);font-variant-numeric:tabular-nums}
header {isolation:isolate;position:relative;overflow:hidden;min-height:164px;padding:24px 30px 22px;display:flex;flex-direction:column;justify-content:flex-end;background:radial-gradient(500px 230px at 78% 18%,var(--lp-brand-soft),transparent 72%),radial-gradient(400px 200px at 18% 10%,var(--lp-gold-soft),transparent 70%),var(--lp-bg);border-bottom:1px solid var(--lp-line)}
header img {position:absolute;z-index:-1;right:0;top:0;width:68%;height:100%;object-fit:cover;object-position:65% 20%;opacity:0.64;mask-image:linear-gradient(90deg,transparent 0%,rgba(0,0,0,0.45) 36%,rgba(0,0,0,0.92) 100%);transition:opacity 260ms var(--lp-motion-ease)}
small,h2 {color:var(--lp-brand);font-size:12px;font-weight:700;letter-spacing:0.03em}
h1 {font-size:clamp(22px,2.4vw,30px);font-weight:700;letter-spacing:-0.025em;line-height:1.22;margin:6px 0 8px}
h2 {margin:0 0 8px;padding-bottom:8px;border-bottom:1px solid var(--lp-line);display:flex;align-items:center;gap:7px}
h2::before {content:"";width:3px;height:12px;border-radius:99px;background:currentColor}
.build {padding:11px 30px;background:var(--lp-solid);color:var(--lp-brand);font-size:12px;font-weight:600;border-bottom:1px solid var(--lp-line)}
.review-summary {padding:16px 30px;background:var(--lp-solid);border-bottom:1px solid var(--lp-line);display:flex;flex-direction:column;gap:10px;font-size:12.5px}
.review-pending {color:var(--lp-ink-2)}
.review-head,.review-items,.curve-head,.title-line,.row-right,.actions,.phase,article,.build {display:flex;align-items:center;gap:10px}
.review-head,.curve-head {flex-wrap:wrap}
.outcome {padding:2px 9px;border-radius:999px;font-size:11.5px;font-weight:700;background:var(--lp-ally-soft);color:var(--lp-ally)}
.outcome[data-outcome="loss"] {background:var(--lp-enemy-soft);color:var(--lp-enemy)}
.outcome[data-outcome="remake"] {background:var(--lp-elev);color:var(--lp-ink-2)}
.meta,.compare-hint,.muted {color:var(--lp-ink-2);font-size:12px}
.obj,.compare-hint,.curve-head b {margin-left:auto}
.load-curve {padding:4px 11px;font-size:12px;background:var(--lp-brand-soft);color:var(--lp-brand);border-color:var(--lp-brand-border)}
.curve-error {color:var(--lp-enemy);font-size:12px;margin:0}
.gold-curve {padding:12px 14px;border-radius:10px;background:var(--lp-bg);border:1px solid var(--lp-line);display:flex;flex-direction:column;gap:8px}
.gold-curve svg {width:100%;height:88px;display:block}
.gold-curve .zero-line {stroke:var(--lp-line-hi);stroke-dasharray:4 4;stroke-width:1}
.gold-curve polyline {fill:none;stroke:var(--lp-brand);stroke-width:2.4;stroke-linecap:round;stroke-linejoin:round}
.gold-curve circle {fill:var(--lp-brand)}
.gold-curve input {width:100%;accent-color:var(--lp-brand)}
.lead {color:var(--lp-ally)}
.deficit {color:var(--lp-enemy)}
.phase {gap:5px;min-height:22px;font-size:12.5px;color:var(--lp-ink-2)}
.stage-top {display:flex;align-items:center;gap:10px;flex-wrap:wrap}
.queue-pill {padding:2px 8px;border-radius:999px;font-size:11px;font-weight:600;background:var(--lp-elev);border:1px solid var(--lp-line);color:var(--lp-ink-2)}
.stage-steps {display:flex;align-items:center;gap:4px;list-style:none;margin:0 0 0 auto;padding:0;flex-wrap:wrap}
.stage-steps li {padding:2px 8px;border-radius:999px;font-size:11px;color:var(--lp-ink-3);border:1px solid transparent}
.stage-steps li.passed {color:var(--lp-ink-2)}
.stage-steps li.active {color:var(--lp-brand);background:var(--lp-brand-soft);border-color:var(--lp-brand-border);font-weight:600}
.actions {margin-top:14px}
button {border:1px solid var(--lp-line-hi);color:var(--lp-ink);background:var(--lp-solid);border-radius:8px;padding:7px 14px;font-size:12.5px;font-weight:500;cursor:pointer;transition:background var(--lp-motion-hover) ease,border-color var(--lp-motion-hover) ease,transform var(--lp-motion-press) var(--lp-motion-spring)}
button:hover {background:var(--lp-elev)}
button:active {transform:scale(0.965)}
.actions button:first-child {background:var(--lp-brand-soft);color:var(--lp-brand);border-color:var(--lp-brand-border);font-weight:600}
.actions button:first-child:hover {background:color-mix(in srgb,var(--lp-brand) 22%,transparent);transform:translateY(-1px)}
.teams {display:grid;grid-template-columns:repeat(auto-fit,minmax(min(320px,100%),1fr));gap:26px;padding:22px 30px 28px}
.enemy h2 {color:var(--lp-enemy)}
article {position:relative;isolation:isolate;overflow:hidden;min-height:54px;padding:8px 12px;border-bottom:1px solid var(--lp-line);border-radius:8px;transition:background var(--lp-motion-hover) ease,transform 150ms var(--lp-motion-ease)}
article:last-of-type {border-bottom:0}
article:hover {background:var(--lp-elev);transform:translateX(3px)}
article.self {background:var(--lp-ally-soft);box-shadow:inset 2px 0 0 var(--lp-ally)}
.row-art {position:absolute;z-index:-1;right:0;top:0;width:54%;height:100%;object-fit:cover;object-position:70% 22%;opacity:0.22;pointer-events:none;mask-image:linear-gradient(90deg,transparent 0%,rgba(0,0,0,0.4) 45%,rgba(0,0,0,0.9) 100%)}
.recent-wr {font-size:12px;font-weight:600;color:var(--lp-brand);font-variant-numeric:tabular-nums}
.identity {min-width:0;flex:1}
.title-line strong,.identity span {overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.title-line small {padding:1px 6px;border-radius:4px;background:var(--lp-brand-soft);color:var(--lp-brand);font-size:10.5px}
.identity span,p,em {color:var(--lp-ink-2);font-size:12px}
.identity span {display:block;margin-top:1px}
.row-right {margin-left:auto;flex:none;gap:8px}
.kda {font-size:12.5px;color:var(--lp-ink);font-weight:700}
em {font-style:normal}
@media(prefers-reduced-motion:reduce){button,article,header img {transition-property:opacity,background-color,color,border-color;transition-duration:90ms}button:active,article:hover,.actions button:first-child:hover {transform:none}}
</style>
