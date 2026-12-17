<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue';
import type { Participant } from '../../../bindings/leaguepingo/internal/core/models';
import { playerName } from '../../presentation';
import { uiText } from '../../uiText';
import type { V2Route } from './ActivityRail.vue';
import AppIcon from '../../components/AppIcon.vue';
import GameIcon from '../../components/GameIcon.vue';

const props = defineProps<{
  open: boolean;
  tabs: Participant[];
  stageTag: string;
}>();

const emit = defineEmits<{
  close: [];
  navigate: [route: V2Route];
  selectTab: [key: string];
  searchPlayer: [query: string];
}>();

const copy = uiText.v2;
const inputEl = ref<HTMLInputElement | null>(null);
const boxEl = ref<HTMLElement | null>(null);
const query = ref('');

watch(() => props.open, async (isOpen) => {
  if (isOpen) {
    query.value = '';
    await nextTick();
    inputEl.value?.focus();
  }
});

const routes = computed(() => [
  { id: 'stage' as const, label: `${copy.nav.stage} · ${props.stageTag}` },
  { id: 'archive' as const, label: copy.nav.archive },
  { id: 'hextech' as const, label: copy.nav.hextech },
].filter(item => {
  const q = query.value.trim().toLowerCase();
  return !q || item.label.toLowerCase().includes(q);
}));

const matchedTabs = computed(() => {
  const q = query.value.trim().toLowerCase();
  return props.tabs.filter(p => !q || playerName(p).toLowerCase().includes(q));
});

function submit() {
  const q = query.value.trim();
  if (!q) return;
  if (q.includes('#')) {
    emit('searchPlayer', q);
    emit('close');
    return;
  }
  if (matchedTabs.value.length) {
    emit('selectTab', matchedTabs.value[0]!.key);
    emit('close');
    return;
  }
  if (routes.value.length) {
    emit('navigate', routes.value[0]!.id);
    emit('close');
  }
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') {
    e.preventDefault();
    emit('close');
    return;
  }
  if (e.key === 'Tab' && boxEl.value) {
    const focusables = Array.from(boxEl.value.querySelectorAll<HTMLElement>('input, button'));
    if (!focusables.length) return;
    const first = focusables[0]!;
    const last = focusables[focusables.length - 1]!;
    if (e.shiftKey && document.activeElement === first) {
      e.preventDefault();
      last.focus();
    } else if (!e.shiftKey && document.activeElement === last) {
      e.preventDefault();
      first.focus();
    }
  }
}
</script>

<template>
  <!-- 0ms instant open/close for high-frequency Ctrl+K keyboard command -->
  <div
    v-if="open"
    class="cmd-backdrop"
    role="dialog"
    aria-modal="true"
    :aria-label="copy.nav.searchPlaceholder"
    @click.self="emit('close')"
    @keydown="onKeydown"
  >
    <div ref="boxEl" class="cmd-box">
      <form class="cmd-head" @submit.prevent="submit">
        <AppIcon name="search" :size="15" class="cmd-icon" />
        <input
          ref="inputEl"
          v-model="query"
          type="search"
          class="cmd-input"
          :placeholder="copy.nav.cmdPlaceholder"
          :aria-label="copy.nav.searchPlaceholder"
        />
        <button type="button" class="esc-btn" @click="emit('close')">ESC</button>
      </form>

      <div class="cmd-list">
        <button
          v-if="query.trim().includes('#')"
          class="cmd-item accent"
          @click="submit"
        >
          <AppIcon name="search" :size="14" />
          <span>{{ query.trim() }}</span>
          <small>{{ copy.nav.cmdEnterHint }}</small>
        </button>

        <button
          v-for="r in routes"
          :key="r.id"
          class="cmd-item"
          @click="emit('navigate', r.id); emit('close')"
        >
          <span class="cmd-dot"></span>
          <span>{{ r.label }}</span>
        </button>

        <button
          v-for="p in matchedTabs"
          :key="p.key"
          class="cmd-item"
          @click="emit('selectTab', p.key); emit('close')"
        >
          <GameIcon v-if="p.championId" :id="p.championId" :size="18" />
          <AppIcon v-else name="user" :size="14" />
          <span>{{ playerName(p) }}</span>
        </button>

        <p v-if="!routes.length && !matchedTabs.length && !query.trim().includes('#')" class="cmd-empty">
          {{ copy.nav.cmdEmpty }}
        </p>
      </div>
    </div>
  </div>
</template>

<style scoped>
.cmd-backdrop {
  position: fixed;
  inset: 0;
  z-index: 40;
  display: flex;
  align-items: flex-start;
  justify-content: center;
  padding: 72px 16px 16px;
  background: rgba(4, 7, 10, 0.62);
}
.cmd-box {
  width: 100%;
  max-width: 520px;
  border-radius: 14px;
  overflow: hidden;
  background: var(--lp-solid);
  box-shadow: var(--lp-shadow-float);
}
.cmd-head {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 14px;
  border-bottom: 1px solid var(--lp-line);
}
.cmd-icon {
  color: var(--lp-ally);
  flex: none;
}
.cmd-input {
  flex: 1;
  min-width: 0;
  border: 0;
  background: transparent;
  color: var(--lp-ink);
  font-size: 13.5px;
  outline: none;
}
.esc-btn {
  padding: 2px 7px;
  border: 0;
  border-radius: 5px;
  background: var(--lp-elev);
  color: var(--lp-muted);
  font-family: var(--lp-font-mono);
  font-size: 10.5px;
  cursor: pointer;
}
.cmd-list {
  padding: 6px;
  display: flex;
  flex-direction: column;
  gap: 2px;
  max-height: 320px;
  overflow-y: auto;
}
.cmd-item {
  width: 100%;
  min-height: 36px;
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 6px 10px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: var(--lp-ink-2);
  font-size: 12.5px;
  text-align: left;
  cursor: pointer;
}
.cmd-item:hover,
.cmd-item:focus-visible {
  background: var(--lp-elev);
  color: var(--lp-ink);
}
.cmd-item.accent {
  background: var(--lp-ally-soft);
  color: var(--lp-ally);
  font-weight: 650;
}
.cmd-item small {
  margin-left: auto;
  font-size: 11px;
  color: var(--lp-muted);
}
.cmd-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--lp-ally);
  margin: 0 4px;
}
.cmd-empty {
  padding: 16px;
  margin: 0;
  text-align: center;
  font-size: 12px;
  color: var(--lp-muted);
}
</style>
