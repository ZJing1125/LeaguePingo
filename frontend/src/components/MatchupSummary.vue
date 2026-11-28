<script setup lang="ts">
import { computed } from "vue";
import type { Participant } from "../../bindings/leaguepingo/internal/core/models";
import { buildMatchupComparison, type LaneMatchup, type StandardPosition } from "../matchupComparison";
import { uiText } from "../uiText";

const props = defineProps<{
  players: Participant[];
  queue: number;
  compact?: boolean;
}>();

const text = uiText.matchupSummary;
const data = computed(() => buildMatchupComparison(props.players, props.queue));

function shortLanes(list: StandardPosition[]) {
  return list.map(pos => text.lanesShort[pos]).join("/");
}

function fmtScore(value: number | null) {
  return value == null ? text.dash : value.toFixed(1);
}

function fmtDelta(value: number | null) {
  if (value == null) return "";
  return `${value > 0 ? "+" : ""}${value.toFixed(1)}`;
}

function laneTone(lane: LaneMatchup) {
  if (lane.verdict === "ally") return "tone-ally";
  if (lane.verdict === "enemy") return "tone-enemy";
  if (lane.verdict === "even") return "tone-even";
  return "tone-muted";
}
</script>

<template>
  <section
    v-if="data && data.available"
    class="matchup-bar"
    :class="{ 'matchup-compact': compact }"
    :aria-label="text.label"
  >
    <div class="matchup-head">
      <div class="matchup-main">
        <strong
          class="matchup-verdict"
          :class="{
            'tone-ally': data.verdict === 'ally',
            'tone-enemy': data.verdict === 'enemy',
            'tone-even': data.verdict === 'even',
            'tone-muted': data.verdict === 'uncertain' || data.verdict === 'pending',
          }"
        >{{ text.verdicts[data.verdict] }}</strong>
        <span v-if="data.strongLanes.length" class="matchup-focus tone-ally">{{ text.strongFocus(shortLanes(data.strongLanes)) }}</span>
        <span v-if="data.weakLanes.length" class="matchup-focus tone-enemy">{{ text.weakFocus(shortLanes(data.weakLanes)) }}</span>
        <span v-if="data.hiddenLanes.length" class="matchup-focus tone-muted">{{ text.fogFocus(shortLanes(data.hiddenLanes)) }}</span>
      </div>
      <div class="matchup-meta">
        <b>{{ text.scorePair(fmtScore(data.ally.mean), fmtScore(data.enemy.mean)) }}</b>
        <small>{{ text.teamCount(data.ally.rated, data.ally.hidden) }} {{ text.vs }} {{ text.teamCount(data.enemy.rated, data.enemy.hidden) }}</small>
      </div>
    </div>

    <div v-if="data.laneMode && data.lanes.length" class="matchup-lanes">
      <div
        v-for="lane in data.lanes"
        :key="lane.position"
        class="matchup-lane"
        :class="laneTone(lane)"
      >
        <span class="lane-pos">{{ text.lanesShort[lane.position] }}</span>
        <template v-if="compact">
          <b class="lane-state">{{ lane.delta != null ? fmtDelta(lane.delta) : text.laneVerdicts[lane.verdict] }}</b>
        </template>
        <template v-else>
          <span class="lane-side">
            <em>{{ lane.allyTier || text.dash }}</em>
            <small v-if="lane.allyScore != null">{{ fmtScore(lane.allyScore) }}</small>
            <i v-if="lane.allyOffRole" class="lane-flag">{{ text.offRole }}</i>
          </span>
          <b class="lane-state">{{ lane.delta != null ? `${text.laneVerdicts[lane.verdict]} ${fmtDelta(lane.delta)}` : text.laneVerdicts[lane.verdict] }}</b>
          <span class="lane-side lane-enemy">
            <i v-if="lane.enemyOffRole" class="lane-flag">{{ text.offRole }}</i>
            <i v-if="lane.enemyInferred || lane.allyInferred" class="lane-flag">{{ text.inferred }}</i>
            <small v-if="lane.enemyScore != null">{{ fmtScore(lane.enemyScore) }}</small>
            <em>{{ lane.enemyTier || text.dash }}</em>
          </span>
        </template>
      </div>
    </div>
  </section>
</template>

<style scoped>
.matchup-bar {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 9px 12px;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--panel, var(--surface));
  font-variant-numeric: tabular-nums;
}
.matchup-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 6px 14px;
}
.matchup-main {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}
.matchup-verdict {
  font-size: 13px;
  font-weight: 650;
}
.matchup-focus {
  font-size: 12px;
  font-weight: 600;
  padding: 1px 6px;
  border-radius: 4px;
  background: var(--raised);
}
.matchup-meta {
  display: flex;
  align-items: baseline;
  gap: 8px;
  font-size: 12px;
}
.matchup-meta b {
  font-weight: 600;
  color: var(--text);
}
.matchup-meta small {
  font-size: 11px;
  color: var(--muted);
}
.matchup-lanes {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 6px;
}
.matchup-lane {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 4px;
  padding: 5px 7px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--surface);
  font-size: 11px;
  min-width: 0;
}
.lane-pos {
  font-weight: 650;
  color: var(--muted);
  flex: none;
}
.lane-side {
  display: inline-flex;
  align-items: baseline;
  gap: 3px;
  min-width: 0;
  overflow: hidden;
}
.lane-side em {
  font-style: normal;
  color: var(--text);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.lane-side small {
  font-size: 11px;
  color: var(--muted);
}
.lane-enemy {
  justify-content: flex-end;
}
.lane-flag {
  font-style: normal;
  font-size: 10px;
  padding: 0 3px;
  border-radius: 3px;
  color: var(--warning);
  border: 1px solid var(--border);
}
.lane-state {
  font-weight: 650;
  white-space: nowrap;
  flex: none;
}
.tone-ally,
.tone-ally .lane-state {
  color: var(--win);
}
.tone-enemy,
.tone-enemy .lane-state {
  color: var(--loss);
}
.tone-even,
.tone-even .lane-state {
  color: var(--text);
}
.tone-muted,
.tone-muted .lane-state {
  color: var(--muted);
}
.matchup-compact {
  flex-direction: row;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 4px 10px;
  padding: 4px 8px;
}
.matchup-compact .matchup-head {
  flex: 1;
  min-width: 0;
  gap: 4px 10px;
}
.matchup-compact .matchup-verdict {
  font-size: 12px;
}
.matchup-compact .matchup-focus,
.matchup-compact .matchup-meta {
  font-size: 11px;
}
.matchup-compact .matchup-lanes {
  display: flex;
  flex-wrap: nowrap;
  gap: 4px;
  flex: none;
}
.matchup-compact .matchup-lane {
  padding: 2px 5px;
  justify-content: center;
  gap: 3px;
}
@media (max-width: 860px) {
  .matchup-bar:not(.matchup-compact) .matchup-lanes {
    grid-template-columns: 1fr;
  }
}
</style>
