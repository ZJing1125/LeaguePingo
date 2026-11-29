import { computed, onMounted, onUnmounted, ref } from "vue";
import { Events } from "@wailsio/runtime";
import * as Service from "../../bindings/leaguepingo/appservice";
import type { State as UpdateState } from "../../bindings/leaguepingo/internal/updatecheck/models";
import { errorMessage } from "../presentation";

export function useAppUpdate(onOpenRequested?: () => void) {
  const state = ref<UpdateState | null>(null);
  const error = ref("");
  let stopUpdate: (() => void) | null = null;
  let stopOpen: (() => void) | null = null;

  const hasUpdate = computed(() => state.value?.status === "available");
  const checking = computed(() => state.value?.status === "checking");
  const installing = computed(() => {
    const s = state.value?.status;
    return s === "downloading" || s === "verifying" || s === "applying";
  });

  async function refresh() {
    try {
      state.value = await Service.UpdateStatus();
    } catch {
      // Synthetic smoke bridges may not stub UpdateStatus; stay silent.
    }
  }

  async function check() {
    error.value = "";
    try {
      state.value = await Service.CheckForUpdates();
    } catch (reason) {
      error.value = errorMessage(reason);
    }
  }

  async function install() {
    error.value = "";
    try {
      state.value = await Service.InstallUpdate();
    } catch (reason) {
      error.value = errorMessage(reason);
    }
  }

  async function cancel() {
    try {
      state.value = await Service.CancelUpdate();
    } catch {
      // Ignore cancel errors if already finished.
    }
  }

  onMounted(() => {
    void refresh();
    stopUpdate = Events.On("leaguepingo:update", (event) => {
      const next = event?.data as UpdateState | undefined;
      if (next && typeof next.status === "string") {
        state.value = next;
        if (next.status !== "error") error.value = "";
      }
    });
    if (onOpenRequested) {
      stopOpen = Events.On("leaguepingo:open-update", () => onOpenRequested());
    }
  });

  onUnmounted(() => {
    stopUpdate?.();
    stopOpen?.();
  });

  return { state, error, hasUpdate, checking, installing, check, install, cancel };
}
