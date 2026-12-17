<script setup lang="ts">
import { computed, ref } from 'vue';
import type { Augment, State as GuideState } from '../../../bindings/leaguepingo/internal/guides/models';
import { uiText } from '../../uiText';
import AppIcon from '../../components/AppIcon.vue';

const props = defineProps<{
  guide: GuideState | null;
}>();

const t = uiText.v2;
const query = ref('');
const rarityFilter = ref<'all' | 'prismatic' | 'gold' | 'silver'>('all');

const augments = computed<Augment[]>(() => {
  const g = props.guide?.matchup ?? props.guide?.base;
  return g?.augments ?? [];
});

function rarityKey(r: number): 'prismatic' | 'gold' | 'silver' {
  if (r >= 3) return 'prismatic';
  if (r === 2) return 'gold';
  return 'silver';
}

function rarityLabel(r: number): string {
  const k = rarityKey(r);
  if (k === 'prismatic') return t.hextech.prismatic;
  if (k === 'gold') return t.hextech.gold;
  return t.hextech.silver;
}

const filtered = computed(() => {
  const q = query.value.trim().toLowerCase();
  return augments.value.filter(a => {
    if (rarityFilter.value !== 'all' && rarityKey(a.rarity) !== rarityFilter.value) return false;
    if (!q) return true;
    return a.name.toLowerCase().includes(q) || a.description.toLowerCase().includes(q);
  });
});
</script>

<template>
  <section class="v2-hextech">
    <header class="v2-hex-head">
      <div>
        <h1 class="v2-hex-title">{{ t.hextech.title }}</h1>
        <p class="v2-hex-sub">{{ t.hextech.subtitle }}</p>
      </div>
    </header>

    <div class="v2-hex-notice">
      <AppIcon name="shield" :size="15" />
      <span>{{ t.hextech.liveNotice }}</span>
    </div>

    <div class="v2-hex-controls">
      <input
        v-model="query"
        type="text"
        class="v2-hex-search"
        :placeholder="t.hextech.searchPlaceholder"
      />
      <div class="v2-hex-filters">
        <button
          v-for="item in ([
            ['all', t.hextech.allRarities],
            ['prismatic', t.hextech.prismatic],
            ['gold', t.hextech.gold],
            ['silver', t.hextech.silver],
          ] as const)"
          :key="item[0]"
          type="button"
          class="v2-chip"
          :class="{ 'is-active': rarityFilter === item[0] }"
          @click="rarityFilter = item[0]"
        >
          {{ item[1] }}
        </button>
      </div>
    </div>

    <div v-if="filtered.length" class="v2-hex-grid">
      <article
        v-for="aug in filtered"
        :key="aug.id"
        class="v2-aug-card"
        :data-rarity="rarityKey(aug.rarity)"
      >
        <div class="v2-aug-top">
          <span class="v2-aug-name">{{ aug.name }}</span>
          <span class="v2-aug-rarity" :data-rarity="rarityKey(aug.rarity)">{{ rarityLabel(aug.rarity) }}</span>
        </div>
        <p class="v2-aug-desc">{{ aug.description }}</p>
      </article>
    </div>
    <div v-else class="v2-hex-empty">
      {{ t.hextech.noMatch }}
    </div>
  </section>
</template>

<style scoped>
.v2-hextech {
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding: 18px 20px 28px;
}

.v2-hex-title { margin: 0; font-size: 20px; font-weight: 650; color: var(--lp-ink-1); }
.v2-hex-sub { margin: 4px 0 0; font-size: 13px; color: var(--lp-ink-2); }

.v2-hex-notice {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 14px;
  border-radius: var(--lp-radius-md);
  background: var(--lp-accent-soft);
  border: 1px solid var(--lp-accent-border);
  color: var(--lp-accent-ink);
  font-size: 12.5px;
}

.v2-hex-controls {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.v2-hex-search {
  flex: 1 1 260px;
  max-width: 420px;
  padding: 8px 12px;
  border-radius: var(--lp-radius-md);
  border: 1px solid var(--lp-border-1);
  background: var(--lp-surface);
  color: var(--lp-ink-1);
  font-size: 13px;
}

.v2-hex-filters { display: flex; gap: 6px; }
.v2-chip {
  padding: 5px 11px;
  border-radius: 999px;
  border: 1px solid var(--lp-border-1);
  background: var(--lp-surface);
  color: var(--lp-ink-2);
  font-size: 12px;
  cursor: pointer;
}
.v2-chip.is-active {
  background: var(--lp-accent-soft);
  border-color: var(--lp-accent-border);
  color: var(--lp-accent-ink);
  font-weight: 600;
}

.v2-hex-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 12px;
}

.v2-aug-card {
  border-radius: var(--lp-radius-lg);
  background: var(--lp-surface);
  box-shadow: var(--lp-ring-surface);
  padding: 14px 16px;
  display: flex;
  flex-direction: column;
  gap: 8px;
  border-top: 2px solid var(--lp-border-2);
}
.v2-aug-card[data-rarity='prismatic'] { border-top-color: var(--lp-accent); }
.v2-aug-card[data-rarity='gold'] { border-top-color: var(--lp-warning); }

.v2-aug-top { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
.v2-aug-name { font-size: 14px; font-weight: 600; color: var(--lp-ink-1); }
.v2-aug-rarity {
  font-size: 11px;
  font-weight: 600;
  padding: 2px 8px;
  border-radius: 999px;
  background: var(--lp-surface-2);
  color: var(--lp-ink-2);
}
.v2-aug-rarity[data-rarity='prismatic'] { background: var(--lp-accent-soft); color: var(--lp-accent-ink); }
.v2-aug-rarity[data-rarity='gold'] { background: var(--lp-warning-soft); color: var(--lp-warning); }
.v2-aug-desc { margin: 0; font-size: 12.5px; color: var(--lp-ink-2); line-height: 1.5; }

.v2-hex-empty {
  padding: 36px 16px;
  text-align: center;
  border-radius: var(--lp-radius-lg);
  background: var(--lp-surface);
  color: var(--lp-ink-3);
  font-size: 13px;
}
</style>
