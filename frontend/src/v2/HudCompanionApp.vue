<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, shallowRef } from 'vue';
import { Events } from '../desktop';
import * as Service from '../apiClient';
import type { Snapshot } from '../../bindings/leaguepingo/internal/core/models';
import type { State as GuideState } from '../../bindings/leaguepingo/internal/guides/models';
import type { OverlayState } from '../../bindings/leaguepingo/models';
import { useLeagueSnapshot } from '../composables/useLeagueSnapshot';
import { useOverlayControls } from '../composables/useOverlayControls';
import { useTheme } from '../composables/useTheme';
import { useLiveGame } from '../composables/useLiveGame';
import { errorMessage } from '../presentation';
import { hostBridge } from '../hostBridge';
import U3Caption from '../components/U3Caption.vue';
import QuickFrame, { type QuickView } from '../components/QuickFrame.vue';
import ClientCompanionView from './companion/ClientCompanionView.vue';
import './styles/v2-base.css';

const { resolved: resolvedTheme } = useTheme();
const { snapshot, acceptSnapshot } = useLeagueSnapshot();
const { overlay, overlayError, acceptOverlay, hideOverlay } = useOverlayControls();
const quick = shallowRef<QuickView | null>(null);
const guide = ref<GuideState | null>(null);
const live = useLiveGame(snapshot);
const captionPreview = !!hostBridge() && new URLSearchParams(location.search).get('caption') === '1';

const isSidebar = computed(() => ['sidebar', 'rail'].includes(overlay.value?.mode || ''));

let alive = true;
const stops: (() => void)[] = [];

function onKey(e: KeyboardEvent) {
  if (e.key === 'Escape') void hideOverlay();
}

onMounted(async () => {
  window.addEventListener('keydown', onKey);
  stops.push(Events.On('leaguepingo:quick', e => { quick.value = e.data as QuickView | null; }));
  stops.push(Events.On('leaguepingo:snapshot', e => acceptSnapshot(e.data as Snapshot)));
  stops.push(Events.On('leaguepingo:overlay', e => acceptOverlay(e.data as OverlayState)));
  stops.push(Events.On('leaguepingo:guide', e => { guide.value = e.data as GuideState | null; }));
  const initial = await Promise.allSettled([Service.Snapshot(), Service.OverlayStatus(), Service.GuideStatus()]);
  if (!alive) return;
  if (initial[0].status === 'fulfilled') acceptSnapshot(initial[0].value);
  else overlayError.value = errorMessage(initial[0].reason);
  if (initial[1].status === 'fulfilled') acceptOverlay(initial[1].value);
  else overlayError.value = errorMessage(initial[1].reason);
  if (initial[2].status === 'fulfilled') guide.value = initial[2].value;
  await nextTick();
  if (alive && new URLSearchParams(location.search).get('view') === 'companion') {
    try {
      await Service.AuxiliaryReady();
    } catch (reason) {
      overlayError.value = errorMessage(reason);
    }
  }
});

onUnmounted(() => {
  alive = false;
  stops.forEach(stop => stop());
  window.removeEventListener('keydown', onKey);
});

async function collapse(value: boolean) {
  try {
    acceptOverlay(await Service.SetSidebarCollapsed(value));
  } catch (reason) {
    overlayError.value = errorMessage(reason);
  }
}
</script>

<template>
  <div class="lp-surface" :data-lp-theme="resolvedTheme">
    <QuickFrame v-if="quick" :key="quick.frame.press" :view="quick" />
    <U3Caption v-else-if="overlay?.mode === 'caption' && overlay.visible" :live="live" :resident="overlay.revision" />
    <template v-else-if="captionPreview && overlay?.mode === 'preview' && overlay.visible">
      <U3Caption v-if="live" :live="live" />
    </template>
    <ClientCompanionView
      v-else-if="isSidebar"
      :snapshot="snapshot"
      :state="overlay"
      :guide="guide"
      :error="overlayError"
      @collapse="collapse"
    />
  </div>
</template>
