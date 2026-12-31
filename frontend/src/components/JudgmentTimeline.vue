<script setup lang="ts">
import type { JudgmentNode } from '../../bindings/leaguepingo/internal/core/models';
import { championName } from '../gameAssets';
import { uiText } from '../uiText';
defineProps<{ nodes?:JudgmentNode[] | null }>();
const t = uiText.judgmentTime;
function label(n:JudgmentNode) {
  if (n.kind === 'accelerate' || n.kind === 'reversal') return t[n.kind];
  const who = (n.team === 'ally' ? t.ally : t.enemy) + championName(n.championId!);
  if (n.kind === 'soloTower' || n.kind === 'soloInhibitor') return who + t[n.kind];
  if (n.kind === 'exit') return who + t.exit;
  return who + t.core(n.route === 'both' ? t.both : n.route === 'objective' ? t.objective : t.turret);
}
</script>

<template>
  <section v-if="nodes?.length" class="judgments">
    <strong>{{ t.title }}</strong>
    <ol>
      <li v-for="(node,index) in nodes" :key="index">
        <time>{{ Math.floor(node.second/60) }}:{{ String(node.second%60).padStart(2,'0') }}</time>
        {{ label(node) }}
      </li>
    </ol>
  </section>
</template>

<style scoped>
.judgments {display:grid;gap:6px;padding:10px 0;font-size:13px;color:var(--lp-ink)}
ol {display:flex;flex-wrap:wrap;gap:6px 18px;margin:0;padding:0;list-style:none;color:var(--lp-ink-2)}
time {color:var(--lp-brand);font-variant-numeric:tabular-nums;margin-right:5px;font-weight:650}
</style>
