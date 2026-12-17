<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import type { MatchTimeline, Participant, Rank, Snapshot } from '../../../bindings/leaguepingo/internal/core/models';
import type { State as GuideState } from '../../../bindings/leaguepingo/internal/guides/models';
import type { LiveSnapshot } from '../../composables/useLiveGame';
import type { MatchStage } from '../../design/matchWorkspaceContract';
import type { V2AnalysisBundle } from '../contracts/analysisEngine';
import * as Service from '../../apiClient';
import { allyRows, draftPhase, formatKda, goldDiffSeries, heroInfo, prepItems, reviewSummary } from '../../design/workspace';
import { acquireTimeline, analysisCache } from '../../analysisCache';
import { clock } from '../../analysisData';
import { championName } from '../../gameAssets';
import { uiText } from '../../uiText';
import AppIcon from '../../components/AppIcon.vue';
import GameIcon from '../../components/GameIcon.vue';
import RatingBadge from '../../components/RatingBadge.vue';
import LpSplashSlice from '../primitives/LpSplashSlice.vue';

const props = defineProps<{
  snapshot: Snapshot | null;
  live: LiveSnapshot | null;
  guide: GuideState | null;
  stage: MatchStage | 'idle';
  analysis: V2AnalysisBundle;
  autoEnabledCount: number;
  autoAcceptOn: boolean;
  postGameOn: boolean;
  briefOn: boolean;
  hasCompanion: boolean;
}>();

const emit = defineEmits<{
  (e: 'inspect-player', player: Participant): void;
  (e: 'open-settings', tab: 'appearance' | 'hud' | 'auto' | 'diagnostics'): void;
  (e: 'open-companion'): void;
  (e: 'refresh'): void;
}>();

const t = uiText.v2;
const ws = uiText.workspace;

const expandedDim = ref<string | null>('objectives');
const timelineState = ref<'idle' | 'loading' | 'ready' | 'error'>('idle');
const timelineData = ref<MatchTimeline | null>(null);
const scrubIndex = ref<number | null>(null);

const allies = computed(() => (props.snapshot ? allyRows(props.snapshot) : []));
const enemies = computed(() =>
  (props.snapshot?.participants ?? [])
    .filter(p => p.team === 'enemy')
    .sort((a, b) => (a.cellId ?? 999) - (b.cellId ?? 999)),
);

const selfParticipant = computed(() =>
  (props.snapshot?.participants ?? []).find(p => p.key === props.snapshot?.selfKey) ?? allies.value[0] ?? null,
);

const heroBannerChampionId = computed(() => {
  if (props.stage === 'review') return reviewActual.value?.selfChampionId || 0;
  const self = selfParticipant.value;
  if (self?.championId) return self.championId;
  const topMastery = self?.profile?.masteries?.[0]?.championId;
  return topMastery || 0;
});

const stageHeading = computed(() => {
  switch (props.stage) {
    case 'lobby': return { title: t.stage.lobbyTitle, sub: t.stage.lobbySub };
    case 'select': return { title: t.stage.selectTitle, sub: t.stage.selectSub };
    case 'loading': return { title: t.stage.loadingTitle, sub: t.stage.loadingSub };
    case 'live': return { title: t.stage.liveTitle, sub: t.stage.liveSub };
    case 'review': return { title: t.stage.reviewTitle, sub: t.stage.reviewSub };
    default: return { title: t.stage.idleTitle, sub: t.stage.idleSub };
  }
});

const draftSubLabel = computed(() => {
  if (!props.snapshot) return '';
  const sub = draftPhase(props.snapshot);
  return ws.phases[sub] ?? '';
});

const bans = computed(() => (props.snapshot?.draftBans ?? []).filter(id => id > 0));
const selfPrepItems = computed(() => prepItems(props.snapshot, props.guide));
const activeGuide = computed(() => props.guide?.matchup ?? props.guide?.base ?? null);
const selfRunes = computed(() => (activeGuide.value?.runeNames ?? []).slice(0, 6));
const selfSkills = computed(() => (activeGuide.value?.skills ?? []).slice(0, 3));

const reviewActual = computed(() => reviewSummary(props.snapshot));
const reviewParticipants = computed(() => props.snapshot?.review?.participants ?? []);

const goldSeries = computed(() => {
  const review = props.snapshot?.review;
  const summary = reviewActual.value;
  if (!timelineData.value || !review?.result || !summary?.allyTeamId) return null;
  return goldDiffSeries(timelineData.value, review.result, summary.allyTeamId);
});

const svgPoints = computed(() => {
  const s = goldSeries.value;
  if (!s || s.points.length < 2) return { line: '', area: '', zeroY: 60 };
  const w = 520;
  const h = 120;
  const mid = h / 2;
  const maxAbs = Math.max(s.maxAbs, 1000);
  const maxT = Math.max(s.maxTimeMs, 1);
  const coords = s.points.map(pt => {
    const x = (pt.timeMs / maxT) * w;
    const y = mid - (pt.diff / maxAbs) * (mid - 10);
    return `${x.toFixed(1)},${y.toFixed(1)}`;
  });
  const line = coords.join(' ');
  const area = `0,${mid} ${line} ${w},${mid}`;
  return { line, area, zeroY: mid };
});

const scrubbedPoint = computed(() => {
  const s = goldSeries.value;
  if (!s || !s.points.length) return null;
  const idx = scrubIndex.value ?? s.points.length - 1;
  return s.points[Math.max(0, Math.min(s.points.length - 1, idx))] ?? null;
});

watch(
  () => [props.stage, props.snapshot?.review?.gameId, props.snapshot?.review?.connectionId] as const,
  ([stage, gameId, connId]) => {
    scrubIndex.value = null;
    if (stage !== 'review' || !gameId || !connId) {
      timelineData.value = null;
      timelineState.value = 'idle';
      return;
    }
    const key = `${connId}:${gameId}`;
    const cached = analysisCache.timeline(key);
    if (cached) {
      timelineData.value = cached;
      timelineState.value = 'ready';
      return;
    }
    timelineData.value = null;
    timelineState.value = 'idle';
  },
  { immediate: true },
);

async function loadReviewTimeline() {
  const rev = props.snapshot?.review;
  if (!rev?.gameId || !rev.connectionId || timelineState.value === 'loading') return;
  timelineState.value = 'loading';
  const key = `${rev.connectionId}:${rev.gameId}`;
  const task = acquireTimeline(key, () => Service.MatchTimeline(rev.selfKey, rev.connectionId, rev.gameId));
  try {
    const tl = await task.promise;
    if (tl) analysisCache.setTimeline(key, tl);
    timelineData.value = tl;
    timelineState.value = tl ? 'ready' : 'error';
  } catch {
    timelineState.value = 'error';
  } finally {
    task.release();
  }
}

function formatRank(ranks: Rank[] | null | undefined, queueKey: string): string {
  const r = (ranks ?? []).find(item => item.queue === queueKey);
  if (!r || !r.tier) return t.common.pending;
  const tierName = (t.tiers as Record<string, string>)[r.tier.toUpperCase()] ?? r.tier;
  const div = r.division ? ` ${r.division}` : '';
  const lp = r.lp != null ? ` · ${r.lp} LP` : '';
  return `${tierName}${div}${lp}`;
}

function playerWinRate(p: Participant): string {
  const wr = p.stats?.winRate ?? null;
  if (wr == null) return '—';
  return `${Math.round(wr)}%`;
}

function playerKda(p: Participant): string {
  const k = p.stats?.kda ?? null;
  if (k == null) return '—';
  return k.toFixed(1);
}

function actualRowFor(p: Participant) {
  const summary = reviewActual.value;
  if (!summary || !p.championId) return null;
  const allyId = summary.allyTeamId;
  if (!allyId) return null;
  const teamId = p.team === 'ally' ? allyId : (allyId === 100 ? 200 : 100);
  return summary.byTeamAndChamp.get(`${teamId}:${p.championId}`) ?? null;
}

function toggleDimension(key: string) {
  expandedDim.value = expandedDim.value === key ? null : key;
}

function dimLabel(key: string): string {
  const map: Record<string, string> = {
    development: uiText.v2.analysis.dimDevHint.slice(0, 2),
    combat: uiText.v2.analysis.dimCombatHint.slice(0, 2),
    objectives: uiText.v2.analysis.dimObjHint.slice(0, 2),
    scaling: uiText.v2.analysis.dimScaleHint.slice(0, 2),
    structure: uiText.v2.analysis.dimStructHint.slice(0, 2),
  };
  return map[key] ?? key;
}
</script>

<template>
  <section class="v2-stage">
    <!-- Hero Stage Banner -->
    <header class="v2-hero">
      <LpSplashSlice :champion-id="heroBannerChampionId" variant="hero" />
      <div class="v2-hero-inner">
        <div class="v2-hero-copy">
          <div class="v2-eyebrow-row">
            <span class="v2-stage-pill" :data-stage="stage">{{ stageHeading.title }}</span>
            <span v-if="stage === 'select' && draftSubLabel" class="v2-sub-pill">{{ draftSubLabel }}</span>
            <span v-if="snapshot?.gameVersion" class="v2-meta-tag">{{ snapshot.gameVersion }}</span>
          </div>
          <h1 class="v2-hero-title">{{ stageHeading.title }}</h1>
          <p class="v2-hero-sub">{{ stageHeading.sub }}</p>
        </div>
        <div class="v2-hero-actions">
          <button
            v-if="hasCompanion && (stage === 'lobby' || stage === 'select')"
            type="button"
            class="v2-btn v2-btn-primary"
            @click="emit('open-companion')"
          >
            {{ t.stage.openCompanion }}
          </button>
          <button
            v-if="stage !== 'idle'"
            type="button"
            class="v2-btn"
            @click="emit('refresh')"
          >
            {{ t.common.refresh }}
          </button>
        </div>
      </div>
    </header>

    <!-- IDLE / DISCONNECTED -->
    <div v-if="stage === 'idle'" class="v2-empty-panel">
      <div class="v2-empty-icon">
        <AppIcon name="shield" :size="24" />
      </div>
      <div class="v2-empty-title">{{ t.stage.idleTitle }}</div>
      <p class="v2-empty-sub">{{ t.stage.idleSub }}</p>
      <div class="v2-empty-actions">
        <button type="button" class="v2-btn v2-btn-primary" @click="emit('open-settings', 'diagnostics')">
          {{ t.settings.tabDiagnostics }}
        </button>
      </div>
    </div>

    <!-- STAGE 1: LOBBY -->
    <div v-else-if="stage === 'lobby'" class="v2-grid-main">
      <div class="v2-card">
        <div class="v2-card-head">
          <h2 class="v2-card-title">{{ t.stage.partyMembers(allies.length) }}</h2>
          <span class="v2-card-meta">{{ t.stage.recentForm }}</span>
        </div>
        <div v-if="allies.length" class="v2-roster-list">
          <button
            v-for="p in allies"
            :key="p.key"
            type="button"
            class="v2-player-row"
            :class="{ 'is-self': p.key === snapshot?.selfKey }"
            @click="emit('inspect-player', p)"
          >
            <LpSplashSlice :champion-id="p.profile?.masteries?.[0]?.championId ?? p.championId ?? 0" variant="row" />
            <div class="v2-row-inner">
              <div class="v2-row-id">
                <GameIcon kind="champions" :id="p.profile?.masteries?.[0]?.championId ?? p.championId ?? 0" :size="36" />
                <div class="v2-row-text">
                  <div class="v2-row-name">
                    <span class="v2-truncate">{{ p.displayName }}</span>
                    <span v-if="p.profile?.level" class="v2-lvl">{{ t.stage.levelLabel(p.profile.level) }}</span>
                  </div>
                  <div class="v2-row-sub">
                    <template v-if="p.privacyState === 'private'">{{ ws.private }}</template>
                    <template v-else>
                      {{ t.stage.rankedSolo }} {{ formatRank(p.profile?.ranks, 'RANKED_SOLO_5x5') }}
                      · {{ t.stage.rankedFlex }} {{ formatRank(p.profile?.ranks, 'RANKED_FLEX_SR') }}
                    </template>
                  </div>
                </div>
              </div>
              <div class="v2-row-metrics v2-num">
                <span class="v2-metric-chip">{{ playerWinRate(p) }}</span>
                <span class="v2-metric-muted">KDA {{ playerKda(p) }}</span>
                <RatingBadge v-if="p.teamRating" :rating="p.teamRating" compact />
              </div>
            </div>
          </button>
        </div>
        <div v-else class="v2-muted-note">{{ t.companion.waitingParty }}</div>
      </div>

      <aside class="v2-side-col">
        <div class="v2-card">
          <div class="v2-card-head">
            <h2 class="v2-card-title">{{ t.stage.queueAutoReady }}</h2>
            <span class="v2-pill-accent">{{ t.auto.enabledCount(autoEnabledCount) }}</span>
          </div>
          <div class="v2-status-rows">
            <div class="v2-status-row">
              <span>{{ t.auto.accept }}</span>
              <span class="v2-badge" :class="{ 'is-on': autoAcceptOn }">{{ autoAcceptOn ? t.auto.on : t.auto.off }}</span>
            </div>
            <div class="v2-status-row">
              <span>{{ t.auto.returnRoom }}</span>
              <span class="v2-badge" :class="{ 'is-on': postGameOn }">{{ postGameOn ? t.auto.on : t.auto.off }}</span>
            </div>
            <div class="v2-status-row">
              <span>{{ t.auto.brief }}</span>
              <span class="v2-badge" :class="{ 'is-on': briefOn }">{{ briefOn ? t.auto.on : t.auto.off }}</span>
            </div>
          </div>
          <button type="button" class="v2-btn v2-btn-full" @click="emit('open-settings', 'auto')">
            {{ t.auto.manageAll }}
          </button>
        </div>
      </aside>
    </div>

    <!-- STAGE 2: DRAFT / CHAMP SELECT -->
    <div v-else-if="stage === 'select'" class="v2-grid-main">
      <div class="v2-draft-col">
        <div v-if="bans.length" class="v2-card v2-bans-bar">
          <span class="v2-card-meta">{{ t.stage.bansHeader }}</span>
          <div class="v2-bans-list">
            <div v-for="banId in bans" :key="banId" class="v2-ban-slot" :title="championName(banId)">
              <GameIcon kind="champions" :id="banId" :size="26" />
            </div>
          </div>
        </div>

        <div class="v2-teams-grid">
          <div class="v2-card">
            <div class="v2-card-head">
              <h2 class="v2-card-title">{{ uiText.quick.allies }}</h2>
              <span class="v2-card-meta">{{ allies.length }}</span>
            </div>
            <div class="v2-roster-list">
              <button
                v-for="p in allies"
                :key="p.key"
                type="button"
                class="v2-player-row"
                :class="{ 'is-self': p.key === snapshot?.selfKey }"
                @click="emit('inspect-player', p)"
              >
                <LpSplashSlice :champion-id="heroInfo(p, snapshot!).id" variant="row" />
                <div class="v2-row-inner">
                  <div class="v2-row-id">
                    <GameIcon kind="champions" :id="heroInfo(p, snapshot!).id" :size="34" />
                    <div class="v2-row-text">
                      <div class="v2-row-name">
                        <span class="v2-truncate">{{ p.displayName }}</span>
                        <span v-if="heroInfo(p, snapshot!).role" class="v2-role-tag">{{ heroInfo(p, snapshot!).role }}</span>
                      </div>
                      <div class="v2-row-sub">
                        <span :class="{ 'is-warn': heroInfo(p, snapshot!).banned }">{{ heroInfo(p, snapshot!).label }}</span>
                        <template v-if="p.privacyState === 'private'"> · {{ ws.private }}</template>
                      </div>
                    </div>
                  </div>
                  <div class="v2-row-metrics v2-num">
                    <RatingBadge v-if="p.teamRating" :rating="p.teamRating" compact />
                  </div>
                </div>
              </button>
            </div>
          </div>

          <div class="v2-card">
            <div class="v2-card-head">
              <h2 class="v2-card-title">{{ uiText.quick.opponents }}</h2>
              <span class="v2-card-meta">{{ enemies.length }}</span>
            </div>
            <div v-if="enemies.length" class="v2-roster-list">
              <button
                v-for="p in enemies"
                :key="p.key"
                type="button"
                class="v2-player-row"
                @click="emit('inspect-player', p)"
              >
                <LpSplashSlice :champion-id="heroInfo(p, snapshot!).id" variant="row" />
                <div class="v2-row-inner">
                  <div class="v2-row-id">
                    <GameIcon kind="champions" :id="heroInfo(p, snapshot!).id" :size="34" />
                    <div class="v2-row-text">
                      <div class="v2-row-name">
                        <span class="v2-truncate">{{ p.displayName }}</span>
                      </div>
                      <div class="v2-row-sub">{{ heroInfo(p, snapshot!).label }}</div>
                    </div>
                  </div>
                  <div class="v2-row-metrics v2-num">
                    <RatingBadge v-if="p.teamRating" :rating="p.teamRating" compact />
                  </div>
                </div>
              </button>
            </div>
            <div v-else class="v2-muted-note">{{ t.common.pending }}</div>
          </div>
        </div>
      </div>

      <aside class="v2-side-col">
        <div class="v2-card">
          <div class="v2-card-head">
            <h2 class="v2-card-title">{{ t.stage.selfPrepTitle }}</h2>
            <span v-if="activeGuide?.version" class="v2-meta-tag">{{ activeGuide.version }}</span>
          </div>
          <template v-if="selfPrepItems.length">
            <div class="v2-prep-items">
              <GameIcon v-for="itemId in selfPrepItems" :key="itemId" kind="items" :id="itemId" :size="36" />
            </div>
            <div v-if="selfSkills.length" class="v2-prep-line">
              <span v-for="(sk, idx) in selfSkills" :key="idx" class="v2-skill-chip">{{ sk }}</span>
            </div>
            <div v-if="selfRunes.length" class="v2-prep-runes">
              <span v-for="(rn, idx) in selfRunes" :key="idx" class="v2-rune-chip">{{ rn }}</span>
            </div>
          </template>
          <p v-else class="v2-muted-note">{{ t.stage.selfPrepEmpty }}</p>
        </div>
      </aside>
    </div>

    <!-- STAGE 3: LOADING -->
    <div v-else-if="stage === 'loading'" class="v2-stack">
      <div class="v2-notice-bar">
        <AppIcon name="shield" :size="15" />
        <span>{{ t.stage.sleepNotice }}</span>
      </div>
      <div class="v2-teams-grid">
        <div v-for="(group, gIdx) in [allies, enemies]" :key="gIdx" class="v2-card">
          <div class="v2-card-head">
            <h2 class="v2-card-title">{{ gIdx === 0 ? uiText.quick.allies : uiText.quick.opponents }}</h2>
            <span class="v2-card-meta">{{ group.length }}</span>
          </div>
          <div class="v2-roster-list">
            <div v-for="p in group" :key="p.key" class="v2-player-row" :class="{ 'is-self': p.key === snapshot?.selfKey }">
              <LpSplashSlice :champion-id="p.championId ?? 0" variant="row" />
              <div class="v2-row-inner">
                <div class="v2-row-id">
                  <GameIcon kind="champions" :id="p.championId ?? 0" :size="34" />
                  <div class="v2-row-text">
                    <div class="v2-row-name">{{ p.displayName }}</div>
                    <div class="v2-row-sub">
                      <template v-if="p.privacyState === 'private'">{{ ws.private }}</template>
                      <template v-else>{{ p.championId ? championName(p.championId) : ws.waiting }}</template>
                    </div>
                  </div>
                </div>
                <RatingBadge v-if="p.teamRating" :rating="p.teamRating" compact />
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- STAGE 4: LIVE DEEP EVIDENCE -->
    <div v-else-if="stage === 'live'" class="v2-stack">
      <div class="v2-notice-bar">
        <AppIcon name="shield" :size="15" />
        <span>{{ t.stage.sleepNotice }}</span>
      </div>

      <div class="v2-grid-main">
        <div class="v2-card">
          <div class="v2-card-head">
            <h2 class="v2-card-title">{{ t.stage.dimTitle }}</h2>
            <span class="v2-card-meta">{{ analysis.situation.primaryReason }}</span>
          </div>
          <div class="v2-dim-list">
            <div
              v-for="dim in analysis.situation.dimensions"
              :key="dim.key"
              class="v2-dim-card"
              :class="{ 'is-open': expandedDim === dim.key }"
            >
              <button type="button" class="v2-dim-head" @click="toggleDimension(dim.key)">
                <div class="v2-dim-left">
                  <span class="v2-dim-key">{{ dimLabel(dim.key) }}</span>
                  <span class="v2-dim-headline">{{ dim.headline }}</span>
                </div>
                <span class="v2-dim-avail" :data-avail="dim.availability">{{ dim.availability }}</span>
              </button>
              <div v-if="expandedDim === dim.key" class="v2-dim-body">
                <p class="v2-dim-summary">{{ dim.summary }}</p>
                <div v-if="dim.facts.length" class="v2-fact-table">
                  <div v-for="(f, idx) in dim.facts" :key="idx" class="v2-fact-row v2-num">
                    <span class="v2-fact-label">{{ f.label }}</span>
                    <span class="v2-fact-val">{{ f.allyValue }}</span>
                    <span class="v2-fact-muted">{{ f.enemyValue }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <aside class="v2-side-col">
          <div class="v2-card">
            <div class="v2-card-head">
              <h2 class="v2-card-title">{{ t.stage.buildCompareTitle }}</h2>
            </div>
            <template v-if="analysis.build.recommended">
              <div class="v2-build-compare">
                <div class="v2-build-box is-recommended">
                  <span class="v2-card-meta">{{ t.stage.buildCurrent }}</span>
                  <div class="v2-build-item">
                    <GameIcon kind="items" :id="analysis.build.recommended.itemId" :size="36" />
                    <div>
                      <div class="v2-row-name">{{ analysis.build.recommended.itemName }}</div>
                      <div class="v2-row-sub v2-num">{{ analysis.build.recommended.rationale }}</div>
                    </div>
                  </div>
                </div>
                <div v-if="analysis.build.baselineOriginal" class="v2-build-box">
                  <span class="v2-card-meta">{{ t.stage.buildOriginal }}</span>
                  <div class="v2-build-item">
                    <GameIcon kind="items" :id="analysis.build.baselineOriginal.itemId" :size="32" />
                    <div class="v2-row-name">{{ analysis.build.baselineOriginal.itemName }}</div>
                  </div>
                </div>
              </div>
            </template>
            <p v-else class="v2-muted-note">{{ t.stage.buildWaiting }}</p>
          </div>

          <div class="v2-card">
            <div class="v2-card-head">
              <h2 class="v2-card-title">{{ analysis.personal.dutyLabel }}</h2>
            </div>
            <p class="v2-muted-note">{{ analysis.personal.feedbackLine }}</p>
            <p v-if="analysis.personal.nextFocusLine" class="v2-accent-note">{{ analysis.personal.nextFocusLine }}</p>
          </div>
        </aside>
      </div>
    </div>

    <!-- STAGE 5: POST-GAME REVIEW -->
    <div v-else-if="stage === 'review'" class="v2-stack">
      <template v-if="reviewActual">
        <!-- Outcome Summary Strip -->
        <div class="v2-card v2-review-strip">
          <div class="v2-review-left">
            <span class="v2-outcome-pill" :data-outcome="reviewActual.outcome">
              {{ reviewActual.outcome === 'win' ? t.archive.win : reviewActual.outcome === 'loss' ? t.archive.loss : reviewActual.outcome === 'remake' ? t.archive.remake : t.common.pending }}
            </span>
            <GameIcon v-if="reviewActual.selfChampionId" kind="champions" :id="reviewActual.selfChampionId" :size="40" />
            <div class="v2-num">
              <div class="v2-review-kda">{{ reviewActual.selfKda || '—' }}</div>
              <div class="v2-row-sub">
                {{ reviewActual.duration }}
                <template v-if="reviewActual.selfDamagePct != null"> · {{ t.archive.damageLabel }} {{ reviewActual.selfDamagePct }}%</template>
              </div>
            </div>
          </div>
          <div class="v2-review-items">
            <GameIcon v-for="id in reviewActual.selfItems" :key="id" kind="items" :id="id" :size="30" />
          </div>
        </div>

        <!-- Gold Advantage Curve + Personal Highlights -->
        <div class="v2-grid-main">
          <div class="v2-card">
            <div class="v2-card-head">
              <h2 class="v2-card-title">{{ t.archive.tabTimeline }}</h2>
              <button
                v-if="timelineState === 'idle' || timelineState === 'error'"
                type="button"
                class="v2-btn v2-btn-sm"
                @click="loadReviewTimeline"
              >
                {{ t.archive.loadTimeline }}
              </button>
              <span v-else-if="timelineState === 'loading'" class="v2-card-meta">{{ t.common.loading }}</span>
            </div>

            <div v-if="goldSeries && goldSeries.points.length > 1" class="v2-chart-wrap">
              <svg viewBox="0 0 520 120" class="v2-gold-svg" preserveAspectRatio="none">
                <line x1="0" :y1="svgPoints.zeroY" x2="520" :y2="svgPoints.zeroY" class="v2-svg-zero" />
                <polygon :points="svgPoints.area" class="v2-svg-area" />
                <polyline :points="svgPoints.line" class="v2-svg-line" />
              </svg>
              <div class="v2-chart-meta v2-num">
                <span v-if="scrubbedPoint">{{ clock(scrubbedPoint.timeMs) }} · {{ scrubbedPoint.diff > 0 ? '+' : '' }}{{ scrubbedPoint.diff.toLocaleString() }}</span>
                <span v-if="goldSeries.peakLead" class="is-lead">{{ t.analysis.turnPeakLead }} +{{ goldSeries.peakLead.diff.toLocaleString() }}</span>
                <span v-if="goldSeries.peakDeficit" class="is-def">{{ t.analysis.turnPeakDeficit }} {{ goldSeries.peakDeficit.diff.toLocaleString() }}</span>
              </div>
            </div>
            <p v-else class="v2-muted-note">{{ t.archive.selectMatchHint }}</p>
          </div>

          <aside class="v2-side-col">
            <div class="v2-card">
              <div class="v2-card-head">
                <h2 class="v2-card-title">{{ t.stage.reviewHighlights }}</h2>
              </div>
              <ul v-if="analysis.narrative?.personalHighlights.length" class="v2-highlight-list">
                <li v-for="(h, idx) in analysis.narrative.personalHighlights" :key="idx">{{ h }}</li>
              </ul>
              <p v-else class="v2-muted-note">{{ t.common.noData }}</p>
            </div>
          </aside>
        </div>

        <!-- Pre-game Five-Horse vs Post-game Actual Table -->
        <div v-if="reviewParticipants.length" class="v2-card">
          <div class="v2-card-head">
            <h2 class="v2-card-title">{{ t.stage.reviewCompareTitle }}</h2>
            <span class="v2-card-meta">{{ reviewParticipants.length }}</span>
          </div>
          <div class="v2-compare-list">
            <div v-for="p in reviewParticipants" :key="p.key" class="v2-compare-row v2-num">
              <div class="v2-row-id">
                <GameIcon kind="champions" :id="p.championId ?? 0" :size="28" />
                <span class="v2-row-name v2-truncate">{{ p.displayName }}</span>
              </div>
              <div class="v2-compare-right">
                <RatingBadge v-if="p.teamRating" :rating="p.teamRating" compact />
                <span v-else class="v2-card-meta">{{ p.privacyState === 'private' ? ws.private : '—' }}</span>
                <span class="v2-metric-chip">
                  {{ actualRowFor(p) ? formatKda(actualRowFor(p)!.summary.kills, actualRowFor(p)!.summary.deaths, actualRowFor(p)!.summary.assists) : '—' }}
                </span>
              </div>
            </div>
          </div>
        </div>
      </template>
      <div v-else class="v2-empty-panel">
        <p class="v2-empty-sub">{{ t.stage.reviewNoMatch }}</p>
      </div>
    </div>
  </section>
</template>

<style scoped>
.v2-stage {
  display: flex;
  flex-direction: column;
  gap: 16px;
  padding: 16px 20px 28px;
}

.v2-hero {
  position: relative;
  overflow: hidden;
  border-radius: var(--lp-radius-xl);
  background: var(--lp-surface);
  box-shadow: var(--lp-ring-surface);
  min-height: 112px;
}

.v2-hero-inner {
  position: relative;
  z-index: 1;
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px;
  padding: 20px 22px;
  flex-wrap: wrap;
}

.v2-eyebrow-row {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 6px;
}

.v2-stage-pill {
  padding: 2px 9px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 600;
  color: var(--lp-accent-ink);
  background: var(--lp-accent-soft);
  border: 1px solid var(--lp-accent-border);
}

.v2-sub-pill,
.v2-meta-tag {
  font-size: 11px;
  color: var(--lp-ink-2);
  padding: 2px 8px;
  border-radius: 999px;
  background: var(--lp-surface-2);
}

.v2-hero-title {
  margin: 0;
  font-size: 22px;
  font-weight: 650;
  letter-spacing: -0.02em;
  color: var(--lp-ink-1);
}

.v2-hero-sub {
  margin: 4px 0 0;
  font-size: 13px;
  color: var(--lp-ink-2);
}

.v2-hero-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.v2-btn {
  padding: 7px 14px;
  border-radius: var(--lp-radius-md);
  border: 1px solid var(--lp-border-1);
  background: var(--lp-surface-2);
  color: var(--lp-ink-1);
  font-size: 12.5px;
  font-weight: 500;
  cursor: pointer;
  transition: background var(--lp-dur-fast) var(--lp-ease-out), transform var(--lp-dur-fast) var(--lp-ease-out);
}

.v2-btn:hover { background: var(--lp-surface-3); }
.v2-btn:active { transform: scale(0.97); }
.v2-btn-primary {
  background: var(--lp-accent);
  color: var(--lp-on-accent);
  border-color: transparent;
  font-weight: 600;
}
.v2-btn-primary:hover { filter: brightness(1.06); background: var(--lp-accent); }
.v2-btn-sm { padding: 4px 10px; font-size: 12px; }
.v2-btn-full { width: 100%; margin-top: 12px; }

.v2-grid-main {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 296px;
  gap: 16px;
  align-items: start;
}

.v2-draft-col,
.v2-side-col,
.v2-stack {
  display: flex;
  flex-direction: column;
  gap: 14px;
  min-width: 0;
}

.v2-teams-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

.v2-card {
  border-radius: var(--lp-radius-lg);
  background: var(--lp-surface);
  box-shadow: var(--lp-ring-surface);
  padding: 14px 16px;
  min-width: 0;
}

.v2-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 12px;
}

.v2-card-title {
  margin: 0;
  font-size: 13.5px;
  font-weight: 600;
  color: var(--lp-ink-1);
}

.v2-card-meta {
  font-size: 11.5px;
  color: var(--lp-ink-3);
}

.v2-roster-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.v2-player-row {
  position: relative;
  overflow: hidden;
  width: 100%;
  border: 1px solid var(--lp-border-1);
  border-radius: var(--lp-radius-md);
  background: var(--lp-surface-2);
  padding: 10px 12px;
  text-align: left;
  cursor: pointer;
  color: var(--lp-ink-1);
  transition: border-color var(--lp-dur-fast) var(--lp-ease-out), transform var(--lp-dur-fast) var(--lp-ease-out);
}

.v2-player-row:hover { border-color: var(--lp-border-2); }
.v2-player-row:active { transform: scale(0.992); }
.v2-player-row.is-self { border-color: var(--lp-accent-border); }

.v2-row-inner {
  position: relative;
  z-index: 1;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.v2-row-id {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.v2-row-text { min-width: 0; }
.v2-row-name {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  font-weight: 600;
  color: var(--lp-ink-1);
}

.v2-row-sub {
  font-size: 11.5px;
  color: var(--lp-ink-2);
  margin-top: 2px;
}

.v2-row-sub .is-warn { color: var(--lp-danger); }

.v2-lvl,
.v2-role-tag {
  font-size: 10.5px;
  font-weight: 500;
  color: var(--lp-ink-3);
  padding: 1px 6px;
  border-radius: 999px;
  background: var(--lp-surface);
}

.v2-row-metrics {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.v2-metric-chip {
  font-size: 12px;
  font-weight: 600;
  color: var(--lp-accent-ink);
  padding: 2px 7px;
  border-radius: 6px;
  background: var(--lp-accent-soft);
}

.v2-metric-muted { font-size: 11.5px; color: var(--lp-ink-2); }

.v2-pill-accent {
  font-size: 11px;
  font-weight: 600;
  color: var(--lp-accent-ink);
  background: var(--lp-accent-soft);
  padding: 2px 8px;
  border-radius: 999px;
}

.v2-status-rows {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.v2-status-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12.5px;
  color: var(--lp-ink-2);
}

.v2-badge {
  font-size: 11px;
  padding: 2px 8px;
  border-radius: 999px;
  background: var(--lp-surface-2);
  color: var(--lp-ink-3);
}

.v2-badge.is-on {
  background: var(--lp-accent-soft);
  color: var(--lp-accent-ink);
}

.v2-bans-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 14px;
}

.v2-bans-list {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.v2-ban-slot {
  opacity: 0.72;
  filter: grayscale(0.45);
  border-radius: 6px;
  overflow: hidden;
  border: 1px solid var(--lp-danger-soft);
}

.v2-prep-items {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 10px;
}

.v2-prep-line,
.v2-prep-runes {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
  margin-top: 8px;
}

.v2-skill-chip,
.v2-rune-chip {
  font-size: 11.5px;
  padding: 2px 8px;
  border-radius: 6px;
  background: var(--lp-surface-2);
  color: var(--lp-ink-2);
}

.v2-notice-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 14px;
  border-radius: var(--lp-radius-md);
  background: var(--lp-accent-soft);
  border: 1px solid var(--lp-accent-border);
  color: var(--lp-accent-ink);
  font-size: 12.5px;
}

.v2-dim-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.v2-dim-card {
  border-radius: var(--lp-radius-md);
  border: 1px solid var(--lp-border-1);
  background: var(--lp-surface-2);
  overflow: hidden;
}

.v2-dim-head {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 12px;
  border: 0;
  background: transparent;
  color: var(--lp-ink-1);
  cursor: pointer;
  text-align: left;
}

.v2-dim-left { display: flex; align-items: center; gap: 10px; }
.v2-dim-key {
  font-size: 11.5px;
  font-weight: 600;
  padding: 2px 8px;
  border-radius: 6px;
  background: var(--lp-surface);
  color: var(--lp-accent-ink);
}
.v2-dim-headline { font-size: 13px; font-weight: 500; }
.v2-dim-avail { font-size: 11px; color: var(--lp-ink-3); }

.v2-dim-body {
  padding: 0 12px 12px;
  border-top: 1px solid var(--lp-border-1);
}

.v2-dim-summary {
  margin: 8px 0;
  font-size: 12px;
  color: var(--lp-ink-2);
}

.v2-fact-table {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.v2-fact-row {
  display: grid;
  grid-template-columns: 1fr auto auto;
  gap: 12px;
  font-size: 12px;
  padding: 4px 8px;
  border-radius: 6px;
  background: var(--lp-surface);
}

.v2-fact-label { color: var(--lp-ink-2); }
.v2-fact-val { color: var(--lp-accent-ink); font-weight: 600; }
.v2-fact-muted { color: var(--lp-ink-3); }

.v2-build-compare { display: flex; flex-direction: column; gap: 10px; }
.v2-build-box {
  padding: 10px 12px;
  border-radius: var(--lp-radius-md);
  background: var(--lp-surface-2);
  border: 1px solid var(--lp-border-1);
}
.v2-build-box.is-recommended { border-color: var(--lp-accent-border); }
.v2-build-item { display: flex; align-items: center; gap: 10px; margin-top: 6px; }

.v2-review-strip {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.v2-review-left { display: flex; align-items: center; gap: 12px; }
.v2-review-kda { font-size: 18px; font-weight: 700; color: var(--lp-ink-1); }
.v2-review-items { display: flex; gap: 6px; }

.v2-outcome-pill {
  padding: 4px 12px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 700;
  background: var(--lp-surface-2);
  color: var(--lp-ink-2);
}
.v2-outcome-pill[data-outcome='win'] { background: var(--lp-accent-soft); color: var(--lp-accent-ink); }
.v2-outcome-pill[data-outcome='loss'] { background: var(--lp-danger-soft); color: var(--lp-danger); }

.v2-chart-wrap { display: flex; flex-direction: column; gap: 8px; }
.v2-gold-svg {
  width: 100%;
  height: 128px;
  border-radius: var(--lp-radius-md);
  background: var(--lp-surface-2);
}
.v2-svg-zero { stroke: var(--lp-border-2); stroke-dasharray: 4 4; stroke-width: 1; }
.v2-svg-area { fill: var(--lp-accent-soft); }
.v2-svg-line { fill: none; stroke: var(--lp-accent); stroke-width: 2; }

.v2-chart-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  font-size: 11.5px;
  color: var(--lp-ink-2);
  flex-wrap: wrap;
}
.v2-chart-meta .is-lead { color: var(--lp-accent-ink); }
.v2-chart-meta .is-def { color: var(--lp-danger); }

.v2-highlight-list {
  margin: 0;
  padding-left: 16px;
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 12.5px;
  color: var(--lp-ink-2);
}

.v2-compare-list { display: flex; flex-direction: column; gap: 6px; }
.v2-compare-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 7px 10px;
  border-radius: var(--lp-radius-sm);
  background: var(--lp-surface-2);
}
.v2-compare-right { display: flex; align-items: center; gap: 10px; }

.v2-empty-panel {
  border-radius: var(--lp-radius-xl);
  background: var(--lp-surface);
  box-shadow: var(--lp-ring-surface);
  padding: 40px 24px;
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  gap: 10px;
}

.v2-empty-icon {
  width: 48px;
  height: 48px;
  border-radius: 14px;
  display: grid;
  place-items: center;
  background: var(--lp-accent-soft);
  color: var(--lp-accent-ink);
}

.v2-empty-title { font-size: 16px; font-weight: 600; color: var(--lp-ink-1); }
.v2-empty-sub { margin: 0; max-width: 440px; font-size: 13px; color: var(--lp-ink-2); }
.v2-empty-actions { margin-top: 6px; }

.v2-muted-note { margin: 0; font-size: 12.5px; color: var(--lp-ink-3); }
.v2-accent-note { margin: 8px 0 0; font-size: 12.5px; color: var(--lp-accent-ink); }

@media (max-width: 980px) {
  .v2-grid-main,
  .v2-teams-grid {
    grid-template-columns: 1fr;
  }
}
</style>
