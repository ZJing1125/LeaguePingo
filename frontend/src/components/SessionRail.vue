<script setup lang="ts">
import { computed, nextTick, ref } from 'vue';
import type { Participant } from '../../bindings/leaguepingo/internal/core/models';
import { uiText } from '../uiText';
import { playerName } from '../presentation';
import AppIcon from './AppIcon.vue';

type View = 'home' | 'players' | 'match' | 'automation' | 'hextech';
const props = defineProps<{
  view:View; tabs:Participant[]; active:string; pinned:string; stage:string;
  collapsed?:boolean;
  automationCount?:number; automationWarning?:boolean;
  acceptEnabled?:boolean; postEnabled?:boolean; briefEnabled?:boolean;
}>();
const emit = defineEmits<{navigate:[view:View]; player:[key:string]; closeTab:[key:string]; search:[query:string]; toggleCollapse:[]}>();
const copy = uiText.workspace;
const searchOpen = ref(false);
const searchInput = ref<HTMLInputElement>();
const filter = ref('');
const autoOpen = ref(false);
const autoButton = ref<HTMLButtonElement>();
function dismissAuto() {
  if (!autoOpen.value) return;
  autoOpen.value = false;
  autoButton.value?.focus();
}
const matches = computed(() => props.tabs.filter(p => playerName(p).toLowerCase().includes(filter.value.trim().toLowerCase())));
const autoItems = computed(() => [
  [copy.autoAcceptLabel, !!props.acceptEnabled],
  [copy.autoPostLabel, !!props.postEnabled],
  [copy.autoBriefLabel, !!props.briefEnabled],
] as const);

async function open() {
  autoOpen.value = false;
  if (props.collapsed) emit('toggleCollapse');
  searchOpen.value = true;
  filter.value = '';
  await nextTick();
  searchInput.value?.focus();
}
function close() {
  autoOpen.value = false;
  searchOpen.value = false;
}
function toggleSearch() {
  if (searchOpen.value && !props.collapsed) close();
  else void open();
}
function select(key:string) {
  close();
  emit('player',key);
}
function submit() {
  const q = filter.value.trim();
  if (!q.includes('#') && matches.value.length) return select(matches.value[0]!.key);
  if (!q) return;
  close();
  emit('search',q);
}
function toggleAuto() {
  searchOpen.value = false;
  if (props.collapsed) openAutomation();
  else autoOpen.value = !autoOpen.value;
}
function openAutomation() {
  autoOpen.value = false;
  emit('navigate','automation');
}
defineExpose({open,close});
</script>

<template>
  <nav class="sessions" :class="{ collapsed }" :aria-label="uiText.app.workspace">
    <!-- 顶部四个纯页面切换导航 -->
    <button :aria-current="view==='home' ? 'page':undefined" :title="copy.home" @click="close();emit('navigate','home')">
      <AppIcon name="user"/>
      <span class="label-full">{{ copy.home }}</span>
      <span class="label-short">{{ copy.shortLabels.home }}</span>
    </button>

    <button :aria-current="view==='match' ? 'page':undefined" :title="copy.stage" @click="close();emit('navigate','match')">
      <AppIcon name="match"/>
      <span class="label-full">{{ copy.stage }}</span>
      <span class="label-short">{{ copy.shortLabels.match }}</span>
    </button>

    <button :aria-current="view==='players' ? 'page':undefined" :title="uiText.app.playerHistoryNav" @click="close();emit('navigate','players')">
      <AppIcon name="history"/>
      <span class="label-full">{{ uiText.app.playerHistoryNav }}</span>
      <span class="label-short">{{ copy.shortLabels.players }}</span>
    </button>

    <button :aria-current="view==='automation' ? 'page':undefined" :title="uiText.common.automation" @click="close();emit('navigate','automation')">
      <AppIcon name="shield"/>
      <span class="label-full">{{ uiText.common.automation }}</span>
      <span class="label-short">{{ copy.shortLabels.automation }}</span>
    </button>

    <button :aria-current="view==='hextech' ? 'page':undefined" :title="uiText.hextechView.title" @click="close();emit('navigate','hextech')">
      <AppIcon name="sparkles"/>
      <span class="label-full">{{ uiText.hextechView.title }}</span>
      <span class="label-short">{{ copy.shortLabels.hextech }}</span>
    </button>

    <!-- 已打开的玩家查询会话（替代重复的顶部 PlayerTabs，内置单行关闭按钮） -->
    <section v-if="tabs.length">
      <h2>{{ copy.rooms }}</h2>
      <div v-for="p in tabs" :key="p.key" class="session-entry">
        <button class="session-btn" :aria-pressed="view==='players' && p.key===active" :title="playerName(p)" @click="select(p.key)">
          <AppIcon v-if="p.key===pinned" name="pin" :size="13" :title="copy.pinned"/>
          <span class="label-full session-name">{{ playerName(p) }}</span>
        </button>
        <button type="button" class="session-close" :aria-label="uiText.common.closeDetails" @click.stop="emit('closeTab', p.key)">
          <AppIcon name="close" :size="12"/>
        </button>
      </div>
    </section>

    <!-- 底部独立功能区：搜索玩家（与上方四导航隔离）+ 自动化状态与收起侧栏 -->
    <footer class="rail-dock" @keydown.esc="dismissAuto">
      <div class="search-cluster">
        <div v-if="searchOpen && !collapsed && filter.trim() && matches.length" class="inline-matches">
          <button v-for="p in matches" :key="p.key" type="button" class="inline-match" @click="select(p.key)">{{ playerName(p) }}</button>
        </div>
        <form v-if="searchOpen && !collapsed" class="inline-search" @submit.prevent="submit" @keydown.esc.stop.prevent="close()">
          <input ref="searchInput" v-model="filter" :placeholder="uiText.app.searchPlaceholder" :aria-label="copy.find" autocomplete="off"/>
          <button type="submit" class="inline-go" :title="uiText.common.search"><AppIcon name="chevron" :size="14"/></button>
        </form>
        <button class="search-action" :aria-expanded="searchOpen && !collapsed" :title="copy.find" aria-keyshortcuts="Control+k" @click="toggleSearch">
          <AppIcon name="search" :size="15"/>
          <span class="label-full">{{ copy.find }}</span>
          <span class="label-short">{{ copy.shortLabels.search }}</span>
        </button>
      </div>

      <div v-if="autoOpen && !collapsed" class="auto-popover" role="region" :aria-label="copy.autoDock">
        <div v-for="[label,enabled] in autoItems" :key="label" class="auto-row">
          <span>{{ label }}</span>
          <b :class="{on:enabled}">{{ enabled ? copy.autoOn : copy.autoOff }}</b>
        </div>
        <button class="auto-manage" @click="openAutomation">{{ copy.autoManage }}</button>
      </div>
      <div class="dock-row">
        <button ref="autoButton" class="auto-dock" :class="{warn:automationWarning}" :aria-expanded="autoOpen && !collapsed" :title="`${copy.autoDock} · ${copy.autoSummary(automationCount ?? 0)}`" @click="toggleAuto">
          <i class="dock-dot" :class="{on:(automationCount ?? 0) > 0, warn:automationWarning}" aria-hidden="true"></i>
          <span class="label-full">{{ copy.autoDock }}</span>
          <span class="label-short">{{ copy.shortLabels.auto }}</span>
          <small>{{ copy.autoSummary(automationCount ?? 0) }}</small>
        </button>
        <button class="rail-toggle" :aria-expanded="!collapsed" :title="collapsed ? copy.railExpand : copy.railCollapse" @click="autoOpen=false;emit('toggleCollapse')">
          <AppIcon :name="collapsed ? 'panel-open' : 'panel-close'" :size="15"/>
          <span class="label-short">{{ collapsed ? copy.shortLabels.expand : copy.shortLabels.collapse }}</span>
        </button>
      </div>
    </footer>
  </nav>
</template>

<style scoped>
.sessions {display:flex;flex-direction:column;gap:3px;padding:12px 10px 12px;overflow:auto;background:var(--lp-rail);color:var(--lp-ink-2);border-right:1px solid var(--lp-line)}
button {display:flex;width:100%;align-items:center;gap:10px;padding:8px 10px;min-height:36px;text-align:left;border:0;border-radius:8px;color:inherit;background:none;font:500 13px var(--lp-font-sans);cursor:pointer;overflow-wrap:anywhere;transition:background var(--lp-motion-hover) ease,color var(--lp-motion-hover) ease,transform var(--lp-motion-press) var(--lp-motion-spring)}
button:hover {background:var(--lp-elev);color:var(--lp-ink)}
button:active {transform:scale(0.975)}
button[aria-current],button[aria-pressed=true] {background:var(--lp-brand-soft);color:var(--lp-brand);font-weight:600;box-shadow:inset 3px 0 0 var(--lp-brand)}
.label-short {display:none;font-size:10px;line-height:1.1;white-space:nowrap}

section {margin-top:12px;padding-top:4px;border-top:1px solid var(--lp-line)}
h2 {font-size:11px;font-weight:600;letter-spacing:0.03em;margin:8px 10px;color:var(--lp-muted)}
.session-entry {position:relative;display:flex;align-items:center}
.session-btn {padding-right:28px;min-height:34px;font-size:12.5px}
.session-name {min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.session-close {position:absolute;right:4px;width:22px;min-height:22px;padding:0;justify-content:center;border-radius:5px;color:var(--lp-muted);opacity:0;transition:opacity 110ms ease,background 110ms ease,color 110ms ease}
.session-entry:hover .session-close,.session-close:focus-visible {opacity:1}
.session-close:hover {background:var(--lp-elev);color:var(--lp-ink)}

.rail-dock {margin-top:auto;padding-top:10px;border-top:1px solid var(--lp-line);display:flex;flex-direction:column;gap:6px;position:relative}
.search-cluster {display:flex;flex-direction:column;gap:4px}
.search-action {background:var(--lp-solid);border:1px solid var(--lp-line);min-height:34px;padding:6px 10px;font-size:12.5px;color:var(--lp-ink-2)}
.search-action:hover,.search-action[aria-expanded=true] {border-color:var(--lp-brand-border);color:var(--lp-brand)}
.inline-search {display:flex;align-items:center;gap:4px;padding:3px 4px 3px 8px;border-radius:8px;background:var(--lp-solid);border:1px solid var(--lp-brand-border);animation:inlineIn 140ms var(--lp-motion-ease)}
@keyframes inlineIn {from {opacity:0;transform:translateY(3px)} to {opacity:1;transform:translateY(0)}}
.inline-search input {flex:1;min-width:0;border:0;outline:none;background:transparent;color:var(--lp-ink);font:12px var(--lp-font-sans);padding:4px 0}
.inline-search input::placeholder {color:var(--lp-muted)}
.inline-go {width:26px;min-height:26px;padding:0;justify-content:center;border-radius:6px;background:var(--lp-brand-soft);color:var(--lp-brand);flex:none}
.inline-matches {display:flex;flex-direction:column;gap:2px;padding:4px;border-radius:8px;background:var(--lp-solid);border:1px solid var(--lp-line)}
.inline-match {min-height:28px;padding:4px 8px;font-size:12px;color:var(--lp-ink-2)}

.dock-row {display:flex;align-items:center;gap:6px}
.auto-dock {flex:1;min-width:0;background:var(--lp-solid);border:1px solid var(--lp-line);min-height:34px;padding:6px 9px;font-size:12px;gap:7px}
.auto-dock:hover {border-color:var(--lp-line-hi)}
.auto-dock.warn {border-color:var(--lp-enemy)}
.auto-dock small {margin-left:auto;color:var(--lp-brand);font-size:11px;font-weight:600;white-space:nowrap}
.rail-toggle {width:34px;min-height:34px;padding:0;justify-content:center;flex:none;border:1px solid var(--lp-line);background:var(--lp-solid);color:var(--lp-muted);border-radius:8px}
.rail-toggle:hover {border-color:var(--lp-line-hi);color:var(--lp-ink);background:var(--lp-elev)}

.dock-dot {width:7px;height:7px;border-radius:50%;background:var(--lp-muted);flex:none}
.dock-dot.on {background:var(--lp-brand);box-shadow:0 0 0 3px var(--lp-brand-soft)}
.dock-dot.warn {background:var(--lp-enemy)}
.auto-popover {padding:10px;border-radius:12px;background:var(--lp-panel);backdrop-filter:blur(18px) saturate(135%);-webkit-backdrop-filter:blur(18px) saturate(135%);border:1px solid var(--lp-line-hi);box-shadow:0 18px 44px rgba(0,0,0,0.34);display:flex;flex-direction:column;gap:5px;font-size:12px}
.auto-row {display:flex;align-items:center;justify-content:space-between;padding:5px 8px;border-radius:7px;background:var(--lp-elev)}
.auto-row b {font-size:11px;font-weight:650;color:var(--lp-muted)}
.auto-row b.on {color:var(--lp-brand)}
.auto-manage {min-height:30px;padding:5px 8px;justify-content:center;font-size:12px;color:var(--lp-brand);background:var(--lp-brand-soft)}

/* Collapsed rail: icon + 2-char label so every action stays unmistakable */
.sessions.collapsed {padding-inline:6px}
.sessions.collapsed>button,.sessions.collapsed .search-action,.sessions.collapsed .auto-dock,.sessions.collapsed .rail-toggle {flex-direction:column;justify-content:center;gap:3px;padding:7px 4px;min-height:46px;width:100%}
.sessions.collapsed .dock-row {flex-direction:column;gap:5px}
.sessions.collapsed .label-full,.sessions.collapsed section,.sessions.collapsed .auto-dock small,.sessions.collapsed .auto-popover,.sessions.collapsed .inline-search,.sessions.collapsed .inline-matches {display:none}
.sessions.collapsed .label-short {display:block}

@media(max-width:1080px){
  .sessions {padding-inline:6px;overflow:visible}
  .sessions>button,.search-action,.auto-dock,.rail-toggle {flex-direction:column;justify-content:center;gap:3px;padding:7px 4px;min-height:46px;width:100%}
  .dock-row {flex-direction:column;gap:5px}
  .label-full,section,.auto-dock small {display:none}
  .auto-popover {position:absolute;left:56px;bottom:0;width:210px;z-index:20;background:var(--lp-solid)}
  .label-short {display:block}
  .search-cluster {position:relative}
  .inline-search {position:absolute;left:56px;bottom:0;width:210px;z-index:20;box-shadow:0 12px 32px rgba(0,0,0,0.42)}
  .inline-matches {position:absolute;left:56px;bottom:40px;width:210px;z-index:20;box-shadow:0 12px 32px rgba(0,0,0,0.42)}
}
@media(prefers-reduced-motion:reduce){button,.inline-search {transition-property:opacity,background-color,color,border-color;transition-duration:90ms;animation:none}button:active {transform:none}}
</style>
