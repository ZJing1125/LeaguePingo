<script setup lang="ts">
import { computed, ref } from 'vue';
import type { Participant } from '../../bindings/leaguepingo/internal/core/models';
import { uiText } from '../uiText';
import { playerName } from '../presentation';
import AppIcon from './AppIcon.vue';

type View = 'home' | 'players' | 'match' | 'automation';
const props = defineProps<{
  view:View; tabs:Participant[]; active:string; pinned:string; stage:string;
  automationCount?:number; automationWarning?:boolean;
  acceptEnabled?:boolean; postEnabled?:boolean; briefEnabled?:boolean;
}>();
const emit = defineEmits<{navigate:[view:View]; player:[key:string]; search:[query:string]}>();
const copy = uiText.workspace;
const dialog = ref<HTMLDialogElement>();
const filter = ref('');
const autoOpen = ref(false);
const matches = computed(() => props.tabs.filter(p => playerName(p).toLowerCase().includes(filter.value.trim().toLowerCase())));
const entries = [
  ['match','match',copy.stage],['home','user',copy.home],['players','history',uiText.app.playerHistoryNav],
  ['automation','shield',uiText.common.automation],
] as const;
const autoItems = computed(() => [
  [copy.autoAcceptLabel, !!props.acceptEnabled],
  [copy.autoPostLabel, !!props.postEnabled],
  [copy.autoBriefLabel, !!props.briefEnabled],
] as const);
function open() {
  autoOpen.value = false;
  filter.value = '';
  dialog.value?.showModal();
}
function close() {
  autoOpen.value = false;
  dialog.value?.close();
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
function openAutomation() {
  autoOpen.value = false;
  emit('navigate','automation');
}
defineExpose({open,close});
</script>

<template>
  <nav class="sessions" :aria-label="uiText.app.workspace">
    <button :title="copy.find" aria-keyshortcuts="Control+k" @click="open"><AppIcon name="search"/><span>{{ copy.find }}</span><kbd>{{ copy.searchKey }}</kbd></button>
    <button v-for="[key,icon,label] in entries" :key="key" :aria-current="view===key ? 'page':undefined" :title="label" @click="autoOpen=false;emit('navigate',key)">
      <AppIcon :name="icon"/><span>{{ label }}</span>
    </button>
    <section v-if="tabs.length">
      <h2>{{ copy.rooms }}</h2>
      <button v-for="p in tabs" :key="p.key" :aria-pressed="view==='players' && p.key===active" @click="select(p.key)"><AppIcon v-if="p.key===pinned" name="pin" :size="14" :title="copy.pinned"/>{{ playerName(p) }}</button>
    </section>
    <footer class="rail-dock">
      <div v-if="autoOpen" class="auto-popover" role="region" :aria-label="copy.autoDock">
        <div v-for="[label,enabled] in autoItems" :key="label" class="auto-row">
          <span>{{ label }}</span>
          <b :class="{on:enabled}">{{ enabled ? copy.autoOn : copy.autoOff }}</b>
        </div>
        <button class="auto-manage" @click="openAutomation">{{ copy.autoManage }}</button>
      </div>
      <button class="auto-dock" :class="{warn:automationWarning}" :aria-expanded="autoOpen" :title="copy.autoDock" @click="autoOpen=!autoOpen">
        <i class="dock-dot" :class="{on:(automationCount ?? 0) > 0, warn:automationWarning}" aria-hidden="true"></i>
        <span>{{ copy.autoDock }}</span>
        <small>{{ copy.autoSummary(automationCount ?? 0) }}</small>
      </button>
    </footer>
    <dialog ref="dialog" :aria-label="copy.find">
      <form @submit.prevent="submit">
        <input v-model="filter" :placeholder="uiText.app.searchPlaceholder" :aria-label="copy.find" autofocus/>
        <button type="submit">{{ uiText.common.search }}</button>
        <button type="button" :aria-label="copy.close" @click="close"><AppIcon name="close"/></button>
      </form>
      <p>{{ copy.searchHint }}</p>
      <button @click="close();emit('navigate','match')"><AppIcon name="match"/>{{ copy.back }} · {{ stage }}</button>
      <button v-for="p in matches" :key="p.key" @click="select(p.key)">{{ playerName(p) }}</button>
    </dialog>
  </nav>
</template>

<style scoped>
.sessions {display:flex;flex-direction:column;gap:3px;padding:14px 10px 12px;overflow:auto;background:var(--lp-rail);color:var(--lp-ink-2);border-right:1px solid var(--lp-line)}
button {display:flex;width:100%;align-items:center;gap:10px;padding:8px 10px;min-height:36px;text-align:left;border:0;border-radius:8px;color:inherit;background:none;font:500 13px var(--lp-font-sans);cursor:pointer;overflow-wrap:anywhere;transition:background var(--lp-motion-hover) ease,color var(--lp-motion-hover) ease,transform var(--lp-motion-press) var(--lp-motion-spring)}
button:hover {background:var(--lp-elev);color:var(--lp-ink)}
button:active {transform:scale(0.975)}
button[aria-current],button[aria-pressed=true] {background:var(--lp-brand-soft);color:var(--lp-brand);font-weight:600;box-shadow:inset 3px 0 0 var(--lp-brand)}
kbd {margin-left:auto;font-family:var(--lp-font-mono);font-size:10.5px;padding:1px 5px;border-radius:4px;border:1px solid var(--lp-line-hi);background:var(--lp-solid);color:var(--lp-muted)}
section {margin-top:12px;padding-top:4px;border-top:1px solid var(--lp-line)}
h2,p {font-size:11px;font-weight:600;letter-spacing:0.03em;margin:8px 10px;color:var(--lp-muted)}
.rail-dock {margin-top:auto;padding-top:10px;border-top:1px solid var(--lp-line);display:flex;flex-direction:column;gap:6px;position:relative}
.auto-dock {background:var(--lp-solid);border:1px solid var(--lp-line);min-height:34px;padding:6px 10px;font-size:12px}
.auto-dock:hover {border-color:var(--lp-line-hi)}
.auto-dock.warn {border-color:var(--lp-enemy)}
.auto-dock small {margin-left:auto;color:var(--lp-brand);font-size:11px;font-weight:600}
.dock-dot {width:7px;height:7px;border-radius:50%;background:var(--lp-muted);flex:none}
.dock-dot.on {background:var(--lp-brand);box-shadow:0 0 0 3px var(--lp-brand-soft)}
.dock-dot.warn {background:var(--lp-enemy)}
.auto-popover {padding:10px;border-radius:12px;background:var(--lp-panel);backdrop-filter:blur(18px) saturate(135%);-webkit-backdrop-filter:blur(18px) saturate(135%);border:1px solid var(--lp-line-hi);box-shadow:0 18px 44px rgba(0,0,0,0.34);display:flex;flex-direction:column;gap:5px;font-size:12px}
.auto-row {display:flex;align-items:center;justify-content:space-between;padding:5px 8px;border-radius:7px;background:var(--lp-elev)}
.auto-row b {font-size:11px;font-weight:650;color:var(--lp-muted)}
.auto-row b.on {color:var(--lp-brand)}
.auto-manage {min-height:30px;padding:5px 8px;justify-content:center;font-size:12px;color:var(--lp-brand);background:var(--lp-brand-soft)}
dialog {margin:auto;padding:16px;width:min(500px,90vw);max-height:65vh;overflow:auto;background:var(--lp-solid);color:var(--lp-ink);border:1px solid var(--lp-line-hi);border-radius:14px;box-shadow:0 24px 64px rgba(0,0,0,0.48)}
dialog::backdrop {background:rgba(7,11,18,0.56);backdrop-filter:blur(6px)}
form {display:flex;align-items:center;gap:6px}
input {flex:1;min-width:0;color:inherit;background:var(--lp-elev);border:1px solid var(--lp-line-hi);padding:9px 11px;border-radius:8px;outline:none}
input:focus {border-color:var(--lp-brand)}
form button {width:auto}
@media(max-width:1080px){.sessions>button,.auto-dock {justify-content:center}.sessions>button span,kbd,section,.auto-dock span,.auto-dock small,.auto-popover {display:none}}
@media(prefers-reduced-motion:reduce){button {transition-property:opacity,background-color,color,border-color;transition-duration:90ms}button:active {transform:none}}
</style>
