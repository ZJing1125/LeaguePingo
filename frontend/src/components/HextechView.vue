<script setup lang="ts">
import { computed, ref } from "vue";
import type { Match, Participant } from "../../bindings/leaguepingo/internal/core/models";
import augmentCatalog from "../assets/game/match-augments.json";
import { championName, championSplash } from "../gameAssets";
import { matchAugmentName } from "../matchMode";
import { decimal, percent, sampleStats } from "../presentation";
import { uiText } from "../uiText";
import AppIcon from "./AppIcon.vue";
import GameIcon from "./GameIcon.vue";

const props = defineProps<{ player?: Participant | null }>();
const copy = uiText.hextechView;
const scope = ref<"used" | "all">("used");
const query = ref("");
const selectedAugmentId = ref<number | null>(null);

const mayhemCatalog = (augmentCatalog as Record<string, Record<string, string>>)["aram-mayhem"] ?? {};

const matches = computed<Match[]>(() =>
  (props.player?.history ?? []).filter((m) => m.queueId === 2400),
);
const stats = computed(() => sampleStats(matches.value));

type AugmentStat = {
  id: number;
  name: string;
  picks: number;
  wins: number;
  losses: number;
  winRate: number | null;
  champions: number[];
};

const usedAugments = computed<AugmentStat[]>(() => {
  const map = new Map<number, { id: number; name: string; picks: number; wins: number; losses: number; champs: Map<number, number> }>();
  for (const m of matches.value) {
    const ids = new Set((m.augmentIds ?? []).filter((id) => id > 0));
    for (const id of ids) {
      let item = map.get(id);
      if (!item) {
        item = { id, name: matchAugmentName(m, id) ?? mayhemCatalog[String(id)] ?? `#${id}`, picks: 0, wins: 0, losses: 0, champs: new Map() };
        map.set(id, item);
      }
      item.picks++;
      if (m.win === true) item.wins++;
      else if (m.win === false) item.losses++;
      if (m.championId > 0) item.champs.set(m.championId, (item.champs.get(m.championId) ?? 0) + 1);
    }
  }
  return [...map.values()]
    .map((item) => {
      const decided = item.wins + item.losses;
      const champions = [...item.champs.entries()]
        .sort((a, b) => b[1] - a[1] || a[0] - b[0])
        .slice(0, 4)
        .map(([cid]) => cid);
      return {
        id: item.id,
        name: item.name,
        picks: item.picks,
        wins: item.wins,
        losses: item.losses,
        winRate: decided ? (item.wins * 100) / decided : null,
        champions,
      };
    })
    .sort((a, b) => b.picks - a.picks || (b.winRate ?? -1) - (a.winRate ?? -1) || a.name.localeCompare(b.name, "zh-CN"));
});

const usedMap = computed(() => new Map(usedAugments.value.map((a) => [a.id, a])));

const allCatalogEntries = computed(() =>
  Object.entries(mayhemCatalog)
    .map(([id, name]) => ({ id: Number(id), name, stat: usedMap.value.get(Number(id)) }))
    .sort((a, b) => (b.stat?.picks ?? 0) - (a.stat?.picks ?? 0) || a.name.localeCompare(b.name, "zh-CN")),
);

const filteredUsed = computed(() => {
  const q = query.value.trim().toLowerCase();
  if (!q) return usedAugments.value;
  return usedAugments.value.filter((item) => item.name.toLowerCase().includes(q) || String(item.id).includes(q));
});

const filteredAll = computed(() => {
  const q = query.value.trim().toLowerCase();
  if (!q) return allCatalogEntries.value;
  return allCatalogEntries.value.filter((item) => item.name.toLowerCase().includes(q) || String(item.id).includes(q));
});

const topAugment = computed(() => usedAugments.value[0] ?? null);
const heroSplash = computed(() => {
  const firstChamp = matches.value[0]?.championId ?? 0;
  return championSplash(firstChamp);
});

const selectedAugmentName = computed(() => {
  if (selectedAugmentId.value == null) return "";
  return usedMap.value.get(selectedAugmentId.value)?.name ?? mayhemCatalog[String(selectedAugmentId.value)] ?? `#${selectedAugmentId.value}`;
});

const comboMatches = computed(() => {
  const id = selectedAugmentId.value;
  if (id == null) return matches.value.slice(0, 8);
  return matches.value.filter((m) => (m.augmentIds ?? []).includes(id));
});

function toggleAugment(id: number) {
  selectedAugmentId.value = selectedAugmentId.value === id ? null : id;
}

function matchAugments(match: Match): { id: number; name: string }[] {
  return (match.augmentIds ?? [])
    .filter((id) => id > 0)
    .map((id) => ({ id, name: matchAugmentName(match, id) ?? mayhemCatalog[String(id)] ?? `#${id}` }));
}
</script>

<template>
  <section class="hextech-workspace" :aria-label="copy.title">
    <header class="hextech-hero">
      <img v-if="heroSplash" :src="heroSplash" alt="" />
      <div class="hero-copy">
        <small><AppIcon name="sparkles" :size="13" />{{ copy.badge }}</small>
        <h1>{{ copy.title }}</h1>
        <p>{{ copy.subtitle }}</p>
        <div v-if="matches.length" class="hero-stats">
          <div><span>{{ copy.statGames }}</span><strong>{{ matches.length }}</strong></div>
          <div><span>{{ copy.statWinRate }}</span><strong class="accent">{{ percent(stats.winRate) }}</strong></div>
          <div><span>{{ copy.statKda }}</span><strong>{{ decimal(stats.kda) }}</strong></div>
          <div v-if="topAugment"><span>{{ copy.statTopAug }}</span><strong class="accent">{{ topAugment.name }}</strong></div>
        </div>
      </div>
    </header>

    <div class="hextech-body">
      <section class="aug-column">
        <div class="col-toolbar">
          <div class="scope-tabs" role="tablist">
            <button type="button" role="tab" :aria-selected="scope === 'used'" @click="scope = 'used'">
              {{ copy.tabUsed(usedAugments.length) }}
            </button>
            <button type="button" role="tab" :aria-selected="scope === 'all'" @click="scope = 'all'">
              {{ copy.tabAll(allCatalogEntries.length) }}
            </button>
          </div>
          <div class="aug-search">
            <AppIcon name="search" :size="14" />
            <input v-model="query" type="search" :aria-label="copy.searchPlaceholder" :placeholder="copy.searchPlaceholder" />
          </div>
        </div>

        <template v-if="scope === 'used'">
          <div v-if="filteredUsed.length" class="used-grid">
            <button
              v-for="item in filteredUsed"
              :key="item.id"
              type="button"
              class="aug-stat-card"
              :class="{ selected: selectedAugmentId === item.id }"
              @click="toggleAugment(item.id)"
            >
              <div class="aug-card-top">
                <strong>{{ item.name }}</strong>
                <span class="pick-badge">{{ copy.pickCount(item.picks) }}</span>
              </div>
              <div class="aug-card-mid">
                <span class="wr-text">{{ percent(item.winRate) }}</span>
                <small>{{ uiText.playerView.outcomes(item.wins, item.losses) }}</small>
                <div class="hero-strip">
                  <GameIcon v-for="cid in item.champions" :key="cid" :id="cid" :size="20" />
                </div>
              </div>
              <div class="wr-bar"><i :style="{ width: `${item.winRate ?? 0}%` }" /></div>
            </button>
          </div>
          <p v-else class="empty-hint">{{ matches.length ? copy.searchEmpty : copy.recentEmpty }}</p>
        </template>

        <template v-else>
          <div v-if="filteredAll.length" class="catalog-grid">
            <button
              v-for="item in filteredAll"
              :key="item.id"
              type="button"
              class="catalog-chip"
              :class="{ played: !!item.stat, selected: selectedAugmentId === item.id }"
              @click="toggleAugment(item.id)"
            >
              <strong>{{ item.name }}</strong>
              <span v-if="item.stat" class="played-tag">{{ copy.pickCount(item.stat.picks) }}</span>
            </button>
          </div>
          <p v-else class="empty-hint">{{ copy.searchEmpty }}</p>
        </template>
      </section>

      <aside class="combo-column">
        <div class="combo-head">
          <h2>{{ selectedAugmentId != null ? copy.comboFiltered(selectedAugmentName, comboMatches.length) : copy.comboTitle }}</h2>
          <button v-if="selectedAugmentId != null" type="button" class="clear-btn" @click="selectedAugmentId = null">
            {{ copy.clearFilter }}
          </button>
        </div>
        <div v-if="comboMatches.length" class="combo-list">
          <article v-for="m in comboMatches" :key="m.gameId" class="combo-card" :class="{ win: m.win, loss: m.win === false }">
            <div class="combo-top">
              <GameIcon :id="m.championId" :size="32" />
              <div class="combo-meta">
                <strong>{{ championName(m.championId).split('·')[0] }}</strong>
                <span>{{ m.kills ?? 0 }} / {{ m.deaths ?? 0 }} / {{ m.assists ?? 0 }}</span>
              </div>
              <span v-if="m.win != null" class="result-pill" :class="{ win: m.win }">
                {{ m.win ? uiText.workspace.reviewWin : uiText.workspace.reviewLoss }}
              </span>
            </div>
            <div v-if="matchAugments(m).length" class="combo-pills">
              <button
                v-for="aug in matchAugments(m)"
                :key="aug.id"
                type="button"
                class="aug-pill"
                :class="{ active: selectedAugmentId === aug.id }"
                @click="toggleAugment(aug.id)"
              >{{ aug.name }}</button>
            </div>
          </article>
        </div>
        <p v-else class="empty-hint">{{ copy.recentEmpty }}</p>
      </aside>
    </div>
  </section>
</template>

<style scoped>
.hextech-workspace {
  --hx: #b69cff;
  --hx-soft: rgba(182, 156, 255, 0.14);
  --hx-border: rgba(182, 156, 255, 0.34);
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
  isolation: isolate;
  position: relative;
  overflow: hidden;
  min-height: 168px;
  padding: 24px 30px 20px;
  display: flex;
  align-items: flex-end;
  border-bottom: 1px solid var(--lp-line);
  background: radial-gradient(480px 210px at 80% 12%, var(--hx-soft), transparent 72%), var(--lp-bg);
}
.hextech-hero > img {
  position: absolute;
  z-index: -1;
  right: 0;
  top: 0;
  width: 62%;
  height: 100%;
  object-fit: cover;
  object-position: 62% 22%;
  opacity: 0.52;
  pointer-events: none;
  mask-image: linear-gradient(90deg, transparent 0%, rgba(0, 0, 0, 0.35) 35%, rgba(0, 0, 0, 0.9) 100%);
}
.hero-copy { max-width: 580px; }
.hero-copy small {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--hx);
  font-size: 12px;
  font-weight: 700;
}
.hero-copy h1 { margin: 6px 0 4px; font-size: 25px; font-weight: 700; letter-spacing: -0.02em; }
.hero-copy p { margin: 0; font-size: 12.5px; color: var(--lp-ink-2); }
.hero-stats {
  display: flex;
  flex-wrap: wrap;
  gap: 18px;
  margin-top: 14px;
  padding-top: 12px;
  border-top: 1px solid var(--lp-line);
}
.hero-stats > div { display: flex; align-items: baseline; gap: 7px; }
.hero-stats span { font-size: 11.5px; color: var(--lp-ink-2); }
.hero-stats strong { font-size: 15px; font-weight: 700; color: var(--lp-ink); }
.hero-stats strong.accent { color: var(--hx); }
.hextech-body {
  display: grid;
  grid-template-columns: minmax(0, 1.35fr) minmax(280px, 0.95fr);
  gap: 22px;
  padding: 20px 30px 28px;
  align-items: start;
}
.col-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 14px;
}
.scope-tabs {
  display: inline-flex;
  gap: 4px;
  padding: 3px;
  border-radius: 9px;
  border: 1px solid var(--lp-line);
  background: var(--lp-solid);
}
.scope-tabs button {
  border: 0;
  border-radius: 6px;
  padding: 5px 12px;
  font-size: 12px;
  font-weight: 500;
  color: var(--lp-ink-2);
  background: transparent;
  cursor: pointer;
}
.scope-tabs button[aria-selected="true"] {
  background: var(--hx-soft);
  color: var(--hx);
  font-weight: 600;
}
.aug-search {
  display: flex;
  align-items: center;
  gap: 7px;
  min-width: 190px;
  flex: 1;
  max-width: 260px;
  padding: 5px 10px;
  border-radius: 8px;
  border: 1px solid var(--lp-line);
  background: var(--lp-solid);
  color: var(--lp-ink-2);
}
.aug-search:focus-within { border-color: var(--hx-border); }
.aug-search input { border: 0; outline: 0; background: transparent; color: var(--lp-ink); font-size: 12px; width: 100%; min-width: 0; }
.used-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 10px;
}
.aug-stat-card {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 12px 13px;
  border-radius: 10px;
  border: 1px solid var(--lp-line);
  background: var(--lp-solid);
  color: var(--lp-ink);
  text-align: left;
  cursor: pointer;
  transition: border-color 140ms ease, background 140ms ease, transform 120ms ease;
}
.aug-stat-card:hover { border-color: var(--hx-border); transform: translateY(-1px); }
.aug-stat-card.selected {
  border-color: var(--hx);
  background: var(--hx-soft);
  box-shadow: 0 0 0 1px var(--hx-border);
}
.aug-card-top { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
.aug-card-top strong { font-size: 13px; font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.pick-badge { font-size: 11px; font-weight: 600; color: var(--hx); white-space: nowrap; }
.aug-card-mid { display: flex; align-items: center; gap: 8px; }
.wr-text { font-size: 14px; font-weight: 700; color: var(--lp-ink); }
.aug-card-mid small { font-size: 11px; color: var(--lp-ink-2); }
.hero-strip { margin-left: auto; display: flex; align-items: center; gap: 3px; }
.wr-bar { height: 3px; border-radius: 99px; background: var(--lp-line); overflow: hidden; }
.wr-bar i { display: block; height: 100%; background: var(--hx); }
.catalog-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(148px, 1fr));
  gap: 7px;
}
.catalog-chip {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  padding: 7px 10px;
  border-radius: 8px;
  border: 1px solid var(--lp-line);
  background: var(--lp-solid);
  color: var(--lp-ink);
  font-size: 12px;
  cursor: pointer;
  text-align: left;
  transition: border-color 140ms ease, background 140ms ease;
}
.catalog-chip:hover { border-color: var(--hx-border); }
.catalog-chip.played { border-color: var(--hx-border); }
.catalog-chip.selected { background: var(--hx-soft); border-color: var(--hx); }
.catalog-chip strong { font-weight: 500; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.played-tag { font-size: 10.5px; color: var(--hx); font-weight: 600; flex: none; }
.combo-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 12px;
  padding-bottom: 8px;
  border-bottom: 1px solid var(--lp-line);
}
.combo-head h2 {
  margin: 0;
  font-size: 13px;
  font-weight: 700;
  color: var(--hx);
  display: inline-flex;
  align-items: center;
  gap: 7px;
}
.combo-head h2::before { content: ""; width: 3px; height: 12px; border-radius: 99px; background: currentColor; }
.clear-btn { border: 0; background: none; color: var(--hx); font-size: 12px; font-weight: 500; cursor: pointer; padding: 0; }
.clear-btn:hover { text-decoration: underline; }
.combo-list { display: flex; flex-direction: column; gap: 10px; }
.combo-card {
  padding: 11px 13px;
  border-radius: 10px;
  border: 1px solid var(--lp-line);
  background: var(--lp-solid);
}
.combo-card.win { box-shadow: inset 2px 0 0 var(--lp-ally); }
.combo-card.loss { box-shadow: inset 2px 0 0 var(--lp-enemy); }
.combo-top { display: flex; align-items: center; gap: 10px; }
.combo-meta { display: flex; flex-direction: column; min-width: 0; }
.combo-meta strong { font-size: 13px; font-weight: 600; }
.combo-meta span { font-size: 11.5px; color: var(--lp-ink-2); }
.result-pill {
  margin-left: auto;
  padding: 2px 8px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 600;
  background: var(--lp-enemy-soft);
  color: var(--lp-enemy);
}
.result-pill.win { background: var(--lp-ally-soft); color: var(--lp-ally); }
.combo-pills { display: flex; flex-wrap: wrap; gap: 5px; margin-top: 9px; }
.aug-pill {
  padding: 3px 8px;
  border-radius: 999px;
  font-size: 11px;
  border: 1px solid var(--lp-line);
  background: var(--lp-bg);
  color: var(--lp-ink-2);
  cursor: pointer;
  transition: border-color 140ms ease, background 140ms ease, color 140ms ease;
}
.aug-pill:hover { border-color: var(--hx-border); color: var(--lp-ink); }
.aug-pill.active { background: var(--hx-soft); border-color: var(--hx); color: var(--hx); font-weight: 600; }
.empty-hint { margin: 6px 0 0; font-size: 12.5px; color: var(--lp-ink-2); }
@media (max-width: 880px) {
  .hextech-body { grid-template-columns: 1fr; padding: 16px 20px; }
  .hextech-hero { padding: 20px; }
}
</style>
