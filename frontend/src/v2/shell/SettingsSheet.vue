<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import * as Service from '../../apiClient';
import { Window as HostWindow } from '../../desktop';
import { readCaptionRows, saveCaptionRows } from '../../design/captionPreferences';
import { FORMAL_HOTKEY_POLICY } from '../../design/tokens';
import type { ThemePreference } from '../../composables/useTheme';
import { errorMessage } from '../../presentation';
import { uiText } from '../../uiText';

export type SettingsTab = 'appearance' | 'hud' | 'auto' | 'diagnostics';

const props = defineProps<{
  open: boolean;
  initialTab: SettingsTab;
  themePreference: ThemePreference;
}>();

const emit = defineEmits<{
  close: [];
  theme: [value: ThemePreference];
}>();

const copy = uiText.v2;
const tab = ref<SettingsTab>('appearance');
const loading = ref(false);
const saving = ref(false);
const statusMsg = ref('');
const errorMsg = ref('');

// Draft states (strictly separated from persisted values)
const holdKey = ref('Backquote');
const holdEnabled = ref(true);
const sidebarEnabled = ref(true);
const guidesEnabled = ref(true);
const captionResource = ref(true);
const captionItem = ref(true);

const autoAccept = ref(false);
const autoAcceptDelay = ref(2);
const autoReturn = ref(false);
const autoQueue = ref(false);
const autoSkipHonor = ref(false);
const autoBrief = ref(false);

const appVersion = ref('');
const hostDiag = ref<Record<string, unknown> | null>(null);

const hotkeyConflict = computed(() => FORMAL_HOTKEY_POLICY.conflictMessage(holdKey.value));

async function loadAll() {
  loading.value = true;
  errorMsg.value = '';
  statusMsg.value = '';
  const rows = readCaptionRows();
  captionResource.value = rows.resource;
  captionItem.value = rows.item;
  try {
    const [info, host] = await Promise.all([
      Service.Info(),
      HostWindow.HostStatus().catch(() => null),
    ]);
    appVersion.value = info.version || '';
    holdKey.value = info.holdKey || 'Backquote';
    holdEnabled.value = Boolean(info.holdEnabled);
    sidebarEnabled.value = Boolean(info.sidebarEnabled);
    guidesEnabled.value = Boolean(info.guidesEnabled);
    autoAccept.value = Boolean(info.autoAcceptEnabled);
    autoAcceptDelay.value = info.autoAcceptDelay ?? 2;
    autoReturn.value = Boolean(info.autoReturnEnabled);
    autoQueue.value = Boolean(info.autoQueueEnabled);
    autoSkipHonor.value = Boolean(info.autoSkipHonor);
    autoBrief.value = Boolean(info.autoAnalysisBrief);
    hostDiag.value = (host as Record<string, unknown> | null) ?? null;
  } catch (err) {
    errorMsg.value = errorMessage(err);
  } finally {
    loading.value = false;
  }
}

watch(() => props.open, (isOpen) => {
  if (isOpen) {
    tab.value = props.initialTab;
    void loadAll();
  }
});

async function saveHudSettings() {
  saving.value = true;
  errorMsg.value = '';
  statusMsg.value = '';
  try {
    saveCaptionRows({ resource: captionResource.value, item: captionItem.value });
    await Service.ConfigureHold(holdEnabled.value, holdKey.value);
    await Service.ConfigureCompanion(sidebarEnabled.value, false, 324);
    await Service.ConfigureGuides(guidesEnabled.value);
    statusMsg.value = copy.common.saved;
  } catch (err) {
    errorMsg.value = errorMessage(err);
  } finally {
    saving.value = false;
  }
}

async function saveAutoSettings() {
  saving.value = true;
  errorMsg.value = '';
  statusMsg.value = '';
  try {
    await Service.ConfigureAutoAccept(autoAccept.value, autoAcceptDelay.value);
    await Service.ConfigurePostGame(autoReturn.value, autoQueue.value, 5, autoSkipHonor.value);
    await Service.ConfigureAnalysisBrief(autoBrief.value, 'allies', true);
    statusMsg.value = copy.common.saved;
  } catch (err) {
    errorMsg.value = errorMessage(err);
  } finally {
    saving.value = false;
  }
}

async function exportDiagnostics() {
  try {
    await Service.ExportDiagnostics();
    statusMsg.value = copy.common.saved;
  } catch (err) {
    errorMsg.value = errorMessage(err);
  }
}
</script>

<template>
  <div
    v-if="open"
    class="sheet-backdrop"
    role="dialog"
    aria-modal="true"
    :aria-label="copy.settings.title"
    @click.self="emit('close')"
    @keydown.esc.prevent="emit('close')"
  >
    <section class="sheet-panel">
      <header class="sheet-head">
        <h2>{{ copy.settings.title }}</h2>
        <button class="sheet-close" :aria-label="copy.common.close" @click="emit('close')">×</button>
      </header>

      <div class="sheet-tabs" role="tablist">
        <button
          v-for="[id, label] in ([
            ['appearance', copy.settings.tabAppearance],
            ['hud', copy.settings.tabHud],
            ['auto', copy.settings.tabAuto],
            ['diagnostics', copy.settings.tabDiagnostics],
          ] as const)"
          :key="id"
          role="tab"
          :aria-selected="tab === id"
          class="tab-btn"
          @click="tab = id; statusMsg = ''; errorMsg = ''"
        >{{ label }}</button>
      </div>

      <div class="sheet-body" :aria-busy="loading">
        <p v-if="errorMsg" class="banner error" role="alert">{{ errorMsg }}</p>
        <p v-if="statusMsg" class="banner ok" role="status">{{ statusMsg }}</p>

        <div v-if="tab === 'appearance'" class="group">
          <div class="theme-cards">
            <button
              v-for="[val, label] in ([
                ['dark', copy.common.dark],
                ['light', copy.common.light],
                ['system', copy.common.system],
              ] as const)"
              :key="val"
              class="theme-card"
              :aria-pressed="themePreference === val"
              @click="emit('theme', val)"
            >
              <span class="swatch" :data-mode="val"></span>
              <strong>{{ label }}</strong>
            </button>
          </div>
        </div>

        <div v-else-if="tab === 'hud'" class="group">
          <div class="card">
            <h3>{{ copy.settings.hotkeyTitle }}</h3>
            <p class="hint">{{ copy.settings.hotkeyHelp }}</p>
            <div class="row">
              <label class="check">
                <input v-model="holdEnabled" type="checkbox" :disabled="loading || saving" />
                <span>{{ uiText.settingsPanel.holdEnabled }}</span>
              </label>
              <select v-model="holdKey" class="select" :disabled="loading || saving">
                <option value="Backquote">~</option>
                <option value="F8">F8</option>
                <option value="F9">F9</option>
                <option value="F10">F10</option>
                <option value="Space">Space</option>
              </select>
            </div>
            <p v-if="hotkeyConflict" class="banner warn">{{ hotkeyConflict }}</p>
          </div>

          <div class="card">
            <h3>{{ copy.settings.captionSlotsTitle }}</h3>
            <p class="hint">{{ copy.settings.captionSlotsHelp }}</p>
            <label class="check">
              <input v-model="captionResource" type="checkbox" :disabled="loading || saving" />
              <span>{{ copy.settings.slotResource }}</span>
            </label>
            <label class="check">
              <input v-model="captionItem" type="checkbox" :disabled="loading || saving" />
              <span>{{ copy.settings.slotItem }}</span>
            </label>
          </div>

          <div class="card">
            <h3>{{ copy.settings.sidebarTitle }}</h3>
            <label class="check">
              <input v-model="sidebarEnabled" type="checkbox" :disabled="loading || saving" />
              <span>{{ copy.settings.sidebarEnable }}</span>
            </label>
            <label class="check">
              <input v-model="guidesEnabled" type="checkbox" :disabled="loading || saving" />
              <span>{{ copy.settings.guidesEnable }}</span>
            </label>
          </div>

          <div class="actions">
            <button class="primary" :disabled="loading || saving" @click="saveHudSettings">
              {{ saving ? copy.common.saving : copy.common.save }}
            </button>
          </div>
        </div>

        <div v-else-if="tab === 'auto'" class="group">
          <p class="hint">{{ copy.auto.subtitle }}</p>
          <div class="card">
            <label class="check">
              <input v-model="autoAccept" type="checkbox" :disabled="loading || saving" />
              <span><strong>{{ copy.auto.accept }}</strong> · {{ copy.auto.acceptDesc }}</span>
            </label>
            <label class="check">
              <input v-model="autoReturn" type="checkbox" :disabled="loading || saving" />
              <span><strong>{{ copy.auto.returnRoom }}</strong> · {{ copy.auto.returnDesc }}</span>
            </label>
            <label class="check">
              <input v-model="autoQueue" type="checkbox" :disabled="loading || saving" />
              <span><strong>{{ copy.auto.queue }}</strong> · {{ copy.auto.queueDesc }}</span>
            </label>
            <label class="check">
              <input v-model="autoBrief" type="checkbox" :disabled="loading || saving" />
              <span><strong>{{ copy.auto.brief }}</strong> · {{ copy.auto.briefDesc }}</span>
            </label>
          </div>
          <div class="actions">
            <button class="primary" :disabled="loading || saving" @click="saveAutoSettings">
              {{ saving ? copy.common.saving : copy.common.save }}
            </button>
          </div>
        </div>

        <div v-else class="group">
          <div class="card">
            <h3>{{ copy.settings.hostAccessTitle }}</h3>
            <div class="kv">
              <span>{{ copy.brand }}</span>
              <strong>{{ appVersion || copy.common.pending }}</strong>
            </div>
            <div class="kv">
              <span>{{ uiText.settingsPanel.hostSelf }}</span>
              <strong>{{ uiText.settingsPanel.elevation(String(hostDiag?.selfElevation ?? '')) }}</strong>
            </div>
            <div class="kv">
              <span>{{ uiText.settingsPanel.hostClient }}</span>
              <strong>{{ hostDiag?.clientAvailable ? copy.common.connected : copy.common.pending }}</strong>
            </div>
          </div>
          <div class="actions">
            <button class="secondary" @click="exportDiagnostics">{{ copy.settings.exportDiag }}</button>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>

<style scoped>
.sheet-backdrop {
  position: fixed;
  inset: 0;
  z-index: 45;
  display: flex;
  justify-content: flex-end;
  background: rgba(4, 7, 10, 0.56);
}
.sheet-panel {
  width: min(500px, 92vw);
  height: 100%;
  background: var(--lp-solid);
  border-left: 1px solid var(--lp-line-hi);
  display: flex;
  flex-direction: column;
  animation: sheet-in 220ms var(--lp-ease-drawer) both;
}
@keyframes sheet-in {
  from { opacity: 0; transform: translateX(24px); }
  to { opacity: 1; transform: translateX(0); }
}
.sheet-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 20px 12px;
  border-bottom: 1px solid var(--lp-line);
}
.sheet-head h2 {
  margin: 0;
  font-size: 16px;
  font-weight: 800;
  letter-spacing: -0.01em;
}
.sheet-close {
  width: 28px;
  height: 28px;
  border: 0;
  border-radius: 7px;
  background: var(--lp-elev);
  color: var(--lp-ink-2);
  font-size: 16px;
  cursor: pointer;
}
.sheet-tabs {
  display: flex;
  gap: 4px;
  padding: 10px 16px;
  border-bottom: 1px solid var(--lp-line);
  overflow-x: auto;
}
.tab-btn {
  padding: 6px 11px;
  border: 0;
  border-radius: 7px;
  background: transparent;
  color: var(--lp-muted);
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
  cursor: pointer;
}
.tab-btn[aria-selected="true"] {
  background: var(--lp-ally-soft);
  color: var(--lp-ally);
}
.sheet-body {
  flex: 1;
  overflow-y: auto;
  padding: 16px 20px 24px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.group {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.card {
  padding: 14px;
  border-radius: 12px;
  background: var(--lp-elev);
  box-shadow: var(--lp-shadow-ring);
  display: flex;
  flex-direction: column;
  gap: 9px;
}
.card h3 {
  margin: 0;
  font-size: 13px;
  font-weight: 750;
}
.hint {
  margin: 0;
  font-size: 12px;
  color: var(--lp-muted);
  max-width: 65ch;
}
.row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}
.check {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12.5px;
  color: var(--lp-ink-2);
  cursor: pointer;
}
.check input {
  accent-color: var(--lp-ally);
}
.select {
  height: 30px;
  padding: 0 8px;
  border-radius: 7px;
  border: 1px solid var(--lp-line-hi);
  background: var(--lp-solid);
  color: var(--lp-ink);
  font-size: 12px;
}
.theme-cards {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 10px;
}
.theme-card {
  padding: 12px;
  border-radius: 10px;
  border: 1px solid transparent;
  box-shadow: var(--lp-shadow-ring);
  background: var(--lp-elev);
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  cursor: pointer;
}
.theme-card[aria-pressed="true"] {
  background: var(--lp-ally-soft);
  box-shadow: 0 0 0 1.5px var(--lp-ally);
  color: var(--lp-ally);
}
.swatch {
  width: 100%;
  height: 34px;
  border-radius: 6px;
  border: 1px solid var(--lp-line-hi);
}
.swatch[data-mode="dark"] { background: linear-gradient(135deg, #090d12, #13252a); }
.swatch[data-mode="light"] { background: linear-gradient(135deg, #f3f2ed, #ffffff); }
.swatch[data-mode="system"] { background: linear-gradient(135deg, #090d12 50%, #f3f2ed 50%); }
.kv {
  display: flex;
  justify-content: space-between;
  font-size: 12.5px;
  padding: 4px 0;
  border-bottom: 1px solid var(--lp-line);
}
.kv:last-child { border-bottom: 0; }
.kv span { color: var(--lp-muted); }
.banner {
  margin: 0;
  padding: 8px 11px;
  border-radius: 8px;
  font-size: 12px;
}
.banner.ok { background: var(--lp-ally-soft); color: var(--lp-ally); }
.banner.warn { background: var(--lp-gold-soft); color: var(--lp-gold); }
.banner.error { background: var(--lp-enemy-soft); color: var(--lp-enemy); }
.actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
.primary,
.secondary {
  height: 34px;
  padding: 0 16px;
  border-radius: 8px;
  font-size: 12.5px;
  font-weight: 700;
  cursor: pointer;
  border: 0;
  transition: transform 130ms var(--lp-ease-out);
}
.primary:active,
.secondary:active { transform: scale(0.97); }
.primary {
  background: var(--lp-ally);
  color: var(--lp-ally-ink);
}
.secondary {
  background: var(--lp-elev);
  color: var(--lp-ink);
  box-shadow: var(--lp-shadow-ring);
}
</style>
