<script setup lang="ts">
import { computed, ref } from "vue";
import type { Match, Participant } from "../../bindings/leaguepingo/internal/core/models";
import augmentCatalog from "../assets/game/match-augments.json";
import { championName } from "../gameAssets";
import { matchAugmentName } from "../matchMode";
import { decimal, percent, sampleStats } from "../presentation";
import { uiText } from "../uiText";
import AppIcon from "./AppIcon.vue";
import GameIcon from "./GameIcon.vue";

const props = defineProps<{ player?: Participant | null }>();
const copy = uiText.hextechView;
const mode = ref<"aram-mayhem" | "arena">("aram-mayhem");
const query = ref("");

const catalog = augmentCatalog as Record<"aram-mayhem" | "arena", Record<string, string>>;
const allAugments = computed(() =>
  Object.entries(catalog[mode.value] ?? {})
    .map(([id, name]) => ({ id: Number(id), name }))
    .sort((a, b) => a.name.localeCompare(b.name, "zh-CN")),
);
const filteredAugments = computed(() => {
  const q = query.value.trim().toLowerCase();
  if (!q) return allAugments.value;
  return allAugments.value.filter(
    (item) => item.name.toLowerCase().includes(q) || String(item.id).includes(q),
  );
});

const modeMatches = computed<Match[]>(() => {
  const history = props.player?.history ?? [];
  return mode.value === "aram-mayhem"
    ? history.filter((m) => m.queueId === 2400)
    : history.filter((m) => m.queueId === 1700 || m.queueId === 1710);
});
const stats = computed(() => sampleStats(modeMatches.value));

function augmentNames(match: Match): string[] {
  return (match.augmentIds ?? [])
    .filter((id) => id > 0)
    .map((id) => matchAugmentName(match, id) ?? `#${id}`);
}
</script>

<template>
  <section class="hextech-workspace" :aria-label="copy.title">
    <header class="hextech-hero">
      <div class="hextech-hero-copy">
        <small><AppIcon name="sparkles" :size="13" />{{ copy.badge }}</small>
        <h1>{{ copy.title }}</h1>
        <p>{{ copy.subtitle }}</p>
      </div>
      <div class="hextech-modes" role="tablist" :aria-label="copy.modeSwitch">
        <button
          type="button"
          role="tab"
          :aria-selected="mode === 'aram-mayhem'"
          @click="mode = 'aram-mayhem'"
        >{{ copy.mayhem }}</button>
        <button
          type="button"
          role="tab"
          :aria-selected="mode === 'arena'"
          @click="mode = 'arena'"
        >{{ copy.arena }}</button>
      </div>
    </header>

    <section class="hextech-recent">
      <div class="section-head">
        <h2>{{ copy.recentTitle }}</h2>
        <span v-if="modeMatches.length" class="recent-summary">
          {{ copy.recentSummary(modeMatches.length, percent(mode === 'arena' ? stats.arena?.firstPlaceRate : stats.winRate), decimal(stats.kda)) }}
        </span>
      </div>
      <div v-if="modeMatches.length" class="recent-grid">
        <article v-for="m in modeMatches.slice(0, 6)" :key="m.gameId" class="recent-card" :class="{ win: m.win, loss: m.win === false }">
          <GameIcon :id="m.championId" :size="36" />
          <div class="recent-body">
            <div class="recent-top">
              <strong>{{ championName(m.championId).split('·')[0] }}</strong>
              <span class="recent-kda">{{ m.kills ?? 0 }} / {{ m.deaths ?? 0 }} / {{ m.assists ?? 0 }}</span>
              <span v-if="mode === 'arena' && m.arena?.placement" class="recent-tag">{{ uiText.arena.place(m.arena.placement) }}</span>
              <span v-else-if="m.win != null" class="recent-tag">{{ m.win ? uiText.workspace.reviewWin : uiText.workspace.reviewLoss }}</span>
            </div>
            <div v-if="augmentNames(m).length" class="recent-augments">
              <span v-for="(name, idx) in augmentNames(m)" :key="idx" class="aug-pill">{{ name }}</span>
            </div>
          </div>
        </article>
      </div>
      <p v-else class="empty-hint">{{ copy.recentEmpty }}</p>
    </section>

    <section class="hextech-catalog">
      <div class="section-head">
        <h2>{{ copy.catalogTitle }}</h2>
        <span class="catalog-count">{{ copy.catalogCount(filteredAugments.length, allAugments.length) }}</span>
      </div>
      <div class="catalog-search">
        <AppIcon name="search" :size="15" />
        <input v-model="query" type="search" :aria-label="copy.searchPlaceholder" :placeholder="copy.searchPlaceholder" />
      </div>
      <div v-if="filteredAugments.length" class="catalog-grid">
        <div v-for="item in filteredAugments" :key="item.id" class="catalog-card">
          <AppIcon name="sparkles" :size="13" />
          <strong>{{ item.name }}</strong>
        </div>
      </div>
      <p v-else class="empty-hint">{{ copy.searchEmpty }}</p>
    </section>
  </section>
</template>

<style scoped>
.hextech-workspace {
  --hx: #b69cff;
  --hx-soft: rgba(182, 156, 255, 0.14);
  --hx-border: rgba(182, 156, 255, 0.32);
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  background: var(--lp-bg);
  color: var(--lp-ink);
  font-variant-numeric: tabular-nums;
}
:root[data-theme="light"] .hextech-workspace {
  --hx: #6b4ce6;
  --hx-soft: rgba(107, 76, 230, 0.10);
  --hx-border: rgba(107, 76, 230, 0.28);
}
.hextech-hero {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 18px;
  flex-wrap: wrap;
  padding: 24px 28px 20px;
  border-bottom: 1px solid var(--lp-line);
  background: radial-gradient(460px 210px at 82% 10%, var(--hx-soft), transparent 72%), var(--lp-bg);
}
.hextech-hero-copy small {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--hx);
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.03em;
}
.hextech-hero-copy h1 {
  margin: 6px 0 4px;
  font-size: 24px;
  font-weight: 700;
  letter-spacing: -0.02em;
}
.hextech-hero-copy p {
  margin: 0;
  font-size: 12.5px;
  color: var(--lp-ink-2);
}
.hextech-modes {
  display: inline-flex;
  gap: 4px;
  padding: 3px;
  border-radius: 10px;
  border: 1px solid var(--lp-line);
  background: var(--lp-solid);
}
.hextech-modes button {
  border: 0;
  border-radius: 7px;
  padding: 6px 14px;
  font-size: 12.5px;
  font-weight: 500;
  color: var(--lp-ink-2);
  background: transparent;
  cursor: pointer;
  transition: background 140ms ease, color 140ms ease;
}
.hextech-modes button[aria-selected="true"] {
  background: var(--hx-soft);
  color: var(--hx);
  font-weight: 600;
}
.hextech-recent,
.hextech-catalog {
  padding: 20px 28px;
}
.hextech-recent {
  border-bottom: 1px solid var(--lp-line);
}
.section-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}
.section-head h2 {
  margin: 0;
  font-size: 13px;
  font-weight: 700;
  color: var(--hx);
  display: inline-flex;
  align-items: center;
  gap: 7px;
}
.section-head h2::before {
  content: "";
  width: 3px;
  height: 12px;
  border-radius: 99px;
  background: currentColor;
}
.recent-summary,
.catalog-count {
  font-size: 12px;
  color: var(--lp-ink-2);
}
.recent-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 10px;
}
.recent-card {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 10px 12px;
  border-radius: 10px;
  border: 1px solid var(--lp-line);
  background: var(--lp-solid);
  transition: border-color 140ms ease;
}
.recent-card.win {
  box-shadow: inset 2px 0 0 var(--lp-ally);
}
.recent-card.loss {
  box-shadow: inset 2px 0 0 var(--lp-enemy);
}
.recent-card:hover {
  border-color: var(--hx-border);
}
.recent-body {
  min-width: 0;
  flex: 1;
}
.recent-top {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12.5px;
}
.recent-kda {
  color: var(--lp-ink-2);
  font-size: 12px;
}
.recent-tag {
  margin-left: auto;
  font-size: 11px;
  font-weight: 600;
  color: var(--hx);
}
.recent-augments {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  margin-top: 6px;
}
.aug-pill {
  padding: 2px 7px;
  border-radius: 999px;
  font-size: 11px;
  background: var(--hx-soft);
  border: 1px solid var(--hx-border);
  color: var(--lp-ink);
}
.catalog-search {
  display: flex;
  align-items: center;
  gap: 8px;
  max-width: 360px;
  padding: 6px 11px;
  border-radius: 8px;
  border: 1px solid var(--lp-line);
  background: var(--lp-solid);
  color: var(--lp-ink-2);
  margin-bottom: 14px;
}
.catalog-search:focus-within {
  border-color: var(--hx-border);
}
.catalog-search input {
  border: 0;
  outline: 0;
  background: transparent;
  color: var(--lp-ink);
  font-size: 12.5px;
  width: 100%;
  min-width: 0;
}
.catalog-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(158px, 1fr));
  gap: 8px;
}
.catalog-card {
  display: flex;
  align-items: center;
  gap: 7px;
  padding: 9px 11px;
  border-radius: 8px;
  border: 1px solid var(--lp-line);
  background: var(--lp-solid);
  color: var(--hx);
  font-size: 12.5px;
  transition: border-color 140ms ease, background 140ms ease;
}
.catalog-card:hover {
  border-color: var(--hx-border);
  background: var(--hx-soft);
}
.catalog-card strong {
  color: var(--lp-ink);
  font-weight: 500;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.empty-hint {
  margin: 4px 0 0;
  font-size: 12.5px;
  color: var(--lp-ink-2);
}
</style>
