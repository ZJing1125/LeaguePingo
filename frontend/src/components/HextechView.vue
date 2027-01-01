<script setup lang="ts">
import { computed, ref, watch, onBeforeUnmount } from "vue";
import type { Match, Participant } from "../../bindings/leaguepingo/internal/core/models";
import type { Augment } from "../../bindings/leaguepingo/internal/guides/models";
import augmentCatalog from "../assets/game/match-augments.json";
import * as Service from "../apiClient";
import { championName, championSplash } from "../gameAssets";
import { matchAugmentName } from "../matchMode";
import { augmentCooccurrence, augmentStats, formatHextechSource, hextechChampions, hextechMatches } from "../hextechStats";
import { date, kda, decimal, errorMessage, percent, sampleStats } from "../presentation";
import { uiText } from "../uiText";
import { acceptGuide, useGuide } from "../useGuide";
import AppIcon from "./AppIcon.vue";
import { explain, guideOrigin, mayhemReview } from "../hextechInsights";
import AugmentIcon from "./AugmentIcon.vue";
import HistoryGameDrawer from "./HistoryGameDrawer.vue";
import GameIcon from "./GameIcon.vue";

const props = defineProps<{ player?: Participant | null; connected?: boolean }>();
const emit = defineEmits<{ modal: [open: boolean] }>();
const selectedMatch = ref<Match | null>(null);
watch(selectedMatch, match => emit("modal", !!match));
onBeforeUnmount(() => emit("modal", false));
const copy = uiText.hextechView;
const mayhemText = uiText.mayhemAugments;
const scope = ref<"used" | "all" | "guide">("used");
const query = ref("");
const rarityFilter = ref(0);
const selectedAugmentId = ref<number | null>(null);
const selectedHeroId = ref<number>(0);
const guideBusy = ref(false);
const guideError = ref("");
const guideState = useGuide();

const mayhemCatalog = (augmentCatalog as Record<string, Record<string, string>>)["aram-mayhem"] ?? {};

const history = computed(() => props.player?.history ?? []);
const matches = computed(() => hextechMatches(history.value, selectedHeroId.value));
const stats = computed(() => sampleStats(matches.value));
const usedAugments = computed(() => augmentStats(matches.value));
const heroPool = computed(() => hextechChampions(hextechMatches(history.value)));
const cooccurrences = computed(() => augmentCooccurrence(matches.value, selectedAugmentId.value).slice(0, 6));

const usedMap = computed(() => new Map(usedAugments.value.map((a) => [a.id, a])));

watch([() => props.player?.key, () => props.player?.connectionId, () => props.connected], () => {
  selectedMatch.value = null;
  selectedHeroId.value = 0;
  selectedAugmentId.value = null;
});
watch(heroPool, heroes => {
  if (!heroes.some(h => h.championId === selectedHeroId.value)) selectedHeroId.value = 0;
});
watch(usedMap, used => {
  if (selectedAugmentId.value != null && !used.has(selectedAugmentId.value)) selectedAugmentId.value = null;
});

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

const activeGuide = computed(() => {
  const g = guideState.value?.base;
  if (!g || g.query?.mode !== "aram-mayhem" || !g.augments?.length ||
      (selectedHeroId.value && g.query.champion !== selectedHeroId.value)) {
    return null;
  }
  return g;
});

function insight(id: number, name: string, peer?: number) {
  const resolve = (key: number, fallback: string) =>
    activeGuide.value?.augments?.find(a => a.id === key) ?? { id: key, name: fallback };
  return explain(resolve(id, name), selectedHeroId.value, peer ? [resolve(peer, mayhemCatalog[peer])] : []);
}
const guideSource = computed(() => formatHextechSource(activeGuide.value));

const filteredGuideAugments = computed(() => {
  const list = activeGuide.value?.augments ?? [];
  const q = query.value.trim().toLowerCase();
  return list.filter((a) => {
    if (rarityFilter.value && a.rarity !== rarityFilter.value) return false;
    if (!q) return true;
    return a.name.toLowerCase().includes(q) || a.description.toLowerCase().includes(q);
  });
});

const topAugment = computed(() => usedAugments.value[0] ?? null);
const heroSplash = computed(() => {
  const firstChamp = selectedHeroId.value || matches.value[0]?.championId || 0;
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

const recaps=computed(()=>new Map(comboMatches.value.map(m=>[m.gameId,mayhemReview(m)])));

function toggleAugment(id: number) {
  selectedAugmentId.value = selectedAugmentId.value === id ? null : id;
}

function matchAugments(match: Match): { id: number; name: string }[] {
  return (match.augmentIds ?? [])
    .filter((id) => id > 0)
    .map((id) => ({ id, name: matchAugmentName(match, id) ?? mayhemCatalog[String(id)] ?? `#${id}` }));
}

function qualityLabel(a: Augment) {
  return ({ 1: mayhemText.silver, 4: mayhemText.gold, 8: mayhemText.prismatic } as Record<number, string>)[a.rarity] || mayhemText.unknownQuality;
}

function tierLabel(a: Augment) {
  return a.tier === 0 ? mayhemText.overpowered : mayhemText.tier(a.tier);
}

async function refreshActiveGuide() {
  if (guideBusy.value) return;
  guideBusy.value = true;
  guideError.value = "";
  try {
    acceptGuide(await Service.SelectGuide("", 0, true));
  } catch (e) {
    guideError.value = errorMessage(e);
  } finally {
    guideBusy.value = false;
  }
}

function selectHero(championId: number) {
  selectedHeroId.value = selectedHeroId.value === championId ? 0 : championId;
  guideError.value = "";
}

function openGuideTab() {
  scope.value = "guide";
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
          <div><span>{{ copy.statWinRate }}</span><strong class="accent">{{ percent(stats.winRate) }}</strong><span>{{ copy.outcomes(stats.outcomeGames ?? 0) }}</span></div>
          <div><span>{{ copy.statKda }}</span><strong>{{ decimal(stats.kda) }}</strong></div>
          <div v-if="topAugment"><span>{{ copy.statTopAug }}</span><AugmentIcon :id="topAugment.id" :name="topAugment.name"/><strong class="accent">{{ topAugment.name }}</strong></div>
        </div>
        <div class="source-strip" :aria-label="copy.sourceLayers">
          <span>{{ copy.layerPersonal }}</span>
          <span>{{ copy.layerGuide }}</span>
        </div>
      </div>
    </header>

    <div v-if="heroPool.length" class="hero-picker" role="group" :aria-label="copy.heroFilter">
      <div class="hero-chips">
        <button type="button" class="hero-chip" :aria-pressed="!selectedHeroId" @click="selectHero(0)">{{ copy.allHeroes }}</button>
        <button
          v-for="h in heroPool"
          :key="h.championId"
          type="button"
          class="hero-chip"
          :aria-pressed="selectedHeroId === h.championId"
          @click="selectHero(h.championId)"
        >
          <GameIcon :id="h.championId" :size="20" />
          <span>{{ championName(h.championId).split('·')[0] }}</span>
          <small>{{ copy.pickCount(h.games) }} · {{ percent(h.winRate) }}</small>
        </button>
      </div>
    </div>

    <div class="hextech-body">
      <section class="aug-column">
        <div class="col-toolbar">
          <div class="scope-tabs" role="tablist">
            <button type="button" role="tab" :aria-selected="scope === 'used'" @click="scope = 'used'">
              {{ copy.tabUsed(usedAugments.length) }}
            </button>
            <button type="button" role="tab" :aria-selected="scope === 'guide'" @click="openGuideTab">
              {{ copy.tabGuide }}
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
                <AugmentIcon :id="item.id" :name="item.name" :size="28"/>
                <strong>{{ item.name }}</strong>
                <span class="pick-badge">{{ copy.pickCount(item.picks) }}</span>
              </div>
              <small v-if="insight(item.id,item.name)" class="insight">{{ insight(item.id,item.name) }}</small>
              <div class="aug-card-mid">
                <div class="hero-strip">
                  <GameIcon v-for="cid in item.champions" :key="cid" :id="cid" :size="20" />
                </div>
              </div>
            </button>
          </div>
          <p v-else class="empty-hint">{{ matches.length ? copy.searchEmpty : copy.recentEmpty }}</p>
        </template>

        <template v-else-if="scope === 'guide'">
          <p v-if="!heroPool.length && !activeGuide" class="empty-hint">{{ copy.guideEmptyHeroes }}</p>

          <div class="guide-panel">
            <div class="guide-meta">
              <strong v-if="activeGuide">{{ copy.guideHero(championName(activeGuide.query.champion)) }}</strong>
              <span v-if="guideSource.available" class="source-pill">
                {{ guideSource.regionKind === 'cn' ? copy.guideSourceCn(guideSource.provider, guideSource.version) : guideSource.regionKind === 'global' ? copy.guideSourceGlobal(guideSource.provider, guideSource.version) : guideOrigin(guideSource.regionKind,guideSource.version) }}
              </span>
              <span v-else class="source-pill muted">{{ copy.guideUnavailable }}</span>
              <select v-if="guideSource.available" v-model="rarityFilter" class="rarity-select" :aria-label="mayhemText.qualityFilter">
                <option :value="0">{{ mayhemText.allQualities }}</option>
                <option :value="1">{{ mayhemText.silver }}</option>
                <option :value="4">{{ mayhemText.gold }}</option>
                <option :value="8">{{ mayhemText.prismatic }}</option>
              </select>
              <button v-if="guideSource.available" type="button" class="clear-btn" :disabled="guideBusy" @click="refreshActiveGuide">
                {{ copy.guideRetry }}
              </button>
            </div>
            <p v-if="guideBusy" class="empty-hint">{{ copy.guideLoading }}</p>
            <p v-else-if="guideError" class="guide-err">{{ guideError }}</p>
            <div v-else-if="filteredGuideAugments.length" class="guide-aug-list">
              <article v-for="a in filteredGuideAugments.slice(0, 24)" :key="a.id" class="guide-aug-card">
                <div class="guide-aug-head">
                  <AugmentIcon :id="a.id" :name="a.name" :size="24"/>
                  <span class="tier-tag">{{ tierLabel(a) }}</span>
                  <strong>{{ a.name }}</strong>
                  <small class="rarity-tag">{{ qualityLabel(a) }}</small>
                </div>
                <small class="insight">{{ explain(a, activeGuide?.query.champion ?? 0) }}</small>
                <p class="guide-aug-desc">{{ a.description }}</p>
                <small class="guide-aug-scores">{{ mayhemText.scores(a.performance == null ? '—' : a.performance.toFixed(1), a.popularity == null ? '—' : a.popularity.toFixed(2)) }}</small>
              </article>
            </div>
            <p v-else-if="guideSource.available" class="empty-hint">{{ copy.searchEmpty }}</p>
          </div>
        </template>

        <template v-else>
          <div v-if="filteredAll.length" class="catalog-grid">
            <button
              v-for="item in filteredAll"
              :key="item.id"
              type="button"
              class="catalog-chip"
              :title="insight(item.id,item.name)"
              :class="{ played: !!item.stat, selected: selectedAugmentId === item.id }"
              @click="toggleAugment(item.id)"
            >
              <AugmentIcon :id="item.id" :name="item.name"/>
              <strong>{{ item.name }}</strong>
              <span v-if="item.stat" class="played-tag">{{ copy.pickCount(item.stat.picks) }}</span>
              <small v-if="selectedAugmentId === item.id" class="insight">{{ insight(item.id,item.name) }}</small>
            </button>
          </div>
          <p v-else class="empty-hint">{{ copy.searchEmpty }}</p>
        </template>
      </section>

      <aside class="combo-column">
        <section v-if="matches.length" class="cooccur-block">
          <div class="combo-head">
            <h2>{{ selectedAugmentId != null ? copy.cooccurFiltered(selectedAugmentName) : copy.cooccurTitle }}</h2>
          </div>
          <p class="cooccur-note">{{ copy.cooccurDisclaimer }}</p>
          <div v-if="cooccurrences.length" class="cooccur-list">
            <button
              v-for="pair in cooccurrences"
              :key="`${pair.firstId}:${pair.secondId}`"
              type="button"
              class="cooccur-row"
              @click="toggleAugment(pair.secondId)"
            >
              <span class="cooccur-names">
                <AugmentIcon :id="pair.firstId" :name="pair.firstName"/>
                <span v-if="selectedAugmentId == null">{{ pair.firstName }}</span>
                {{ copy.pair }}
                <AugmentIcon :id="pair.secondId" :name="pair.secondName"/>
                <span>{{ pair.secondName }}</span>
              </span>
              <small class="insight">{{ insight(pair.secondId,pair.secondName,pair.firstId) }}</small>
              <span class="cooccur-meta">{{ copy.pickCount(pair.games) }}</span>
            </button>
          </div>
          <p v-else class="empty-hint">{{ copy.cooccurEmpty }}</p>
        </section>

        <div class="combo-head">
          <h2>{{ selectedAugmentId != null ? copy.comboFiltered(selectedAugmentName, comboMatches.length) : copy.comboTitle }}</h2>
          <button v-if="selectedAugmentId != null" type="button" class="clear-btn" @click="selectedAugmentId = null">
            {{ copy.clearFilter }}
          </button>
        </div>
        <div v-if="comboMatches.length" class="combo-list">
          <article v-for="m in comboMatches" :key="m.gameId" class="combo-card" :class="{ win: m.win, loss: m.win === false }">
            <button type="button" class="combo-top" :aria-label="uiText.playerHistoryNavigation.matchDetails(championName(m.championId), date(m.playedAt))" @click="selectedMatch=m">
              <GameIcon :id="m.championId" :size="32" />
              <span class="combo-meta">
                <strong>{{ championName(m.championId).split('·')[0] }}</strong>
                <span>{{ kda(m) }} · {{ date(m.playedAt) }}</span>
              </span>
              <span v-if="m.win != null" class="result-pill" :class="{ win: m.win }">
                {{ m.win ? uiText.workspace.reviewWin : uiText.workspace.reviewLoss }}
              </span>
              <AppIcon name="chevron" :size="15"/>
            </button>
            <div v-if="recaps.get(m.gameId)?.title || recaps.get(m.gameId)?.synced.length" class="recap">
              <b>{{ recaps.get(m.gameId)?.title }}</b>
              <small v-if="recaps.get(m.gameId)?.synced.length">{{ uiText.hexInsights.synergy }}</small>
              <GameIcon v-for="id in recaps.get(m.gameId)?.synced" :key="id" :id="id" kind="items" :size="18"/>
            </div>
            <div v-if="matchAugments(m).length" class="combo-pills">
              <button
                v-for="aug in matchAugments(m)"
                :key="aug.id"
                type="button"
                class="aug-pill"
                :class="{ active: selectedAugmentId === aug.id }"
                @click="toggleAugment(aug.id)"
              ><AugmentIcon :id="aug.id" :name="aug.name" :size="16"/>{{ aug.name }}</button>
            </div>
          </article>
        </div>
        <p v-else class="empty-hint">{{ selectedAugmentId != null ? copy.noSelection : copy.recentEmpty }}</p>
      </aside>
    </div>
    <HistoryGameDrawer v-if="selectedMatch && player" active :match="selectedMatch" :player="player"
      :connected="connected" @close="selectedMatch=null"/>
  </section>
</template>

<style scoped>
.recap{display:flex;align-items:center;flex-wrap:wrap;gap:6px;font-size:12px;color:var(--lp-brand,var(--accent))}
.insight{display:block;color:var(--accent);line-height:1.5;white-space:normal;overflow-wrap:anywhere}.insight:empty{display:none}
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
  --hx: #593ac2;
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
.hero-stats > div { display: flex; align-items: center; gap: 7px; }
.hero-stats span { font-size: 11.5px; color: var(--lp-ink-2); }
.hero-stats strong { font-size: 15px; font-weight: 700; color: var(--lp-ink); }
.hero-stats strong.accent { color: var(--hx); }
.source-strip { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 10px; }
.source-strip span { font-size: 11px; padding: 2px 8px; border-radius: 6px; background: var(--lp-solid); border: 1px solid var(--lp-line); color: var(--lp-ink-2); }
.hero-picker { padding: 14px 30px 0; }
.hero-chips { display: flex; flex-wrap: wrap; gap: 7px; }
.hero-chip { display: inline-flex; align-items: center; gap: 6px; padding: 5px 9px; border-radius: 8px; border: 1px solid var(--lp-line); background: var(--lp-solid); color: var(--lp-ink); font-size: 12px; cursor: pointer; }
.hero-chip[aria-pressed=true] { border-color: var(--hx); background: var(--hx-soft); color: var(--hx); font-weight: 600; }
.hero-chip small { font-size: 11px; color: var(--lp-ink-2); }
.guide-panel { display: flex; flex-direction: column; gap: 10px; }
.guide-meta { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; }
.source-pill { font-size: 11.5px; padding: 3px 9px; border-radius: 6px; background: var(--hx-soft); color: var(--hx); font-weight: 600; }
.source-pill.muted { background: var(--lp-solid); color: var(--lp-ink-2); border: 1px solid var(--lp-line); font-weight: 500; }
.rarity-select { font: inherit; font-size: 12px; padding: 4px 8px; border-radius: 6px; border: 1px solid var(--lp-line); background: var(--lp-solid); color: var(--lp-ink); }
.guide-err { margin: 0; font-size: 12px; color: var(--lp-enemy); }
.guide-aug-list { display: grid; grid-template-columns: repeat(auto-fill, minmax(240px, 1fr)); gap: 10px; }
.guide-aug-card { padding: 11px 13px; border-radius: 10px; border: 1px solid var(--lp-line); background: var(--lp-solid); display: flex; flex-direction: column; gap: 6px; }
.guide-aug-head { display: flex; align-items: center; gap: 7px; }
.tier-tag { font-size: 11px; font-weight: 700; padding: 1px 6px; border-radius: 4px; background: var(--hx-soft); color: var(--hx); }
.guide-aug-head strong { font-size: 13px; font-weight: 600; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.rarity-tag { margin-left: auto; font-size: 11px; color: var(--lp-ink-2); white-space: nowrap; }
.guide-aug-desc { margin: 0; font-size: 12px; line-height: 1.55; color: var(--lp-ink-2); white-space: pre-line; }
.guide-aug-scores { font-size: 11px; color: var(--lp-ink-2); }
.cooccur-block { margin-bottom: 18px; }
.cooccur-note { margin: -6px 0 10px; font-size: 11px; color: var(--lp-ink-2); }
.cooccur-list { display: flex; flex-direction: column; gap: 6px; }
.cooccur-row .insight{order:3;flex-basis:100%}
.cooccur-row { display: flex; flex-wrap:wrap; align-items: center; justify-content: space-between; gap: 10px; padding: 7px 10px; border-radius: 8px; border: 1px solid var(--lp-line); background: var(--lp-solid); color: var(--lp-ink); font-size: 12px; cursor: pointer; text-align: left; }
.cooccur-row:hover { border-color: var(--hx-border); }
.cooccur-names { display:flex; align-items:center; gap:5px; min-width:0; font-weight:500; }
.cooccur-names > span:not(.augment-icon) { overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }
.cooccur-meta { font-size: 11.5px; color: var(--hx); font-weight: 600; white-space: nowrap; }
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
.aug-card-top strong, .catalog-chip strong { flex:1; }
.aug-card-top strong { font-size: 13px; font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.pick-badge { font-size: 11px; font-weight: 600; color: var(--hx); white-space: nowrap; }
.aug-card-mid { display: flex; align-items: center; gap: 8px; }
.aug-card-mid small { font-size: 11px; color: var(--lp-ink-2); }
.hero-strip { margin-left: 36px; display: flex; align-items: center; gap: 3px; }
.catalog-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(148px, 1fr));
  gap: 7px;
}
.catalog-chip .insight {flex-basis:100%}
.catalog-chip {
  display: flex;
  flex-wrap:wrap;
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
  position: relative;
  padding: 11px 13px;
  border-radius: 10px;
  border: 1px solid var(--lp-line);
  background: var(--lp-solid);
}
.combo-card.win { box-shadow: inset 2px 0 0 var(--lp-ally); }
.combo-card.loss { box-shadow: inset 2px 0 0 var(--lp-enemy); }
.combo-top { width:100%; padding:0; background:none; border:0; color:inherit; text-align:left; cursor:pointer; display: flex; align-items: center; gap: 10px; }
.combo-top::after { content:""; position:absolute; inset:0; border-radius:10px; }
.combo-top:hover::after { box-shadow:inset 0 0 0 1px var(--hx-border); }
.combo-meta + svg { margin-left:auto; }
.combo-top:hover strong { color:var(--hx); }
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
  position:relative;
  display:inline-flex; align-items:center; gap:5px;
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
  .hero-picker { padding-inline:20px; }
}
@media(max-width:1000px) {
  .hero-copy {min-width:0}
  .hextech-body {padding-inline:18px}
  .scope-tabs {flex-wrap:wrap}
}
@media(prefers-reduced-motion:reduce) {
  .hextech-workspace button {transition:none;transform:none}
}
</style>
