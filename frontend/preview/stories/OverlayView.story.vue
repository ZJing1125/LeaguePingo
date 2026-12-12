<script setup lang="ts">
import { ref } from "vue";
import type {
  HistoryState,
  IdentityState,
} from "../../bindings/leaguepingo/internal/core/models";
import OverlayView from "../../src/components/OverlayView.vue";
import { makeOverlayState, makeSnapshot, makePlayer } from "../fixtures";
const state = ref(makeOverlayState());
const ready = makeSnapshot();
const partial = makeSnapshot({
  readyCount: 5,
  knownCount: 9,
  participants: Array.from({ length: 10 }, (_, i) =>
    makePlayer(
      i,
      i < 5
        ? {}
        : {
            historyState: (i === 9 ? "failed" : "pending") as HistoryState,
            identityState: (i === 8 ? "unavailable" : "known") as IdentityState,
            displayName: i === 8 ? "身份不可获取" : `合成玩家${i + 1}#DEMO`,
            history: [],
            error: i === 9 ? "本次准备失败，可在主窗口重试" : "",
          },
    ),
  ),
});
const demo = ref({
  connectionId:1, gameId:42, queueId:420, seq:1, capturedAtMs:0, status:'active',
  modeKind:'rift', gameTimeSec:872, playerGold:875, rulesStatus:'configured',
  timers:[
    {key:'dragon', label:'小龙', state:'respawning', remainingSec:32, urgent:true},
    {key:'baron', label:'大龙', state:'upcoming', remainingSec:328, urgent:false},
  ],
  buildAdvice:{status:'ready',reference:false,suggestions:[
    {itemId:3089,name:'灭世者的死亡之帽',remainingGold:1100,ownedCredit:2500},
  ]},
});
</script>
<template>
  <Story title="对局 / 快览">
    <Variant title="十人就绪"
      ><div style="width: 1100px; height: 640px">
        <OverlayView
          :snapshot="ready"
          :state="state"
          status="对局中"
          :busy="false"
          error=""
          @pin="state.pinned = !state.pinned"
        /></div
    ></Variant>
    <Variant title="部分就绪与失败"
      ><div style="width: 1100px; height: 640px">
        <OverlayView
          :snapshot="partial"
          :state="state"
          status="选人 · 准备资料"
          :busy="false"
          error=""
        /></div
    ></Variant>
    <Variant title="断线与旧资料"
      ><div style="width: 1100px; height: 640px">
        <OverlayView
          :snapshot="
            makeSnapshot({
              connected: false,
              participants: ready.participants!.map((p) => ({
                ...p,
                stale: true,
              })),
            })
          "
          :state="state"
          status="连接中断 · 保留资料"
          :busy="false"
          error=""
        /></div
    ></Variant>
    <Variant title="400 × 360 最小尺寸"
      ><div style="width: 400px; height: 360px">
        <OverlayView
          :snapshot="ready"
          :state="state"
          status="对局中"
          :busy="false"
          error=""
        /></div
    ></Variant>
    <Variant title="按住只读快览"
      ><div style="width: 1100px; height: 640px">
        <OverlayView
          :snapshot="ready"
          :state="{ ...state, mode: 'hold' }"
          status="对局中"
          :busy="false"
          error=""
        /></div
    ></Variant>
    <Variant title="局内模拟 · 差价与资源">
      <div style="width:1100px;height:640px">
        <OverlayView :snapshot="ready" :state="state" :live="demo" status="对局中" :busy="false" error="" />
      </div>
      <template #controls>
        <HstNumber v-model="demo.playerGold" title="当前金币" />
        <HstNumber v-model="demo.timers[0].remainingSec" title="小龙剩余秒数" />
      </template>
    </Variant>
    <Variant title="局内模拟 · 最小尺寸">
      <div style="width:400px;height:360px">
        <OverlayView :snapshot="ready" :state="state" :live="{...demo,playerGold:1230}" status="对局中" :busy="false" error="" />
      </div>
    </Variant>
  </Story>
</template>
