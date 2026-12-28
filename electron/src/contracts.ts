import { validImpact, validMovement, validFocusRows, validTrimKeys, type EvidenceTrim, validQuick, type QuickPacket } from './quickGate';
import type { Rectangle } from 'electron';
import type { Snapshot, Frame } from './desktopController';

type Fields = Record<string, unknown>;
export function fields(v: unknown): v is Fields {
  return v !== null && typeof v === 'object' && !Array.isArray(v);
}
const text = (v: unknown) => typeof v === 'string';
const flag = (v: unknown) => typeof v === 'boolean';
const count = (v: unknown): v is number => typeof v === 'number' && Number.isSafeInteger(v) && v >= 0;
const rect = (v: unknown) => fields(v) && Number.isSafeInteger(v.x) && Number.isSafeInteger(v.y)
  && count(v.width) && count(v.height);

export interface Preferences {
  shortcut: string; holdKey: string; holdEnabled: boolean;
  sidebarEnabled: boolean; previewEnabled: boolean; sidebarWidth: number;
}
export function preferences(v: unknown): v is Preferences {
  return fields(v) && text(v.shortcut) && text(v.holdKey) && flag(v.holdEnabled)
    && flag(v.sidebarEnabled) && flag(v.previewEnabled) && count(v.sidebarWidth);
}

function player(v: unknown) {
  return fields(v) && text(v.key) && count(v.connectionId);
}
function snapshot(v: unknown): v is Snapshot {
  return fields(v) && flag(v.connected) && text(v.phase) && text(v.region)
    && count(v.gameId) && count(v.connectionId) && count(v.generation)
    && typeof v.updatedAt === 'string' && Number.isFinite(Date.parse(v.updatedAt))
    && (v.participants === null || Array.isArray(v.participants) && v.participants.every(player));
}
function scoped(v: Fields) {
  return count(v.connectionId) && count(v.gameId) && count(v.gameRevision);
}
function frame(v: unknown): v is Frame {
  if (!fields(v) || !scoped(v) || !rect(v.client) || !flag(v.supported)
    || !flag(v.clientActive) || !flag(v.gameActive) || !flag(v.gameAvailable)) return false;
  if (v.gameClient !== undefined) {
    const r = v.gameClient;
    if (!rect(r) || !fields(r) || ![r.x,r.y,r.width,r.height]
      .every(n => typeof n === 'number' && Math.abs(n) <= 0x7fffffff)) return false;
    if ((r.width === 0 || r.height === 0 || !v.gameActive || !v.gameAvailable) &&
        (r.x !== 0 || r.y !== 0 || r.width !== 0 || r.height !== 0)) return false;
  }
  const a = v.access;
  return fields(a) && flag(a.elevationMismatch) && [a.self,a.client,a.game].every(
    e => e === 'unknown' || e === 'standard' || e === 'elevated');
}
function state(v: unknown): v is Fields {
  return fields(v) && count(v.revision) && text(v.status);
}
function timer(v: unknown) {
  return fields(v) && text(v.key) && text(v.label) && text(v.state) && count(v.remainingSec) && flag(v.urgent);
}
function item(v: unknown) {
  return fields(v) && count(v.itemId) && text(v.name) && text(v.reason)
    && count(v.totalGold) && count(v.ownedCredit) && count(v.remainingGold)
    && (v.affordable === undefined || flag(v.affordable));
}
function gapFact(v:unknown) {
  if (!fields(v) || !flag(v.known) || !flag(v.comparable) ||
      !Object.keys(v).every(k=>['known','comparable','start','end','movement'].includes(k))) return false;
  return Number.isSafeInteger(v.start) && Number.isSafeInteger(v.end) &&
    (v.movement===undefined || v.comparable && validMovement(v.movement,Number(v.start),Number(v.end))) &&
    (v.known || v.end===0 && !v.comparable) && (v.comparable || v.start===0);
}
function rankedEvidence(v:unknown,start:number,end:number) {
  if (!fields(v) || end-start<120 || !gapFact(v.levels) || !gapFact(v.kills)) return false;
  const event=(name:unknown,at:unknown,side:unknown,names:string[])=>name===undefined ? at===undefined && side===undefined :
    text(name) && names.includes(name) && count(at) && at>0 && at>=start && at<=end &&
    (side===undefined || side==='allies' || side==='opponents' || side==='self');
  const t=v.spread;
  if (t!==undefined && (!fields(t) || t.known!==true || !count(t.allies) || t.allies>5 ||
      !count(t.opponents) || t.opponents>5 || Object.keys(t).length!==3)) return false;
  return Object.keys(v).every(k=>['levels','kills','spread','resource','resourceAt','resourceSide','structure','structureAt','structureSide'].includes(k)) &&
    event(v.resource,v.resourceAt,v.resourceSide,['DragonKill','BaronKill','HeraldKill','HordeKill','VoidGrubKill']) &&
    event(v.structure,v.structureAt,v.structureSide,['TurretKilled','InhibKilled']);
}
// Conversion times are historical evidence. Their age is independent of
// the live observation TTL, and two distinct fights can share a window.
function pushWindow(v:unknown, focus:Fields, now:number) {
  if (!fields(v) || !Object.keys(v).every(k=>['start','end','continuing','routes'].includes(k)) ||
      !count(v.start) || !count(v.end) || v.start>=v.end || v.end>=now) return false;
  const heroes = new Set<string>();
  for (const row of [focus.allies,focus.opponents]) {
    if (typeof row==='string' && row.startsWith('push:')) {
      for (const token of row.slice(5).split(',')) if (!token.endsWith('e')) heroes.add(token.replace(/[sb]+$/, ''));
    }
  }
  if (!heroes.size) return false;
  if (v.routes!==undefined) {
    if (!Array.isArray(v.routes) || v.routes.length!==heroes.size) return false;
    const remaining=new Set(heroes);
    for (const route of v.routes) {
      if (!fields(route) || !Object.keys(route).every(k=>['championId','structures','objectives','afterEpic'].includes(k))
          || !count(route.championId)
          || !remaining.delete(String(route.championId)) || !count(route.structures) || !count(route.objectives)
          || (route.afterEpic!==undefined && (!count(route.afterEpic) || route.afterEpic>route.structures))
          || route.structures+route.objectives<2 || route.structures+route.objectives>2048) return false;
    }
  }
  if (v.continuing===undefined) return true;
  if (typeof v.continuing!=='string' || !/^[1-9]\d{0,3}(,[1-9]\d{0,3}){0,9}$/.test(v.continuing)) return false;
  const retained = v.continuing.split(',');
  return new Set(retained).size===retained.length && retained.every(id=>heroes.has(id));
}
function situationSummary(v:unknown) {
  if (!fields(v)) return false;
  const axes=/^(development|combat|objectives|scaling|structure)(,(development|combat|objectives|scaling|structure)){0,4}$/;
  return Object.keys(v).every(k=>['phase','state','trend','reversal','strengths','shortfalls','meta','patchPairs','priorPatch'].includes(k))
    && (v.priorPatch===undefined || text(v.priorPatch))
    && (v.patchPairs===undefined || (v.meta!==undefined && count(v.patchPairs) && v.patchPairs>=1 && v.patchPairs<=5))
    && (v.meta===undefined || (text(v.meta) && ['allies','opponents','even'].includes(v.meta)))
    && text(v.phase) && ['early','mid','late'].includes(v.phase)
    && text(v.state) && ['strongLead','lead','even','deficit','strongDeficit','ahead','behind','conflicting','unknown'].includes(v.state)
    && (v.trend===undefined || (text(v.trend) && ['improving','flat','worsening'].includes(v.trend)))
    && (v.reversal===undefined || flag(v.reversal))
    && (v.strengths===undefined || (text(v.strengths) && axes.test(v.strengths)))
    && (v.shortfalls===undefined || (text(v.shortfalls) && axes.test(v.shortfalls)));
}
function windowSignals(v:unknown, focus:Fields) {
  if (!fields(v) || Object.keys(v).length!==5 || !flag(v.gearKnown) ||
      !count(focus.start) || !count(focus.end) || focus.end-focus.start<120) return false;
  for (const delta of [v.allyDelta,v.enemyDelta]) {
    if (typeof delta!=='number' || !Number.isSafeInteger(delta) || Math.abs(delta)>35 || (!v.gearKnown && delta!==0)) return false;
  }
  for (const id of [v.allyRisk,v.enemyRisk]) {
    if (!count(id) || id>9999 || (id && (!fields(focus.evidence) || !fields(focus.evidence.spread) || focus.evidence.spread.known!==true))) return false;
  }
  return true;
}

function mapProgress(v:unknown, now:number) {
  if (!fields(v) || !Object.keys(v).every(k=>['start','end','allies','opponents'].includes(k)) ||
      !count(v.start) || !count(v.end) || v.end-v.start<240 || now<=v.end || now-v.end>120) return false;
  const seen=new Set<string>();
  for (const team of [v.allies,v.opponents]) {
    if (team===undefined) continue;
    if (typeof team!=='string' || !/^[1-9]\d{0,3}(,[1-9]\d{0,3}){0,4}$/.test(team)) return false;
    for (const id of team.split(',')) {
      if (seen.has(id)) return false;
      seen.add(id);
    }
  }
  return seen.size>0;
}

function liveFocus(s:Fields) {
  const f=s.focus;
  if (f===undefined) return true;
  if (s.status!=='active' || s.modeKind!=='rift' || (s.queueId!==420 && s.queueId!==440 && s.queueId!==480) ||
      !fields(f) || !count(f.expiresAtMs) || !f.expiresAtMs || !count(s.capturedAtMs) ||
      f.expiresAtMs>s.capturedAtMs+4000 || !count(f.generation) || !f.generation || !count(f.start) || !count(f.end) ||
      f.start>=f.end || f.end!==s.gameTimeSec) return false;
  if (s.queueId===480 && f.spikes!==undefined) return false;
  if (f.impact!==undefined && (s.queueId===480 || f.end-f.start<120 || !validImpact(f.impact))) return false;
  if (f.progress!==undefined && (s.queueId===480 || !mapProgress(f.progress,f.end))) return false;
  if (f.signals!==undefined && (s.queueId===480 || !windowSignals(f.signals,f))) return false;
  if (f.evidence!==undefined && !rankedEvidence(f.evidence,f.start,f.end)) return false;
  if (f.situation!==undefined && (s.queueId===480 || !situationSummary(f.situation))) return false;
  if (f.feedback==='objectiveClean' && (f.role!=='jungle' || !fields(f.evidence) || f.evidence.resourceSide!=='self')) return false;
  if (f.feedback==='pushClean' && (f.role!=='top' || !fields(f.evidence) || f.evidence.structureSide!=='self')) return false;
  if (f.feedback==='assistClean' && f.role!=='support') return false;
  if (f.feedback==='tempoClean' && (f.role!=='mid' || f.activityTrend!=='up')) return false;
  if (f.feedback==='surviveClean' && f.role!=='adc') return false;
  if (f.repeatedKiller!==undefined) {
    if (!count(f.repeatedKiller) || !f.repeatedKiller || f.repeatedKiller>9999 ||
        !count(f.exposureStart) || !count(f.exposureEnd) || f.exposureEnd-f.exposureStart<240 ||
        f.end<=f.exposureEnd || f.end-f.exposureEnd>120) return false;
  } else if ((f.exposureStart??0)!==0 || (f.exposureEnd??0)!==0) return false;
  if (f.role!==undefined && (!text(f.role) || !['top','jungle','mid','adc','support'].includes(f.role))) return false;
  if (f.activityTrend!==undefined || f.deathTrend!==undefined) {
    if (f.end<240 || ![f.activityTrend,f.deathTrend].every(v=>text(v) && ['up','down','flat'].includes(v))) return false;
  }
  return Object.keys(f).every(k=>['impact','spikes','progress','signals','push','evidence','situation','expiresAtMs','role','activityTrend','deathTrend','repeatedKiller','exposureStart','exposureEnd','generation','start','end','allies','opponents','feedback'].includes(k))
    && (f.evidence!==undefined || f.repeatedKiller!==undefined || f.allies!==undefined || f.opponents!==undefined || f.feedback!==undefined)
    && validFocusRows(f,f.start,f.end)
    && (f.push===undefined || pushWindow(f.push,f,f.end));
}
function live(v: unknown) {
  return fields(v) && count(v.seq) && count(v.connectionId) && count(v.gameId)
    && Number.isSafeInteger(v.queueId) && count(v.capturedAtMs) && text(v.status) && text(v.modeKind) && count(v.gameTimeSec)
    && liveFocus(v) && text(v.rulesStatus) && Array.isArray(v.timers) && v.timers.every(timer)
    && (v.playerGold === undefined || count(v.playerGold))
    && fields(v.buildAdvice) && text(v.buildAdvice.status) && Array.isArray(v.buildAdvice.suggestions)
    && flag(v.buildAdvice.reference) && v.buildAdvice.suggestions.every(item);
}

function guide(v: unknown) {
  return state(v) && text(v.scope) && fields(v.query);
}

export interface Initial {
  settings: Preferences & { pinned:boolean; main?:Rectangle; overlay?:Rectangle };
  snapshot: Snapshot;
  host: { holdAvailable:boolean; holdWarning?:string; holdVisible?:boolean; frame?:Frame;
    holdConnectionId?:number; holdGameId?:number; holdGameRevision?:number };
}
export type Bootstrap = Initial & { live:Fields; guides:Fields };
function isBootstrap(v: unknown): v is Bootstrap {
  if (fields(v) && fields(v.settings) && fields(v.host)) {
    const c = v.settings, h = v.host;
    if (snapshot(v.snapshot) && guide(v.guides) && live(v.live) && flag(v.settingsWarning)
      && preferences(c) && flag(c.pinned) && rect(c.main) && rect(c.overlay)
      && frame(h.frame) && flag(h.holdAvailable) && flag(h.holdVisible) && text(h.holdWarning)
      && count(h.holdConnectionId) && count(h.holdGameId) && count(h.holdGameRevision)) {
      return true;
    }
  }
  return false;
}
export function readBootstrap(v: unknown): Bootstrap {
  if (!isBootstrap(v)) throw new Error('Invalid bootstrap');
  return v;
}

type Hold = {quick?:QuickPacket;visible:boolean; available:boolean; warning:string; connectionId:number; gameId:number; gameRevision:number};
type Payloads = {
  'transport.ready':null; 'engine.snapshot':Snapshot; 'window.frame':Frame; 'hold.state':Hold; 'hold.trim':{press:number;keys:string[]} & EvidenceTrim;
  'window.toggle':Fields; 'player.updated':Fields; 'guide.state':Fields;
  'automation.accept':Fields; 'automation.postgame':Fields; 'live.snapshot':Fields;
};
export type HostEvent = {[K in keyof Payloads]:{seq:number;topic:K;payload:Payloads[K]}}[keyof Payloads];
const validators: Record<keyof Payloads,(v:unknown)=>boolean> = {
  'transport.ready': v => v === null,
  'engine.snapshot':snapshot, 'window.frame':frame,
  'hold.trim': v => fields(v) && count(v.press) && v.press>0 && validTrimKeys(v.keys)
    && (v.dropPush===undefined || v.dropPush===true) && (v.dropExposure===undefined || v.dropExposure===true)
    && Object.keys(v).every(k=>['press','keys','dropPush','dropExposure'].includes(k)),
  'hold.state': v => fields(v) && (v.quick===undefined || validQuick(v.quick)) && scoped(v) && flag(v.visible) && flag(v.available) && text(v.warning),
  'window.toggle':v => fields(v) && Object.keys(v).length === 0,
  'player.updated':player, 'guide.state':guide, 'automation.accept':v => state(v) && flag(v.enabled),
  'automation.postgame':v => state(v) && flag(v.returnEnabled) && flag(v.queueEnabled) && flag(v.skipHonor), 'live.snapshot':live,
};
export function readEvent(v: unknown): HostEvent {
  if (!fields(v) || !count(v.seq) || typeof v.topic !== 'string' || !Object.hasOwn(validators,v.topic)
      || !validators[v.topic as keyof Payloads](v.payload)) throw new Error('Invalid event');
  return v as HostEvent;
}
