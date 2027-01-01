<script setup lang="ts">
import { computed } from "vue";
import type { Match } from "../../bindings/leaguepingo/internal/core/models";
import { recentTeammates } from "../historyInsights";
import { historyTarget } from "../playerHistoryNavigation";
import { percent } from "../presentation";
import { uiText } from "../uiText";
import PlayerHistoryAction from "./PlayerHistoryAction.vue";

const props = defineProps<{ matches: Match[]; connectionId: number }>();
const teammates = computed(() => recentTeammates(props.matches, props.connectionId));
</script>

<template>
  <section v-if="teammates.length" class="teammates">
    <h2>{{ uiText.historyFilters.teammates }}</h2>
    <PlayerHistoryAction v-for="peer in teammates" :key="peer.name" class="teammate"
      :target="historyTarget(peer.name, connectionId)">
      <strong>{{ peer.name.split('#')[0] }}</strong>
      <span>{{ uiText.historyFilters.shared(peer.games) }}</span>
      <b>{{ percent(peer.outcomes ? 100 * peer.wins / peer.outcomes : null) }}</b>
      <i v-if="peer.outcomes"><i :style="{width: percent(100 * peer.wins / peer.outcomes)}"/></i>
    </PlayerHistoryAction>
  </section>
</template>

<style scoped>
.teammates { grid-column:1/-1; display:grid; grid-template-columns:repeat(auto-fit,minmax(min(100%,260px),1fr)); column-gap:20px; border:1px solid var(--border); background:var(--panel); border-radius:8px; padding:0 12px 6px; min-width:0; }
h2 { grid-column:1/-1; font-size:13px; margin:0; line-height:40px; border-bottom:1px solid var(--border); }
.teammates .teammate { display:grid; grid-template-columns:minmax(0,1fr) auto 38px; width:100%; padding:8px 0; gap:5px; align-items:center; font-size:12px; text-align:left; }
strong { white-space:nowrap; text-overflow:ellipsis; overflow:hidden; }
span, b { font-size:11px; color:var(--muted); }
b { text-align:right; font-variant-numeric:tabular-nums; }
i { grid-column:1/-1; display:block; height:3px; border-radius:2px; background:color-mix(in srgb,var(--loss) 60%,transparent); }
i i { background:var(--win); }
.teammates button.teammate:enabled:hover {background:var(--hover);text-decoration:none}
.teammates button.teammate:enabled:hover strong {color:var(--accent)}
.teammate b {white-space:nowrap}
</style>
