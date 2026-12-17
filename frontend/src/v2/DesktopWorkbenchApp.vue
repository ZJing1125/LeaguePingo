<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue';
import { Events } from '../desktop';
import * as Service from '../apiClient';
import type { Participant, Snapshot } from '../../bindings/leaguepingo/internal/core/models';
import type { State as GuideState } from '../../bindings/leaguepingo/internal/guides/models';
import type { OverlayState } from '../../bindings/leaguepingo/models';
import { useLeagueSnapshot } from '../composables/useLeagueSnapshot';
import { useLiveGame } from '../composables/useLiveGame';
import { useAutomation } from '../composables/useAutomation';
import { useHomePlayer } from '../composables/useHomePlayer';
import { usePlayerWorkspace } from '../composables/usePlayerWorkspace';
import { usePlayerActions } from '../composables/usePlayerActions';
import { useOverlayControls } from '../composables/useOverlayControls';
import { useTheme } from '../composables/useTheme';
import type { MatchStage } from '../design/matchWorkspaceContract';
import { hostBridge } from '../hostBridge';
import { uiText } from '../uiText';
import { buildV2AnalysisBundle } from './store/analysisAdapter';
import ActivityRail, { type V2Route } from './shell/ActivityRail.vue';
import LpWindowChrome from './primitives/LpWindowChrome.vue';
import CommandPalette from './shell/CommandPalette.vue';
import SettingsSheet, { type SettingsTab } from './shell/SettingsSheet.vue';
import MatchStageWorkspace from './stage/MatchStageWorkspace.vue';
import ArchiveWorkspace from './archive/ArchiveWorkspace.vue';
import HextechAtlasView from './hextech/HextechAtlasView.vue';
import './styles/v2-base.css';

const t = uiText.v2;
const { preference: themePref, resolved: resolvedTheme, setTheme } = useTheme();
const { snapshot, acceptSnapshot } = useLeagueSnapshot();
const live = useLiveGame(snapshot);
const automation = useAutomation();
const { acceptOverlay, toggleOverlay } = useOverlayControls();

const activeRoute = ref<V2Route>('stage');
const paletteOpen = ref(false);
const settingsOpen = ref(false);
const settingsTab = ref<SettingsTab>('appearance');

const workspace = usePlayerWorkspace(snapshot);
const homeViewProxy = computed(() => (activeRoute.value === 'archive' && !workspace.activeKey.value ? 'home' : 'other'));
const actions = usePlayerActions(snapshot, workspace, acceptSnapshot, () => {});
const homeBusy = computed(() => actions.searching.value || actions.rosterBusy.value);
const home = useHomePlayer(snapshot, homeViewProxy, homeBusy);

const guide = ref<GuideState | null>(null);
const isElectron = computed(() => !!hostBridge());

const currentStage = computed<MatchStage | 'idle'>(() => {
  const s = snapshot.value;
  if (!s?.connected) return 'idle';
  if (s.phase === 'ChampSelect') return 'select';
  if (s.phase === 'GameStart') return 'loading';
  if (s.phase === 'InProgress') return 'live';
  if (['WaitingForStats', 'PreEndOfGame', 'EndOfGame'].includes(s.phase) || s.review) return 'review';
  return 'lobby';
});

const stageTag = computed(() => {
  switch (currentStage.value) {
    case 'lobby': return t.stage.lobbyTitle;
    case 'select': return t.stage.selectTitle;
    case 'loading': return t.stage.loadingTitle;
    case 'live': return t.stage.liveTitle;
    case 'review': return t.stage.reviewTitle;
    default: return t.common.disconnected;
  }
});

const analysis = computed(() => buildV2AnalysisBundle(snapshot.value, live.value, guide.value, null));

const selfParticipant = computed<Participant | null>(() => {
  const fromSnap = (snapshot.value?.participants ?? []).find(p => p.key === snapshot.value?.selfKey) ?? null;
  return fromSnap ?? home.player.value ?? null;
});

const selfRankLabel = computed(() => {
  const solo = selfParticipant.value?.profile?.ranks?.find(r => r.queue === 'RANKED_SOLO_5x5');
  if (!solo || !solo.tier) return t.common.pending;
  const tierName = (t.tiers as Record<string, string>)[solo.tier.toUpperCase()] ?? solo.tier;
  return `${tierName}${solo.division ? ` ${solo.division}` : ''}`;
});

const activeArchivePlayer = computed<Participant | null>(() => {
  if (workspace.active.value) return workspace.active.value;
  return home.player.value ?? selfParticipant.value;
});

const activeStageBanner = computed<string | null>(() => {
  if (activeRoute.value === 'stage') return null;
  if (currentStage.value === 'select') return t.stage.selectTitle;
  if (currentStage.value === 'live') return t.stage.liveTitle;
  if (currentStage.value === 'review') return t.stage.reviewTitle;
  return null;
});

const compactWindow = ref(window.innerWidth <= 1080);

function onResize() {
  compactWindow.value = window.innerWidth <= 1080;
}

function onGlobalKey(e: KeyboardEvent) {
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
    e.preventDefault();
    paletteOpen.value = !paletteOpen.value;
  }
}

watch(snapshot, next => {
  if (next) workspace.acceptSnapshot(next);
});

let alive = true;
const stops: (() => void)[] = [];

onMounted(async () => {
  window.addEventListener('resize', onResize);
  window.addEventListener('keydown', onGlobalKey);
  stops.push(Events.On('leaguepingo:snapshot', e => acceptSnapshot(e.data as Snapshot)));
  stops.push(Events.On('leaguepingo:overlay', e => acceptOverlay(e.data as OverlayState)));
  stops.push(Events.On('leaguepingo:guide', e => { guide.value = e.data as GuideState | null; }));

  const init = await Promise.allSettled([
    Service.Snapshot(),
    Service.OverlayStatus(),
    Service.GuideStatus(),
  ]);
  if (!alive) return;
  if (init[0].status === 'fulfilled') acceptSnapshot(init[0].value);
  if (init[1].status === 'fulfilled') acceptOverlay(init[1].value);
  if (init[2].status === 'fulfilled') guide.value = init[2].value;
});

onUnmounted(() => {
  alive = false;
  window.removeEventListener('resize', onResize);
  window.removeEventListener('keydown', onGlobalKey);
  stops.forEach(s => s());
});

function navigate(route: V2Route) {
  activeRoute.value = route;
  if (route === 'archive') {
    workspace.activeKey.value = '';
    void home.retry();
  }
}

function selectPlayerTab(key: string) {
  workspace.activeKey.value = key;
  activeRoute.value = 'archive';
}

function closePlayerTab(key: string) {
  workspace.closeTab(key);
}

function inspectPlayer(player: Participant) {
  workspace.openPlayer(player, true);
  activeRoute.value = 'archive';
}

function lookupRiotId(riotId: string) {
  actions.query.value = riotId;
  activeRoute.value = 'archive';
  void actions.search();
}

function openSettings(tab: SettingsTab = 'appearance') {
  settingsTab.value = tab;
  settingsOpen.value = true;
}

function togglePinCurrent() {
  const cur = workspace.active.value;
  if (!cur) return;
  workspace.pinnedKey.value = workspace.pinnedKey.value === cur.key ? '' : cur.key;
}

function refreshArchive() {
  if (workspace.active.value) {
    void actions.refreshPlayer(workspace.active.value);
  } else {
    void home.retry();
  }
}

async function refreshStage() {
  try {
    acceptSnapshot(await Service.RefreshRoster());
  } catch {
    // Keep current snapshot on transient error.
  }
}
</script>

<template>
  <div class="lp-v2-root lp-surface v2-root" :class="{ 'is-compact': compactWindow }" :data-lp-theme="resolvedTheme">
    <ActivityRail
      :route="activeRoute"
      :stage-tag="stageTag"
      :tabs="workspace.tabs.value"
      :active-tab-key="workspace.activeKey.value"
      :pinned-key="workspace.pinnedKey.value"
      :self-name="selfParticipant?.displayName || ''"
      :self-rank="selfRankLabel"
      :auto-count="automation.activeCount.value"
      :auto-warning="automation.warning.value"
      :accept-enabled="automation.acceptEnabled.value"
      :post-enabled="automation.postEnabled.value"
      :brief-enabled="!!automation.brief.value?.enabled"
      @navigate="navigate"
      @select-tab="selectPlayerTab"
      @close-tab="closePlayerTab"
      @open-cmd="paletteOpen = true"
      @open-settings="openSettings"
    />

    <div class="v2-workspace-col">
      <LpWindowChrome
        :connected="!!snapshot?.connected"
        :status-label="stageTag"
        :theme-preference="themePref"
        @theme="setTheme"
        @companion="toggleOverlay"
      />

      <main class="v2-main-scroll">
        <MatchStageWorkspace
          v-if="activeRoute === 'stage'"
          :snapshot="snapshot"
          :live="live"
          :guide="guide"
          :stage="currentStage"
          :analysis="analysis"
          :auto-enabled-count="automation.activeCount.value"
          :auto-accept-on="automation.acceptEnabled.value"
          :post-game-on="automation.postEnabled.value"
          :brief-on="!!automation.brief.value?.enabled"
          :has-companion="isElectron"
          @inspect-player="inspectPlayer"
          @open-settings="openSettings"
          @open-companion="toggleOverlay"
          @refresh="refreshStage"
        />

        <ArchiveWorkspace
          v-else-if="activeRoute === 'archive'"
          :player="activeArchivePlayer"
          :is-lookup="!!workspace.active.value"
          :is-pinned="!!workspace.active.value && workspace.pinnedKey.value === workspace.active.value.key"
          :loading="home.loading.value || actions.manualBusy.value"
          :error="home.error.value"
          :active-stage-banner="activeStageBanner"
          @refresh="refreshArchive"
          @toggle-pin="togglePinCurrent"
          @back-to-stage="navigate('stage')"
        />

        <HextechAtlasView
          v-else
          :guide="guide"
        />
      </main>
    </div>

    <CommandPalette
      :open="paletteOpen"
      :tabs="workspace.tabs.value"
      :stage-tag="stageTag"
      @close="paletteOpen = false"
      @navigate="r => { paletteOpen = false; navigate(r); }"
      @select-tab="k => { paletteOpen = false; selectPlayerTab(k); }"
      @search-player="id => { paletteOpen = false; lookupRiotId(id); }"
    />

    <SettingsSheet
      :open="settingsOpen"
      :initial-tab="settingsTab"
      :theme-preference="themePref"
      @close="settingsOpen = false"
      @theme="setTheme"
    />
  </div>
</template>

<style scoped>
.v2-root {
  width: 100vw;
  height: 100vh;
  display: grid;
  grid-template-columns: 218px minmax(0, 1fr);
  background: var(--lp-canvas);
  color: var(--lp-ink-1);
  overflow: hidden;
}

.v2-root.is-compact {
  grid-template-columns: 62px minmax(0, 1fr);
}

.v2-workspace-col {
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
  height: 100%;
}

.v2-main-scroll {
  flex: 1 1 auto;
  min-height: 0;
  overflow-y: auto;
}
</style>
