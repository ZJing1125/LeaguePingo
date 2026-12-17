<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import type { Match, MatchDetail, MatchPlayer, MatchTimeline } from '../../../bindings/leaguepingo/internal/core/models';
import * as Service from '../../apiClient';
import { acquireTimeline, analysisCache } from '../../analysisCache';
import { clock } from '../../analysisData';
import { formatKda, goldDiffSeries } from '../../design/workspace';
import { championName } from '../../gameAssets';
import { uiText } from '../../uiText';
import GameIcon from '../../components/GameIcon.vue';

const props = defineProps<{
  match: Match | null;
  connectionId: number;
  playerKey: string;
}>();

const t = uiText.v2;
type TabKey = 'scoreboard' | 'team' | 'timeline' | 'build';
const activeTab = ref<TabKey>('scoreboard');

const detail = ref<MatchDetail | null>(null);
const detailState = ref<'idle' | 'loading' | 'ready' | 'error'>('idle');
const timeline = ref<MatchTimeline | null>(null);
const timelineState = ref<'idle' | 'loading' | 'ready' | 'error'>('idle');

watch(
  () => [props.match?.gameId, props.connectionId] as const,
  ([gameId, connId]) => {
    activeTab.value = 'scoreboard';
    if (!gameId || !connId) {
      detail.value = null;
      detailState.value = 'idle';
      timeline.value = null;
      timelineState.value = 'idle';
      return;
    }
    const key = `${connId}:${gameId}`;
    const cachedDetail = analysisCache.detail(key);
    detail.value = cachedDetail ?? null;
    detailState.value = cachedDetail ? 'ready' : 'idle';
    const cachedTl = analysisCache.timeline(key);
    timeline.value = cachedTl ?? null;
    timelineState.value = cachedTl ? 'ready' : 'idle';
  },
  { immediate: true },
);

async function loadDetail() {
  if (!props.match?.gameId || !props.connectionId || detailState.value === 'loading') return;
  detailState.value = 'loading';
  const key = `${props.connectionId}:${props.match.gameId}`;
  try {
    const res = await analysisCache.fetchDetail(key, () => Service.MatchDetail(props.playerKey, props.connectionId, props.match!.gameId));
    detail.value = res;
    detailState.value = res ? 'ready' : 'error';
  } catch {
    detailState.value = 'error';
  }
}

async function loadTimeline() {
  if (!props.match?.gameId || !props.connectionId || timelineState.value === 'loading') return;
  timelineState.value = 'loading';
  const key = `${props.connectionId}:${props.match.gameId}`;
  const task = acquireTimeline(key, () => Service.MatchTimeline(props.playerKey, props.connectionId, props.match!.gameId));
  try {
    const res = await task.promise;
    if (res) analysisCache.setTimeline(key, res);
    timeline.value = res;
    timelineState.value = res ? 'ready' : 'error';
  } catch {
    timelineState.value = 'error';
  } finally {
    task.release();
  }
}

const allyTeamId = computed(() => {
  const players = detail.value?.players ?? [];
  const target = players.find(p => p.target);
  return target?.teamId ?? 100;
});

const teams = computed(() => {
  const players = detail.value?.players ?? [];
  const allyId = allyTeamId.value;
  return {
    ally: players.filter(p => p.teamId === allyId),
    enemy: players.filter(p => p.teamId !== allyId),
  };
});

const maxDamage = computed(() => {
  const players = detail.value?.players ?? [];
  return Math.max(1, ...players.map(p => p.summary.damage ?? 0));
});

const teamBars = computed(() => {
  const sum = (list: MatchPlayer[], pick: (m: Match) => number) =>
    list.reduce((acc, p) => acc + pick(p.summary), 0);
  const a = teams.value.ally;
  const e = teams.value.enemy;
  if (!a.length && !e.length) return [];
  const rows = [
    { label: t.archive.damageLabel, ally: sum(a, m => m.damage ?? 0), enemy: sum(e, m => m.damage ?? 0) },
    { label: t.archive.goldLabel, ally: sum(a, m => m.gold ?? 0), enemy: sum(e, m => m.gold ?? 0) },
    { label: t.archive.csLabel, ally: sum(a, m => m.cs ?? 0), enemy: sum(e, m => m.cs ?? 0) },
  ];
  return rows.map(r => {
    const total = Math.max(1, r.ally + r.enemy);
    return { ...r, allyPct: Math.round((r.ally / total) * 100) };
  });
});

const goldSeries = computed(() => {
  if (!timeline.value) return null;
  const det = detail.value ?? timeline.value.detail ?? null;
  if (!det) return null;
  return goldDiffSeries(timeline.value, det, allyTeamId.value);
});

const svgPoints = computed(() => {
  const s = goldSeries.value;
  if (!s || s.points.length < 2) return { line: '', area: '', zeroY: 64 };
  const w = 520;
  const h = 128;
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

const finalItems = computed(() =>
  (props.match?.items ?? []).filter((id): id is number => typeof id === 'number' && id > 0),
);

function durationText(sec: number | null | undefined): string {
  if (!sec || sec <= 0) return '—';
  return `${Math.floor(sec / 60)}:${String(sec % 60).padStart(2, '0')}`;
}
</script>

<template>
  <section class="v2-anatomy">
    <template v-if="match">
      <!-- Match Header -->
      <header class="v2-anatomy-head">
        <div class="v2-head-left">
          <GameIcon kind="champions" :id="match.championId" :size="44" />
          <div>
            <div class="v2-head-title">
              <span>{{ championName(match.championId) }}</span>
              <span class="v2-outcome" :data-outcome="match.earlyEnd ? 'remake' : match.win ? 'win' : 'loss'">
                {{ match.earlyEnd ? t.archive.remake : match.win ? t.archive.win : t.archive.loss }}
              </span>
            </div>
            <div class="v2-head-sub v2-num">
              {{ formatKda(match.kills, match.deaths, match.assists) }}
              · {{ t.archive.csLabel }} {{ match.cs ?? 0 }}
              · {{ durationText(match.duration) }}
            </div>
          </div>
        </div>
        <div class="v2-tabs" role="tablist">
          <button
            v-for="tab in ([
              ['scoreboard', t.archive.tabScoreboard],
              ['team', t.archive.tabTeam],
              ['timeline', t.archive.tabTimeline],
              ['build', t.archive.tabBuild],
            ] as const)"
            :key="tab[0]"
            type="button"
            role="tab"
            class="v2-tab"
            :class="{ 'is-active': activeTab === tab[0] }"
            :aria-selected="activeTab === tab[0]"
            @click="activeTab = tab[0]"
          >
            {{ tab[1] }}
          </button>
        </div>
      </header>

      <!-- TAB 1: SCOREBOARD -->
      <div v-if="activeTab === 'scoreboard'" class="v2-pane-body">
        <div v-if="detail && (teams.ally.length || teams.enemy.length)" class="v2-sb-groups">
          <div v-for="(group, gIdx) in [teams.ally, teams.enemy]" :key="gIdx" class="v2-sb-team">
            <div class="v2-sb-team-title">{{ gIdx === 0 ? uiText.quick.allies : uiText.quick.opponents }}</div>
            <div v-for="p in group" :key="p.participantId" class="v2-sb-row v2-num" :class="{ 'is-target': p.target }">
              <div class="v2-sb-id">
                <GameIcon kind="champions" :id="p.summary.championId" :size="26" />
                <span class="v2-truncate">{{ p.displayName }}</span>
              </div>
              <span class="v2-sb-kda">{{ formatKda(p.summary.kills, p.summary.deaths, p.summary.assists) }}</span>
              <div class="v2-dmg-cell">
                <span>{{ (p.summary.damage ?? 0).toLocaleString() }}</span>
                <div class="v2-dmg-track">
                  <div class="v2-dmg-fill" :style="{ width: `${Math.round(((p.summary.damage ?? 0) / maxDamage) * 100)}%` }" />
                </div>
              </div>
              <div class="v2-sb-items">
                <GameIcon
                  v-for="(id, iIdx) in (p.summary.items ?? []).filter((x): x is number => typeof x === 'number' && x > 0).slice(0, 6)"
                  :key="`${p.participantId}-${iIdx}-${id}`"
                  kind="items"
                  :id="id"
                  :size="20"
                />
              </div>
            </div>
          </div>
        </div>
        <div v-else class="v2-pane-empty">
          <button
            type="button"
            class="v2-btn v2-btn-primary"
            :disabled="detailState === 'loading'"
            @click="loadDetail"
          >
            {{ detailState === 'loading' ? t.archive.loadingDetail : t.archive.loadDetail }}
          </button>
        </div>
      </div>

      <!-- TAB 2: TEAM COMPARISON -->
      <div v-else-if="activeTab === 'team'" class="v2-pane-body">
        <div v-if="teamBars.length" class="v2-bars">
          <div v-for="bar in teamBars" :key="bar.label" class="v2-bar-row v2-num">
            <div class="v2-bar-labels">
              <span class="is-ally">{{ bar.ally.toLocaleString() }}</span>
              <span class="v2-bar-name">{{ bar.label }}</span>
              <span class="is-enemy">{{ bar.enemy.toLocaleString() }}</span>
            </div>
            <div class="v2-bar-track">
              <div class="v2-bar-ally" :style="{ width: `${bar.allyPct}%` }" />
            </div>
          </div>
        </div>
        <div v-else class="v2-pane-empty">
          <button type="button" class="v2-btn v2-btn-primary" :disabled="detailState === 'loading'" @click="loadDetail">
            {{ detailState === 'loading' ? t.archive.loadingDetail : t.archive.loadDetail }}
          </button>
        </div>
      </div>

      <!-- TAB 3: TIMELINE -->
      <div v-else-if="activeTab === 'timeline'" class="v2-pane-body">
        <div v-if="goldSeries && goldSeries.points.length > 1" class="v2-tl-wrap">
          <svg viewBox="0 0 520 128" class="v2-gold-svg" preserveAspectRatio="none">
            <line x1="0" :y1="svgPoints.zeroY" x2="520" :y2="svgPoints.zeroY" class="v2-svg-zero" />
            <polygon :points="svgPoints.area" class="v2-svg-area" />
            <polyline :points="svgPoints.line" class="v2-svg-line" />
          </svg>
          <div class="v2-tl-meta v2-num">
            <span v-if="goldSeries.peakLead" class="is-ally">
              {{ t.analysis.turnPeakLead }} +{{ goldSeries.peakLead.diff.toLocaleString() }} ({{ clock(goldSeries.peakLead.timeMs) }})
            </span>
            <span v-if="goldSeries.peakDeficit" class="is-enemy">
              {{ t.analysis.turnPeakDeficit }} {{ goldSeries.peakDeficit.diff.toLocaleString() }} ({{ clock(goldSeries.peakDeficit.timeMs) }})
            </span>
          </div>
        </div>
        <div v-else class="v2-pane-empty">
          <button type="button" class="v2-btn v2-btn-primary" :disabled="timelineState === 'loading'" @click="loadTimeline">
            {{ timelineState === 'loading' ? t.common.loading : t.archive.loadTimeline }}
          </button>
        </div>
      </div>

      <!-- TAB 4: BUILD & RUNES -->
      <div v-else class="v2-pane-body">
        <div class="v2-build-section">
          <div class="v2-sb-team-title">{{ t.archive.tabBuild }}</div>
          <div class="v2-items-row">
            <GameIcon v-for="(id, idx) in finalItems" :key="`${idx}-${id}`" kind="items" :id="id" :size="36" />
          </div>
          <div class="v2-stat-pills v2-num">
            <span>{{ t.archive.damageLabel }} {{ (match.damage ?? 0).toLocaleString() }}</span>
            <span>{{ t.archive.goldLabel }} {{ (match.gold ?? 0).toLocaleString() }}</span>
            <span>{{ t.archive.csLabel }} {{ match.cs ?? 0 }}</span>
          </div>
        </div>
      </div>
    </template>

    <div v-else class="v2-pane-empty">
      <p class="v2-empty-hint">{{ t.archive.selectMatchHint }}</p>
    </div>
  </section>
</template>

<style scoped>
.v2-anatomy {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
  border-radius: var(--lp-radius-lg);
  background: var(--lp-surface);
  box-shadow: var(--lp-ring-surface);
  overflow: hidden;
}

.v2-anatomy-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 14px 16px;
  border-bottom: 1px solid var(--lp-border-1);
  flex-wrap: wrap;
}

.v2-head-left { display: flex; align-items: center; gap: 12px; }
.v2-head-title { display: flex; align-items: center; gap: 8px; font-size: 15px; font-weight: 600; color: var(--lp-ink-1); }
.v2-head-sub { font-size: 12px; color: var(--lp-ink-2); margin-top: 2px; }

.v2-outcome {
  font-size: 11px;
  font-weight: 600;
  padding: 2px 8px;
  border-radius: 999px;
  background: var(--lp-surface-2);
  color: var(--lp-ink-2);
}
.v2-outcome[data-outcome='win'] { background: var(--lp-accent-soft); color: var(--lp-accent-ink); }
.v2-outcome[data-outcome='loss'] { background: var(--lp-danger-soft); color: var(--lp-danger); }

.v2-tabs { display: flex; gap: 4px; background: var(--lp-surface-2); padding: 3px; border-radius: var(--lp-radius-md); }
.v2-tab {
  padding: 5px 10px;
  border: 0;
  border-radius: var(--lp-radius-sm);
  background: transparent;
  color: var(--lp-ink-2);
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
}
.v2-tab.is-active { background: var(--lp-surface); color: var(--lp-ink-1); box-shadow: var(--lp-ring-surface); }

.v2-pane-body {
  flex: 1 1 auto;
  overflow-y: auto;
  padding: 14px 16px;
}

.v2-sb-groups { display: flex; flex-direction: column; gap: 14px; }
.v2-sb-team { display: flex; flex-direction: column; gap: 6px; }
.v2-sb-team-title { font-size: 11.5px; font-weight: 600; color: var(--lp-ink-3); text-transform: uppercase; letter-spacing: 0.04em; }

.v2-sb-row {
  display: grid;
  grid-template-columns: minmax(110px, 1.4fr) 74px 100px auto;
  align-items: center;
  gap: 10px;
  padding: 6px 8px;
  border-radius: var(--lp-radius-sm);
  background: var(--lp-surface-2);
  font-size: 12px;
}
.v2-sb-row.is-target { border: 1px solid var(--lp-accent-border); }
.v2-sb-id { display: flex; align-items: center; gap: 8px; min-width: 0; color: var(--lp-ink-1); }
.v2-sb-kda { color: var(--lp-ink-1); font-weight: 600; }
.v2-dmg-cell { display: flex; flex-direction: column; gap: 3px; font-size: 11px; color: var(--lp-ink-2); }
.v2-dmg-track { height: 4px; border-radius: 99px; background: var(--lp-surface); overflow: hidden; }
.v2-dmg-fill { height: 100%; background: var(--lp-accent); border-radius: 99px; }
.v2-sb-items { display: flex; gap: 3px; }

.v2-bars { display: flex; flex-direction: column; gap: 14px; }
.v2-bar-row { display: flex; flex-direction: column; gap: 6px; }
.v2-bar-labels { display: flex; justify-content: space-between; font-size: 12.5px; }
.v2-bar-name { color: var(--lp-ink-2); }
.is-ally { color: var(--lp-accent-ink); font-weight: 600; }
.is-enemy { color: var(--lp-danger); font-weight: 600; }
.v2-bar-track { height: 8px; border-radius: 99px; background: var(--lp-danger-soft); overflow: hidden; }
.v2-bar-ally { height: 100%; background: var(--lp-accent); border-radius: 99px; }

.v2-tl-wrap { display: flex; flex-direction: column; gap: 10px; }
.v2-gold-svg { width: 100%; height: 136px; border-radius: var(--lp-radius-md); background: var(--lp-surface-2); }
.v2-svg-zero { stroke: var(--lp-border-2); stroke-dasharray: 4 4; }
.v2-svg-area { fill: var(--lp-accent-soft); }
.v2-svg-line { fill: none; stroke: var(--lp-accent); stroke-width: 2; }
.v2-tl-meta { display: flex; justify-content: space-between; gap: 12px; font-size: 12px; flex-wrap: wrap; }

.v2-build-section { display: flex; flex-direction: column; gap: 12px; }
.v2-items-row { display: flex; gap: 8px; flex-wrap: wrap; }
.v2-stat-pills { display: flex; gap: 12px; font-size: 12.5px; color: var(--lp-ink-2); }

.v2-pane-empty {
  height: 100%;
  min-height: 200px;
  display: grid;
  place-items: center;
  padding: 24px;
  text-align: center;
}
.v2-empty-hint { margin: 0; max-width: 340px; font-size: 13px; color: var(--lp-ink-3); }

.v2-btn {
  padding: 8px 16px;
  border-radius: var(--lp-radius-md);
  border: 1px solid var(--lp-border-1);
  background: var(--lp-surface-2);
  color: var(--lp-ink-1);
  font-size: 12.5px;
  font-weight: 600;
  cursor: pointer;
}
.v2-btn-primary { background: var(--lp-accent); color: var(--lp-on-accent); border-color: transparent; }
.v2-btn:disabled { opacity: 0.6; cursor: default; }
</style>
