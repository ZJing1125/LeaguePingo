<script setup lang="ts">
import { computed } from "vue";
import iconIds from "../assets/game/match-augment-icons.json";
import { uiText } from "../uiText";

const props = withDefaults(defineProps<{ id: number; name?: string; size?: number }>(), { size: 20 });
const label = computed(() => props.name?.trim() || uiText.matchMode.augment(props.id));
const fallback = computed(() => props.name?.trim().replace(/^#\d+$/, "")[0] || uiText.historyFilters.unknownMark);
// Local 16 × 16 sprite, in iconIds order (CommunityDragon cdragon/augments/zh_cn.json).
const position = computed(() => {
  const index = iconIds.indexOf(props.id);
  return index < 0 ? undefined : `${index % 16 * 100 / 15}% ${Math.floor(index / 16) * 100 / 15}%`;
});
</script>

<template>
  <span class="augment-icon" :class="{ sprite: position }" role="img" :aria-label="label" :title="label"
    :style="{ width: size+'px', height: size+'px', fontSize: Math.round(size * .7)+'px', backgroundPosition: position }"
  >{{ position ? '' : fallback }}</span>
</template>

<style scoped>
.augment-icon { display:inline-grid; place-items:center; flex:none; vertical-align:middle; border-radius:20%; background-color:var(--lp-brand-soft,var(--panel)); color:var(--lp-brand,var(--accent)); box-shadow:inset 0 0 0 1px var(--lp-line-hi,var(--border)); line-height:1; }
.sprite { background-color:var(--lp-sprite,var(--muted)); background-image:url("../assets/game/match-augments.webp"); background-size:1600% 1600%; }
</style>
