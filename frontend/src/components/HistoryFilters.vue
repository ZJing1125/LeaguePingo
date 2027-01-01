<script setup lang="ts">
import { computed } from "vue";
import type { Match } from "../../bindings/leaguepingo/internal/core/models";
import { queueName } from "../presentation";
import { championName } from "../gameAssets";
import type { HistoryResult } from "../historyInsights";
import { uiText } from "../uiText";

const props = defineProps<{ matches: Match[]; modes: number[]; modeLabel: string; queue: string; hero: number; result: HistoryResult; busy?: boolean }>();
defineEmits<{ mode: [queue: string]; hero: [id: number]; result: [value: HistoryResult] }>();
const copy = uiText.historyFilters;
const shortcuts = [["all", copy.all], ["420", copy.solo], ["440", copy.flex], ["450", copy.aram], ["2400", copy.mayhem]] as const;
const quick = computed(() => shortcuts.some(([id]) => id === props.queue));
const results = { all: copy.all, win: uiText.common.winMark, loss: uiText.common.lossMark };
const heroes = computed(() => [...new Set(props.matches.map(m => m.championId).filter(id => id > 0))]);
</script>

<template>
  <div class="history-choices">
    <div role="group" :aria-label="copy.modes">
      <button v-for="[id, label] in shortcuts" :key="id" type="button"
        :disabled="busy" :aria-pressed="queue === id" @click="$emit('mode', id)">{{ label }}</button>
      <select :value="queue" :aria-label="modeLabel" :title="copy.more" :class="{ more: quick }" :disabled="busy"
        @change="$emit('mode', ($event.target as HTMLSelectElement).value)">
        <option value="all">{{ uiText.common.allModes }}</option>
        <option v-if="!quick && !modes.includes(Number(queue))" :value="queue">{{ uiText.playerView.emptyMode(queueName(Number(queue))) }}</option>
        <option v-for="mode in modes" :key="mode" :value="String(mode)">{{ queueName(mode) }}</option>
      </select>
    </div>
    <div class="local" :title="copy.local">
      <div role="group" :aria-label="copy.result">
        <button v-for="(label, key) in results" :key="key" type="button"
          :aria-pressed="key === result" @click="$emit('result', key)">{{ label }}</button>
      </div>
      <button v-if="hero" type="button" class="chip" :aria-label="copy.clear(championName(hero))"
        :title="copy.clear(championName(hero))" @click="$emit('hero', 0)">
        <span>{{ championName(hero).split('·')[0] }}</span> {{ copy.clearMark }}
      </button>
      <select v-else :aria-label="copy.hero" :disabled="!heroes.length" @change="$emit('hero', Number(($event.target as HTMLSelectElement).value))">
        <option value="0">{{ copy.hero }}</option>
        <option v-for="id in heroes" :key="id" :value="id">{{ championName(id) }}</option>
      </select>
    </div>
  </div>
</template>

<style scoped>
.history-choices, .local, [role=group], .chip { display:flex; align-items:center; gap:2px; }
.history-choices { flex:none; flex-wrap:wrap; gap:5px; padding:4px 0; }
.local { margin-left:auto; gap:6px; }
[role=group] { flex-wrap:wrap; }
button, select { min-height:26px; font-size:12px; border-radius:5px; }
button { background:none; border:0; color:var(--muted); padding:3px 5px; }
button:hover { color:var(--text); background:var(--surface); }
button[aria-pressed=true], .chip { color:var(--accent); background:color-mix(in srgb,var(--accent) 12%,transparent); font-weight:600; }
.local select,.chip { width:90px; padding:2px 6px; }
.history-choices select.more { width:30px; padding:0 0 0 30px; background-position:center; }
.history-choices select:not(.more) { max-width:112px; padding:3px 22px 3px 6px; }
.chip { justify-content:space-between; }
.chip span { overflow:hidden; white-space:nowrap; text-overflow:ellipsis; }
.history-choices {container-type:inline-size}
.history-choices button {white-space:nowrap}
@container(max-width:525px) {
  .local {margin-left:0;flex:1 0 100%;justify-content:space-between}
  .history-choices > [role=group] {flex:1 0 100%;justify-content:space-between}
}
</style>
