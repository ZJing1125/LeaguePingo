<script setup lang="ts">
import { computed } from 'vue';
import type { LiveSnapshot } from '../composables/useLiveGame';
import { uiText } from '../uiText';
import GameIcon from './GameIcon.vue';

const props = defineProps<{live:LiveSnapshot}>();
const copy = uiText.liveHUD;
const rift = computed(() => props.live.modeKind === 'rift');
const build = computed(() => props.live.buildAdvice);
const item = computed(() => rift.value && build.value.status === 'ready' ? build.value.suggestions[0] : undefined);
const timers = computed(() => rift.value && props.live.rulesStatus === 'configured'
  ? props.live.timers.filter(t => ['upcoming','respawning','alive'].includes(t.state)) : []);
function clock(seconds:number) {
  return [Math.floor(seconds / 60),seconds % 60].map(value=>String(value).padStart(2,'0')).join(':');
}
</script>

<template>
  <section class="live-bar" :aria-label="copy.title">
    <time :aria-label="copy.time">{{ clock(live.gameTimeSec) }}</time>
    <span v-if="live.playerGold != null" class="gold">{{ copy.balance(live.playerGold) }}</span>
    <div v-if="item" class="purchase">
      <GameIcon kind="items" :id="item.itemId" :size="26" />
      <small>{{ build.reference ? copy.reference : copy.core }}</small>
      <strong>{{ item.name }}</strong>
      <span v-if="item.ownedCredit">{{ copy.credit(item.ownedCredit) }}</span>
      <span>{{ copy.cost(item.remainingGold) }}</span>
      <b v-if="live.playerGold != null" :class="{funded:live.playerGold >= item.remainingGold}">
        {{ live.playerGold >= item.remainingGold ? copy.enough : copy.gap(item.remainingGold-live.playerGold) }}
      </b>
    </div>
    <span v-else-if="rift && build.status === 'complete'">{{ copy.complete }}</span>
    <span v-else-if="rift && build.status === 'version-mismatch'">{{ copy.mismatch }}</span>
    <div v-if="timers.length" class="objectives">
      <span v-for="t in timers" :key="t.key" :class="{urgent:t.urgent}">
        {{ t.label }} <strong>{{ t.state === 'alive' ? copy.alive : clock(t.remainingSec) }}</strong>
      </span>
    </div>
  </section>
</template>

<style scoped>
.live-bar,.purchase,.objectives {display:flex;align-items:center;flex-wrap:wrap;gap:5px 12px}
.live-bar {flex:none;padding:5px 10px;background:linear-gradient(100deg,#213532,#19282c);
  color:#b8cac6;border-inline-start:3px solid #83d6b9;border-radius:5px;font-size:12px;font-variant-numeric:tabular-nums}
time,strong {color:#f2f7f4;font-size:14px;font-weight:600}
.gold {color:#ffdc8c}
.purchase {gap:5px 8px}
.purchase small {font-size:11px}
.purchase b {color:#ffbf9b}
.purchase .funded {color:#8feac9}
.objectives {margin-inline-start:auto}
.urgent strong {color:#ffb288}

.gold,time,.purchase b,.objectives b {font-family:var(--lp-font-display);font-weight:700;font-variant-numeric:tabular-nums}
</style>
