<script setup lang="ts">
import { shallowRef, watch, computed, nextTick, onMounted, onUnmounted } from 'vue';
import { Events } from "./desktop";
import * as Service from "./apiClient";
import type { Snapshot } from '../bindings/leaguepingo/internal/core/models';
import type { OverlayState } from '../bindings/leaguepingo/models';
import { useLeagueSnapshot } from './composables/useLeagueSnapshot';
import { useOverlayControls } from './composables/useOverlayControls';
import { useTheme } from './composables/useTheme';
import { errorMessage } from './presentation';
import './design/tokens.css';
import { warmQuickIcons } from './gameAssets';
import { hostBridge } from './hostBridge';
import U3Caption from './components/U3Caption.vue';
import QuickFrame, { type QuickView } from './components/QuickFrame.vue';
import OverlayView from './components/OverlayView.vue';
import ClientSidebar from './components/ClientSidebar.vue';
import { useLiveGame } from './composables/useLiveGame';
useTheme();
const { snapshot,acceptSnapshot,status }=useLeagueSnapshot();
const {overlay,overlayBusy,overlayError,acceptOverlay,hideOverlay,pinOverlay}=useOverlayControls();
const quick = shallowRef<QuickView|null>(null);
const live = useLiveGame(snapshot);
if (!hostBridge()) {
  watch(quick,(frame,_,cleanup) => {
    if (!frame) return;
    const timer=setTimeout(() => {quick.value=null;},Math.max(0,frame.frame.expires-Date.now()));
    cleanup(() => clearTimeout(timer));
  });
  watch(() => [snapshot.value?.connectionId,snapshot.value?.gameId,snapshot.value?.phase].join('/'), () => {quick.value=null;});
}
const captionPreview = !!hostBridge() && new URLSearchParams(location.search).get('caption') === '1';
const sidebar=computed(()=>['sidebar','rail'].includes(overlay.value?.mode || ''));
let alive=true; const stops:(()=>void)[]=[];
function onKey(e:KeyboardEvent){if(e.key==='Escape') void hideOverlay();}
onMounted(async()=>{
  if (hostBridge()) warmQuickIcons();
  window.addEventListener('keydown',onKey);
  stops.push(Events.On('leaguepingo:quick',e=>{quick.value=e.data as QuickView|null;}));
  stops.push(Events.On('leaguepingo:snapshot',e=>acceptSnapshot(e.data as Snapshot)));
  stops.push(Events.On('leaguepingo:overlay',e=>acceptOverlay(e.data as OverlayState)));
  const initial=await Promise.allSettled([Service.Snapshot(),Service.OverlayStatus()]);
  if(!alive)return;
  if(initial[0].status==='fulfilled')acceptSnapshot(initial[0].value);else overlayError.value=errorMessage(initial[0].reason);
  if(initial[1].status==='fulfilled')acceptOverlay(initial[1].value);else overlayError.value=errorMessage(initial[1].reason);
  await nextTick();
  if(alive && new URLSearchParams(location.search).get('view')==='companion'){
    try {await Service.AuxiliaryReady();}catch(reason){overlayError.value=errorMessage(reason);}
  }
});
onUnmounted(()=>{alive=false;stops.forEach(stop=>stop());window.removeEventListener('keydown',onKey);});
async function collapse(value:boolean){try{acceptOverlay(await Service.SetSidebarCollapsed(value));}catch(reason){overlayError.value=errorMessage(reason);}}
async function queue(value:number){try{acceptSnapshot(await Service.SetScoutQueue(value));}catch(reason){overlayError.value=errorMessage(reason);}}
</script>
<template>
  <QuickFrame v-if="quick" :key="quick.frame.press" :view="quick" />
  <U3Caption v-else-if="overlay?.mode === 'caption' && overlay.visible" :live="live" :resident="overlay.revision" />
  <template v-else-if="captionPreview && overlay?.mode === 'preview' && overlay.visible">
    <U3Caption v-if="live" :live="live" />
  </template>
  <ClientSidebar v-else-if="sidebar" :snapshot="snapshot" :state="overlay" :status="status" :error="overlayError" @collapse="collapse" @queue="queue" />
  <OverlayView v-else :live="live" :snapshot="snapshot" :state="overlay" :status="status" :busy="overlayBusy" :error="overlayError" @hide="hideOverlay" @pin="pinOverlay" />
</template>
