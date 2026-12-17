<script setup lang="ts">
import { computed } from 'vue';
import { championSplash } from '../../gameAssets';

const props = withDefaults(defineProps<{
  championId?: number;
  variant?: 'hero' | 'row';
  opacity?: number;
}>(), {
  championId: 0,
  variant: 'row',
  opacity: 0.34,
});

const src = computed(() => championSplash(props.championId));
</script>

<template>
  <div v-if="src" class="lp-splash" :class="variant" aria-hidden="true">
    <img :src="src" alt="" :style="{ opacity: String(opacity) }" />
  </div>
</template>

<style scoped>
.lp-splash {
  position: absolute;
  inset: 0;
  z-index: 0;
  pointer-events: none;
  overflow: hidden;
}
.lp-splash img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  object-position: 68% 20%;
  transform: scale(1.03);
}
/* 5-stop eased mask prevents hard linear gradient banding */
.lp-splash.row img {
  mask-image: linear-gradient(
    90deg,
    rgba(0, 0, 0, 0.03) 0%,
    rgba(0, 0, 0, 0.14) 30%,
    rgba(0, 0, 0, 0.44) 58%,
    rgba(0, 0, 0, 0.78) 82%,
    rgba(0, 0, 0, 0.96) 100%
  );
  -webkit-mask-image: linear-gradient(
    90deg,
    rgba(0, 0, 0, 0.03) 0%,
    rgba(0, 0, 0, 0.14) 30%,
    rgba(0, 0, 0, 0.44) 58%,
    rgba(0, 0, 0, 0.78) 82%,
    rgba(0, 0, 0, 0.96) 100%
  );
}
.lp-splash.hero::after {
  content: '';
  position: absolute;
  inset: 0;
  background:
    linear-gradient(
      180deg,
      rgba(9, 13, 18, 0.14) 0%,
      rgba(9, 13, 18, 0.42) 48%,
      rgba(9, 13, 18, 0.82) 78%,
      var(--lp-bg) 100%
    ),
    linear-gradient(
      90deg,
      var(--lp-bg) 0%,
      rgba(9, 13, 18, 0.72) 28%,
      rgba(9, 13, 18, 0.22) 60%,
      transparent 100%
    );
}
:global([data-lp-theme="light"]) .lp-splash.hero::after {
  background:
    linear-gradient(
      180deg,
      rgba(243, 242, 237, 0.25) 0%,
      rgba(243, 242, 237, 0.62) 52%,
      var(--lp-bg) 100%
    ),
    linear-gradient(
      90deg,
      var(--lp-bg) 0%,
      rgba(243, 242, 237, 0.82) 34%,
      transparent 78%
    );
}
</style>
