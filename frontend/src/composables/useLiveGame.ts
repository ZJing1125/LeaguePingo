import { computed, onScopeDispose, shallowRef, watch, type Ref } from 'vue';
import { Events } from '../desktop';
import { LiveSnapshot as readLive } from '../apiClient';
import { hostSleeping } from '../hostActivity';

import type { uiText } from '../uiText';

export interface GapFact {
  known:boolean;comparable:boolean;start:number;end:number;
  movement?:keyof typeof uiText.rankedEvidence.movement;
}
interface RankedEvidence {
  kills:GapFact;levels:GapFact;
  spread?:{known:true;allies:number;opponents:number};
  resourceSide?:'allies'|'opponents'|'self';structureSide?:'allies'|'opponents'|'self';
  resource?:'DragonKill'|'BaronKill'|'HeraldKill'|'HordeKill'|'VoidGrubKill';resourceAt?:number;
  structure?:'TurretKilled'|'InhibKilled';structureAt?:number;
}
export interface CoreRoute { championId:number; structures:number; objectives:number; afterEpic?:number }
interface SituationSummary {
  growth?:'accelerate'|'scale';
  phase?:'early'|'mid'|'late';
  state?:'strongLead'|'lead'|'even'|'deficit'|'strongDeficit'|'ahead'|'behind'|'conflicting'|'unknown';
  trend?:'improving'|'flat'|'worsening';
  reversal?:boolean;
  meta?:'allies'|'opponents'|'even';
  patchPairs?:number;
  priorPatch?:string;
  strengths?:string;
  shortfalls?:string;
}
type Trend = "up" | "down" | "flat";
interface Scope { connectionId:number; gameId:number; queueId:number }
interface Session extends Scope { connected:boolean; phase:string }
export interface LiveSnapshot extends Scope {
  mayhem?:string;
  seq:number; capturedAtMs:number; status:string; modeKind:string; gameTimeSec:number;
  focus?:{impact?:string;spikes?:string;decision?:{resources?:string;personal?:string;priority?:'threat'|'item'|'resource';allies?:string;enemies?:string;headline?:string};signals?:{gearKnown:boolean;allyDelta:number;enemyDelta:number;allyRisk:number;enemyRisk:number};
    progress?:{start:number;end:number;allies?:string;opponents?:string};
    push?:{start:number;end:number;continuing?:string;routes?:CoreRoute[]};evidence?:RankedEvidence;situation?:SituationSummary;expiresAtMs:number;role?:'top'|'jungle'|'mid'|'adc'|'support';activityTrend?:Trend;deathTrend?:Trend;repeatedKiller?:number;exposureStart?:number;exposureEnd?:number;generation:number;start:number;end:number;allies?:string;opponents?:string;feedback?:'clean'|'steady'|'deaths'|'pushClean'|'assistClean'|'tempoClean'|'objectiveClean'|'surviveClean'};
  playerGold?:number; rulesStatus:string;
  timers:{key:string;label:string;state:string;remainingSec:number;urgent:boolean}[];
  buildAdvice:{status:string; reference:boolean; suggestions:{
    itemId:number; name:string; remainingGold:number; ownedCredit:number;
  }[]; pivot?:{itemId:number;name:string;remainingGold:number;context:string}};
}

// Host validates the wire payload before dispatch. Keep a single candidate so
// a hidden window can receive the live and engine snapshots in either order.
export function useLiveGame(session: Ref<Session|null>) {
  const latest = shallowRef<LiveSnapshot|null>(null);
  const visible = shallowRef<LiveSnapshot|null>(null);
  let highest = -1;
  let expiry: ReturnType<typeof setTimeout> | undefined;
  let focusExpiry: ReturnType<typeof setTimeout> | undefined;
  function accept(next: LiveSnapshot|null) {
    if (!next) { latest.value = null; return; }
    if (!Number.isSafeInteger(next.seq) || next.seq <= highest) return;
    highest = next.seq;
    latest.value = next.status === 'active' ? next : null;
  }
  const stop = Events.On('leaguepingo:live', event => accept(event.data as LiveSnapshot|null));

  const scope = computed(() => {
    const s = session.value;
    return s?.connected && s.gameId > 0 && ['GameStart','InProgress'].includes(s.phase)
      ? [s.connectionId,s.gameId,s.queueId].join('/') : '';
  });
  // Retire the prior session even if the same game resumes after reconnect.
  // A newer frame may already have arrived before its engine snapshot.
  watch(scope, (key,previous,onCleanup) => {
    if (key && session.value?.queueId === 2400) {
      const request = readLive();
      onCleanup(() => request.cancel());
      void request.then(value => { if (scope.value === key) accept(value as LiveSnapshot); }).catch(() => {});
    }
    const frame = latest.value;
    if (frame && previous === [frame.connectionId,frame.gameId,frame.queueId].join('/')) latest.value = null;
  }, {flush:'sync',immediate:true});
  watch([scope,latest,hostSleeping], ([key,frame,sleep]) => {
    clearTimeout(expiry); clearTimeout(focusExpiry);
    visible.value = null;
    if (!frame || sleep) return;
    if (!key || key !== [frame.connectionId,frame.gameId,frame.queueId].join('/')) return;
    const age = Date.now() - frame.capturedAtMs;
    if (!Number.isFinite(age) || age < 0 || age >= 4000) return;
    // Other fields may refresh while the game clock is paused. Never
    // republish expired evidence, including on wake or bootstrap.
    const remaining = frame.focus ? frame.focus.expiresAtMs - Date.now() : 0;
    const withdraw = () => { visible.value = {...frame,focus:undefined}; };
    if (frame.focus && !(remaining > 0)) withdraw();
    else {
      visible.value = frame;
      if (remaining > 0 && remaining < 4000-age) focusExpiry = setTimeout(withdraw,remaining);
    }
    expiry = setTimeout(() => { visible.value = null; },4000-age);
  }, {flush:'sync'});
  onScopeDispose(() => { stop?.(); clearTimeout(expiry); clearTimeout(focusExpiry); });
  return visible;
}
