<script setup lang="ts">
import { computed } from "vue";
import { uiText } from "../uiText";
import { tierName } from "../presentation";
import { rankEmblem } from "../gameAssets";

const props = defineProps<{ tier?: string }>();
// Metallic facet palette: [outerRim, midFacet, gemCore]
const palette: Record<string, [string, string, string]> = {
  IRON:        ["#71717a", "#52525b", "#a1a1aa"],
  BRONZE:      ["#b47349", "#7c4a2b", "#e0a578"],
  SILVER:      ["#94a3b8", "#64748b", "#e2e8f0"],
  GOLD:        ["#eab308", "#a16207", "#fef08a"],
  PLATINUM:    ["#2dd4bf", "#0f766e", "#99f6e4"],
  EMERALD:     ["#10b981", "#047857", "#6ee7b7"],
  DIAMOND:     ["#60a5fa", "#2563eb", "#bfdbfe"],
  MASTER:      ["#c084fc", "#7e22ce", "#f3e8ff"],
  GRANDMASTER: ["#fb7185", "#be123c", "#fecdd3"],
  CHALLENGER:  ["#38bdf8", "#0284c7", "#fef08a"],
};
const key = computed(() => props.tier?.toUpperCase() ?? "");
const colors = computed(() => palette[key.value] ?? null);
</script>
<template>
  <img v-if="rankEmblem(tier)" class="rank-emblem" :src="rankEmblem(tier)" :alt="tierName(tier!)" decoding="async" />
  <span
    v-else-if="colors"
    class="rank-emblem rank-crest"
    role="img"
    :aria-label="tierName(tier!)"
    :style="{ '--c-rim': colors[0], '--c-mid': colors[1], '--c-gem': colors[2] }"
  >
    <svg viewBox="0 0 40 40" aria-hidden="true">
      <!-- Winged metallic crest -->
      <path d="M5 12L12 15V22L6 18L5 12Z" class="wing" />
      <path d="M35 12L28 15V22L34 18L35 12Z" class="wing" />
      <!-- Shield body -->
      <path d="M20 4L31 10V21.5C31 28.2 26.2 33 20 36C13.8 33 9 28.2 9 21.5V10L20 4Z" class="shield-outer" />
      <!-- Right facet shading -->
      <path d="M20 4L31 10V21.5C31 28.2 26.2 33 20 36V4Z" class="shield-shade" />
      <!-- Center faceted gem -->
      <path d="M20 11L25.5 19.5L20 28L14.5 19.5L20 11Z" class="gem-outer" />
      <path d="M20 13.5L23.2 19.5L20 25.5L16.8 19.5L20 13.5Z" class="gem-core" />
    </svg>
  </span>
  <span v-else class="rank-emblem rank-placeholder" role="img" :aria-label="tier === 'NONE' || tier === 'UNRANKED' ? uiText.common.unranked : uiText.rankEmblem.missing">—</span>
</template>
<style scoped>
/* Preserve source cascade and contextual sizing; shared tokens remain global. */
.home-rank>.rank-emblem{width:44px;height:44px;}
.scout-rank .rank-emblem { width: 36px; height: 28px; flex: none; }
.overlay-shell .scout-rank .rank-emblem { height: 22px; width: 30px; }
.rank-emblem { object-fit: contain; }
.rank-crest { display: inline-grid; place-items: center; width: 40px; height: 40px; flex: none; }
.rank-crest svg { width: 100%; height: 100%; display: block; filter: drop-shadow(0 2px 6px rgba(0, 0, 0, 0.28)); }
.rank-crest .wing { fill: color-mix(in srgb, var(--c-rim) 34%, transparent); stroke: var(--c-rim); stroke-width: 1.2; stroke-linejoin: round; }
.rank-crest .shield-outer { fill: color-mix(in srgb, var(--c-mid) 45%, var(--panel, #101827)); stroke: var(--c-rim); stroke-width: 1.6; stroke-linejoin: round; }
.rank-crest .shield-shade { fill: rgba(255, 255, 255, 0.08); }
.rank-crest .gem-outer { fill: color-mix(in srgb, var(--c-rim) 55%, transparent); stroke: var(--c-gem); stroke-width: 1.1; stroke-linejoin: round; }
.rank-crest .gem-core { fill: var(--c-gem); opacity: 0.9; }
.rank-placeholder { display: grid; place-items: center; color: var(--muted); font-size: 20px; opacity: .5; }
.rank-card > .rank-emblem { width: 40px; height: 40px; object-fit: contain; flex: none; }
.scout-card .scout-rank .rank-emblem { width: 36px; height: 28px; }
.overlay-shell .scout-card .scout-rank .rank-emblem { width: 30px; height: 22px; }
.sidebar-identity .rank-emblem {object-fit:contain;flex:none;height:30px;width:34px;}
.overlay-shell .scout-rank .rank-emblem {height:22px;}
</style>
