<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue';
import type { MatchTimeline, Participant, Snapshot } from '../../bindings/leaguepingo/internal/core/models';
import type { MatchStage } from '../design/matchWorkspaceContract';
import { acquireTimeline, analysisCache } from '../analysisCache';
import { clock } from '../analysisData';
import * as Service from '../apiClient';
import { formatKda, goldDiffSeries, heroInfo, normalizePercent, reviewSummary } from '../design/workspace';
import { buildPersonalHighlights, buildTeamComparison, buildTimelineMilestones } from '../design/reviewProgression';
import { championSplash } from '../gameAssets';
import { decimal, errorMessage, percent, playerName, queueName } from '../presentation';
import { sampleStats } from '../matchStats';
import { rankPresentation } from '../rankPresentation';
import { scoutStats } from '../scoutStats';
import { uiText } from '../uiText';
import JudgmentTimeline from './JudgmentTimeline.vue';
import { useGuide } from '../useGuide';
import { reviewInsights } from '../reviewInsights';
import { mayhemReview } from '../hextechInsights';
import AugmentIcon from './AugmentIcon.vue';
import MayhemAugments from './MayhemAugments.vue';
import MayhemBrief from './MayhemBrief.vue';
import RankedEvidence from './RankedEvidence.vue';
import { useLiveGame } from '../composables/useLiveGame';
import AppIcon from './AppIcon.vue';
import GameIcon from './GameIcon.vue';
import RankEmblem from './RankEmblem.vue';
import RatingBadge from './RatingBadge.vue';

const props = defineProps<{
  snapshot: Snapshot | null;
  stage: MatchStage;
  hasReview?: boolean;
  acceptEnabled?: boolean;
  postEnabled?: boolean;
  briefEnabled?: boolean;
}>();
const emit = defineEmits<{
  review: [];
  companion: [];
  automation: [];
  openPlayer: [player: Participant];
}>();

const copy = uiText.workspace;
const guide=useGuide();
const cards=computed(()=>{
 const s=props.snapshot,g=guide.value;
 return s?.queueId===2400 && g?.scope===`${s.connectionId}:${s.selfKey}:${s.gameId}` &&
   g.query.mode==='aram-mayhem' && g.base?.augments?.length && !g.stale &&
   s.participants?.some(p=>p.key===s.selfKey && p.championId===g.query.champion) ? g : null;
});
const live = useLiveGame(computed(() => props.snapshot));
const builds = computed(() =>
  desktopStage.value === 'live' && live.value?.buildAdvice?.status === 'ready'
    ? live.value.buildAdvice
    : null,
);
function buildCost(remaining: number) {
  const gold = live.value?.playerGold;
  if (gold == null) return uiText.liveHUD.cost(remaining);
  return gold >= remaining ? uiText.liveHUD.enough : uiText.liveHUD.gap(remaining - gold);
}
const review = computed(() => props.stage === 'review' ? reviewSummary(props.snapshot) : null);
const scoutQueue = computed(() => props.stage === 'review'
  ? (props.snapshot?.review?.scoutQueue ?? props.snapshot?.scoutQueue ?? 0)
  : (props.snapshot?.scoutQueue ?? 0));
const desktopStage = computed<'lobby' | 'live' | 'review'>(() =>
  props.stage === 'live' ? 'live' : props.stage === 'review' ? 'review' : 'lobby',
);
const stageOrder: Array<'lobby' | 'live' | 'review'> = ['lobby', 'live', 'review'];
const stageIndex = computed(() => stageOrder.indexOf(desktopStage.value));
const queueLabel = computed(() => {
  const q = props.stage === 'review'
    ? (props.snapshot?.review?.queueId ?? props.snapshot?.queueId ?? 0)
    : (props.snapshot?.queueId ?? 0);
  return q > 0 ? queueName(q) : copy.queuePending;
});

const timeline = ref<MatchTimeline | null>(null);
const timelineBusy = ref(false);
const timelineError = ref('');
const selectedIdx = ref(0);
let timelineRevision = 0;
let releaseTimeline: (() => void) | undefined;

const mayhemRecap=computed(()=>{
  const r=props.snapshot?.review;
  return desktopStage.value==='review' && r?.queueId===2400 ? mayhemReview(reviewInsights(r)?.self.summary) : null;
});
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
const compactNum = (v: number | null) => v == null ? '—' : v >= 10000 ? `${(v / 1000).toFixed(1)}k` : v.toLocaleString();

const teamComparison = computed(() =>
  desktopStage.value === 'review'
    ? buildTeamComparison(props.snapshot?.review?.result ?? null, review.value?.allyTeamId ?? null)
    : null,
);
const personalHighlights = computed(() =>
  desktopStage.value === 'review'
    ? buildPersonalHighlights(props.snapshot?.review?.result ?? null, review.value?.allyTeamId ?? null, timeline.value ? goldSeries.value : null)
    : [],
);
const liveJudgments = computed(() => desktopStage.value === 'review' ? props.snapshot?.review?.liveJudgments ?? null : null);
const timelineMilestones = computed(() =>
  desktopStage.value === 'review' && timeline.value
    ? buildTimelineMilestones(timeline.value, props.snapshot?.review?.result ?? null, review.value?.allyTeamId ?? null, goldSeries.value)
    : [],
);

function jumpToTime(timeMs: number) {
  const pts = goldSeries.value.points;
  if (!pts.length) return;
  let best = 0;
  let bestDist = Math.abs(pts[0]!.timeMs - timeMs);
  for (let i = 1; i < pts.length; i++) {
    const dist = Math.abs(pts[i]!.timeMs - timeMs);
    if (dist < bestDist) {
      bestDist = dist;
      best = i;
    }
  }
  selectedIdx.value = best;
}

const teams = computed(() => {
  const s = props.snapshot;
  if (!s?.connected) return [];
  const rev = s.review;
  const people = desktopStage.value === 'review'
    ? rev?.connectionId === s.connectionId && (!s.gameId || rev.gameId === s.gameId) ? rev.participants : null
    : s.participants;
  const sides = desktopStage.value === 'lobby' ? ['ally'] as const : ['ally', 'enemy'] as const;
  const allyTeamId = review.value?.allyTeamId ?? null;
  const enemyTeamId = allyTeamId === 100 ? 200 : allyTeamId === 200 ? 100 : null;
  return sides.map(side => ({
    side,
    rows: (people ?? [])
      .filter(p => p.team === side)
      .map(p => {
        const hero = heroInfo(p, s);
        const visible = p.identityState === 'known';
        const stats = visible ? scoutStats(p, scoutQueue.value) : null;
        const recent = visible && p.privacyState !== 'private' && p.history?.length ? sampleStats(p.history) : null;
        const recentHeroId = visible ? (p.history?.[0]?.championId || p.scout?.champions?.[0]?.championId || 0) : 0;
        const soloData = visible ? rankPresentation(p, 'RANKED_SOLO_5x5') : null;
        const soloTier = soloData?.rank?.tier;
        const solo = soloData?.rank && soloTier && !['NONE', 'UNRANKED'].includes(soloTier)
          ? { tier: soloTier, label: soloData.label }
          : null;
        const tid = side === 'ally' ? allyTeamId : enemyTeamId;
        const actualPlayer = desktopStage.value === 'review' && tid && hero.id
          ? review.value?.byTeamAndChamp.get(`${tid}:${hero.id}`) : undefined;
        return {
          raw: p,
          key: p.key,
          hero,
          stats,
          solo,
          avatar: visible ? (p.profile?.profileIconData || '') : '',
          level: visible ? p.profile?.level : undefined,
          splash: hero.id ? championSplash(hero.id) : (desktopStage.value === 'lobby' && recentHeroId ? championSplash(recentHeroId) : ''),
          recentHeroId,
          recentWinRate: recent?.outcomeGames ? percent(recent.winRate) : '',
          recentKda: recent?.outcomeGames ? decimal(recent.kda) : '',
          privateProfile: visible && p.privacyState === 'private',
          clickable: visible,
          actualKda: actualPlayer ? formatKda(actualPlayer.summary.kills, actualPlayer.summary.deaths, actualPlayer.summary.assists) : '',
          actualDamagePct: normalizePercent(actualPlayer?.damageShare),
          actualItems: desktopStage.value === 'review' ? (actualPlayer?.summary?.items ?? []).filter((id): id is number => typeof id === 'number' && id > 0).slice(0, 6) : [],
          goBadge: desktopStage.value === 'review' && hero.id && liveJudgments.value
            ? (side === 'ally' && liveJudgments.value.allySurpriseChampions?.includes(hero.id)
                ? 'surprise'
                : (side === 'ally' ? liveJudgments.value.allyPushChampions : liveJudgments.value.enemyPushChampions)?.includes(hero.id)
                  ? 'push'
                  : 'none')
            : 'none',
          name: visible ? playerName(p) : copy.hidden,
          self: side === 'ally' && p.key === (desktopStage.value === 'review' && rev?.selfKey ? rev.selfKey : s.selfKey),
        };
      }),
  }));
});

const lobbyReadiness = computed(() => {
  const rows = teams.value[0]?.rows ?? [];
  const total = rows.length;
  const ready = rows.filter(r => r.raw.historyState === 'ready' || (r.raw.history?.length ?? 0) > 0).length;
  return { total, ready };
});

const autoItems = computed(() => [
  { label: copy.autoAcceptLabel, on: !!props.acceptEnabled },
  { label: copy.autoPostLabel, on: !!props.postEnabled },
  { label: copy.autoBriefLabel, on: !!props.briefEnabled },
]);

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

function inspectRow(row: { raw: Participant; clickable: boolean }) {
  if (row.clickable) emit('openPlayer', row.raw);
}
</script>

<template>
  <section class="match-stage" :data-stage="desktopStage">
    <header class="stage-hero">
      <img v-if="artwork" :src="artwork" alt="" />
      <div class="hero-copy">
        <div class="hero-eyebrow">
          <small>{{ copy.stage }}</small>
          <span v-if="snapshot?.connected" class="queue-pill">{{ queueLabel }}</span>
        </div>
        <h1>{{ snapshot?.connected ? copy.stages[desktopStage] : copy.idle }}</h1>
        <p v-if="desktopStage === 'live' && snapshot?.connected" class="hero-sub">{{ copy.live }}</p>
        <p v-else-if="desktopStage === 'lobby' && snapshot?.connected" class="hero-sub">{{ copy.lobbySubtitle }}</p>
        <div v-if="snapshot?.connected" class="actions">
          <button v-if="hasReview" class="ghost-btn open-review" @click="$emit('review')">{{ desktopStage === 'review' ? copy.review : uiText.matchRoom.review }}</button>
          <button v-if="desktopStage === 'lobby'" class="primary-btn" @click="$emit('companion')">
            <AppIcon name="panel" :size="14" />
            {{ uiText.clientSidebar.label }}
          </button>
          <button class="ghost-btn" @click="$emit('automation')">
            <AppIcon name="shield" :size="14" />
            {{ uiText.common.automation }}
          </button>
        </div>
      </div>
    </header>

    <nav v-if="snapshot?.connected" class="stage-rail" :aria-label="copy.stage">
      <ol>
        <li
          v-for="(step, idx) in stageOrder"
          :key="step"
          :class="{ active: step === desktopStage, passed: idx < stageIndex }"
        >
          <span class="step-dot" aria-hidden="true">{{ idx + 1 }}</span>
          <span class="step-name">{{ copy.stages[step] }}</span>
        </li>
      </ol>
    </nav>

    <MayhemBrief v-if="desktopStage === 'live' && live?.queueId===2400 && live.mayhem" :payload="live.mayhem" />
    <details v-if="desktopStage==='live' && cards" class="compare-tools">
      <summary>{{ uiText.mayhemAugments.manual }}</summary>
      <MayhemAugments :key="cards.scope+':'+cards.query.champion" :state="cards" :payload="live?.mayhem"/>
    </details>
    <RankedEvidence v-if="desktopStage === 'live' && live?.focus" :key="live.focus.generation" :focus="live.focus" />
    <div v-if="builds?.suggestions.length" class="build">
      <div v-for="sug in builds.suggestions" :key="sug.itemId" class="live-build-item">
        <strong>{{ builds.reference ? uiText.liveHUD.reference : uiText.liveHUD.core }}</strong>
        <GameIcon :id="sug.itemId" kind="items" :size="24" :title="sug.name" />
        <span>{{ sug.name }}</span>
        <b>{{ buildCost(sug.remainingGold) }}</b>
      </div>
      <template v-if="builds.pivot">
        <div class="live-build-item">
          <strong>{{ live?.queueId===2400 ? uiText.hexInsights.alternate : uiText.liveHUD.alternative }}</strong>
          <GameIcon :id="builds.pivot.itemId" kind="items" :size="24" :title="builds.pivot.name" />
          <span>{{ builds.pivot.name }}</span>
          <b>{{ buildCost(builds.pivot.remainingGold) }}</b>
        </div>
        <span class="build-context">{{ builds.pivot.context }}</span>
      </template>
    </div>

    <section v-if="stage === 'review' && snapshot?.connected && review" class="review-summary">
      <div v-if="review.outcome === 'pending'" class="review-pending">{{ copy.reviewWaiting }}</div>
      <template v-else>
        <JudgmentTimeline :nodes="liveJudgments?.nodes" />
        <div class="review-head">
          <span class="outcome" :data-outcome="review.outcome">{{ outcomeLabel }}</span>
          <strong v-if="review.selfKda">{{ copy.reviewSelf }} · {{ review.selfKda }}</strong>
          <span v-if="review.duration" class="meta">{{ review.duration }}</span>
          <span v-if="review.selfDamagePct != null" class="meta">{{ copy.damageShare(review.selfDamagePct) }}</span>
          <span v-if="review.selfParticipationPct != null" class="meta">{{ copy.participation(review.selfParticipationPct) }}</span>
          <span v-if="review.allyObjectives && snapshot?.review?.queueId!==2400" class="meta obj">{{ copy.objectives(review.allyObjectives.dragons, review.allyObjectives.barons, review.allyObjectives.towers) }}</span>
        </div>
        <div v-if="mayhemRecap" class="review-items recap">
          <b v-if="mayhemRecap.title">{{ mayhemRecap.title }}</b>
          <AugmentIcon v-for="a in mayhemRecap.choices" :key="a.id" :id="a.id" :name="a.name"/>
          <small v-if="mayhemRecap.synced.length">{{ uiText.hexInsights.synergy }}</small>
          <GameIcon v-for="id in mayhemRecap.synced" :key="id" :id="id" kind="items" :size="21"/>
        </div>
        <div v-if="teamComparison" class="team-compare-grid" :aria-label="copy.reviewTeamCompare">
          <div class="cmp-cell"><span>{{ copy.reviewKills }}</span><b class="ally-v">{{ compactNum(teamComparison.allyKills) }}</b><i>:</i><b class="enemy-v">{{ compactNum(teamComparison.enemyKills) }}</b></div>
          <div class="cmp-cell"><span>{{ copy.reviewGold }}</span><b class="ally-v">{{ compactNum(teamComparison.allyGold) }}</b><i>:</i><b class="enemy-v">{{ compactNum(teamComparison.enemyGold) }}</b></div>
          <div class="cmp-cell"><span>{{ copy.reviewDamage }}</span><b class="ally-v">{{ compactNum(teamComparison.allyDamage) }}</b><i>:</i><b class="enemy-v">{{ compactNum(teamComparison.enemyDamage) }}</b></div>
          <div v-if="snapshot?.review?.queueId!==2400" class="cmp-cell"><span>{{ copy.reviewDragons }}</span><b class="ally-v">{{ compactNum(teamComparison.allyDragons) }}</b><i>:</i><b class="enemy-v">{{ compactNum(teamComparison.enemyDragons) }}</b></div>
          <div v-if="snapshot?.review?.queueId!==2400" class="cmp-cell"><span>{{ copy.reviewBarons }}</span><b class="ally-v">{{ compactNum(teamComparison.allyBarons) }}</b><i>:</i><b class="enemy-v">{{ compactNum(teamComparison.enemyBarons) }}</b></div>
          <div class="cmp-cell"><span>{{ copy.reviewTowers }}</span><b class="ally-v">{{ compactNum(teamComparison.allyTowers) }}</b><i>:</i><b class="enemy-v">{{ compactNum(teamComparison.enemyTowers) }}</b></div>
        </div>
        <div v-if="personalHighlights.length" class="review-highlights">
          <small class="section-cap">{{ copy.reviewHighlightsTitle }}</small>
          <ul>
            <li v-for="(h, i) in personalHighlights" :key="i" :class="h.kind">{{ h.text }}</li>
          </ul>
        </div>
        <div class="review-items">
          <GameIcon v-for="(id, i) in review.selfItems" :key="i" :id="id" kind="items" :size="24" />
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
            <line class="zero-line" x1="15" x2="525" y1="46" y2="46" />
            <polyline :points="chartPolyline" />
            <circle v-if="activePoint" :cx="chartX(activePoint.timeMs)" :cy="chartY(activePoint.diff)" r="4" />
          </svg>
          <input v-if="goldSeries.points.length > 1" v-model.number="selectedIdx" type="range" :min="0" :max="goldSeries.points.length - 1" :aria-label="copy.goldCurveTitle" />
          <p v-else class="meta">{{ copy.goldCurveEmpty }}</p>
          <small class="curve-caveat">{{ copy.reviewGoldCaveat }}</small>
          <div v-if="timelineMilestones.length" class="review-milestones">
            <small class="section-cap">{{ copy.reviewMilestonesTitle }}</small>
            <div class="milestone-list">
              <button
                v-for="(m, idx) in timelineMilestones"
                :key="idx"
                type="button"
                class="milestone-chip"
                :class="m.side"
                @click="jumpToTime(m.timeMs)"
              >
                <span class="ms-time">{{ clock(m.timeMs) }}</span>
                <span>{{ m.label }}</span>
              </button>
            </div>
          </div>
          <p v-else class="meta">{{ copy.reviewMilestonesEmpty }}</p>
        </div>
      </template>
    </section>

    <div v-if="snapshot?.connected && desktopStage === 'lobby'" class="lobby-grid">
      <section class="lobby-squad">
        <div class="panel-head">
          <h2>{{ copy.lobbySquad }}</h2>
          <span class="meta">{{ copy.squadCount(lobbyReadiness.total) }}</span>
        </div>
        <div v-if="teams[0]?.rows.length" class="squad-list">
          <article
            v-for="row in teams[0].rows"
            :key="row.key"
            class="member-card"
            :class="{ self: row.self, clickable: row.clickable }"
            :tabindex="row.clickable ? 0 : undefined"
            :role="row.clickable ? 'button' : undefined"
            @click="inspectRow(row)"
            @keydown.enter="inspectRow(row)"
          >
            <img v-if="row.splash" class="row-art" :src="row.splash" alt="" />
            <div class="summoner-avatar">
              <img v-if="row.avatar" :src="row.avatar" alt="" />
              <AppIcon v-else name="user" :size="20" />
            </div>
            <div class="identity">
              <div class="title-line">
                <strong>{{ row.name }}</strong>
                <small v-if="row.self">{{ copy.self }}</small>
              </div>
              <div class="sub-line">
                <span v-if="row.level">{{ uiText.common.level(row.level) }}</span>
                <span v-if="row.privateProfile">{{ copy.private }}</span>
                <span v-else-if="row.recentWinRate">{{ row.recentWinRate }} · KDA {{ row.recentKda }}</span>
              </div>
            </div>
            <div class="row-right">
              <div v-if="row.solo" class="rank-pill">
                <RankEmblem :tier="row.solo.tier" :size="22" />
                <span>{{ row.solo.label }}</span>
              </div>
              <RatingBadge
                v-if="!row.privateProfile && row.stats?.analysis?.score != null"
                compact
                :analysis="row.stats.analysis"
                :rating="row.stats.rating?.queueId === scoutQueue ? row.stats.rating : undefined"
              />
              <AppIcon v-if="row.clickable" name="chevron" :size="15" class="row-arrow" />
            </div>
          </article>
        </div>
        <p v-else class="empty-msg">{{ copy.empty }}</p>
      </section>

      <aside class="lobby-side">
        <div class="side-card">
          <div class="panel-head">
            <h2>{{ copy.lobbyReadiness }}</h2>
          </div>
          <dl class="kv-list">
            <div><dt>{{ copy.currentQueueLabel }}</dt><dd>{{ queueLabel }}</dd></div>
            <div><dt>{{ copy.historySynced }}</dt><dd>{{ lobbyReadiness.ready }} / {{ lobbyReadiness.total }}</dd></div>
          </dl>
        </div>

        <div class="side-card">
          <div class="panel-head">
            <h2>{{ copy.autoDock }}</h2>
            <button type="button" class="text-link" @click="$emit('automation')">{{ copy.autoManage }}</button>
          </div>
          <ul class="auto-list">
            <li v-for="item in autoItems" :key="item.label">
              <span>{{ item.label }}</span>
              <b :class="{ on: item.on }">{{ item.on ? copy.autoOn : copy.autoOff }}</b>
            </li>
          </ul>
        </div>
      </aside>
    </div>

    <div v-else-if="snapshot?.connected" class="teams">
      <section v-for="{ side, rows } in teams" :key="side" :class="side">
        <h2>{{ uiText.common[side] }}</h2>
        <article
          v-for="row in rows"
          :key="row.key"
          :class="{ self: row.self, clickable: row.clickable }"
          :tabindex="row.clickable ? 0 : undefined"
          :role="row.clickable ? 'button' : undefined"
          @click="inspectRow(row)"
          @keydown.enter="inspectRow(row)"
        >
          <img v-if="row.splash" class="row-art" :src="row.splash" alt="" />
          <GameIcon v-if="row.hero.id" :id="row.hero.id" :size="34" />
          <div class="identity">
            <div class="title-line">
              <strong>{{ row.hero.label }}</strong>
              <small v-if="row.self">{{ copy.self }}</small>
              <span v-if="row.goBadge === 'surprise'" class="contrast-pill darkhorse">{{ uiText.quick.surprise }}</span>
              <span v-else-if="row.goBadge === 'push'" class="contrast-pill delivered">{{ uiText.quick.push }}</span>
            </div>
            <span v-if="row.name">{{ row.name }}</span>
          </div>
          <div class="row-right">
            <div v-if="row.solo && desktopStage !== 'review'" class="rank-pill">
              <RankEmblem :tier="row.solo.tier" :size="18" />
              <span>{{ row.solo.label }}</span>
            </div>
            <small v-if="row.privateProfile" class="muted">{{ copy.private }}</small>
            <RatingBadge
              v-else-if="row.stats?.analysis?.score != null"
              compact
              :analysis="row.stats.analysis"
              :rating="row.stats.rating?.queueId === scoutQueue ? row.stats.rating : undefined"
            />
            <div v-if="desktopStage === 'review' && row.actualItems.length" class="row-items">
              <GameIcon v-for="(id, idx) in row.actualItems" :key="idx" :id="id" kind="items" :size="18" />
            </div>
            <div v-if="row.actualKda" class="actual-col">
              <b class="kda">{{ row.actualKda }}</b>
              <small v-if="row.actualDamagePct != null" class="muted">{{ copy.damageShare(row.actualDamagePct) }}</small>
            </div>
            <em v-else-if="row.hero.role">{{ row.hero.role }}</em>
            <AppIcon v-if="row.clickable" name="chevron" :size="14" class="row-arrow" />
          </div>
        </article>
        <p v-if="!rows.length" class="empty-msg">{{ side === 'enemy' ? copy.unknown : copy.empty }}</p>
      </section>
    </div>
  </section>
</template>

<style scoped>
.recap b{color:var(--lp-brand);background:var(--lp-brand-soft);padding:3px 8px;border-radius:6px}
.compare-tools{padding:10px 24px;color:var(--lp-ink)}.compare-tools summary{color:var(--lp-brand);cursor:pointer}
.match-stage {
  flex: 1;
  min-height: 0;
  overflow: auto;
  background: var(--lp-bg);
  color: var(--lp-ink);
  font: 13.5px/1.45 var(--lp-font-sans);
  font-variant-numeric: tabular-nums;
}
.stage-hero {
  isolation: isolate;
  position: relative;
  overflow: hidden;
  min-height: 176px;
  padding: 24px 30px 22px;
  display: flex;
  flex-direction: column;
  justify-content: flex-end;
  background: radial-gradient(480px 220px at 78% 18%, var(--lp-brand-soft), transparent 72%), var(--lp-bg);
  border-bottom: 1px solid var(--lp-line);
}
.match-stage[data-stage="live"] .stage-hero {
  min-height: 112px;
  padding: 14px 30px;
}
.stage-hero > img {
  position: absolute;
  z-index: -1;
  right: 0;
  top: 0;
  width: 66%;
  height: 100%;
  object-fit: cover;
  object-position: 62% 20%;
  opacity: 0.68;
  pointer-events: none;
  mask-image: linear-gradient(90deg, transparent 0%, rgba(0, 0, 0, 0.35) 32%, rgba(0, 0, 0, 0.92) 100%);
  transition: opacity 260ms var(--lp-motion-ease);
}
.hero-copy { max-width: 520px; }
.hero-eyebrow { display: flex; align-items: center; gap: 8px; }
small, h2 { color: var(--lp-brand); font-size: 12px; font-weight: 700; letter-spacing: 0.03em; }
.queue-pill {
  padding: 2px 9px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 600;
  background: var(--lp-solid);
  border: 1px solid var(--lp-line);
  color: var(--lp-ink-2);
}
h1 { font-size: clamp(22px, 2.4vw, 30px); font-weight: 700; letter-spacing: -0.025em; line-height: 1.22; margin: 6px 0 6px; }
.hero-sub { margin: 0; font-size: 12.5px; color: var(--lp-ink-2); }
h2 { margin: 0; display: flex; align-items: center; gap: 7px; }
h2::before { content: ""; width: 3px; height: 12px; border-radius: 99px; background: currentColor; }
.actions { display: flex; align-items: center; gap: 8px; margin-top: 14px; }
.actions button {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  border: 1px solid var(--lp-line);
  color: var(--lp-ink);
  background: var(--lp-solid);
  border-radius: 8px;
  padding: 6px 13px;
  font-size: 12.5px;
  font-weight: 500;
  cursor: pointer;
  transition: background 140ms ease, border-color 140ms ease, transform 120ms ease;
}
.actions button:hover { background: var(--lp-elev); border-color: var(--lp-line-hi); }
.actions button:active { transform: scale(0.97); }
.actions .primary-btn {
  background: var(--lp-brand-soft);
  color: var(--lp-brand);
  border-color: var(--lp-brand-border);
  font-weight: 600;
}
.actions .primary-btn:hover { background: color-mix(in srgb, var(--lp-brand) 22%, transparent); }
.phase { display: flex; align-items: center; gap: 6px; min-height: 24px; font-size: 12.5px; color: var(--lp-ink-2); }
.stage-rail {
  padding: 9px 30px;
  background: var(--lp-solid);
  border-bottom: 1px solid var(--lp-line);
}
.stage-rail ol {
  display: flex;
  align-items: center;
  gap: 6px;
  list-style: none;
  margin: 0;
  padding: 0;
  flex-wrap: wrap;
}
.stage-rail li {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: var(--lp-ink-3);
}
.stage-rail li:not(:last-child)::after {
  content: "";
  display: inline-block;
  width: 22px;
  height: 1px;
  margin-left: 4px;
  background: var(--lp-line);
}
.stage-rail li.passed:not(:last-child)::after {
  background: var(--lp-brand-border);
}
.step-dot {
  width: 18px;
  height: 18px;
  border-radius: 50%;
  display: grid;
  place-items: center;
  font-size: 10.5px;
  font-weight: 700;
  border: 1px solid var(--lp-line);
  background: var(--lp-bg);
  color: var(--lp-ink-3);
}
.stage-rail li.passed { color: var(--lp-ink-2); }
.stage-rail li.passed .step-dot {
  border-color: var(--lp-brand-border);
  color: var(--lp-brand);
}
.stage-rail li.active { color: var(--lp-brand); font-weight: 600; }
.stage-rail li.active .step-dot {
  background: var(--lp-brand-soft);
  border-color: var(--lp-brand);
  color: var(--lp-brand);
}
.summoner-avatar {
  width: 40px;
  height: 40px;
  border-radius: 10px;
  overflow: hidden;
  flex: none;
  display: grid;
  place-items: center;
  background: var(--lp-bg);
  border: 1px solid var(--lp-line);
  color: var(--lp-ink-3);
}
.summoner-avatar img { width: 100%; height: 100%; object-fit: cover; display: block; }
.build {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px 16px;
  padding: 11px 30px;
  background: var(--lp-solid);
  color: var(--lp-brand);
  font-size: 12px;
  font-weight: 600;
  border-bottom: 1px solid var(--lp-line);
}
.build-context { flex-basis: 100%; color: var(--lp-ink-2); }
.live-build-item { display: inline-flex; align-items: center; gap: 6px; color: var(--lp-ink); }
.live-build-item strong { color: var(--lp-brand); margin-right: 6px; }
.live-build-item b { color: var(--lp-gold); font-weight: 700; }
.lobby-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.55fr) minmax(260px, 0.95fr);
  gap: 20px;
  padding: 22px 30px 28px;
  align-items: start;
}
.panel-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 12px;
  padding-bottom: 8px;
  border-bottom: 1px solid var(--lp-line);
}
.squad-list { display: flex; flex-direction: column; gap: 10px; }
.member-card {
  position: relative;
  isolation: isolate;
  overflow: hidden;
  display: flex;
  align-items: center;
  gap: 12px;
  min-height: 66px;
  padding: 12px 14px;
  border-radius: 10px;
  border: 1px solid var(--lp-line);
  background: var(--lp-solid);
  transition: border-color 140ms ease, background 140ms ease, transform 140ms ease;
}
.member-card.clickable, .teams article.clickable { cursor: pointer; }
.member-card.clickable:hover, .teams article.clickable:hover {
  border-color: var(--lp-brand-border);
  background: var(--lp-elev);
  transform: translateY(-1px);
}
.member-card.self {
  background: var(--lp-ally-soft);
  border-color: color-mix(in srgb, var(--lp-ally) 30%, var(--lp-line));
  box-shadow: inset 2px 0 0 var(--lp-ally);
}
.lobby-side { display: flex; flex-direction: column; gap: 14px; }
.side-card {
  padding: 14px 16px;
  border-radius: 10px;
  border: 1px solid var(--lp-line);
  background: var(--lp-solid);
}
.kv-list { display: flex; flex-direction: column; gap: 8px; margin: 0; }
.kv-list > div { display: flex; align-items: center; justify-content: space-between; font-size: 12.5px; }
.kv-list dt { color: var(--lp-ink-2); }
.kv-list dd { margin: 0; font-weight: 600; color: var(--lp-ink); }
.auto-list { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 8px; }
.auto-list li { display: flex; align-items: center; justify-content: space-between; font-size: 12.5px; color: var(--lp-ink-2); }
.auto-list b { font-size: 11.5px; font-weight: 600; color: var(--lp-ink-3); }
.auto-list b.on { color: var(--lp-brand); }
.text-link { border: 0; padding: 0; background: none; color: var(--lp-brand); font-size: 12px; font-weight: 500; cursor: pointer; }
.text-link:hover { text-decoration: underline; }
.rank-pill {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 0 2px;
  font-size: 12.5px;
  font-weight: 600;
  color: var(--lp-ink);
  white-space: nowrap;
  text-shadow: 0 1px 6px rgba(0, 0, 0, 0.55);
}
.rank-pill :deep(.rank-emblem) { width: 28px; height: 28px; flex: none; }
:root[data-theme="light"] .rank-pill { text-shadow: none; }
.sub-line { display: flex; align-items: center; gap: 10px; margin-top: 2px; font-size: 12px; color: var(--lp-ink-2); }
.row-arrow { color: var(--lp-ink-3); flex: none; transition: transform 140ms ease, color 140ms ease; }
.clickable:hover .row-arrow { color: var(--lp-brand); transform: translateX(2px); }
.teams { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(320px, 100%), 1fr)); gap: 24px; padding: 22px 30px 28px; }
.teams h2 { margin-bottom: 10px; padding-bottom: 8px; border-bottom: 1px solid var(--lp-line); }
.enemy h2 { color: var(--lp-enemy); }
.teams article {
  position: relative;
  isolation: isolate;
  overflow: hidden;
  display: flex;
  align-items: center;
  gap: 10px;
  min-height: 54px;
  padding: 8px 12px;
  border: 1px solid transparent;
  border-bottom-color: var(--lp-line);
  border-radius: 8px;
  transition: background 140ms ease, border-color 140ms ease;
}
.teams article:last-of-type { border-bottom-color: transparent; }
.teams article.self { background: var(--lp-ally-soft); box-shadow: inset 2px 0 0 var(--lp-ally); }
.row-art {
  position: absolute;
  z-index: -1;
  right: 0;
  top: 0;
  width: 50%;
  height: 100%;
  object-fit: cover;
  object-position: 70% 22%;
  opacity: 0.2;
  pointer-events: none;
  mask-image: linear-gradient(90deg, transparent 0%, rgba(0, 0, 0, 0.35) 45%, rgba(0, 0, 0, 0.9) 100%);
}
.identity { min-width: 0; flex: 1; }
.title-line { display: flex; align-items: center; gap: 8px; }
.title-line strong, .identity > span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.title-line small { padding: 1px 6px; border-radius: 4px; background: var(--lp-brand-soft); color: var(--lp-brand); font-size: 10.5px; }
.identity > span, em { color: var(--lp-ink-2); font-size: 12px; font-style: normal; display: block; margin-top: 1px; }
.row-right { margin-left: auto; flex: none; display: flex; align-items: center; gap: 8px; }
.kda { font-size: 12.5px; color: var(--lp-ink); font-weight: 700; }
.empty-msg { color: var(--lp-ink-2); font-size: 12.5px; margin: 4px 0; }
.review-summary { padding: 16px 30px; background: var(--lp-solid); border-bottom: 1px solid var(--lp-line); display: flex; flex-direction: column; gap: 10px; font-size: 12.5px; }
.review-pending { color: var(--lp-ink-2); }
.review-head, .review-items, .curve-head { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
.outcome { padding: 2px 9px; border-radius: 999px; font-size: 11.5px; font-weight: 700; background: var(--lp-ally-soft); color: var(--lp-ally); }
.outcome[data-outcome="loss"] { background: var(--lp-enemy-soft); color: var(--lp-enemy); }
.outcome[data-outcome="remake"] { background: var(--lp-elev); color: var(--lp-ink-2); }
.meta, .compare-hint, .muted { color: var(--lp-ink-2); font-size: 12px; }
.obj, .compare-hint, .curve-head b { margin-left: auto; }
.load-curve { padding: 4px 11px; border-radius: 7px; border: 1px solid var(--lp-brand-border); font-size: 12px; background: var(--lp-brand-soft); color: var(--lp-brand); cursor: pointer; }
.curve-error { color: var(--lp-enemy); font-size: 12px; margin: 0; }
.gold-curve { padding: 12px 14px; border-radius: 10px; background: var(--lp-bg); border: 1px solid var(--lp-line); display: flex; flex-direction: column; gap: 8px; }
.gold-curve svg { width: 100%; height: 88px; display: block; }
.gold-curve .zero-line { stroke: var(--lp-line-hi); stroke-dasharray: 4 4; stroke-width: 1; }
.gold-curve polyline { fill: none; stroke: var(--lp-brand); stroke-width: 2.4; stroke-linecap: round; stroke-linejoin: round; }
.gold-curve circle { fill: var(--lp-brand); }
.gold-curve input { width: 100%; accent-color: var(--lp-brand); }
.lead { color: var(--lp-ally); }
.deficit { color: var(--lp-enemy); }
.team-compare-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(130px, 1fr));
  gap: 8px;
}
.cmp-cell {
  display: flex;
  align-items: center;
  gap: 5px;
  padding: 7px 10px;
  border-radius: 8px;
  background: var(--lp-bg);
  border: 1px solid var(--lp-line);
  font-size: 12px;
}
.cmp-cell span { color: var(--lp-ink-2); margin-right: auto; }
.cmp-cell i { font-style: normal; color: var(--lp-muted); }
.ally-v { color: var(--lp-ally); font-weight: 700; }
.enemy-v { color: var(--lp-enemy); font-weight: 700; }
.review-highlights { display: flex; flex-direction: column; gap: 6px; }
.section-cap { font-size: 11px; font-weight: 600; color: var(--lp-ink-2); }
.review-highlights ul { list-style: none; margin: 0; padding: 0; display: flex; flex-wrap: wrap; gap: 6px; }
.review-highlights li {
  padding: 4px 10px;
  border-radius: 7px;
  font-size: 12px;
  border: 1px solid var(--lp-line);
  background: var(--lp-bg);
  color: var(--lp-ink);
}
.review-highlights li.positive { border-color: var(--lp-brand-border); background: var(--lp-brand-soft); color: var(--lp-brand); }
.review-highlights li.watch { border-color: color-mix(in srgb, var(--lp-gold) 45%, transparent); background: var(--lp-gold-soft); color: var(--lp-gold); }
.curve-caveat { font-size: 11px; color: var(--lp-muted); }
.review-milestones { display: flex; flex-direction: column; gap: 6px; padding-top: 6px; border-top: 1px solid var(--lp-line); }
.milestone-list { display: flex; flex-wrap: wrap; gap: 6px; }
.milestone-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 4px 9px;
  border-radius: 7px;
  border: 1px solid var(--lp-line);
  background: var(--lp-solid);
  color: var(--lp-ink);
  font-size: 11.5px;
  cursor: pointer;
}
.milestone-chip.ally { border-color: var(--lp-brand-border); }
.milestone-chip.enemy { border-color: color-mix(in srgb, var(--lp-enemy) 38%, transparent); }
.milestone-chip:hover { background: var(--lp-elev); }
.ms-time { font-weight: 700; color: var(--lp-brand); }
.milestone-chip.enemy .ms-time { color: var(--lp-enemy); }
.contrast-pill { padding: 1px 6px; border-radius: 4px; font-size: 10.5px; font-weight: 600; }
.contrast-pill.delivered { background: var(--lp-brand-soft); color: var(--lp-brand); }
.contrast-pill.darkhorse { background: var(--lp-gold-soft); color: var(--lp-gold); }
.row-items { display: flex; align-items: center; gap: 3px; }
.actual-col { display: flex; flex-direction: column; align-items: flex-end; line-height: 1.25; }
@media (max-width: 820px) {
  .lobby-grid { grid-template-columns: 1fr; padding: 16px 20px; }
  .stage-hero { padding: 20px; }
  .row-items { display: none; }
}

.kda,.live-build-item b,.ms-time {font-family:var(--lp-font-display);font-weight:700;font-variant-numeric:tabular-nums}
@media (prefers-reduced-motion: reduce) {
  .stage-hero > img, .actions button, .member-card, .teams article, .row-arrow { transition-duration: 0s; }
  .actions button:active, .member-card.clickable:hover, .teams article.clickable:hover, .clickable:hover .row-arrow { transform: none; }
}
</style>
