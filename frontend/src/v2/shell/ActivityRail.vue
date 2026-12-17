<script setup lang="ts">
import { ref } from 'vue';
import type { Participant } from '../../../bindings/leaguepingo/internal/core/models';
import { assetVersion } from '../../gameAssets';
import { playerName } from '../../presentation';
import { uiText } from '../../uiText';
import AppIcon from '../../components/AppIcon.vue';
import GameIcon from '../../components/GameIcon.vue';

export type V2Route = 'stage' | 'archive' | 'hextech';

defineProps<{
  route: V2Route;
  stageTag: string;
  tabs: Participant[];
  activeTabKey: string;
  pinnedKey: string;
  selfName: string;
  selfRank: string;
  autoCount: number;
  autoWarning: boolean;
  acceptEnabled: boolean;
  postEnabled: boolean;
  briefEnabled: boolean;
}>();

const emit = defineEmits<{
  navigate: [route: V2Route];
  selectTab: [key: string];
  closeTab: [key: string];
  openCmd: [];
  openSettings: [tab?: 'appearance' | 'hud' | 'auto' | 'diagnostics'];
}>();

const copy = uiText.v2;
const autoOpen = ref(false);
</script>

<template>
  <aside class="v2-rail" :aria-label="uiText.app.workspace">
    <div class="rail-top">
      <div class="brand-row">
        <div class="brand-id">
          <span class="brand-mark">LP</span>
          <span class="rail-text brand-name">League<em>Pingo</em></span>
        </div>
        <span class="patch-pill rail-badge">{{ assetVersion }}</span>
      </div>

      <button class="cmd-trigger" :title="copy.nav.searchPlaceholder" aria-keyshortcuts="Control+k" @click="emit('openCmd')">
        <AppIcon name="search" :size="14" />
        <span class="rail-text cmd-placeholder">{{ copy.nav.searchPlaceholder }}</span>
        <kbd class="rail-badge">Ctrl K</kbd>
      </button>

      <nav class="rail-group">
        <div class="rail-group-label rail-text">{{ copy.nav.mainGroup }}</div>
        <button
          class="rail-btn"
          :aria-current="route === 'stage' ? 'page' : undefined"
          :title="copy.nav.stage"
          @click="autoOpen = false; emit('navigate', 'stage')"
        >
          <span class="nav-dot" :class="{ active: route === 'stage' }"></span>
          <span class="rail-text nav-label">{{ copy.nav.stage }}</span>
          <span class="rail-badge stage-pill">{{ stageTag }}</span>
        </button>

        <button
          class="rail-btn"
          :aria-current="route === 'archive' && !activeTabKey ? 'page' : undefined"
          :title="copy.nav.archive"
          @click="autoOpen = false; emit('navigate', 'archive')"
        >
          <AppIcon name="history" :size="15" />
          <span class="rail-text nav-label">{{ copy.nav.archive }}</span>
        </button>

        <button
          class="rail-btn"
          :aria-current="route === 'hextech' ? 'page' : undefined"
          :title="copy.nav.hextech"
          @click="autoOpen = false; emit('navigate', 'hextech')"
        >
          <AppIcon name="match" :size="15" />
          <span class="rail-text nav-label">{{ copy.nav.hextech }}</span>
        </button>
      </nav>

      <div v-if="tabs.length" class="rail-group pinned-group">
        <div class="rail-group-label rail-text">
          <span>{{ copy.nav.pinnedGroup }}</span>
          <span>{{ tabs.length }}</span>
        </div>
        <div v-for="p in tabs" :key="p.key" class="tab-row">
          <button
            class="rail-btn tab-main"
            :aria-current="route === 'archive' && activeTabKey === p.key ? 'page' : undefined"
            :title="playerName(p)"
            @click="autoOpen = false; emit('selectTab', p.key)"
          >
            <GameIcon v-if="p.championId" :id="p.championId" :size="18" />
            <AppIcon v-else name="user" :size="15" />
            <span class="rail-text nav-label">{{ playerName(p) }}</span>
            <AppIcon v-if="p.key === pinnedKey" name="pin" :size="12" class="rail-badge pin-icon" />
          </button>
          <button
            class="tab-close rail-badge"
            :aria-label="copy.nav.closeTab"
            @click.stop="emit('closeTab', p.key)"
          >×</button>
        </div>
      </div>
    </div>

    <footer class="rail-dock">
      <div v-if="autoOpen" class="auto-popover" role="region" :aria-label="copy.auto.title">
        <div class="auto-pop-head">
          <strong>{{ copy.auto.title }}</strong>
          <button class="pop-close" @click="autoOpen = false">{{ copy.common.close }}</button>
        </div>
        <div class="auto-pop-row">
          <span>{{ copy.auto.accept }}</span>
          <b :class="{ on: acceptEnabled }">{{ acceptEnabled ? copy.auto.on : copy.auto.off }}</b>
        </div>
        <div class="auto-pop-row">
          <span>{{ copy.auto.returnRoom }}</span>
          <b :class="{ on: postEnabled }">{{ postEnabled ? copy.auto.on : copy.auto.off }}</b>
        </div>
        <div class="auto-pop-row">
          <span>{{ copy.auto.brief }}</span>
          <b :class="{ on: briefEnabled }">{{ briefEnabled ? copy.auto.on : copy.auto.off }}</b>
        </div>
        <button class="auto-pop-cta" @click="autoOpen = false; emit('openSettings', 'auto')">
          {{ copy.auto.manageAll }}
        </button>
      </div>

      <div class="dock-actions">
        <button
          class="dock-auto-btn"
          :class="{ warn: autoWarning }"
          :aria-expanded="autoOpen"
          :title="copy.auto.title"
          @click="autoOpen = !autoOpen"
        >
          <i class="dock-dot" :class="{ on: autoCount > 0, warn: autoWarning }" aria-hidden="true"></i>
          <span class="rail-text dock-label">{{ copy.auto.title }}</span>
          <small class="rail-badge">{{ copy.auto.enabledCount(autoCount) }}</small>
        </button>

        <button
          class="dock-settings-btn"
          :title="copy.nav.settings"
          :aria-label="copy.nav.settings"
          @click="autoOpen = false; emit('openSettings', 'appearance')"
        >
          <AppIcon name="settings" :size="15" />
        </button>
      </div>

      <div v-if="selfName" class="self-footer rail-text">
        <span class="self-name">{{ selfName }}</span>
        <span v-if="selfRank" class="self-rank">{{ selfRank }}</span>
      </div>
    </footer>
  </aside>
</template>

<style scoped>
.v2-rail {
  width: 218px;
  height: 100%;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  padding: 12px 10px 10px;
  background: var(--lp-rail);
  border-right: 1px solid var(--lp-line);
  position: relative;
  z-index: 8;
  flex: none;
}
.rail-top {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-height: 0;
  overflow-y: auto;
}
.brand-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 2px 4px;
  -webkit-app-region: drag;
}
.brand-id {
  display: flex;
  align-items: center;
  gap: 8px;
}
.brand-mark {
  width: 24px;
  height: 24px;
  border-radius: 6px;
  background: var(--lp-ally-soft);
  border: 1px solid rgba(116, 235, 198, 0.38);
  color: var(--lp-ally);
  font-size: 10.5px;
  font-weight: 900;
  display: grid;
  place-items: center;
  flex: none;
}
.brand-name {
  font-size: 14.5px;
  font-weight: 800;
  letter-spacing: -0.02em;
  color: var(--lp-ink);
}
.brand-name em {
  font-style: normal;
  color: var(--lp-ally);
}
.patch-pill {
  padding: 1px 6px;
  border-radius: 999px;
  font-size: 10.5px;
  font-weight: 700;
  background: var(--lp-ally-soft);
  color: var(--lp-ally);
}

.cmd-trigger {
  width: 100%;
  height: 34px;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 0 9px;
  border-radius: 8px;
  border: 1px solid transparent;
  box-shadow: var(--lp-shadow-ring);
  background: var(--lp-solid);
  color: var(--lp-muted);
  font-size: 12px;
  cursor: pointer;
  transition: box-shadow 140ms ease, color 140ms ease, transform 130ms var(--lp-ease-out);
}
.cmd-trigger:hover {
  box-shadow: var(--lp-shadow-ring-hover);
  color: var(--lp-ink-2);
}
.cmd-trigger:active {
  transform: scale(0.98);
}
.cmd-placeholder {
  flex: 1;
  text-align: left;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.cmd-trigger kbd {
  padding: 1px 5px;
  border-radius: 4px;
  background: var(--lp-elev);
  color: var(--lp-ink-2);
  font-family: var(--lp-font-mono);
  font-size: 10px;
}

.rail-group {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.rail-group-label {
  display: flex;
  justify-content: space-between;
  padding: 2px 8px 4px;
  font-size: 11px;
  font-weight: 600;
  color: var(--lp-muted);
}
.rail-btn {
  width: 100%;
  min-height: 34px;
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 6px 10px 6px 9px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: var(--lp-ink-2);
  font-size: 12.5px;
  font-weight: 500;
  text-align: left;
  cursor: pointer;
  transition: background-color 130ms ease, color 130ms ease, transform 130ms var(--lp-ease-out);
}
.rail-btn:hover {
  background: var(--lp-elev);
  color: var(--lp-ink);
}
.rail-btn:active {
  transform: scale(0.97);
}
.rail-btn[aria-current="page"] {
  background: var(--lp-ally-soft);
  color: var(--lp-ink);
  font-weight: 700;
  box-shadow: inset 2.5px 0 0 var(--lp-ally);
}
.nav-dot {
  width: 7px;
  height: 7px;
  margin: 0 4px;
  border-radius: 50%;
  background: var(--lp-muted);
  flex: none;
}
.nav-dot.active {
  background: var(--lp-ally);
}
.nav-label {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.stage-pill {
  font-size: 10.5px;
  font-weight: 700;
  color: var(--lp-ally);
}

.tab-row {
  display: flex;
  align-items: center;
  gap: 2px;
}
.tab-main {
  flex: 1;
  min-width: 0;
}
.pin-icon {
  color: var(--lp-ally);
  flex: none;
}
.tab-close {
  width: 24px;
  height: 24px;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--lp-muted);
  cursor: pointer;
  display: grid;
  place-items: center;
  flex: none;
}
.tab-close:hover {
  background: var(--lp-elev);
  color: var(--lp-ink);
}

.rail-dock {
  position: relative;
  padding-top: 10px;
  border-top: 1px solid var(--lp-line);
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.dock-actions {
  display: flex;
  align-items: center;
  gap: 6px;
}
.dock-auto-btn {
  flex: 1;
  min-width: 0;
  height: 34px;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 0 9px;
  border-radius: 8px;
  border: 1px solid transparent;
  box-shadow: var(--lp-shadow-ring);
  background: var(--lp-solid);
  color: var(--lp-ink-2);
  font-size: 12px;
  cursor: pointer;
  transition: box-shadow 130ms ease, transform 130ms var(--lp-ease-out);
}
.dock-auto-btn:hover {
  box-shadow: var(--lp-shadow-ring-hover);
  color: var(--lp-ink);
}
.dock-auto-btn:active {
  transform: scale(0.97);
}
.dock-auto-btn.warn {
  box-shadow: 0 0 0 1px var(--lp-enemy);
}
.dock-label {
  flex: 1;
  text-align: left;
  font-weight: 600;
}
.dock-auto-btn small {
  font-size: 11px;
  color: var(--lp-muted);
}
.dock-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--lp-muted);
  flex: none;
}
.dock-dot.on {
  background: var(--lp-ally);
}
.dock-dot.warn {
  background: var(--lp-enemy);
}
.dock-settings-btn {
  width: 34px;
  height: 34px;
  border-radius: 8px;
  border: 1px solid transparent;
  box-shadow: var(--lp-shadow-ring);
  background: var(--lp-solid);
  color: var(--lp-ink-2);
  display: grid;
  place-items: center;
  cursor: pointer;
  flex: none;
  transition: box-shadow 130ms ease, color 130ms ease, transform 130ms var(--lp-ease-out);
}
.dock-settings-btn:hover {
  box-shadow: var(--lp-shadow-ring-hover);
  color: var(--lp-ink);
}
.dock-settings-btn:active {
  transform: scale(0.95);
}

.auto-popover {
  position: absolute;
  left: 0;
  bottom: calc(100% + 8px);
  width: 248px;
  padding: 10px;
  border-radius: 12px;
  background: var(--lp-solid);
  box-shadow: var(--lp-shadow-float);
  display: flex;
  flex-direction: column;
  gap: 6px;
  z-index: 20;
  transform-origin: bottom left;
  animation: v2-pop-in 180ms var(--lp-ease-out) both;
}
@keyframes v2-pop-in {
  from { opacity: 0; transform: scale(0.96) translateY(4px); }
  to { opacity: 1; transform: scale(1) translateY(0); }
}
.auto-pop-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12px;
  padding: 0 2px 4px;
}
.pop-close {
  border: 0;
  background: none;
  color: var(--lp-muted);
  font-size: 11px;
  cursor: pointer;
}
.auto-pop-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 6px 8px;
  border-radius: 6px;
  background: var(--lp-elev);
  font-size: 12px;
}
.auto-pop-row b {
  font-size: 11px;
  color: var(--lp-muted);
}
.auto-pop-row b.on {
  color: var(--lp-ally);
}
.auto-pop-cta {
  height: 30px;
  border: 0;
  border-radius: 6px;
  background: var(--lp-ally-soft);
  color: var(--lp-ally);
  font-size: 12px;
  font-weight: 650;
  cursor: pointer;
}

.self-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 4px;
  font-size: 11px;
  color: var(--lp-muted);
  gap: 6px;
}
.self-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.self-rank {
  color: var(--lp-ink-2);
  flex: none;
}

@media (max-width: 1080px) {
  .v2-rail {
    width: 62px;
    padding: 10px 6px;
    align-items: center;
  }
  .rail-text,
  .rail-badge {
    display: none !important;
  }
  .brand-row {
    justify-content: center;
  }
  .cmd-trigger,
  .rail-btn,
  .dock-auto-btn {
    justify-content: center;
    padding: 0;
  }
  .dock-actions {
    flex-direction: column;
    width: 100%;
  }
  .dock-auto-btn,
  .dock-settings-btn {
    width: 40px;
  }
}
</style>
