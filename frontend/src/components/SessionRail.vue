<script setup lang="ts">
import { computed, ref } from 'vue';
import type { Participant } from '../../bindings/leaguepingo/internal/core/models';
import { uiText } from '../uiText';
import { playerName } from '../presentation';
import AppIcon from './AppIcon.vue';

type View = 'home' | 'players' | 'match' | 'automation';
const props = defineProps<{view:View;tabs:Participant[];active:string;pinned:string;stage:string}>();
const emit = defineEmits<{navigate:[view:View]; player:[key:string]; search:[query:string]}>();
const copy = uiText.workspace;
const dialog = ref<HTMLDialogElement>();
const filter = ref('');
const matches = computed(() => props.tabs.filter(p => playerName(p).toLowerCase().includes(filter.value.trim().toLowerCase())));
const entries = [
  ['match','match',copy.stage],['home','user',copy.home],['players','history',uiText.app.playerHistoryNav],
  ['automation','shield',uiText.common.automation],
] as const;
function open() {
  filter.value = '';
  dialog.value?.showModal();
}
function select(key:string) {
  dialog.value?.close();
  emit('player',key);
}
function submit() {
  const q = filter.value.trim();
  if (!q.includes('#') && matches.value.length) return select(matches.value[0]!.key);
  if (!q) return;
  dialog.value?.close();
  emit('search',q);
}
defineExpose({open,close:()=>dialog.value?.close()});
</script>

<template>
  <nav class="sessions" :aria-label="uiText.app.workspace">
    <button :title="copy.find" aria-keyshortcuts="Control+k" @click="open"><AppIcon name="search"/><span>{{ copy.find }}</span><kbd>{{ copy.searchKey }}</kbd></button>
    <button v-for="[key,icon,label] in entries" :key="key" :aria-current="view===key ? 'page':undefined" :title="label" @click="emit('navigate',key)">
      <AppIcon :name="icon"/><span>{{ label }}</span>
    </button>
    <section v-if="tabs.length">
      <h2>{{ copy.rooms }}</h2>
      <button v-for="p in tabs" :key="p.key" :aria-pressed="view==='players' && p.key===active" @click="select(p.key)"><AppIcon v-if="p.key===pinned" name="pin" :size="14" :title="copy.pinned"/>{{ playerName(p) }}</button>
    </section>
    <dialog ref="dialog" :aria-label="copy.find">
      <form @submit.prevent="submit">
        <input v-model="filter" :placeholder="uiText.app.searchPlaceholder" :aria-label="copy.find" autofocus/>
        <button type="submit">{{ uiText.common.search }}</button>
        <button type="button" :aria-label="copy.close" @click="dialog?.close()"><AppIcon name="close"/></button>
      </form>
      <p>{{ copy.searchHint }}</p>
      <button @click="dialog?.close();emit('navigate','match')"><AppIcon name="match"/>{{ copy.back }} · {{ stage }}</button>
      <button v-for="p in matches" :key="p.key" @click="select(p.key)">{{ playerName(p) }}</button>
    </dialog>
  </nav>
</template>

<style scoped>
.sessions {display:flex;flex-direction:column;gap:5px;padding:18px 10px;overflow:auto;background:var(--lp-rail);color:var(--lp-ink-2);border-right:1px solid var(--lp-line)}
button {display:flex;width:100%;align-items:center;gap:10px;padding:10px;min-height:40px;text-align:left;border:0;border-radius:8px;color:inherit;background:none;font:500 13px var(--lp-font-sans);cursor:pointer;overflow-wrap:anywhere}
button:hover {background:var(--lp-elev)}
button[aria-current],button[aria-pressed=true] {background:var(--lp-ally-soft);color:var(--lp-ally)}
kbd {margin-left:auto;font-size:11px;color:var(--lp-ink-2)}
section {margin-top:14px;border-top:1px solid var(--lp-line)}
h2,p {font-size:12px;margin:12px;color:var(--lp-ink-2)}
dialog {margin:auto;padding:16px;width:min(480px,90vw);max-height:65vh;overflow:auto;background:var(--lp-solid);color:var(--lp-ink);border:1px solid var(--lp-line-hi);border-radius:14px}
dialog::backdrop {background:#04080fa8}
form {display:flex;align-items:center;gap:4px}
input {flex:1;min-width:0;color:inherit;background:var(--lp-elev);border:1px solid var(--lp-line-hi);padding:10px;border-radius:7px}
form button {width:auto}
@media(max-width:1080px){.sessions>button {justify-content:center}.sessions>button span,kbd,section {display:none}}
</style>
