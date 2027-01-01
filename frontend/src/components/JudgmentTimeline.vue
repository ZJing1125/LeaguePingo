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
ol {display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,276px),1fr));gap:0 18px;margin:0;padding:0;list-style:none;color:var(--lp-ink-2)}
li {display:grid;grid-template-columns:46px 1fr;line-height:1.55;padding:6px 0;border-top:1px solid var(--lp-line,var(--border))}
time {color:var(--lp-brand);font-variant-numeric:tabular-nums;margin-right:5px;font-weight:600}
</style>
