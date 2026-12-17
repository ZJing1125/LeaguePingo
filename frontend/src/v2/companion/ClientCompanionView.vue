<script setup lang="ts">
import { computed } from 'vue';
import type { Participant, Rank, Snapshot } from '../../../bindings/leaguepingo/internal/core/models';
import type { State as GuideState } from '../../../bindings/leaguepingo/internal/guides/models';
import type { OverlayState } from '../../../bindings/leaguepingo/models';
import { allyRows, draftPhase, heroInfo, prepItems } from '../../design/workspace';
import { championName } from '../../gameAssets';
import { uiText } from '../../uiText';
import AppIcon from '../../components/AppIcon.vue';
import GameIcon from '../../components/GameIcon.vue';
import RatingBadge from '../../components/RatingBadge.vue';
import LpSplashSlice from '../primitives/LpSplashSlice.vue';

const props = defineProps<{
  snapshot: Snapshot | null;
  state: OverlayState | null;
  guide: GuideState | null;
  error?: string;
}>();

const emit = defineEmits<{
  (e: 'collapse', collapsed: boolean): void;
}>();

const t = uiText.v2;
const ws = uiText.workspace;

const isRail = computed(() => props.state?.mode === 'rail');
const isDraft = computed(() => props.snapshot?.phase === 'ChampSelect');
const subPhase = computed(() => (props.snapshot ? draftPhase(props.snapshot) : 'unknown'));
const isLast10 = computed(() => isDraft.value && subPhase.value === 'last10');

const allies = computed(() => (props.snapshot ? allyRows(props.snapshot).slice(0, 5) : []));
const paddedAllies = computed<(Participant | null)[]>(() => {
  const list: (Participant | null)[] = [...allies.value];
  while (list.length < 5) list.push(null);
  return list;
});

const bans = computed(() => (props.snapshot?.draftBans ?? []).filter(id => id > 0).slice(0, 10));
const prep = computed(() => prepItems(props.snapshot, props.guide));
const activeGuide = computed(() => props.guide?.matchup ?? props.guide?.base ?? null);
const skills = computed(() => (activeGuide.value?.skills ?? []).slice(0, 3).join(' > '));

function formatRank(ranks: Rank[] | null | undefined): string {
  const solo = (ranks ?? []).find(r => r.queue === 'RANKED_SOLO_5x5') ?? ranks?.[0];
  if (!solo || !solo.tier) return t.common.pending;
  const tierName = (t.tiers as Record<string, string>)[solo.tier.toUpperCase()] ?? solo.tier;
  const div = solo.division ? ` ${solo.division}` : '';
  const lp = solo.lp != null ? ` · ${solo.lp}LP` : '';
  return `${tierName}${div}${lp}`;
}

function rowHeroId(p: Participant | null): number {
  if (!p || !props.snapshot) return 0;
  if (isDraft.value) return heroInfo(p, props.snapshot).id;
  return p.profile?.masteries?.[0]?.championId ?? p.championId ?? 0;
}

function rowSubtitle(p: Participant): string {
  if (p.privacyState === 'private') return ws.private;
  if (isDraft.value && props.snapshot) {
    const info = heroInfo(p, props.snapshot);
    const label = info.label ?? ws.waiting;
    return info.role ? `${info.role} · ${label}` : label;
  }
  return formatRank(p.profile?.ranks);
}
</script>

<template>
  <!-- 44 DIP COLLAPSED RAIL -->
  <aside v-if="isRail" class="v2-rail-dock">
    <button
      type="button"
      class="v2-rail-expand"
      :title="t.companion.expand"
      @click="emit('collapse', false)"
    >
      <span class="v2-rail-mark">LP</span>
      <AppIcon name="chevron" :size="14" />
    </button>
  </aside>

  <!-- 324 DIP UNIFIED COMPANION (Lobby + 5 Draft Sub-phases, 0px outer height shift) -->
  <aside v-else class="v2-companion" :data-last10="isLast10 ? 'true' : 'false'">
    <!-- Row 1: Header (40px fixed) -->
    <header class="v2-comp-head">
      <div class="v2-comp-brand">
        <span class="v2-comp-dot" />
        <span class="v2-comp-title">{{ isDraft ? (ws.phases[subPhase] || t.companion.title) : t.companion.lobbyMode }}</span>
      </div>
      <button type="button" class="v2-comp-btn" @click="emit('collapse', true)">
        {{ t.companion.collapse }}
      </button>
    </header>

    <!-- Row 2: Bans or Mode Strip (44px fixed) -->
    <div class="v2-comp-strip">
      <template v-if="isDraft && bans.length">
        <div class="v2-bans-strip">
          <div v-for="banId in bans" :key="banId" class="v2-ban-mini" :title="championName(banId)">
            <GameIcon kind="champions" :id="banId" :size="22" />
          </div>
        </div>
      </template>
      <template v-else-if="isLast10">
        <div class="v2-last10-strip">{{ t.companion.last10Banner }}</div>
      </template>
      <template v-else>
        <div class="v2-strip-meta">
          <span>{{ snapshot?.connected ? t.common.connected : t.common.disconnected }}</span>
          <span v-if="snapshot?.gameVersion">{{ snapshot.gameVersion }}</span>
        </div>
      </template>
    </div>

    <!-- Rows 3..7: 5 Fixed-Height Ally/Party Slots (58px each) -->
    <div
      v-for="(p, idx) in paddedAllies"
      :key="p ? p.key : `empty-${idx}`"
      class="v2-comp-row"
      :class="{
        'is-self': p && p.key === snapshot?.selfKey,
        'is-dimmed': isLast10 && (!p || p.key !== snapshot?.selfKey),
        'is-empty': !p,
      }"
    >
      <template v-if="p">
        <LpSplashSlice :champion-id="rowHeroId(p)" variant="row" />
        <div class="v2-comp-row-inner">
          <GameIcon kind="champions" :id="rowHeroId(p)" :size="32" />
          <div class="v2-comp-text">
            <div class="v2-comp-name v2-truncate">{{ p.displayName }}</div>
            <div class="v2-comp-sub v2-truncate">{{ rowSubtitle(p) }}</div>
          </div>
          <RatingBadge v-if="p.teamRating" :rating="p.teamRating" compact />
        </div>
      </template>
      <div v-else class="v2-comp-placeholder">
        {{ t.companion.waitingHero }}
      </div>
    </div>

    <!-- Row 8: Self Prep / Last-10s Anchor Footer (76px fixed) -->
    <footer class="v2-comp-foot" :class="{ 'is-highlight': isLast10 }">
      <template v-if="prep.length">
        <div class="v2-foot-items">
          <GameIcon v-for="itemId in prep" :key="itemId" kind="items" :id="itemId" :size="30" />
        </div>
        <div v-if="skills" class="v2-foot-meta v2-num">{{ skills }}</div>
      </template>
      <div v-else class="v2-foot-meta">
        {{ error || t.companion.prepPending }}
      </div>
    </footer>
  </aside>
</template>

<style scoped>
.v2-rail-dock {
  width: 44px;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--lp-surface);
  border-left: 1px solid var(--lp-border-1);
}

.v2-rail-expand {
  width: 34px;
  padding: 12px 0;
  border-radius: var(--lp-radius-md);
  border: 1px solid var(--lp-border-1);
  background: var(--lp-surface-2);
  color: var(--lp-accent-ink);
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  cursor: pointer;
}

.v2-rail-mark {
  font-size: 11px;
  font-weight: 800;
  letter-spacing: 0.04em;
}

.v2-companion {
  width: 324px;
  height: 450px;
  display: grid;
  grid-template-rows: 40px 44px repeat(5, 58px) 76px;
  background: var(--lp-canvas);
  color: var(--lp-ink-1);
  border-left: 1px solid var(--lp-border-1);
  overflow: hidden;
  user-select: none;
}

.v2-comp-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 12px;
  background: var(--lp-surface);
  border-bottom: 1px solid var(--lp-border-1);
}

.v2-comp-brand { display: flex; align-items: center; gap: 7px; }
.v2-comp-dot { width: 7px; height: 7px; border-radius: 50%; background: var(--lp-accent); }
.v2-comp-title { font-size: 12.5px; font-weight: 600; color: var(--lp-ink-1); }

.v2-comp-btn {
  padding: 3px 8px;
  border-radius: 6px;
  border: 1px solid var(--lp-border-1);
  background: var(--lp-surface-2);
  color: var(--lp-ink-2);
  font-size: 11px;
  cursor: pointer;
}
.v2-comp-btn:hover { color: var(--lp-ink-1); }

.v2-comp-strip {
  display: flex;
  align-items: center;
  padding: 0 12px;
  border-bottom: 1px solid var(--lp-border-1);
  background: var(--lp-surface-2);
}

.v2-bans-strip { display: flex; gap: 4px; overflow: hidden; }
.v2-ban-mini { border-radius: 4px; overflow: hidden; opacity: 0.78; filter: grayscale(0.35); }
.v2-last10-strip { font-size: 11.5px; font-weight: 600; color: var(--lp-warning); }
.v2-strip-meta { width: 100%; display: flex; justify-content: space-between; font-size: 11.5px; color: var(--lp-ink-2); }

.v2-comp-row {
  position: relative;
  overflow: hidden;
  display: flex;
  align-items: center;
  padding: 0 12px;
  border-bottom: 1px solid var(--lp-border-1);
  background: var(--lp-surface);
  transition: opacity var(--lp-dur-base) var(--lp-ease-out);
}
.v2-comp-row.is-self { box-shadow: inset 3px 0 0 var(--lp-accent); }
.v2-comp-row.is-dimmed { opacity: 0.42; }

.v2-comp-row-inner {
  position: relative;
  z-index: 1;
  width: 100%;
  display: flex;
  align-items: center;
  gap: 9px;
  min-width: 0;
}

.v2-comp-text { flex: 1 1 auto; min-width: 0; }
.v2-comp-name { font-size: 12.5px; font-weight: 600; color: var(--lp-ink-1); }
.v2-comp-sub { font-size: 11px; color: var(--lp-ink-2); margin-top: 1px; }
.v2-comp-placeholder { font-size: 11.5px; color: var(--lp-ink-3); }

.v2-comp-foot {
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: 6px;
  padding: 8px 12px;
  background: var(--lp-surface);
}
.v2-comp-foot.is-highlight {
  background: var(--lp-accent-soft);
  box-shadow: inset 0 1px 0 var(--lp-accent-border);
}

.v2-foot-items { display: flex; gap: 6px; }
.v2-foot-meta { font-size: 11.5px; color: var(--lp-ink-2); }
</style>
