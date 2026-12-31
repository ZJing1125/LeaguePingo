<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import * as Service from "../apiClient";
import type { AppInfo, OverlayState } from "../../bindings/leaguepingo/models";
import { errorMessage } from "../presentation";
import { applyBriefConfiguration, useAutomation } from "../composables/useAutomation";
import { workspaceEnabled } from "../design/workspace";
import { readCaptionRows, readCaptionSlotPrefs, readPersonalRiskPref, saveCaptionRows, saveCaptionSlotPrefs, savePersonalRiskPref, type CaptionSlotPin } from "../design/captionPreferences";
import { defaultMatchupCoachingPrefs, useCoachingDraft } from "../design/matchupCoachingPolicy";
import { hostBridge } from "../hostBridge";
import ExperimentalBadge from "./ExperimentalBadge.vue";
import { uiText } from "../uiText";
import {applyAnalysisBrief} from "../analysisBriefState";

defineProps<{ overlayState?: OverlayState | null }>();
const emit = defineEmits<{ settings: [] }>();
const fixedWidth = workspaceEnabled();
const resident = !!hostBridge() && new URLSearchParams(location.search).get('resident') === '1';
const tab = ref<'flow' | 'overlay' | 'hotkeys'>('flow');
const tabs = [
  { id: 'flow' as const, label: uiText.settingsPanel.assistTabs.flow },
  { id: 'overlay' as const, label: uiText.settingsPanel.assistTabs.overlay },
  { id: 'hotkeys' as const, label: uiText.settingsPanel.assistTabs.hotkeys },
];
const info = ref<AppInfo | null>(null);
const busy = ref(false);
const loading = ref(true);
const unavailable = computed(() => loading.value || busy.value || !info.value);
const text = uiText.automationState;
const message = ref("");
const error = ref("");
const acceptEnabled = ref(false), acceptDelay = ref(1);
const briefEnabled = ref(false), briefAudience = ref("team"), briefSelf = ref(true), briefPreview = ref("");
const skipHonor = ref(false), returnEnabled = ref(false), queueEnabled = ref(false), queueDelay = ref(10);
const rows = ref(resident ? readCaptionRows() : { resource: true, item: true });
const savedRows = ref({ ...rows.value });
const personalRisk = ref(resident ? readPersonalRiskPref() : true);
const savedPersonalRisk = ref(personalRisk.value);
const slotPrefs = ref(resident ? readCaptionSlotPrefs() : { slot1: 'auto' as CaptionSlotPin, slot2: 'auto' as CaptionSlotPin });
const savedSlotPrefs = ref({ ...slotPrefs.value });
const slotPinOptions: { value: CaptionSlotPin; label: string }[] = [
  { value: 'auto', label: uiText.captionPreferences.pins.auto },
  { value: 'resource', label: uiText.captionPreferences.pins.resource },
  { value: 'threat', label: uiText.captionPreferences.pins.threat },
  { value: 'item', label: uiText.captionPreferences.pins.item },
  { value: 'off', label: uiText.captionPreferences.pins.off },
];
const holdEnabled = ref(true), holdKey = ref("Backquote"), shortcut = ref("Ctrl+Shift+P");
const sidebarEnabled = ref(true), previewEnabled = ref(true), sidebarWidth = ref(320);
const guidesEnabled = ref(true);
const { draft: coachingPrefs, current: savedCoachingPrefs, commit: saveCoaching } = useCoachingDraft();
const live = useAutomation();
async function muteBrief() {try {applyAnalysisBrief(await Service.MuteAnalysisBrief());} catch(reason) {error.value=errorMessage(reason);} }
const { acceptText, postText, acceptVisible, postVisible, accept, post, skipAccept, cancelPost, error: liveError, activeCount, warning } = live;

type AutomationDraft = {
  briefEnabled: boolean;
  briefAudience: string;
  briefSelf: boolean;
  acceptEnabled: boolean;
  acceptDelay: number;
  skipHonor: boolean;
  returnEnabled: boolean;
  queueEnabled: boolean;
  queueDelay: number;
};

function apply(next: AppInfo) {
  info.value = next;
  applyBriefConfiguration(next);
  briefEnabled.value = next.autoAnalysisBrief ?? false;
  briefAudience.value = next.analysisAudience ?? 'team';
  briefSelf.value = next.analysisIncludeSelf ?? true;
  acceptEnabled.value = next.autoAcceptEnabled ?? false;
  acceptDelay.value = next.autoAcceptDelay ?? 1;
  skipHonor.value = next.autoSkipHonor ?? false;
  returnEnabled.value = next.autoReturnEnabled ?? false;
  queueEnabled.value = next.autoQueueEnabled ?? false;
  queueDelay.value = next.autoQueueDelay ?? 10;
  shortcut.value = next.shortcut;
  holdEnabled.value = next.holdEnabled ?? true;
  holdKey.value = next.holdKey || 'Backquote';
  sidebarEnabled.value = next.sidebarEnabled ?? true;
  previewEnabled.value = next.previewEnabled ?? true;
  sidebarWidth.value = next.sidebarWidth || 320;
  guidesEnabled.value = next.guidesEnabled ?? true;
}
function currentDraft(): AutomationDraft {
  return {
    briefEnabled: briefEnabled.value, briefAudience: briefAudience.value, briefSelf: briefSelf.value,
    acceptEnabled: acceptEnabled.value,
    acceptDelay: acceptDelay.value,
    skipHonor: skipHonor.value,
    returnEnabled: returnEnabled.value,
    queueEnabled: queueEnabled.value,
    queueDelay: queueDelay.value,
  };
}
function acceptChanged(target: AutomationDraft, current: AppInfo) {
  return target.acceptEnabled !== (current.autoAcceptEnabled ?? false) ||
    target.acceptDelay !== (current.autoAcceptDelay ?? 1);
}
function postChanged(target: AutomationDraft, current: AppInfo) {
  return target.skipHonor !== (current.autoSkipHonor ?? false) ||
    target.returnEnabled !== (current.autoReturnEnabled ?? false) ||
    target.queueEnabled !== (current.autoQueueEnabled ?? false) ||
    target.queueDelay !== (current.autoQueueDelay ?? 10);
}
function briefChanged(target: AutomationDraft, current: AppInfo) {
  return target.briefEnabled !== (current.autoAnalysisBrief ?? false) || target.briefAudience !== (current.analysisAudience ?? 'team') || target.briefSelf !== (current.analysisIncludeSelf ?? true);
}
const briefStatus = computed(() => {
  if (!info.value) return "";
  if (!briefChanged(currentDraft(), info.value)) return live.briefText.value;
  if (info.value.autoAnalysisBrief) return uiText.analysisBrief.afterSave;
  return briefEnabled.value ? uiText.analysisBrief.enableAfterSave : "";
});
let previewRevision = 0;
watch([briefEnabled, briefSelf, briefAudience], () => { briefPreview.value = ""; previewRevision++; });
const dirty = computed(() => !!info.value && (
  briefChanged(currentDraft(), info.value) ||
  acceptEnabled.value !== (info.value.autoAcceptEnabled ?? false) ||
  acceptDelay.value !== (info.value.autoAcceptDelay ?? 1) ||
  skipHonor.value !== (info.value.autoSkipHonor ?? false) ||
  returnEnabled.value !== (info.value.autoReturnEnabled ?? false) ||
  queueEnabled.value !== (info.value.autoQueueEnabled ?? false) ||
  queueDelay.value !== (info.value.autoQueueDelay ?? 10)
));
const overlayDirty = computed(() => !!info.value && (
  rows.value.resource !== savedRows.value.resource ||
  rows.value.item !== savedRows.value.item ||
  personalRisk.value !== savedPersonalRisk.value ||
  slotPrefs.value.slot1 !== savedSlotPrefs.value.slot1 ||
  slotPrefs.value.slot2 !== savedSlotPrefs.value.slot2 ||
  shortcut.value !== info.value.shortcut ||
  holdEnabled.value !== (info.value.holdEnabled ?? true) ||
  holdKey.value !== (info.value.holdKey || 'Backquote') ||
  sidebarEnabled.value !== (info.value.sidebarEnabled ?? true) ||
  previewEnabled.value !== (info.value.previewEnabled ?? true) ||
  sidebarWidth.value !== (info.value.sidebarWidth || 320) ||
  guidesEnabled.value !== (info.value.guidesEnabled ?? true) ||
  coachingPrefs.value.enabled !== savedCoachingPrefs.value.enabled ||
  coachingPrefs.value.inGameHints !== savedCoachingPrefs.value.inGameHints
));
const anyEnabled = computed(() => !!info.value && (
  briefEnabled.value || (info.value.autoAnalysisBrief ?? false) || acceptEnabled.value || skipHonor.value || returnEnabled.value || queueEnabled.value ||
  (info.value.autoAcceptEnabled ?? false) || (info.value.autoSkipHonor ?? false) ||
  (info.value.autoReturnEnabled ?? false) || (info.value.autoQueueEnabled ?? false)
));
async function load() {
  loading.value = true; error.value = "";
  try { apply(await Service.Info()); }
  catch (reason) { error.value = errorMessage(reason); }
  finally { loading.value = false; }
}
async function persist(target: AutomationDraft, successMessage: string) {
  if (busy.value || loading.value || !info.value) return;
  busy.value = true; error.value = ""; message.value = "";
  let applied = false;
  let latest = info.value;
  try {
    // Keep the requested values stable across both calls. Applying the first
    // response here would otherwise erase unsaved values from the other card.
    if (briefChanged(target, latest) && !target.briefEnabled) {
      latest = await Service.ConfigureAnalysisBrief(target.briefEnabled, target.briefAudience, target.briefSelf);
      applied = true;
    }
    if (acceptChanged(target, latest)) {
      latest = await Service.ConfigureAutoAccept(target.acceptEnabled, target.acceptDelay);
      applied = true;
    }
    if (postChanged(target, latest)) {
      latest = await Service.ConfigurePostGame(target.returnEnabled, target.queueEnabled, target.queueDelay, target.skipHonor);
      applied = true;
    }
    if (briefChanged(target, latest)) {
      latest = await Service.ConfigureAnalysisBrief(target.briefEnabled, target.briefAudience, target.briefSelf);
      applied = true;
    }
    apply(latest);
    message.value = successMessage;
    await live.refresh();
  } catch (reason) {
    // Reflect any first call that succeeded instead of restoring stale drafts.
    if (applied) apply(latest);
    error.value = `${applied ? uiText.common.partiallyApplied : ""}${errorMessage(reason)}`;
    await live.refresh();
  } finally { busy.value = false; }
}
async function save() {
  if (!dirty.value) return;
  await persist(currentDraft(), uiText.automationView.saved);
}
async function disableAll() {
  const target = currentDraft();
  target.briefEnabled = false;
  target.acceptEnabled = false;
  target.skipHonor = false;
  target.returnEnabled = false;
  target.queueEnabled = false;
  await persist(target, uiText.automationView.disabledAll);
}
async function saveOverlay() {
  if (busy.value || loading.value || !info.value || !overlayDirty.value) return;
  busy.value = true; error.value = ""; message.value = "";
  let applied = false;
  let latest = info.value;
  try {
    if (shortcut.value !== latest.shortcut) { latest = await Service.ConfigureShortcut(shortcut.value); applied = true; }
    if (holdEnabled.value !== (latest.holdEnabled ?? true) || holdKey.value !== (latest.holdKey || 'Backquote')) {
      latest = await Service.ConfigureHold(holdEnabled.value, holdKey.value); applied = true;
    }
    if (sidebarEnabled.value !== (latest.sidebarEnabled ?? true) || previewEnabled.value !== (latest.previewEnabled ?? true) || sidebarWidth.value !== (latest.sidebarWidth || 320)) {
      latest = await Service.ConfigureCompanion(sidebarEnabled.value, previewEnabled.value, sidebarWidth.value); applied = true;
    }
    if (guidesEnabled.value !== (latest.guidesEnabled ?? true)) {
      latest = await Service.ConfigureGuides(guidesEnabled.value); applied = true;
    }
    if (resident) {
      saveCaptionRows(rows.value); savedRows.value = { ...rows.value };
      savePersonalRiskPref(personalRisk.value); savedPersonalRisk.value = personalRisk.value;
      saveCaptionSlotPrefs(slotPrefs.value); savedSlotPrefs.value = { ...slotPrefs.value };
    }
    saveCoaching();
    apply(latest);
    message.value = uiText.settingsPanel.saved;
  } catch (reason) {
    if (applied) apply(latest);
    error.value = `${applied ? uiText.common.partiallyApplied : ""}${errorMessage(reason)}`;
  } finally { busy.value = false; }
}
function resetOverlayDefaults() {
  shortcut.value = 'Ctrl+Shift+P';
  holdEnabled.value = true;
  holdKey.value = 'Backquote';
  sidebarEnabled.value = true;
  if (resident) {
    rows.value = { resource: true, item: true };
    personalRisk.value = true;
    slotPrefs.value = { slot1: 'auto', slot2: 'auto' };
  }
  else previewEnabled.value = true;
  if (!fixedWidth) sidebarWidth.value = 320;
  guidesEnabled.value = true;
  coachingPrefs.value = defaultMatchupCoachingPrefs();
  message.value = uiText.settingsPanel.defaults;
}
async function previewBrief() {
  error.value = '';
  const revision = ++previewRevision;
  try {
    const text = await Service.PreviewAnalysisBriefWithOptions(briefSelf.value);
    if (revision === previewRevision) briefPreview.value = text || uiText.analysisBrief.emptyPreview;
  } catch (reason) { if (revision === previewRevision) error.value = errorMessage(reason); }
}
onMounted(() => { void load(); });
</script>
<template>
  <section class="automation-workspace" :aria-label="uiText.common.automation" :aria-busy="loading || busy">
    <header class="automation-head">
      <div>
        <h1>{{ uiText.common.automation }}</h1>
        <p class="muted">{{ uiText.automationView.introduction }}</p>
        <p class="automation-boundary">{{ uiText.automationView.boundaries }}</p>
      </div>
      <button class="secondary" type="button" @click="emit('settings')">{{ uiText.voice.title }}</button>
      <span class="automation-state" :class="{ busy: activeCount > 0, warn: warning }">
        <span class="dot" />{{ activeCount ? uiText.automationView.enabledCount(activeCount) : uiText.automationView.allDisabled }}
      </span>
    </header>

    <nav class="assist-tabs" role="tablist" :aria-label="uiText.settingsPanel.assistTabs.label">
      <button
        v-for="item in tabs"
        :id="`assist-tab-${item.id}`"
        :key="item.id"
        type="button"
        role="tab"
        :aria-selected="tab === item.id"
        @click="tab = item.id"
      >{{ item.label }}<span v-if="(item.id === 'flow' && dirty) || (item.id !== 'flow' && overlayDirty)" class="tab-dot" /></button>
    </nav>

    <template v-if="tab === 'flow'">
    <article class="automation-card" :class="{ on: acceptEnabled }">
      <header>
        <h2>{{ uiText.automationView.acceptHeading }}<ExperimentalBadge :feature="uiText.automationView.acceptTitle" /></h2>
        <label class="automation-switch"><input v-model="acceptEnabled" type="checkbox" :aria-label="uiText.automationView.acceptEnabled" :disabled="unavailable" />{{ uiText.common.enable }}</label>
      </header>
      <p class="muted">{{ uiText.automationView.acceptHelp }}</p>
      <label class="automation-field">{{ uiText.automationView.acceptDelayLabel }}<select v-model.number="acceptDelay" :aria-label="uiText.automationView.acceptDelay" :disabled="unavailable">
          <option v-for="seconds in [0, 1, 3, 5]" :key="seconds" :value="seconds">{{ seconds ? uiText.common.seconds(seconds) : uiText.automationView.immediately }}</option>
        </select>
      </label>
      <p v-if="acceptEnabled && acceptVisible" class="automation-live" data-live="accept">
        <span>{{ liveError || acceptText }}</span>
        <button v-if="accept?.status === 'countdown'" class="secondary" :disabled="busy" @click="skipAccept">{{ uiText.common.skipOnce }}</button>
      </p>
    </article>

    <article class="automation-card" :class="{ on: skipHonor || returnEnabled || queueEnabled }">
      <header>
        <h2>{{ uiText.automationView.postgameHeading }}<ExperimentalBadge :feature="uiText.automationView.postgameTitle" /></h2>
      </header>
      <div class="automation-rows">
        <label class="automation-switch"><input v-model="skipHonor" type="checkbox" :aria-label="uiText.automationView.skipHonor" :disabled="unavailable" />{{ uiText.automationView.skipHonor }}</label>
        <small class="muted">{{ uiText.automationView.skipHonorHelp }}</small>
        <label class="automation-switch"><input v-model="returnEnabled" type="checkbox" :aria-label="uiText.automationView.returnLobby" :disabled="unavailable" />{{ uiText.automationView.returnLobby }}</label>
        <label class="automation-switch"><input v-model="queueEnabled" type="checkbox" :aria-label="uiText.automationView.queueAfterReturn" :disabled="unavailable" />{{ uiText.automationView.queueAfterReturn }}</label>
        <label class="automation-field">{{ uiText.automationView.queueDelayLabel }}<select v-model.number="queueDelay" :aria-label="uiText.automationView.queueDelay" :disabled="unavailable">
            <option v-for="seconds in [5, 10, 15, 20]" :key="seconds" :value="seconds">{{ uiText.automationView.secondsText(seconds) }}</option>
          </select>
        </label>
        <small v-if="queueEnabled && !returnEnabled" class="muted">{{ uiText.automationView.manualReturnHelp }}</small>
      </div>
      <p v-if="(skipHonor || returnEnabled || queueEnabled) && postVisible" class="automation-live" data-live="post">
        <span>{{ liveError || postText }}</span>
        <button v-if="['honor-countdown','waiting-honor','return-countdown','queue-countdown','waiting-result','waiting-return','waiting-ready','waiting-postgame','continuing-postgame'].includes(post?.status ?? '')" class="secondary" :disabled="busy" @click="cancelPost">{{ uiText.automationView.cancelOnce }}</button>
      </p>
    </article>

    <article class="automation-card" :class="{on:briefEnabled}">
      <header><h2>{{ uiText.analysisBrief.title }}<ExperimentalBadge :feature="uiText.analysisBrief.title"/></h2><label class="automation-switch"><input v-model="briefEnabled" type="checkbox" :aria-label="uiText.analysisBrief.enabled" :disabled="unavailable"/>{{ uiText.common.enable }}</label></header>
      <p class="muted">{{ uiText.analysisBrief.help }}</p>
      <div class="automation-rows"><label class="automation-field">{{ uiText.analysisBrief.audience }}<select v-model="briefAudience" :aria-label="uiText.analysisBrief.audience" :disabled="unavailable"><option value="team">{{ uiText.analysisBrief.team }}</option><option value="self">{{ uiText.analysisBrief.self }}</option></select></label><label class="automation-switch"><input v-model="briefSelf" type="checkbox" :disabled="unavailable"/>{{ uiText.analysisBrief.includeSelf }}</label></div>
      <p v-if="briefEnabled || info?.autoAnalysisBrief" class="automation-live" data-live="brief">{{ briefStatus }}</p>
      <button v-if="['waiting','queued','waiting-chat'].includes(live.brief.value?.status ?? '')" class="secondary" :disabled="unavailable" @click="muteBrief">{{uiText.analysisBrief.mute}}</button>
 <button class="secondary" :disabled="unavailable" @click="previewBrief">{{ uiText.analysisBrief.preview }}</button>
      <textarea v-if="briefPreview" class="brief-preview" :aria-label="uiText.analysisBrief.previewLabel" :value="briefPreview" readonly rows="6"/>
    </article>

    <footer class="automation-actions">
      <button class="secondary stop-all" type="button" :disabled="unavailable || !anyEnabled" @click="disableAll">{{ uiText.automationView.stopAll }}</button>
      <span class="muted">{{ loading ? text.loading : !info ? text.unavailable : dirty ? uiText.common.unsaved : uiText.common.synced }}</span>
      <button class="primary" type="button" :disabled="unavailable || !dirty" @click="save">{{ busy ? uiText.common.saving : uiText.automationView.save }}</button>
    </footer>
    </template>

    <form v-else-if="tab === 'overlay'" class="assist-form" @submit.prevent="saveOverlay">
      <article class="automation-card" :class="{ on: sidebarEnabled }">
        <header>
          <h2>{{ uiText.settingsPanel.companion }}</h2>
          <label class="automation-switch"><input v-model="sidebarEnabled" type="checkbox" :disabled="unavailable" />{{ uiText.settingsPanel.enableSidebar }}</label>
        </header>
        <p class="muted">{{ uiText.settingsPanel.companionHelp }}</p>
        <div class="automation-rows">
          <label v-if="!resident" class="automation-switch"><input v-model="previewEnabled" type="checkbox" :disabled="unavailable" />{{ uiText.settingsPanel.autoPreview }}</label>
          <small v-if="fixedWidth" class="muted">{{ uiText.captionPreferences.width }}</small>
          <label v-else class="automation-field">{{ uiText.settingsPanel.sidebarWidth }}
            <select v-model.number="sidebarWidth" :disabled="unavailable" :aria-label="uiText.settingsPanel.sidebarWidth">
              <option v-for="width in [280,300,320,340,360,380,400,420]" :key="width" :value="width">{{ width }} px</option>
            </select>
          </label>
        </div>
      </article>

      <article v-if="resident" class="automation-card caption-preferences" :class="{ on: rows.resource || rows.item }">
        <header><h2>{{ uiText.captionPreferences.title }}</h2></header>
        <p class="muted">{{ uiText.captionPreferences.help }}</p>
        <div class="automation-rows">
          <label class="automation-switch"><input v-model="rows.resource" type="checkbox" :disabled="unavailable" />{{ uiText.captionPreferences.resource }}</label>
          <label class="automation-switch"><input v-model="rows.item" type="checkbox" :disabled="unavailable" />{{ uiText.captionPreferences.item }}</label>
          <label class="automation-switch"><input v-model="personalRisk" type="checkbox" :disabled="unavailable" />{{ uiText.captionPreferences.personalRisk }}</label>
          <label class="automation-field">{{ uiText.captionPreferences.slot1 }}
            <select v-model="slotPrefs.slot1" :aria-label="uiText.captionPreferences.slot1" :disabled="unavailable">
              <option v-for="opt in slotPinOptions" :key="opt.value" :value="opt.value">{{ opt.label }}</option>
            </select>
          </label>
          <label class="automation-field">{{ uiText.captionPreferences.slot2 }}
            <select v-model="slotPrefs.slot2" :aria-label="uiText.captionPreferences.slot2" :disabled="unavailable">
              <option v-for="opt in slotPinOptions" :key="opt.value" :value="opt.value">{{ opt.label }}</option>
            </select>
          </label>
        </div>
      </article>

      <article class="automation-card" :class="{ on: guidesEnabled }">
        <header>
          <h2>{{ uiText.common.guide }}</h2>
          <label class="automation-switch"><input v-model="guidesEnabled" type="checkbox" :disabled="unavailable" />{{ uiText.settingsPanel.enableGuides }}</label>
        </header>
        <p class="muted">{{ uiText.settingsPanel.guidesHelp }}</p>
        <div class="automation-rows">
          <label class="automation-switch"><input v-model="coachingPrefs.enabled" type="checkbox" :disabled="unavailable || !guidesEnabled" />{{ uiText.guidePanel.coachingEnable }}</label>
          <label class="automation-switch"><input v-model="coachingPrefs.inGameHints" type="checkbox" :disabled="unavailable || !guidesEnabled || !coachingPrefs.enabled" />{{ uiText.guidePanel.coachingInGameHints }}</label>
        </div>
        <p class="muted">{{ uiText.guidePanel.coachingHelp }}</p>
      </article>

      <footer class="automation-actions">
        <button class="secondary" type="button" :disabled="unavailable" @click="resetOverlayDefaults">{{ uiText.settingsPanel.restore }}</button>
        <span class="muted">{{ loading ? text.loading : !info ? text.unavailable : overlayDirty ? uiText.common.unsaved : uiText.common.synced }}</span>
        <button class="primary" type="submit" :disabled="unavailable || !overlayDirty">{{ busy ? uiText.common.saving : uiText.settingsPanel.save }}</button>
      </footer>
    </form>

    <form v-else class="assist-form" @submit.prevent="saveOverlay">
      <article class="automation-card" :class="{ on: holdEnabled }">
        <header>
          <h2>{{ uiText.settingsPanel.hold }}</h2>
          <label class="automation-switch"><input v-model="holdEnabled" type="checkbox" :aria-label="uiText.settingsPanel.holdEnabledLabel" :disabled="unavailable" />{{ uiText.settingsPanel.holdEnabled }}</label>
        </header>
        <p class="muted">{{ uiText.settingsPanel.holdHelp }}</p>
        <p class="muted">{{ uiText.settingsPanel.inputPrivacy }}</p>
        <div class="automation-rows">
          <label class="automation-field">{{ uiText.settingsPanel.holdKey }}
            <select v-model="holdKey" :aria-label="uiText.settingsPanel.holdKey" :disabled="unavailable">
              <option value="Backquote">{{ uiText.settingsPanel.backquote }}</option>
              <option v-for="key in ['F8', 'F9', 'F10']" :key="key" :value="key">{{ key }}</option>
            </select>
          </label>
        </div>
        <p v-if="overlayState?.holdWarning" class="quality-warning" role="status">{{ overlayState.holdWarning }}</p>
      </article>

      <article class="automation-card">
        <header><h2>{{ uiText.settingsPanel.shortcut }}</h2></header>
        <p class="muted">{{ uiText.settingsPanel.shortcutHelp }}</p>
        <div class="automation-rows">
          <label class="automation-field">{{ uiText.settingsPanel.shortcutLabel }}
            <select v-model="shortcut" :aria-label="uiText.settingsPanel.shortcutLabel" :disabled="unavailable">
              <option v-for="letter in 'ABCDEFGHIJKLMNOPQRSTUVWXYZ'.split('')" :key="letter" :value="`Ctrl+Shift+${letter}`">Ctrl+Shift+{{ letter }}</option>
            </select>
          </label>
        </div>
        <p class="muted assist-applied" v-if="info">{{ uiText.settingsPanel.applied((info.holdEnabled ?? true) ? ((info.holdKey || 'Backquote') === 'Backquote' ? '~' : info.holdKey) : uiText.settingsPanel.holdDisabled, info.shortcut) }}</p>
        <details class="assist-help"><summary>{{ uiText.settingsPanel.keyHelp }}</summary><p class="muted">{{ uiText.settingsPanel.keyHelpDescription }}</p></details>
      </article>

      <footer class="automation-actions">
        <button class="secondary" type="button" :disabled="unavailable" @click="resetOverlayDefaults">{{ uiText.settingsPanel.restore }}</button>
        <span class="muted">{{ loading ? text.loading : !info ? text.unavailable : overlayDirty ? uiText.common.unsaved : uiText.common.synced }}</span>
        <button class="primary" type="submit" :disabled="unavailable || !overlayDirty">{{ busy ? uiText.common.saving : uiText.settingsPanel.save }}</button>
      </footer>
    </form>
    <p v-if="error" class="error-banner" role="alert">{{ error }}</p>
    <p v-else-if="message" class="settings-message" role="status">{{ message }}</p>
    <button v-if="!info && !loading" class="secondary" type="button" @click="load">{{ text.retry }}</button>
  </section>
</template>
<style scoped>
.brief-preview{display:block;width:100%;margin-top:10px;font-size:12px;resize:vertical;}
.automation-workspace { padding: 20px 24px 28px; overflow-y: auto; min-height: 0; }
.automation-head { display: flex; align-items: flex-start; justify-content: space-between; gap: 16px; margin-bottom: 18px; }
.automation-head h1 { font-size: 20px; margin: 0 0 6px; }
.automation-head p { margin: 0; }
.automation-boundary { max-width: 760px; margin-top: 7px !important; color: var(--muted); font-size: 12px; line-height: 1.6; }
.automation-state { display: inline-flex; align-items: center; gap: 7px; flex: none; font-size: 12px; color: var(--muted); border: 1px solid var(--border); border-radius: 999px; padding: 5px 11px; }
.automation-state .dot { width: 7px; height: 7px; border-radius: 50%; background: var(--muted); }
.automation-state.busy { color: var(--text); }
.automation-state.busy .dot { background: var(--accent); }
.automation-state.warn { color: var(--danger, #e06c6c); border-color: currentColor; }
.automation-state.warn .dot { background: currentColor; }
.automation-card { border: 1px solid var(--border); border-radius: 12px; padding: 16px 18px; margin-bottom: 14px; background: var(--panel); box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.05); transition: border-color 140ms ease, box-shadow 140ms ease; }
.automation-card:hover { border-color: color-mix(in srgb, var(--accent) 34%, var(--border)); }
.automation-card.on { border-color: color-mix(in srgb, var(--accent) 48%, var(--border)); box-shadow: 0 0 0 1px color-mix(in srgb, var(--accent) 18%, transparent), inset 0 1px 0 rgba(255, 255, 255, 0.07); }
.automation-card header { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.automation-card h2 { font-size: 15px; margin: 0; display: flex; align-items: center; gap: 8px; }
.automation-card > p { margin: 8px 0 12px; }
.automation-rows { display: flex; flex-direction: column; gap: 8px; margin-top: 10px; }
.automation-switch { display: flex; align-items: center; gap: 8px; font-size: 13px; }
.automation-switch input { accent-color: var(--accent); }
.automation-field { display: inline-flex; align-items: center; gap: 8px; font-size: 13px; margin-top: 4px; }
.automation-field select { min-height: 30px; }
.automation-live { display: flex; align-items: center; justify-content: space-between; gap: 10px; margin: 12px 0 0; padding: 8px 10px; border: 1px solid var(--border); border-radius: 6px; font-size: 12px; font-variant-numeric: tabular-nums; color: var(--text); }
.automation-actions { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; margin-top: 18px; }
.automation-actions .muted { margin-left: auto; font-size: 12px; }
.automation-actions .stop-all:not(:disabled) { color: var(--danger, #e06c6c); border-color: currentColor; }
.assist-tabs { display: inline-flex; gap: 4px; padding: 3px; border-radius: 10px; border: 1px solid var(--border); background: var(--panel); margin-bottom: 16px; }
.assist-tabs button { position: relative; border: 0; border-radius: 7px; padding: 6px 14px; font-size: 13px; font-weight: 500; color: var(--muted); background: transparent; cursor: pointer; transition: background 140ms ease, color 140ms ease; }
.assist-tabs button:hover { color: var(--text); }
.assist-tabs button[aria-selected="true"] { background: color-mix(in srgb, var(--accent) 16%, transparent); color: var(--accent); font-weight: 600; }
.tab-dot { display: inline-block; width: 6px; height: 6px; border-radius: 50%; background: var(--accent); margin-left: 6px; vertical-align: middle; }
.assist-applied { margin-top: 10px; font-size: 12px; }
.assist-help { margin-top: 10px; font-size: 12px; }
.assist-help summary { cursor: pointer; color: var(--text); }
.assist-help p { margin: 6px 0 0; line-height: 1.6; }
@media (max-width: 880px) { .automation-workspace { padding: 16px; } .automation-head { flex-direction: column; gap: 10px; } }
</style>
