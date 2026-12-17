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
.sessions {display:flex;flex-direction:column;gap:5px;padding:18px 10px 12px;overflow:auto;background:var(--lp-rail);color:var(--lp-ink-2);border-right:1px solid var(--lp-line)}
button {display:flex;width:100%;align-items:center;gap:10px;padding:10px;min-height:40px;text-align:left;border:0;border-radius:8px;color:inherit;background:none;font:500 13px var(--lp-font-sans);cursor:pointer;overflow-wrap:anywhere}
button:hover {background:var(--lp-elev)}
button[aria-current],button[aria-pressed=true] {background:var(--lp-ally-soft);color:var(--lp-ally)}
kbd {margin-left:auto;font-size:11px;color:var(--lp-ink-2)}
section {margin-top:14px;border-top:1px solid var(--lp-line)}
h2,p {font-size:12px;margin:12px;color:var(--lp-ink-2)}
.rail-dock {margin-top:auto;padding-top:10px;border-top:1px solid var(--lp-line);display:flex;flex-direction:column;gap:6px}
.auto-dock {background:var(--lp-panel);border:1px solid var(--lp-line);min-height:36px;padding:7px 10px;font-size:12px}
.auto-dock.warn {border-color:var(--lp-enemy)}
.auto-dock small {margin-left:auto;color:var(--lp-muted);font-size:11px}
.dock-dot {width:7px;height:7px;border-radius:50%;background:var(--lp-muted);flex:none}
.dock-dot.on {background:var(--lp-ally)}
.dock-dot.warn {background:var(--lp-enemy)}
.auto-popover {padding:8px;border-radius:10px;background:var(--lp-solid);border:1px solid var(--lp-line-hi);display:flex;flex-direction:column;gap:5px;font-size:12px}
.auto-row {display:flex;align-items:center;justify-content:space-between;padding:4px 6px;border-radius:6px;background:var(--lp-elev)}
.auto-row b {font-size:11px;font-weight:650;color:var(--lp-muted)}
.auto-row b.on {color:var(--lp-ally)}
.auto-manage {min-height:30px;padding:5px 8px;justify-content:center;font-size:12px;color:var(--lp-ally);background:var(--lp-ally-soft)}
dialog {margin:auto;padding:16px;width:min(480px,90vw);max-height:65vh;overflow:auto;background:var(--lp-solid);color:var(--lp-ink);border:1px solid var(--lp-line-hi);border-radius:14px}
dialog::backdrop {background:#04080fa8}
form {display:flex;align-items:center;gap:4px}
input {flex:1;min-width:0;color:inherit;background:var(--lp-elev);border:1px solid var(--lp-line-hi);padding:10px;border-radius:7px}
form button {width:auto}
@media(max-width:1080px){.sessions>button,.auto-dock {justify-content:center}.sessions>button span,kbd,section,.auto-dock span,.auto-dock small,.auto-popover {display:none}}
</style>
