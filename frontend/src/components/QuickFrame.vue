<script setup lang="ts">
import { ref, watch } from 'vue';
import { acknowledgeQuick } from '../desktop';
import { uiText } from '../uiText';

export interface QuickView {
  token: number;
  frame: { press:number; start:number; end:number; expires:number; rows:Record<string,string> };
}
const props=defineProps<{view:QuickView}>();
const panel=ref<HTMLElement>();
const copy=uiText.quick;
const order=['self','share','kills','levels','build','reference','gold'] as const;
// Keep the original grid tracks when a dependent fact is withdrawn.
const present=order.filter(key=>props.view.frame.rows[key]!==undefined);
const clock=(seconds:number)=>Math.floor(seconds/60)+':'+String(seconds%60).padStart(2,'0');

// Run after Vue commits the whole packet. Superseded callbacks must not
// authorize a different press, even if the original window never appeared.
watch(()=>props.view, (view,_,cancel)=>{
  const id=requestAnimationFrame(()=>{
    const box=panel.value?.getBoundingClientRect();
    if (props.view!==view || Date.now()>=view.frame.expires || !box || !box.width || !box.height ||
        box.bottom>window.innerHeight || box.right>window.innerWidth) return;
    acknowledgeQuick(view.token);
  });
  cancel(()=>cancelAnimationFrame(id));
},{immediate:true,flush:'post'});
</script>

<template>
  <section ref="panel" class="quick-frame" :aria-label="copy.title">
    <header><strong>{{ copy.title }}</strong><time>{{ clock(view.frame.start) }} – {{ clock(view.frame.end) }}</time></header>
    <dl>
      <div v-for="key in present" :key="key" :class="{withdrawn: !view.frame.rows[key]}">
        <dt>{{ copy[key] }}</dt><dd>{{ view.frame.rows[key] }}</dd>
      </div>
    </dl>
  </section>
</template>

<style scoped>
.quick-frame {
  position: fixed; inset: 8% auto auto 50%; transform: translateX(-50%);
  width: min(420px, 94vw); box-sizing: border-box; pointer-events: none;
  background: rgb(13 20 32 / 94%); color: #f6f9ff; border: 1px solid #52627a;
  border-radius: 12px; font: 15px/1.4 "Segoe UI", "Microsoft YaHei", sans-serif;
  font-variant-numeric: tabular-nums; padding: 12px 18px;
}
header, dl div { display: flex; align-items: baseline; justify-content: space-between; gap: 12px; }
header { padding-bottom: 8px; border-bottom: 1px solid #374458; }
time { color: #8fe4d7; font-size: 14px; }
dl { margin: 4px 0 0; }
dl div { padding: 4px 0; min-height: 29px; box-sizing: border-box; align-items: center; }
.withdrawn { visibility: hidden; }
dt { color: #bfcbdd; font-size: 13px; flex-shrink: 0; }
dd { margin: 0; font-weight: 600; text-align: right; overflow-wrap: anywhere; }
</style>
