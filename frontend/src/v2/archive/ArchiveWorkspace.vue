<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import type { Match, Participant, Rank } from '../../../bindings/leaguepingo/internal/core/models';
import { formatKda } from '../../design/workspace';
import { championName } from '../../gameAssets';
import { uiText } from '../../uiText';
import GameIcon from '../../components/GameIcon.vue';
import LpSplashSlice from '../primitives/LpSplashSlice.vue';
import MatchAnatomyPane from './MatchAnatomyPane.vue';

const props = defineProps<{
  player: Participant | null;
  isLookup: boolean;
  isPinned: boolean;
  loading: boolean;
  error: string;
  activeStageBanner: string | null;
}>();

const emit = defineEmits<{
  (e: 'refresh'): void;
  (e: 'toggle-pin'): void;
  (e: 'back-to-stage'): void;
}>();

const t = uiText.v2;
type ModeFilter = 'all' | '420' | '440' | '450' | 'mayhem';
const modeFilter = ref<ModeFilter>('all');
const selectedGameId = ref<number | null>(null);

const allMatches = computed(() => props.player?.history ?? []);

const filteredMatches = computed(() => {
  const list = allMatches.value;
  if (modeFilter.value === 'all') return list;
  if (modeFilter.value === 'mayhem') return list.filter(m => m.queueId === 2400 || m.queueId === 1700);
  const qid = Number(modeFilter.value);
  return list.filter(m => m.queueId === qid);
});

const selectedMatch = computed<Match | null>(() => {
  const list = filteredMatches.value;
  if (!list.length) return null;
  return list.find(m => m.gameId === selectedGameId.value) ?? list[0] ?? null;
});

watch(
  () => props.player?.key,
  () => {
    modeFilter.value = 'all';
    selectedGameId.value = null;
  },
);

const sampleMetrics = computed(() => {
  const list = filteredMatches.value.slice(0, 20);
  if (!list.length) return { count: 0, winRate: '—', avgKda: '—' };
  const decided = list.filter(m => !m.earlyEnd && m.win != null);
  const wins = decided.filter(m => m.win === true).length;
  const winRate = decided.length ? `${Math.round((wins / decided.length) * 100)}%` : '—';
  let k = 0; let d = 0; let a = 0;
  for (const m of list) {
    k += m.kills ?? 0;
    d += m.deaths ?? 0;
    a += m.assists ?? 0;
  }
  const avgKda = ((k + a) / Math.max(1, d)).toFixed(2);
  return { count: list.length, winRate, avgKda };
});

const heroSplashId = computed(() =>
  selectedMatch.value?.championId
  ?? props.player?.profile?.masteries?.[0]?.championId
  ?? props.player?.championId
  ?? 0,
);

function rankText(ranks: Rank[] | null | undefined, queue: string): string {
  const r = (ranks ?? []).find(item => item.queue === queue);
  if (!r || !r.tier) return t.common.pending;
  const tierName = (t.tiers as Record<string, string>)[r.tier.toUpperCase()] ?? r.tier;
  const div = r.division ? ` ${r.division}` : '';
  const lp = r.lp != null ? ` · ${r.lp} LP` : '';
  return `${tierName}${div}${lp}`;
}

function durationText(sec: number | null | undefined): string {
  if (!sec || sec <= 0) return '—';
  return `${Math.floor(sec / 60)}:${String(sec % 60).padStart(2, '0')}`;
}
</script>

<template>
  <section class="v2-archive">
    <!-- Non-intrusive stage-aware return banner -->
    <div v-if="activeStageBanner" class="v2-stage-banner">
      <span>{{ t.archive.backToStage(activeStageBanner) }}</span>
      <button type="button" class="v2-banner-btn" @click="emit('back-to-stage')">
        {{ t.nav.stage }}
      </button>
    </div>

    <div class="v2-archive-split">
      <!-- LEFT MASTER COLUMN (320px) -->
      <aside class="v2-master">
        <header class="v2-id-card">
          <LpSplashSlice :champion-id="heroSplashId" variant="row" />
          <div class="v2-id-inner">
            <div class="v2-id-top">
              <GameIcon kind="champions" :id="heroSplashId" :size="44" />
              <div class="v2-id-meta">
                <div class="v2-id-name v2-truncate">{{ player?.displayName || t.archive.myProfile }}</div>
                <div class="v2-id-sub">
                  <template v-if="player?.profile?.level">{{ t.stage.levelLabel(player.profile.level) }}</template>
                  <template v-else>{{ isLookup ? t.archive.lookupProfile : t.archive.myProfile }}</template>
                </div>
              </div>
              <div class="v2-id-actions">
                <button v-if="isLookup && player" type="button" class="v2-chip-btn" @click="emit('toggle-pin')">
                  {{ isPinned ? t.nav.unpinTab : t.nav.pinTab }}
                </button>
                <button type="button" class="v2-chip-btn" :disabled="loading" @click="emit('refresh')">
                  {{ loading ? t.common.loading : t.common.refresh }}
                </button>
              </div>
            </div>

            <div class="v2-rank-grid">
              <div class="v2-rank-box">
                <span class="v2-rank-label">{{ t.stage.rankedSolo }}</span>
                <span class="v2-rank-val">{{ rankText(player?.profile?.ranks, 'RANKED_SOLO_5x5') }}</span>
              </div>
              <div class="v2-rank-box">
                <span class="v2-rank-label">{{ t.stage.rankedFlex }}</span>
                <span class="v2-rank-val">{{ rankText(player?.profile?.ranks, 'RANKED_FLEX_SR') }}</span>
              </div>
            </div>

            <div class="v2-sample-row v2-num">
              <span>{{ t.archive.recent20(sampleMetrics.count) }}</span>
              <span>{{ t.archive.winRateLabel }} <strong>{{ sampleMetrics.winRate }}</strong></span>
              <span>{{ t.archive.avgKdaLabel }} <strong>{{ sampleMetrics.avgKda }}</strong></span>
            </div>
          </div>
        </header>

        <!-- Mode filter chips -->
        <div class="v2-filter-row">
          <button
            v-for="item in ([
              ['all', t.archive.modeAll],
              ['420', t.archive.modeSolo],
              ['440', t.archive.modeFlex],
              ['450', t.archive.modeAram],
              ['mayhem', t.archive.modeMayhem],
            ] as const)"
            :key="item[0]"
            type="button"
            class="v2-filter-chip"
            :class="{ 'is-active': modeFilter === item[0] }"
            @click="modeFilter = item[0]"
          >
            {{ item[1] }}
          </button>
        </div>

        <p v-if="error" class="v2-error-note">{{ error }}</p>

        <!-- Dense Match Stream -->
        <div class="v2-match-list">
          <button
            v-for="m in filteredMatches"
            :key="m.gameId"
            type="button"
            class="v2-match-item v2-num"
            :class="{
              'is-selected': selectedMatch?.gameId === m.gameId,
              'is-win': !m.earlyEnd && m.win === true,
              'is-loss': !m.earlyEnd && m.win === false,
            }"
            @click="selectedGameId = m.gameId"
          >
            <GameIcon kind="champions" :id="m.championId" :size="34" />
            <div class="v2-match-mid">
              <div class="v2-match-top">
                <span class="v2-match-hero v2-truncate">{{ championName(m.championId) }}</span>
                <span class="v2-match-dur">{{ durationText(m.duration) }}</span>
              </div>
              <div class="v2-match-kda">{{ formatKda(m.kills, m.deaths, m.assists) }}</div>
            </div>
          </button>
          <div v-if="!filteredMatches.length" class="v2-empty-list">
            {{ loading ? t.common.loading : t.common.noData }}
          </div>
        </div>
      </aside>

      <!-- RIGHT IN-PLACE ANATOMY PANE -->
      <div class="v2-detail-col">
        <MatchAnatomyPane
          :match="selectedMatch"
          :connection-id="player?.connectionId ?? 0"
          :player-key="player?.key ?? ''"
        />
      </div>
    </div>
  </section>
</template>

<style scoped>
.v2-archive {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 14px 18px 20px;
  height: 100%;
  min-height: 0;
}

.v2-stage-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 8px 14px;
  border-radius: var(--lp-radius-md);
  background: var(--lp-accent-soft);
  border: 1px solid var(--lp-accent-border);
  color: var(--lp-accent-ink);
  font-size: 12.5px;
  flex-shrink: 0;
}

.v2-banner-btn {
  padding: 4px 10px;
  border-radius: var(--lp-radius-sm);
  border: 0;
  background: var(--lp-accent);
  color: var(--lp-on-accent);
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
}

.v2-archive-split {
  flex: 1 1 auto;
  min-height: 0;
  display: grid;
  grid-template-columns: 320px minmax(0, 1fr);
  gap: 14px;
}

.v2-master {
  display: flex;
  flex-direction: column;
  gap: 10px;
  min-height: 0;
}

.v2-id-card {
  position: relative;
  overflow: hidden;
  border-radius: var(--lp-radius-lg);
  background: var(--lp-surface);
  box-shadow: var(--lp-ring-surface);
  padding: 12px 14px;
  flex-shrink: 0;
}

.v2-id-inner { position: relative; z-index: 1; display: flex; flex-direction: column; gap: 10px; }
.v2-id-top { display: flex; align-items: center; gap: 10px; }
.v2-id-meta { flex: 1 1 auto; min-width: 0; }
.v2-id-name { font-size: 14.5px; font-weight: 650; color: var(--lp-ink-1); }
.v2-id-sub { font-size: 11.5px; color: var(--lp-ink-2); }
.v2-id-actions { display: flex; gap: 4px; flex-shrink: 0; }

.v2-chip-btn {
  padding: 4px 8px;
  border-radius: 6px;
  border: 1px solid var(--lp-border-1);
  background: var(--lp-surface-2);
  color: var(--lp-ink-2);
  font-size: 11px;
  cursor: pointer;
}
.v2-chip-btn:hover { color: var(--lp-ink-1); }

.v2-rank-grid { display: grid; grid-template-columns: repeat(2, 1fr); gap: 8px; }
.v2-rank-box {
  padding: 6px 8px;
  border-radius: var(--lp-radius-sm);
  background: var(--lp-surface-2);
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.v2-rank-label { font-size: 10.5px; color: var(--lp-ink-3); }
.v2-rank-val { font-size: 12px; font-weight: 600; color: var(--lp-ink-1); }

.v2-sample-row {
  display: flex;
  justify-content: space-between;
  font-size: 11.5px;
  color: var(--lp-ink-2);
}
.v2-sample-row strong { color: var(--lp-accent-ink); }

.v2-filter-row { display: flex; gap: 4px; flex-wrap: wrap; flex-shrink: 0; }
.v2-filter-chip {
  padding: 4px 9px;
  border-radius: 999px;
  border: 1px solid var(--lp-border-1);
  background: var(--lp-surface);
  color: var(--lp-ink-2);
  font-size: 11.5px;
  cursor: pointer;
}
.v2-filter-chip.is-active {
  background: var(--lp-accent-soft);
  border-color: var(--lp-accent-border);
  color: var(--lp-accent-ink);
  font-weight: 600;
}

.v2-match-list {
  flex: 1 1 auto;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding-right: 2px;
}

.v2-match-item {
  width: 100%;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 10px;
  border-radius: var(--lp-radius-md);
  border: 1px solid var(--lp-border-1);
  border-left: 3px solid var(--lp-border-2);
  background: var(--lp-surface);
  color: var(--lp-ink-1);
  text-align: left;
  cursor: pointer;
  transition: background var(--lp-dur-fast) var(--lp-ease-out);
}
.v2-match-item.is-win { border-left-color: var(--lp-accent); }
.v2-match-item.is-loss { border-left-color: var(--lp-danger); }
.v2-match-item.is-selected { background: var(--lp-surface-2); border-color: var(--lp-accent-border); }
.v2-match-mid { flex: 1 1 auto; min-width: 0; }
.v2-match-top { display: flex; justify-content: space-between; gap: 8px; font-size: 12.5px; font-weight: 600; }
.v2-match-dur { font-size: 11px; color: var(--lp-ink-3); font-weight: 400; }
.v2-match-kda { font-size: 12px; color: var(--lp-ink-2); margin-top: 2px; }

.v2-detail-col { min-width: 0; min-height: 0; }
.v2-empty-list { padding: 24px 12px; text-align: center; font-size: 12.5px; color: var(--lp-ink-3); }
.v2-error-note { margin: 0; font-size: 12px; color: var(--lp-danger); }

@media (max-width: 900px) {
  .v2-archive-split { grid-template-columns: 1fr; }
}
</style>
