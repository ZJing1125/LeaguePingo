<script setup lang="ts">
import { computed } from "vue";
import { uiText } from "../uiText";
import { tierName } from "../presentation";
import { rankEmblem } from "../gameAssets";

const props = defineProps<{ tier?: string }>();
const palette: Record<string, [string, string]> = {
  IRON: ["#6e737b", "#9ca3af"],
  BRONZE: ["#8c5a3c", "#c88a5b"],
  SILVER: ["#788799", "#cbd5e1"],
  GOLD: ["#b48324", "#f2ca63"],
  PLATINUM: ["#1d8a8e", "#5eead4"],
  EMERALD: ["#0d8a5f", "#34d399"],
  DIAMOND: ["#3b6fd8", "#7dd3fc"],
  MASTER: ["#7e3af2", "#c084fc"],
  GRANDMASTER: ["#c83745", "#fb7185"],
  CHALLENGER: ["#0ea5e9", "#fde047"],
};
const key = computed(() => props.tier?.toUpperCase() ?? "");
const colors = computed(() => palette[key.value] ?? null);
const shortChar = computed(() => (colors.value && props.tier ? tierName(props.tier).slice(0, 1) : ""));
</script>
<template>
  <img v-if="rankEmblem(tier)" class="rank-emblem" :src="rankEmblem(tier)" :alt="tierName(tier!)" decoding="async" />
  <span
    v-else-if="colors"
    class="rank-emblem rank-crest"
    role="img"
    :aria-label="tierName(tier!)"
    :style="{ '--crest-a': colors[0], '--crest-b': colors[1] }"
  >
    <svg viewBox="0 0 36 36" aria-hidden="true">
      <path d="M18 3L31 9.5V19.5C31 26.8 25.3 31.6 18 34C10.7 31.6 5 26.8 5 19.5V9.5L18 3Z" class="crest-bg" />
      <path d="M18 6.5L27.8 11.4V19.2C27.8 24.8 23.4 28.6 18 30.6C12.6 28.6 8.2 24.8 8.2 19.2V11.4L18 6.5Z" class="crest-inner" />
    </svg>
    <b>{{ shortChar }}</b>
  </span>
  <span v-else class="rank-emblem rank-placeholder" role="img" :aria-label="tier === 'NONE' || tier === 'UNRANKED' ? uiText.common.unranked : uiText.rankEmblem.missing">—</span>
</template>
<style scoped>
/* Preserve source cascade and contextual sizing; shared tokens remain global. */
.home-rank>.rank-emblem{width:44px;height:44px;}
.scout-rank .rank-emblem { width: 36px; height: 28px; flex: none; }
.overlay-shell .scout-rank .rank-emblem { height: 22px; width: 30px; }
.rank-emblem { object-fit: contain; }
.rank-crest { position: relative; display: inline-grid; place-items: center; width: 38px; height: 38px; flex: none; }
.rank-crest svg { width: 100%; height: 100%; display: block; }
.rank-crest .crest-bg { fill: color-mix(in srgb, var(--crest-a) 26%, transparent); stroke: var(--crest-b); stroke-width: 1.5; }
.rank-crest .crest-inner { fill: color-mix(in srgb, var(--crest-b) 18%, transparent); stroke: color-mix(in srgb, var(--crest-b) 55%, transparent); stroke-width: 1; }
.rank-crest b { position: absolute; font-size: 13px; font-weight: 700; color: var(--crest-b); line-height: 1; }
.rank-placeholder { display: grid; place-items: center; color: var(--muted); font-size: 20px; opacity: .5; }
.rank-card > .rank-emblem { width: 40px; height: 40px; object-fit: contain; flex: none; }
.scout-card .scout-rank .rank-emblem { width: 36px; height: 28px; }
.overlay-shell .scout-card .scout-rank .rank-emblem { width: 30px; height: 22px; }
.sidebar-identity .rank-emblem {object-fit:contain;flex:none;height:30px;width:34px;}
.overlay-shell .scout-rank .rank-emblem {height:22px;}
</style>
