<script setup lang="ts">
import { computed } from "vue";
import type { MatchReview } from "../../bindings/leaguepingo/internal/core/models";
import { historyHeroName } from "../historyMatch";
import { kda, number, percent, positionName } from "../presentation";
import { reviewInsights } from "../reviewInsights";
import { uiText } from "../uiText";
import AugmentIcon from "./AugmentIcon.vue";
import { mayhemReview } from "../hextechInsights";
import JudgmentTimeline from './JudgmentTimeline.vue';
import GameIcon from "./GameIcon.vue";

const props = defineProps<{ review: MatchReview }>();
defineEmits<{ select: [key: string] }>();
const copy = uiText.reviewInsights;
const data = computed(() => reviewInsights(props.review));
const recap = computed(() => mayhemReview(data.value?.self.summary));
const duel = computed(() => data.value?.matchup);
function delta(value: number | null) {
  if (value == null) return copy.missing;
  const rounded = Math.round(value * 10) / 10;
  return (rounded > 0 ? "+" : "") + rounded;
}
</script>

<template>
  <section v-if="data" class="comparison" :aria-label="copy.comparison">
    <JudgmentTimeline :nodes="review.liveJudgments?.nodes" />
    <div class="summary">
      <div class="intro">
        <h2>{{ duel ? copy.matchup : copy.personal }}</h2>
        <template v-if="duel">
          <span>{{ copy.versus(positionName(duel.role), historyHeroName(duel.opponent.summary.championId)) }}</span>
          <strong v-if="duel.points.length">{{ duel.points.join(copy.join) }}</strong>
        </template>
        <span v-else>{{ historyHeroName(data.self.summary.championId) }}</span>
        <template v-if="recap">
          <span class="synced"><b v-if="recap.title">{{ recap.title }}</b>{{ uiText.hexInsights.recap }}
            <AugmentIcon v-for="a in recap.choices" :key="a.id" :id="a.id" :name="a.name"/>
          </span>
          <span v-if="recap.synced.length" class="synced">{{ uiText.hexInsights.synergy }}
            <GameIcon v-for="id in recap.synced" :key="id" :id="id" kind="items" :size="20"/>
          </span>
          <span v-for="line in recap.lines" :key="line">{{ line }}</span>
        </template>
      </div>
      <div v-if="duel" class="metrics">
        <span>{{ copy.goldDiff }}<b>{{ delta(duel.gold) }}</b></span>
        <span>{{ copy.damageDiff }}<b>{{ delta(duel.damage) }}</b></span>
        <span v-if="duel.cs != null">{{ copy.csDiff }}<b>{{ delta(duel.cs) }}</b></span>
        <span>{{ copy.participationDiff }}<b>{{ duel.participation == null ? copy.missing : copy.points(delta(duel.participation)) }}</b></span>
        <small>{{ copy.sharePair(percent(data.self.damageShare), percent(duel.opponent.damageShare)) }}</small>
      </div>
      <div v-else class="metrics">
        <span>{{ copy.damageShare }}<b>{{ percent(data.self.damageShare) }}</b></span>
        <span>{{ copy.goldShare }}<b>{{ percent(data.self.goldShare) }}</b></span>
        <span>{{ copy.participation }}<b>{{ percent(data.self.participation ?? data.self.summary.participation) }}</b></span>
        <span>{{ copy.kda }}<b>{{ kda(data.self.summary) }}</b></span>
      </div>
    </div>
    <header>
      <h2>{{ copy.comparison }}</h2>
      <span v-if="data.teams.some(t => t.rows.some(row => row.key))">{{ copy.hint }}</span>
    </header>
    <div class="teams" :class="{ live: data.hasLive }">
      <section v-for="team in data.teams" :key="team.side" :aria-label="copy[team.side]">
        <div class="line headings">
          <b>{{ copy[team.side] }}</b><span :title="copy.preHint">{{ copy.pre }}</span><span v-if="data.hasLive">{{ copy.live }}</span>
          <span class="actual">
            <span>{{ copy.final }}{{ copy.join }}{{ copy.kda }}</span>
            <span>{{ copy.damageShare }}</span><span>{{ copy.participation }}</span><span>{{ copy.gold }}</span>
          </span>
        </div>
        <button v-for="row in team.rows" :key="row.player.participantId" type="button" class="line"
          :class="{ self: row.player.target }" :disabled="!row.key"
          :title="row.key ? copy.open(historyHeroName(row.player.summary.championId)) : undefined"
          @click="row.key && $emit('select', row.key)">
          <span class="hero">
            <GameIcon :id="row.player.summary.championId" :size="24"/>
            <span>{{ historyHeroName(row.player.summary.championId) }}</span>
            <b v-if="row.player.target">{{ copy.self }}</b>
          </span>
          <span>{{ row.expected ?? copy.missing }}</span>
          <span v-if="data.hasLive" class="tags">
            <b v-if="row.core">{{ copy.core }}</b><b v-if="row.surprise">{{ copy.surprise }}</b>
            <template v-if="!row.core && !row.surprise">{{ copy.missing }}</template>
          </span>
          <span class="actual">
            <span>{{ kda(row.player.summary) }}</span>
            <span>{{ percent(row.player.damageShare) }}</span>
            <span>{{ percent(row.player.participation ?? row.player.summary.participation) }}</span>
            <span>{{ number(row.player.summary.gold) }}</span>
          </span>
        </button>
      </section>
    </div>
  </section>
</template>

<style scoped>
.synced{display:flex;flex-wrap:wrap;align-items:center;gap:4px}.synced b{color:var(--lp-brand,var(--accent))}
.comparison { container-type:inline-size; margin:12px 0 18px; font-size:12px; font-variant-numeric:tabular-nums; color:var(--text); }
.summary,header,.hero,.tags { display:flex; align-items:center; gap:6px; }
.summary,header { justify-content:space-between; gap:16px; color:var(--muted); }
.summary { padding:12px 16px; background:color-mix(in srgb,var(--accent) 6%,var(--panel)); border-radius:8px; }
.intro { display:grid; gap:4px; }
h2 { margin:0; font-size:14px; color:var(--text); }
strong,.hero b,.tags b { color:var(--accent); }
.metrics { display:grid; grid-template-columns:repeat(4,minmax(0,1fr)); flex:1; max-width:620px; gap:6px 12px; }
.metrics b { display:block; margin-top:3px; font-size:15px; color:var(--text); }
.metrics small { grid-column:1/-1; font-size:12px; }
header { margin:14px 0 8px; }
.teams { display:grid; gap:12px; grid-template-columns:repeat(2,minmax(0,1fr)); }
.teams section { border:1px solid var(--border); border-radius:7px; }
.line { display:grid; align-items:center; grid-template-columns:minmax(98px,1fr) 64px minmax(236px,2fr); gap:6px; padding:6px 9px; }
.live .line { grid-template-columns:minmax(98px,1fr) 64px 66px minmax(236px,2fr); }
.headings { background:var(--raised); color:var(--muted); font-size:11px; }
.headings b { font-size:12px; color:var(--text); }
button.line { width:100%; background:none; border:0; border-radius:0; border-top:1px solid var(--border); text-align:left; font:inherit; color:inherit; }
button.line:enabled {cursor:pointer}
button.line:disabled { opacity:1; cursor:default; color:inherit; }
button.line:disabled:not(.self):hover {background:transparent}
button.line:enabled .hero span {text-decoration:underline;text-underline-offset:3px;text-decoration-color:var(--lp-brand-border,var(--border))}
button.line.self { background:color-mix(in srgb,var(--accent) 7%,transparent); }
button.line:enabled:hover,button.line:focus-visible { background:color-mix(in srgb,var(--accent) 13%,transparent); }
.hero span { white-space:nowrap; text-overflow:ellipsis; overflow:hidden; }
.hero b { flex:none; }
.actual { display:grid; grid-template-columns:minmax(88px,1.7fr) minmax(48px,1fr) minmax(44px,1fr) minmax(42px,1fr); gap:3px; text-align:right; white-space:nowrap; }

@container (max-width:1050px) { .teams { grid-template-columns:1fr; } }
@container (max-width:740px) {
  .summary { align-items:stretch; flex-direction:column; gap:10px; }
  .metrics { max-width:none; }
}
@container (max-width:535px) {
  .line,.live .line { grid-template-columns:1fr auto auto; }
  .actual { grid-column:1/-1; }
  .metrics { grid-template-columns:repeat(2,minmax(0,1fr)); }
}

.metrics b {font-family:var(--lp-font-display);font-weight:700;font-variant-numeric:tabular-nums}
</style>
