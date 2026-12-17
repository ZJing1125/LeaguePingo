<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue';
import { Events, Window as HostWindow } from '../../desktop';
import type { ThemePreference } from '../../composables/useTheme';
import { uiText } from '../../uiText';
import AppIcon from '../../components/AppIcon.vue';

defineProps<{
  connected: boolean;
  statusLabel: string;
  themePreference: ThemePreference;
}>();

const emit = defineEmits<{
  theme: [value: ThemePreference];
  companion: [];
}>();

const copy = uiText.v2.common;
const maximised = ref(false);
const stops: (() => void)[] = [];

async function syncMaximised() {
  try { maximised.value = Boolean(await HostWindow.IsMaximised()); } catch { /* ignore */ }
}
function minimise() { void HostWindow.Minimise(); }
async function toggleMax() {
  await HostWindow.ToggleMaximise();
  void syncMaximised();
}
function closeWin() { void HostWindow.Close(); }

onMounted(() => {
  void syncMaximised();
  stops.push(Events.On(Events.Types.Common.WindowMaximise, () => { maximised.value = true; }));
  stops.push(Events.On(Events.Types.Common.WindowUnMaximise, () => { maximised.value = false; }));
  stops.push(Events.On(Events.Types.Common.WindowRestore, () => { void syncMaximised(); }));
});
onUnmounted(() => { stops.forEach(s => s()); });
</script>

<template>
  <header class="v2-chrome" @dblclick.self="toggleMax">
    <div class="chrome-drag-spacer" @dblclick="toggleMax"></div>
    <div class="chrome-controls">
      <span class="conn-pill" :class="{ online: connected }" :title="statusLabel">
        <i class="conn-dot" aria-hidden="true"></i>
        <span>{{ statusLabel }}</span>
      </span>

      <select
        class="theme-chip"
        :aria-label="uiText.common.theme"
        :value="themePreference"
        @change="emit('theme', ($event.target as HTMLSelectElement).value as ThemePreference)"
      >
        <option value="dark">{{ copy.dark }}</option>
        <option value="light">{{ copy.light }}</option>
        <option value="system">{{ copy.system }}</option>
      </select>

      <button
        class="win-btn"
        :title="uiText.common.toggleAssistant"
        :aria-label="uiText.common.toggleAssistant"
        @click="emit('companion')"
      >
        <AppIcon name="panel" :size="15" />
      </button>

      <span class="divider" aria-hidden="true"></span>

      <button class="win-btn" :aria-label="copy.minimise" @click="minimise">
        <AppIcon name="minimise" :size="14" />
      </button>
      <button
        class="win-btn"
        :aria-label="maximised ? copy.restore : copy.maximise"
        @click="toggleMax"
      >
        <AppIcon :name="maximised ? 'restore' : 'maximise'" :size="14" />
      </button>
      <button class="win-btn close" :aria-label="copy.close" @click="closeWin">
        <AppIcon name="close" :size="14" />
      </button>
    </div>
  </header>
</template>

<style scoped>
.v2-chrome {
  height: 38px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 8px 0 16px;
  border-bottom: 1px solid var(--lp-line);
  background: transparent;
  -webkit-app-region: drag;
  flex: none;
  z-index: 10;
}
.chrome-drag-spacer {
  flex: 1;
  height: 100%;
}
.chrome-controls {
  display: flex;
  align-items: center;
  gap: 6px;
  -webkit-app-region: no-drag;
}
.conn-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 9px;
  border-radius: 999px;
  font-size: 11.5px;
  color: var(--lp-muted);
  background: var(--lp-elev);
}
.conn-pill.online {
  color: var(--lp-ink-2);
}
.conn-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--lp-muted);
}
.conn-pill.online .conn-dot {
  background: var(--lp-ally);
}
.theme-chip {
  height: 26px;
  padding: 0 8px;
  border-radius: 6px;
  border: 1px solid var(--lp-line);
  background: var(--lp-solid);
  color: var(--lp-ink-2);
  font-size: 11.5px;
  cursor: pointer;
}
.divider {
  width: 1px;
  height: 14px;
  background: var(--lp-line-hi);
  margin: 0 2px;
}
.win-btn {
  width: 28px;
  height: 26px;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--lp-ink-2);
  display: grid;
  place-items: center;
  cursor: pointer;
  transition: transform 130ms var(--lp-ease-out), background-color 130ms ease, color 130ms ease;
}
.win-btn:hover {
  background: var(--lp-elev);
  color: var(--lp-ink);
}
.win-btn:active {
  transform: scale(0.95);
}
.win-btn.close:hover {
  background: var(--lp-enemy-soft);
  color: var(--lp-enemy);
}
</style>
