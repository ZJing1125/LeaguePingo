import { ref } from 'vue';

// Wails retains its existing visibility behaviour. Electron updates this from
// native show/hide events, including the HUD with backgroundThrottling disabled.
export const hostSleeping = ref(false);
