<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue';
import { Events, Window } from '../desktop';
import { hostBridge } from '../hostBridge';
import { readHostDiagnostics, type HostDiagnostics } from '../hostDiagnostics';
import { errorMessage } from '../presentation';
import { uiText } from '../uiText';

defineProps<{ shortcutAvailable?: boolean }>();
const supported = !!hostBridge();
const status = ref<HostDiagnostics | null>(null), error = ref('');
let alive = true, sleeping = false, busy = false, version = 0, context = '';
let timer: ReturnType<typeof setInterval> | undefined;
const stops: (() => void)[] = [];
function invalidate() { version++; status.value = null; error.value = ''; }
async function refresh() {
  if (!supported || !alive || sleeping || document.hidden || busy) return;
  busy = true;
  const revision = version;
  try {
    const value = readHostDiagnostics(await Window.HostStatus());
    if (alive && revision === version) { status.value = value; error.value = ''; }
  } catch (reason) {
    if (alive && revision === version) { status.value = null; error.value = errorMessage(reason); }
  } finally { busy = false; }
}
function visibility() {
  clearInterval(timer); timer = undefined;
  if (sleeping || document.hidden) { invalidate(); return; }
  void refresh(); timer = setInterval(() => void refresh(), 5000);
}
onMounted(() => {
  if (!supported) return;
  document.addEventListener('visibilitychange', visibility);
  stops.push(Events.On('leaguepingo:sleep', event => { sleeping = event.data === true; visibility(); }));
  stops.push(Events.On('leaguepingo:snapshot', event => {
    const s = event.data as { connectionId?: number; gameId?: number; connected?: boolean; phase?: string };
    const key = `${s.connectionId}:${s.gameId}:${s.connected}:${s.phase}`;
    if (context !== key) { context = key; invalidate(); void refresh(); }
  }));
  visibility();
});
onUnmounted(() => { alive = false; invalidate(); clearInterval(timer); stops.forEach(stop => stop()); document.removeEventListener('visibilitychange', visibility); });
defineExpose({ refresh });
</script>
<template>
  <section v-if="supported" class="host-diagnostics" :aria-label="uiText.settingsPanel.hostDiagnostics">
    <h2>{{ uiText.settingsPanel.hostDiagnostics }}</h2>
    <dl>
      <div><dt>{{ uiText.settingsPanel.hostSelf }}</dt><dd>{{ uiText.settingsPanel.elevation(status?.access.self) }}</dd></div>
      <div><dt>{{ uiText.settingsPanel.hostClient }}</dt><dd>{{ uiText.settingsPanel.hostTarget(status?.state, status?.clientAvailable, status?.access.client) }}</dd></div>
      <div><dt>{{ uiText.settingsPanel.hostGame }}</dt><dd>{{ status?.stage === 'pregame' ? uiText.settingsPanel.gameNotStarted : uiText.settingsPanel.hostTarget(status?.state, status?.gameAvailable, status?.access.game) }}</dd></div>
      <div><dt>{{ uiText.settingsPanel.hostHold }}</dt><dd>{{ status ? status.holdAvailable ? uiText.settingsPanel.listenerStarted : uiText.settingsPanel.listenerStopped : uiText.settingsPanel.hostPending }}</dd></div>
      <div><dt>{{ uiText.settingsPanel.hostShortcut }}</dt><dd>{{ shortcutAvailable === undefined ? uiText.settingsPanel.hostPending : shortcutAvailable ? uiText.settingsPanel.shortcutRegistered : uiText.settingsPanel.shortcutUnregistered }}</dd></div>
    </dl>
    <p v-if="status?.access.elevationMismatch" class="quality-warning" role="status">{{ uiText.settingsPanel.elevationMismatch }}</p>
    <p v-else-if="status?.stage === 'game' && status.state === 'observed' && !status.gameAvailable" class="muted" role="status">{{ uiText.settingsPanel.gameUnconfirmed }}</p>
    <p v-if="error" class="quality-warning" role="status">{{ error }}</p>
  </section>
</template>
<style scoped>
.host-diagnostics { margin: 18px 0; }
dl { margin: 10px 0 0; display: grid; gap: 8px; }
dl > div { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1.5fr); gap: 16px; align-items: baseline; }
dt { color: var(--muted); }
dd { margin: 0; text-align: right; overflow-wrap: anywhere; }
p { margin: 10px 0 0; }
</style>
