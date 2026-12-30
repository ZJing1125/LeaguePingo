<script setup lang="ts">
import './design/tokens.css';
import { workspaceEnabled } from './design/workspace';
import { mapLcuPhaseToMatchStage } from './design/matchWorkspaceContract';
import SessionRail from './components/SessionRail.vue';
import MatchStage from './components/MatchStage.vue';
import { uiText } from "./uiText";
import { useGuide } from "./useGuide";
import AutoAcceptNotice from "./components/AutoAcceptNotice.vue";
import PostGameNotice from "./components/PostGameNotice.vue";
import { computed, nextTick, onMounted, onUnmounted, provide, ref, watch } from "vue";
import { Events } from "./desktop";
import * as Service from "./apiClient";
import type { Snapshot as SnapshotModel } from "../bindings/leaguepingo/internal/core/models";
import type { OverlayState } from "../bindings/leaguepingo/models";
import PlayerView from "./components/PlayerView.vue";
import PlayerTabs from "./components/PlayerTabs.vue";
import TransientNotice from "./components/TransientNotice.vue";
import SettingsPanel from "./components/SettingsPanel.vue";
import AppIcon from "./components/AppIcon.vue";
import BrandIcon from "./components/BrandIcon.vue";
import DesktopTitleBar from "./components/DesktopTitleBar.vue";
import HomeView from "./components/HomeView.vue";
import ReviewRoom from "./components/ReviewRoom.vue";
import MatchRoom from "./components/MatchRoom.vue";
import AutomationView from "./components/AutomationView.vue";
import HextechView from "./components/HextechView.vue";
import { useAutomation } from "./composables/useAutomation";
import { useTransientMessages } from "./transientMessages";
import { errorMessage, normalizeRiotIDInput } from "./presentation";
import { newestPlayer, operationKey, playerTabId } from "./playerState";
import { useLeagueSnapshot } from "./composables/useLeagueSnapshot";
import { usePlayerWorkspace } from "./composables/usePlayerWorkspace";
import { usePlayerActions } from "./composables/usePlayerActions";
import { useOverlayControls } from "./composables/useOverlayControls";
import { useTheme, type ThemePreference } from "./composables/useTheme";
import { playerHistoryNavigation } from "./playerHistoryNavigation";
import { useHomePlayer } from "./composables/useHomePlayer";
import { useAppUpdate } from "./composables/useAppUpdate";

const { preference: themePreference, resolved: resolvedTheme, saveError: themeError, setTheme } = useTheme();
const settingsOpen = ref(false);
const settingsInitialArea = ref("appearance");
const appUpdate = useAppUpdate(() => {
  settingsInitialArea.value = "diagnostics";
  settingsOpen.value = true;
});
function openSettings() {
  settingsInitialArea.value = appUpdate.hasUpdate.value ? "diagnostics" : "appearance";
  settingsOpen.value = true;
}
const mainElement = ref<HTMLElement | null>(null);
const { messages: playerErrors, setMessage } = useTransientMessages();
const historyJumpError = computed(() => playerErrors.historyJump || "");
const searchError = computed(() => playerErrors.search || "");
const league = useLeagueSnapshot();
useGuide(); // Subscribe once at startup; navigating to the guide is a memory-only view.
const {
  activeCount: automationCount,
  warning: automationWarning,
  acceptEnabled: automationAccept,
  postEnabled: automationPost,
  brief: automationBrief,
} = useAutomation();
const { snapshot, status } = league;
const workspace = usePlayerWorkspace(snapshot, (player) => {
  delete playerErrors[operationKey(player)];
});
const {
  view,
  tabs,
  activeKey,
  pinnedKey,
  active,
  stateFor,
  closeTab,
} = workspace;
const reviewModalOpen = ref(false);
const homeModalOpen = ref(false);
const hextechModalOpen = ref(false);
const historyModalOpen = computed(() => homeModalOpen.value || hextechModalOpen.value);
const matchModalOpen = computed(() => view.value === "match" && reviewModalOpen.value || historyModalOpen.value);
const workbench = workspaceEnabled();
const rail = ref<InstanceType<typeof SessionRail>>();
const railCollapsed = ref(false);
const detail = ref(false);
const lastReview = computed(() => {
  const s = snapshot.value;
  const r = s?.review;
  if (!workbench || !s?.connected || !r?.gameId || !s.selfKey || r.selfKey !== s.selfKey ||
      r.connectionId !== s.connectionId || !['Lobby','None','Matchmaking','ReadyCheck','EndOfGame','PreEndOfGame','WaitingForStats'].includes(s.phase) ||
      (s.gameId && r.gameId !== s.gameId)) return null;
  return r;
});
const reviewScope = computed(() => {
  const r = lastReview.value;
  return r ? JSON.stringify([r.connectionId,r.selfKey,r.gameId]) : '';
});
watch([reviewScope,view], () => {
  if (workbench) {
    detail.value = false;
    reviewModalOpen.value = false;
  }
}, { flush:'sync' });
const phase = computed(() => mapLcuPhaseToMatchStage(snapshot.value?.phase ?? ''));
const stageVisible = computed(() => workbench && view.value === 'match' && !detail.value);
function navigate(target:typeof view.value) {
  detail.value = false;
  view.value = target;
}
let navigationEpoch = 0;
function lookup() {
  const epoch = navigationEpoch;
  void search(workbench ? () => epoch === navigationEpoch : undefined);
}
if (workbench) {
  watch([view, activeKey], () => { navigationEpoch++; }, {flush:'sync'});
  navigate('match');
  watch(phase, next => {
    if (next !== 'select') return;
    navigationEpoch++;
    if (queuedSearch.value) {
      queuedSearch.value = false;
      setMessage('search','');
    }
    const keep = view.value === 'players' && pinnedKey.value && pinnedKey.value === activeKey.value;
    if (!keep && !matchModalOpen.value && !settingsOpen.value) {
      rail.value?.close();
      navigate('match');
    }
  });
}
function acceptSnapshot(next: SnapshotModel) {
  if (league.acceptSnapshot(next)) workspace.acceptSnapshot(next);
}
const {
  query,
  searching,
  rosterBusy,
  manualBusy,
  refreshing,
  openPlayerDetails,
  search,
  canOpenHistory,
  openHistory,
  refreshPlayer,
} = usePlayerActions(snapshot, workspace, acceptSnapshot, setMessage);
provide(playerHistoryNavigation, {
  available: canOpenHistory,
  busy: manualBusy,
  error: historyJumpError,
  async open(target) {
    const opening = openHistory(target);
    await nextTick();
    document.getElementById(playerTabId(workspace.activeKey.value))?.focus({ preventScroll: true });
    const player = await opening;
    if (player) {
      await nextTick();
      document.getElementById(playerTabId(player.key))?.focus({ preventScroll: true });
    }
  },
});
const home = useHomePlayer(snapshot, view, computed(() => manualBusy.value || rosterBusy.value));
const { player: homePlayer, loading: homeLoading, error: homeError } = home;
const queuedSearch = ref(false);
let queuedConnection = 0;
function submitSearch() {
  if (queuedSearch.value) { queuedSearch.value = false; setMessage("search", ""); return; }
  if (homeLoading.value && !manualBusy.value && /^[^#]+#[^#]+$/.test(normalizeRiotIDInput(query.value))) {
    queuedSearch.value = true;
    queuedConnection = snapshot.value?.connectionId ?? 0;
    setMessage("search", uiText.app.queuedSearch);
    return;
  }
  lookup();
}
watch(query, () => { if (queuedSearch.value) setMessage("search", ""); queuedSearch.value = false; });
watch([homeLoading, manualBusy], ([homeBusy, actionBusy]) => {
  if (!homeBusy && !actionBusy && queuedSearch.value) {
    queuedSearch.value = false;
    if (snapshot.value?.connected && queuedConnection === snapshot.value.connectionId) lookup();
  }
});
watch(() => [snapshot.value?.connected, snapshot.value?.connectionId], () => {
  if (!snapshot.value?.connected || queuedConnection !== snapshot.value.connectionId) queuedSearch.value = false;
});
async function refreshHome() {
  if (homePlayer.value) {
    const result = await refreshPlayer(homePlayer.value);
    if (result) home.accept(result);
  } else await home.retry();
}
const {
  overlay,
  overlayError,
  acceptOverlay,
  toggleOverlay,
} = useOverlayControls();
async function showCompanion() {
  if (['Lobby','Matchmaking','ReadyCheck','ChampSelect'].includes(snapshot.value?.phase || '')) {
    if (overlay.value?.sidebarEnabled === false) {setMessage('search',uiText.app.sidebarDisabled);return;}
    try {acceptOverlay(await Service.SetSidebarCollapsed(false));}
    catch (reason) {setMessage('search',errorMessage(reason));}
  } else await toggleOverlay();
}
type BackEntry = { view: 'home' } | { view: 'players'; key: string };
const playerBackStack = ref<BackEntry[]>([]);
let navigatingBack = false;
let lastResolvedPlayerKey = '';
function pushBackEntry(entry: BackEntry) {
  const top = playerBackStack.value[playerBackStack.value.length - 1];
  if (top && top.view === entry.view && (entry.view === 'home' || (top.view === 'players' && top.key === entry.key))) return;
  playerBackStack.value.push(entry);
  if (playerBackStack.value.length > 24) playerBackStack.value.shift();
}
watch([view, activeKey], ([nextView, nextKey], [prevView, prevKey]) => {
  if (navigatingBack) return;
  if (prevView === 'home' && nextView === 'players') {
    pushBackEntry({ view: 'home' });
    if (nextKey && !nextKey.startsWith('query-')) lastResolvedPlayerKey = nextKey;
    return;
  }
  if (nextView === 'players' && nextKey && !nextKey.startsWith('query-')) {
    const prev = prevView === 'players' && prevKey && !prevKey.startsWith('query-') ? prevKey : lastResolvedPlayerKey;
    if (prev && prev !== nextKey && tabs.value.some(t => t.key === prev)) {
      pushBackEntry({ view: 'players', key: prev });
    }
    lastResolvedPlayerKey = nextKey;
  }
});
watch(tabs, (list) => {
  const keys = new Set(list.map(t => t.key));
  playerBackStack.value = playerBackStack.value.filter(e => e.view === 'home' || keys.has(e.key));
});
const nextBackTarget = computed<BackEntry | null>(() => {
  for (let i = playerBackStack.value.length - 1; i >= 0; i--) {
    const e = playerBackStack.value[i];
    if (e.view === 'home') return e;
    if (e.key !== activeKey.value && tabs.value.some(t => t.key === e.key)) return e;
  }
  return null;
});
const canGoBackPlayer = computed(() => !!nextBackTarget.value);
const backPlayerTitle = computed(() => {
  const target = nextBackTarget.value;
  if (!target) return uiText.workspace.backPlayer;
  if (target.view === 'home') return uiText.workspace.previousPlayer(uiText.workspace.home);
  const p = tabs.value.find(t => t.key === target.key);
  return uiText.workspace.previousPlayer(p?.displayName || target.key);
});
function goBackPlayer() {
  while (playerBackStack.value.length) {
    const entry = playerBackStack.value.pop()!;
    if (entry.view === 'home') {
      navigatingBack = true;
      navigate('home');
      void nextTick(() => { navigatingBack = false; });
      return;
    }
    if (entry.key !== activeKey.value && tabs.value.some(t => t.key === entry.key)) {
      navigatingBack = true;
      lastResolvedPlayerKey = entry.key;
      activeKey.value = entry.key;
      navigate('players');
      void nextTick(() => { navigatingBack = false; });
      return;
    }
  }
}
function onMouseBack(event: MouseEvent) {
  if (event.button === 3 && view.value === 'players' && canGoBackPlayer.value && !settingsOpen.value && !matchModalOpen.value) {
    event.preventDefault();
    goBackPlayer();
  }
}
function isEditableTarget(target: EventTarget | null) {
  if (!(target instanceof HTMLElement)) return false;
  return target.isContentEditable || ['INPUT', 'TEXTAREA', 'SELECT'].includes(target.tagName);
}
function onKey(event: KeyboardEvent) {
  if (event.altKey && event.key === 'ArrowLeft' && !isEditableTarget(event.target) && view.value === 'players' && canGoBackPlayer.value && !settingsOpen.value && !matchModalOpen.value) {
    event.preventDefault();
    goBackPlayer();
    return;
  }
  if (event.key === "Escape") {
    if (settingsOpen.value) {
      settingsOpen.value = false;
      return;
    }
  }
}
let componentAlive = true;
const pendingPlayers=new Map<string,import('../bindings/leaguepingo/internal/core/models').Participant>();
function readingPlayer(key:string){
  return historyModalOpen.value && key===snapshot.value?.selfKey || view.value==='players' && active.value?.key===key && workspace.stateFor(key).expanded.length>0;
}
function playerUpdate(p:import('../bindings/leaguepingo/internal/core/models').Participant){
  if(!snapshot.value?.connected || p.connectionId!==snapshot.value.connectionId)return;
  if(readingPlayer(p.key)){
    if(!pendingPlayers.has(p.key) && pendingPlayers.size>=64)pendingPlayers.delete(pendingPlayers.keys().next().value!);
    pendingPlayers.set(p.key,newestPlayer(p,pendingPlayers.get(p.key)??null)!);return;
  }
  workspace.acceptRecovery(p);home.accept(p);
}
watch(()=>[historyModalOpen.value,view.value,active.value?.key,active.value?workspace.stateFor(active.value.key).expanded.length:0,snapshot.value?.connected,snapshot.value?.connectionId],()=>{
  for(const [key,p] of pendingPlayers){
    if(!snapshot.value?.connected || p.connectionId!==snapshot.value.connectionId){pendingPlayers.delete(key);continue;}
    if(!readingPlayer(key)){pendingPlayers.delete(key);playerUpdate(p);}
  }
});
let stopPlayer: (()=>void)|undefined;
let stopSnapshot: (() => void) | undefined,
  stopOverlay: (() => void) | undefined;
onMounted(async () => {
  window.addEventListener("keydown", onKey);
  window.addEventListener("mouseup", onMouseBack);
  stopPlayer=Events.On('leaguepingo:player-updated',event=>{
    const p=event.data as import('../bindings/leaguepingo/internal/core/models').Participant;
    playerUpdate(p);
  });
  stopSnapshot = Events.On("leaguepingo:snapshot", (event) => {
    acceptSnapshot(event.data as SnapshotModel);
  });
  stopOverlay = Events.On("leaguepingo:overlay", (event) =>
    acceptOverlay(event.data as OverlayState),
  );
  const initial = await Promise.allSettled([
    Service.Snapshot(),
    Service.OverlayStatus(),
  ]);
  if (!componentAlive) return;
  if (initial[0].status === "fulfilled") acceptSnapshot(initial[0].value);
  else setMessage("search", errorMessage(initial[0].reason));
  if (initial[1].status === "fulfilled") acceptOverlay(initial[1].value);
  else overlayError.value = errorMessage(initial[1].reason);
});
onUnmounted(() => {
  componentAlive = false;
  stopSnapshot?.();
  stopPlayer?.();
  stopOverlay?.();
  window.removeEventListener("keydown", onKey);
  window.removeEventListener("mouseup", onMouseBack);
});
</script>

<template>
  <main class="desktop-app" :class="{workbench, 'lp-surface':workbench, 'rail-collapsed': workbench && railCollapsed}" :data-lp-theme="workbench ? resolvedTheme : undefined">
    <DesktopTitleBar :modal-open="settingsOpen || matchModalOpen">
        <span class="nav-wordmark window-brand"
          ><BrandIcon />League<span>Pingo</span></span
        >
        <nav v-if="!workbench" class="workspace-nav" :aria-label="uiText.app.workspace">
          <button
            :class="{ active: view === 'home' }"
            :aria-current="view === 'home' ? 'page' : undefined"
            :aria-label="uiText.common.home"
            @click="view = 'home'"
          >{{ uiText.common.home }}</button>
          <button
            :class="{ active: view === 'match' }"
            :aria-current="view === 'match' ? 'page' : undefined"
            :aria-label="uiText.common.matchRoom"
            @click="view = 'match'"
          >{{ uiText.app.matchRoomNav }}</button
          ><button
            :class="{ active: view === 'players' }"
            :aria-current="view === 'players' ? 'page' : undefined"
            :aria-label="uiText.common.playerHistory"
            @click="view = 'players'"
          >{{ uiText.app.playerHistoryNav }}</button
          ><button
            :class="{ active: view === 'automation' }"
            :aria-current="view === 'automation' ? 'page' : undefined"
            :aria-label="uiText.common.automation"
            @click="view = 'automation'"
          >
            <span class="nav-full">{{ uiText.common.automation }}</span><span class="nav-short">{{ uiText.app.automationShort }}</span>
          </button>
        </nav>
        <form v-if="!workbench || searching || queuedSearch" class="global-search" @submit.prevent="submitSearch()" :aria-busy="searching || queuedSearch" :title="queuedSearch ? uiText.app.queuedSearchHint : manualBusy && !searching ? uiText.app.busySearchHint : uiText.app.searchHint">
          <AppIcon name="search" :size="16" />
          <input
            v-model="query"
            :aria-label="uiText.common.playerId"
            :placeholder="uiText.app.searchPlaceholder"
            autocomplete="off"
          /><button class="primary" :disabled="manualBusy && !queuedSearch">
            {{ searching ? uiText.common.searching : queuedSearch ? uiText.app.cancelWait : manualBusy ? uiText.app.pleaseWait : uiText.common.search }}
          </button>
        </form>
        <button
          v-if="workbench"
          type="button"
          class="theme-switch"
          role="switch"
          :aria-checked="resolvedTheme === 'dark'"
          :aria-label="uiText.common.theme"
          :title="resolvedTheme === 'dark' ? uiText.common.light : uiText.common.dark"
          @click="setTheme(resolvedTheme === 'dark' ? 'light' : 'dark')"
        >
          <span class="theme-switch-icon" :class="{ active: resolvedTheme !== 'dark' }"><AppIcon name="sun" :size="12" /></span>
          <span class="theme-switch-icon" :class="{ active: resolvedTheme === 'dark' }"><AppIcon name="moon" :size="12" /></span>
          <span class="theme-switch-thumb" :class="{ dark: resolvedTheme === 'dark' }" aria-hidden="true" />
        </button>
        <select v-else class="theme-select" :aria-label="uiText.common.theme" :value="themePreference" @change="setTheme(($event.target as HTMLSelectElement).value as ThemePreference)">
          <option value="light">{{ uiText.common.light }}</option><option value="dark">{{ uiText.common.dark }}</option><option value="system">{{ uiText.common.system }}</option>
        </select>
        <span class="toolbar-status" :title="status"
          ><span
            class="connection-light"
            :class="{ online: snapshot?.connected }"
          ></span
          >{{ status.split(" · ")[0] }}</span
        >
        <button
          v-if="!workbench && automationCount > 0"
          class="automation-chip"
          :class="{ warn: automationWarning }"
          :aria-label="uiText.app.automationEnabledHint(automationCount)"
          :title="automationWarning ? uiText.app.automationWarning : uiText.app.automationEnabled"
          @click="view = 'automation'"
        >
          <span class="dot" />{{ uiText.app.automationCount(automationCount) }}</button>
        <button
          class="icon-button settings-trigger"
          :aria-label="uiText.common.settings"
          :title="appUpdate.hasUpdate.value ? uiText.settingsPanel.updateBadge : uiText.common.settings"
          @click="openSettings"
        >
          <AppIcon name="settings" />
          <span v-if="appUpdate.hasUpdate.value" class="update-dot" aria-hidden="true" />
        </button>
        <button
          class="icon-button"
          :aria-label="uiText.common.toggleAssistant"
          :title="uiText.common.toggleAssistant"
          @click="toggleOverlay"
        >
          <AppIcon name="panel" />
        </button>
    </DesktopTitleBar>
    <SessionRail v-if="workbench" ref="rail" :inert="settingsOpen || matchModalOpen" :tabs="tabs"
      :pinned="pinnedKey" :stage="uiText.workspace.stages[phase]" :active="activeKey" :view="view"
      :collapsed="railCollapsed"
      :automation-count="automationCount" :automation-warning="automationWarning"
      :accept-enabled="automationAccept" :post-enabled="automationPost" :brief-enabled="!!automationBrief?.enabled"
      @navigate="navigate" @player="activeKey=$event; navigate('players')" @close-tab="closeTab"
      @search="query=$event; submitSearch()"
      @toggle-collapse="railCollapsed=!railCollapsed"/>
    <div
      ref="mainElement"
      class="app-main"
      :inert="settingsOpen || matchModalOpen"
    >
      <p
        v-if="overlayError || overlay?.warning || overlay?.holdWarning"
        class="error-banner workspace-message"
        role="status"
      >
        {{ overlayError || overlay?.warning || overlay?.holdWarning }}
      </p>
      <p
        v-if="!snapshot?.connected && snapshot?.message"
        class="error-banner workspace-message"
      >
        {{ snapshot.message }}
      </p>
      <TransientNotice
        :message="searchError || historyJumpError"
        banner-class="workspace-message"
      />
      <AutoAcceptNotice class="workspace-message" />
      <PostGameNotice class="workspace-message" />
      <MatchStage
        v-if="stageVisible"
        :snapshot="snapshot"
        :stage="phase"
        :has-review="!!lastReview"
        @review="detail = true"
        :accept-enabled="automationAccept"
        :post-enabled="automationPost"
        :brief-enabled="!!automationBrief?.enabled"
        @open-player="openPlayerDetails"
        @automation="navigate('automation')"
        @companion="showCompanion"
      />
      <HomeView
        v-show="view === 'home'"
        :active="view === 'home'"
        :player="homePlayer"
        :snapshot="snapshot"
        :status="status"
        :loading="homeLoading"
        :busy="manualBusy"
        :error="homeError || (homePlayer ? playerErrors[operationKey(homePlayer)] || '' : '')"
        @modal="homeModalOpen = $event" @open="openPlayerDetails"
        @match="view = 'match'"
        @refresh="refreshHome"
        @recovered="home.accept"
      />
      <section v-show="view === 'players'" class="players-workspace">
        <PlayerTabs
          v-if="!workbench && tabs.length"
          :players="tabs"
          :active-key="activeKey"
          @select="activeKey = $event"
          @close="closeTab"
        />
        <PlayerView
          v-if="active"
          id="player-panel"
          role="tabpanel"
          :aria-labelledby="playerTabId(active.key)"
          tabindex="0"
          :player="active"
          :state="stateFor(active.key)"
          :self="active.key === snapshot?.selfKey && active.connectionId === snapshot?.connectionId"
          :active="view === 'players'"
          :busy="manualBusy"
          :refreshing="refreshing(active)"
          :connected="snapshot?.connected"
          :automatic-history="snapshot?.stage==='idle'"
          :error="playerErrors[operationKey(active)] || active.error"
          @refresh="refreshPlayer"
          @recovered="workspace.acceptRecovery"
        >
          <template v-if="workbench || canGoBackPlayer" #header-actions>
            <div class="query-context">
              <button v-if="canGoBackPlayer" class="back-btn" :title="backPlayerTitle" @click="goBackPlayer">
                <AppIcon name="arrow-left" :size="14"/>
                {{ uiText.workspace.backPlayer }}
              </button>
              <button v-if="workbench" class="return-stage" @click="navigate('match')">{{ uiText.workspace.stage }}</button>
              <button v-if="workbench" class="pin-btn" :aria-pressed="pinnedKey===activeKey"
                :aria-label="pinnedKey===activeKey ? uiText.workspace.unpin : uiText.workspace.pin"
                :title="`${pinnedKey===activeKey ? uiText.workspace.unpin : uiText.workspace.pin} · ${uiText.workspace.pinnedHelp}`"
                :disabled="active.stale || !activeKey || activeKey.startsWith('query-')"
                @click="pinnedKey=pinnedKey===activeKey?'':activeKey">
                <AppIcon name="pin" :size="14"/>
              </button>
            </div>
          </template>
        </PlayerView>
        <div v-else class="empty-state initial-empty">
          <AppIcon name="search" :size="42" />
          <h1>{{ uiText.app.playerOverview }}</h1>
          <p>{{ uiText.app.emptyWorkspace }}</p>
          <button class="secondary" @click="view = 'match'">{{ uiText.app.openMatchRoom }}</button>
        </div>
      </section>
      <section v-if="workbench && detail && lastReview && view === 'match'" class="match-workspace review-host">
        <button class="secondary review-back" @click="detail = false">{{ uiText.workspace.back }}</button>
        <ReviewRoom :key="reviewScope" :review="lastReview" connected active :in-game="false"
          @snapshot="acceptSnapshot" @modal="reviewModalOpen = $event"/>
      </section>
      <section v-if="!workbench" v-show="view === 'match' && !stageVisible" class="match-workspace review-host">
        <MatchRoom :snapshot="snapshot" :active="view === 'match' && !stageVisible" @snapshot="acceptSnapshot" @modal="reviewModalOpen = $event" @companion="showCompanion"/>
      </section>
      <section v-if="view === 'automation'" class="automation-host">
        <AutomationView :overlay-state="overlay" @settings="settingsOpen = true" />
      </section>
      <section v-if="view === 'hextech'" class="automation-host">
        <HextechView :key="snapshot?.connectionId" :player="homePlayer" :connected="snapshot?.connected"
          @modal="hextechModalOpen = $event" />
      </section>
    </div>
    <SettingsPanel
      :overlay-state="overlay"
      :theme="themePreference"
      :resolved-theme="resolvedTheme"
      :theme-error="themeError"
      :initial-area="settingsInitialArea"
      :update-state="appUpdate.state.value"
      :update-error="appUpdate.error.value"
      @theme="setTheme"
      @automation="settingsOpen = false; view = 'automation'"
      @check-update="appUpdate.check"
      @install-update="appUpdate.install"
      @cancel-update="appUpdate.cancel"
      v-if="settingsOpen"
      @close="settingsOpen = false"
    />
  </main>
</template>
<style scoped>
.review-back {align-self:flex-start;margin:8px 18px 0}
/* Scope inside :where and retain original specificity with :is; child boundaries use :deep. */
:where(.workspace-message):is(.workspace-message) {
  margin: 8px 20px 0;
}
:where(.window-brand):is(.window-brand) {
  display: flex;
  align-items: center;
  gap: 9px;
  padding-left: 16px;
  min-width: 0;
}
:where(.window-brand):is(.window-inactive .window-brand) {
  opacity: 0.6;
}
:where(.settings-trigger):is(.settings-trigger) {
  justify-content: flex-start;
  padding: 7px 0;
}
:where(.toolbar-status):is(.toolbar-status) {
  display: flex;
  align-items: center;
  gap: 7px;
  font-size: 11px;
  color: var(--muted);
  white-space: nowrap;
}
:where(.app-main):is(.app-main) {
  flex: 1;
  min-width: 0;
  min-height: 0;
  display: flex;
  flex-direction: column;
  position: relative;
}
:where(.global-search):is(.global-search) {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-left: auto;
  width: min(450px, 55%);
  padding: 3px 4px 3px 12px;
  border: 1px solid var(--border);
  background: #171b24;
  border-radius: 7px;
}
:where(.global-search):is(.global-search) :deep(input) {
  background: none;
  border: 0;
  padding: 4px 0;
  min-width: 80px;
  width: 100%;
  font-size: 12px;
}
:where(.global-search):is(.global-search) :deep(button) {
  padding: 4px 10px;
}
:where(.players-workspace):is(.players-workspace) {
  min-height: 0;
  flex: 1;
  display: flex;
  flex-direction: column;
}
:where(.initial-empty):is(.initial-empty) {
  flex: 1;
}
:where(.match-workspace):is(.match-workspace) {
  min-height: 0;
  flex: 1;
  display: flex;
  flex-direction: column;
  padding: 18px 20px 0;
}
:where(.match-workspace):is(.match-workspace) :deep(>.error-banner) {
  margin-bottom: 8px;
}
@media (max-width: 1000px) {
  :where(.settings-trigger):is(.settings-trigger) {
    justify-content: center;
  }
}
@media (max-width: 760px) {
  :where(.global-search):is(.global-search) {
    width: auto;
    flex: 1;
  }
}
@media (max-width: 760px) {
  :where(.toolbar-status):is(.toolbar-status) {
    display: none;
  }
}
@media (max-width: 760px) {
  :where(.match-workspace):is(.match-workspace) {
    padding: 15px 12px 0;
  }
}
:where(.theme-select):is(.theme-select) {
  flex: none;
  font-size: 12px;
  max-width: 102px;
  padding: 6px 5px;
  cursor: pointer;
}
@media (max-width: 1150px) {
  :where(.workspace-nav):is(.workspace-nav) { gap: 14px; }
}
@media (max-width: 1150px) {
  :where(.global-search):is(.global-search) { flex: 1; min-width: 200px; }
}
@media (max-width: 999px) {
  :where(.nav-wordmark):is(.app-toolbar .nav-wordmark) { font-size: 13px; }
}
@media (max-width: 999px) {
  :where(.workspace-nav):is(.app-toolbar .workspace-nav) { gap: 10px; }
}
@media (max-width: 999px) {
  :where(.global-search):is(.app-toolbar .global-search) { min-width: 180px; }
}
@media (max-width: 999px) {
  :where(.theme-select):is(.theme-select) { max-width: 88px; font-size: 11px; }
}
:where(.match-workspace):is(.desktop-app .match-workspace) :deep(.roster-toolbar) { height: 46px; padding-block: 3px; }
:where(.match-workspace):is(.match-workspace) :deep(.roster-toolbar .section-eyebrow) { display: none; }
:where(.match-workspace):is(.match-workspace) :deep(.roster-toolbar h1) { font-size: 23px; line-height: 26px; margin: 0 0 2px; }
:where(.match-workspace):is(.desktop-app .match-workspace) :deep(.roster-progress) { height: 22px; min-height: 22px; margin-bottom: 2px; padding-block: 2px; }
:where(.window-brand):is(.window-brand) {
  gap: 0;
  padding-left: 0;
}
:where(.window-brand):is(.window-inactive .window-brand) {
  opacity: 0.65;
}
:where(.app-main):is(.app-main) {
  width: 100%;
  overflow: hidden;
  background:
    radial-gradient(ellipse at 55% 0, var(--page-glow), transparent 65%), var(--surface);
}
:where(.nav-wordmark):is(.nav-wordmark) {
  display: flex;
  align-items: center;
  font-size: 18px;
  letter-spacing: -0.6px;
  font-weight: 750;
  white-space: nowrap;
}
:where(.nav-wordmark):is(.nav-wordmark) :deep(>span:last-child) {
  color: var(--accent-art);
}
:where(.workspace-nav):is(.workspace-nav) {
  display: flex;
  height: 100%;
  gap: 22px;
  flex: none;
  margin-left: 14px;
}
:where(.workspace-nav):is(.workspace-nav) :deep(button) {
  position: relative;
  padding: 0 2px;
  font-weight: 600;
  font-size: 12px;
  color: var(--muted);
  background: none;
  border: 0;
}
:where(.workspace-nav):is(.workspace-nav) :deep(button.active) {
  color: var(--text);
}
:where(.workspace-nav):is(.workspace-nav) :deep(button.active:after) {
  content: "";
  height: 3px;
  background: var(--accent-art);
  position: absolute;
  bottom: 0;
  left: 0;  right: 0;
}
:where(.nav-short):is(.workspace-nav .nav-short) { display: none; }
:where(.automation-chip):is(.automation-chip) {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  flex: none;
  border: 1px solid var(--border);
  border-radius: 999px;
  padding: 4px 10px;
  font-size: 12px;
  color: var(--text);
  background: none;
}
:where(.automation-chip):is(.automation-chip) :deep(.dot) { width: 7px; height: 7px; border-radius: 50%; background: var(--accent); }
:where(.automation-chip.warn):is(.automation-chip.warn) { color: var(--danger, #e06c6c); border-color: currentColor; }
:where(.automation-chip.warn):is(.automation-chip.warn) :deep(.dot) { background: currentColor; }
:where(.automation-host):is(.automation-host) { display: flex; flex-direction: column; min-height: 0; flex: 1; }
:where(.global-search):is(.global-search) {
  flex: 1;
  width: auto;
  min-width: 180px;
  max-width: 360px;
  background: var(--search-bg);
  border: 0;
  border-radius: 3px;
  margin-left: auto;
}
:where(.global-search):is(.global-search) :deep(button) {
  font-size: 11px;
}
:where(.toolbar-status):is(.toolbar-status) {
  font-size: 11px;
  white-space: nowrap;
  max-width: 100px;
  overflow: hidden;
  text-overflow: ellipsis;
}
:where(.match-workspace):is(.match-workspace) {
  padding: 0 28px 14px;
  gap: 0;
  overflow: hidden;
}
:where(.match-workspace):is(.match-workspace) :deep(>.roster-message) {
  font-size: 10px;
  margin: 0 0 4px;
  line-height: 16px;
  flex: none;
}
:where(.players-workspace):is(.players-workspace) {
  overflow: hidden;
}
@media (max-width: 1150px) {
  :where(.workspace-nav):is(.workspace-nav) {
    margin-left: 2px;
    gap: 15px;
  }

}
@media (max-width: 1150px) {
  :where(.nav-wordmark):is(.nav-wordmark) {
    font-size: 16px;
  }

}
@media (max-width: 1150px) {
  :where(.global-search):is(.global-search) {
    width: auto;
  }

}
@media (max-width: 1150px) {
  :where(.toolbar-status):is(.toolbar-status) {
    display: none;
  }

}
@media (max-width: 1150px) {
  :where(.match-workspace):is(.match-workspace) {
    padding-inline: 20px;
  }

}
@media (max-width: 999px) {
  :where(.nav-wordmark):is(.nav-wordmark) {
    font-size: 14px;
  }
}
@media (max-width: 999px) {
  :where(.workspace-nav):is(.workspace-nav) {
    gap: 13px;
  }
}
@media (max-width: 999px) {
  :where(.workspace-nav):is(.workspace-nav) :deep(button) {
    font-size: 11px;
  }
}
@media (max-width: 999px) {
  :where(.global-search):is(.global-search) {
    width: auto;
    gap: 5px;
  }
}
@media (max-width: 999px) {
  :where(.global-search):is(.global-search) :deep(button) {
    padding: 4px 6px;
    font-size: 11px;
  }
}
@media (max-width: 999px) {
  :where(.match-workspace):is(.match-workspace) {
    padding-inline: 18px;
  }
}
:where(.players-workspace):is(.players-workspace) :deep(.rank-query) {
  color: #f4e5c8;
  border-color: #a1ad8e80;
  background: #243b34;
}
:where(.match-workspace):is(.match-workspace) :deep(.card-intent) {
  top: 58px;
  right: 10px;
  font-size: 10px;
}
:where(.match-workspace):is(.match-workspace) :deep(.current-hero) {
  min-height: 25px;
  gap: 5px;
  font-size: 12px;
  padding: 4px 0;
}
:where(.match-workspace):is(.match-workspace) :deep(.current-hero>span) {
  font-size: 12px;
}
:where(.match-workspace):is(.match-workspace) :deep(.current-hero>b) {
  font-size: 12px;
}
:where(.match-workspace):is(.match-workspace) :deep(.current-hero>small) {
  display: none;
}
:where(.match-workspace):is(.match-workspace) :deep(.block-caption) {
  display: flex;
  justify-content: space-between;
  font-size: 11px;
}
:where(.match-workspace):is(.match-workspace) :deep(.block-caption small) {
  font-size: 10px;
}
:where(.match-workspace):is(.match-workspace) :deep(.recent-games) {
  gap: 5px;
}
:where(.match-workspace):is(.match-workspace) :deep(.recent-game>small) {
  font-size: 10px;
}
:where(.match-workspace):is(.match-workspace) :deep(.main-heroes-row) {
  display: flex;
  min-height: 24px;
  gap: 6px;
}
:where(.match-workspace):is(.match-workspace) :deep(.main-heroes-row>span:first-child) {
  font-size: 11px;
}
:where(.match-workspace):is(.match-workspace) :deep(.main-hero small) {
  font-size: 11px;
}
:where(.match-workspace):is(.match-workspace) :deep(.main-heroes) {
  gap: 7px;
}
:where(.match-workspace):is(.match-workspace) :deep(.card-freshness) {
  font-size: 11px;
}
@media (max-width: 1150px) { :where(.nav-full):is(.workspace-nav .nav-full) { display: none; } }
@media (max-width: 1150px) { :where(.nav-short):is(.workspace-nav .nav-short) { display: inline; } }
:where(.match-workspace.review-host):is(.match-workspace.review-host) {padding:0;overflow:hidden;}
.settings-trigger { position: relative; }
.update-dot { position: absolute; top: 6px; right: 6px; width: 6px; height: 6px; border-radius: 50%; background: var(--accent); }
</style>

<style scoped>
.query-context {display:inline-flex;align-items:center;gap:6px}
.query-context button {display:inline-flex;align-items:center;justify-content:center;gap:5px;padding:5px 10px;border-radius:7px;border:1px solid var(--lp-line);background:var(--lp-bg);color:var(--lp-ink-2);font-size:12px;font-weight:500;cursor:pointer;white-space:nowrap}
.query-context .pin-btn {width:28px;height:28px;padding:0}
.query-context button:hover:not(:disabled),.query-context button[aria-pressed=true] {background:var(--lp-brand-soft);border-color:var(--lp-brand-border);color:var(--lp-brand)}
.desktop-app.workbench {--titlebar-height:48px;display:grid;grid-template-columns:var(--lp-rail-w) minmax(0,1fr);grid-template-rows:auto minmax(0,1fr);background:var(--lp-bg)}
.desktop-app.workbench.rail-collapsed {grid-template-columns:var(--lp-rail-compact-w) minmax(0,1fr)}
.desktop-app.workbench :deep(.desktop-titlebar) {height:48px;background:var(--lp-rail);border-bottom:1px solid var(--lp-line)}
.desktop-app.workbench :deep(.nav-wordmark) {color:var(--lp-ink)}
.desktop-app.workbench :deep(.nav-wordmark > span:last-child) {color:var(--lp-brand)}
.workbench :deep(.theme-switch) {margin-left:auto;position:relative;display:inline-flex;align-items:center;justify-content:space-between;width:52px;height:26px;padding:0 6px;border-radius:999px;border:1px solid var(--lp-line);background:var(--lp-bg);color:var(--lp-ink-3);cursor:pointer;flex:none;transition:border-color 140ms ease}
.workbench :deep(.theme-switch:hover) {border-color:var(--lp-brand-border)}
.workbench :deep(.theme-switch-icon) {position:relative;z-index:1;display:grid;place-items:center;width:14px;height:14px;transition:color 180ms ease}
.workbench :deep(.theme-switch-icon.active) {color:var(--lp-brand)}
.workbench :deep(.theme-switch-thumb) {position:absolute;top:2px;left:2px;width:20px;height:20px;border-radius:50%;background:var(--lp-brand-soft);border:1px solid var(--lp-brand-border);transform:translateX(0);transition:transform 200ms cubic-bezier(0.22,1,0.36,1)}
.workbench :deep(.theme-switch-thumb.dark) {transform:translateX(26px)}
.workbench :deep(.theme-select) {margin-left:auto}
.workbench>.app-main {grid-column:2;grid-row:2}
@media(max-width:1080px){.desktop-app.workbench {grid-template-columns:var(--lp-rail-compact-w) minmax(0,1fr)}}
</style>
