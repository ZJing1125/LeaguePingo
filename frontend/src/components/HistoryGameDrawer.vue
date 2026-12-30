<script setup lang="ts">
import type { Match, Participant } from "../../bindings/leaguepingo/internal/core/models";
import { date, duration, outcome, positionName, queueName } from "../presentation";
import { historyHeroName, historyPosition } from "../historyMatch";
import { uiText } from "../uiText";
import AppIcon from "./AppIcon.vue";
import GameIcon from "./GameIcon.vue";
import MatchDetails from "./MatchDetails.vue";
import PlayerDrawer from "./PlayerDrawer.vue";

defineProps<{ player: Participant; match: Match; connected?: boolean; active: boolean }>();
defineEmits<{ close: [] }>();
</script>

<template>
    <PlayerDrawer :player-key="`home-game-${match.gameId}`" :label="uiText.common.details" modal fit :active="active" @close="$emit('close')">
      <header class="home-game-heading">
        <div class="home-game-identity">
          <GameIcon :id="match.championId" :size="32"/>
          <div>
            <h2>{{ historyHeroName(match.championId) }} · {{ outcome(match) }}</h2>
            <p><span v-if="historyPosition(match)">{{ positionName(match.position) }}</span><span>{{ queueName(match.queueId) }}</span><span>{{ date(match.playedAt) }}</span><span>{{ duration(match.duration) }}</span></p>
          </div>
        </div>
        <button class="icon-button" :aria-label="uiText.common.closeDetails" @click="$emit('close')"><AppIcon name="close"/></button>
      </header>
      <div class="home-game-content"><MatchDetails :player="player" :game-id="match.gameId" :match="match" :connected="connected" self/></div>
    </PlayerDrawer>
</template>

<style scoped>
.home-game-heading { display:flex; justify-content:space-between; align-items:center; gap:12px; padding:10px 14px; flex:none; }
.home-game-identity { display:flex; align-items:center; gap:8px; min-width:0; }
.home-game-heading h2 { margin:0; font-size:15px; }
.home-game-heading p { display:flex; gap:4px 9px; flex-wrap:wrap; margin:2px 0 0; font-size:11px; color:var(--muted); }
.home-game-content { min-height:0; overflow:auto; background:var(--panel); container-type:inline-size; }
</style>
