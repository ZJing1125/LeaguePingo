export interface QuickPacket {
  generation:number; liveSeq:number; press:number; expires:number; buildUntil:number; start:number; end:number;
  pushStart?:number; pushEnd?:number; exposureStart?:number; exposureEnd?:number;
  rows:Record<string,string>;
  altBasis?:'coreSpike'|'completeNow';
}

export interface EvidenceTrim { dropPush?:boolean; dropExposure?:boolean }
const keys = new Set(['situation','impact','spikes','allies','opponents','feedback','self','share','kills','levels','build','reference','gold','alt']);
const quickKey = (key:unknown) => typeof key === 'string' && keys.has(key);

// All rows can coexist except for build and reference. Derive this limit
// from the actual key set so a dense correction cannot break the stream.
export function validTrimKeys(value:unknown) {
  return Array.isArray(value) && value.length<keys.size && value.every(quickKey)
    && new Set(value).size===value.length && !(value.includes('build') && value.includes('reference'));
}

// Go seals a 120s interval only after the next game second arrives.
const intervalSeconds=120;
function validFocus(raw:string, allied:boolean, end:number) {
  if (!/^(seed[345]|push):[1-9]\d{0,3}s?[be]?(,[1-9]\d{0,3}s?[be]?){0,4}$/.test(raw)) return false;
  const [kind,list]=raw.split(':') as [string,string];
  if (kind==='push' ? end<intervalSeconds : end>=intervalSeconds) return false;
  const ids=list.split(',').map(v=>parseInt(v,10));
  if (kind!=='push' && (list.includes('b') || list.includes('e') || ids.length>=Number(kind.at(-1)))) return false;
  return new Set(ids).size===ids.length && (list.match(/s/g)?.length??0)<=(allied?1:0);
}

export function validFocusRows(rows:Record<string,unknown>, start:number, end:number, held=false) {
  const {allies,opponents,feedback}=rows;
  if (feedback!==undefined && (end-start<intervalSeconds || typeof feedback!=='string' ||
      !['clean','steady','deaths','objectiveClean','pushClean','assistClean','tempoClean','surviveClean'].includes(feedback) && !(held && end>2*intervalSeconds && /^repeat:[1-9]\d{0,3}$/.test(feedback)))) return false;
  if (held && typeof feedback==='string' && feedback.endsWith('Clean')) {
    if (typeof rows.self!=='string' || !/^\d+ \/ 0$/.test(rows.self)) return false;
    if ((feedback==='assistClean'||feedback==='tempoClean'||feedback==='surviveClean') && parseInt(rows.self,10)<2) return false;
    if (feedback==='tempoClean' && end<240) return false;
  }
  if (allies!==undefined && (typeof allies!=='string' || !validFocus(allies,true,end))) return false;
  if (opponents!==undefined && (typeof opponents!=='string' || !validFocus(opponents,false,end))) return false;
  if (rows.spikes!==undefined) {
    if (end-start<intervalSeconds || typeof opponents!=='string' || !opponents.startsWith('push:') ||
        typeof rows.spikes!=='string' || !/^\d{1,4}:[1-9]\d{0,6}(,\d{1,4}:[1-9]\d{0,6}){0,4}$/.test(rows.spikes)) return false;
    const cores=new Set(opponents.slice(5).split(',').filter(v=>!v.endsWith('e')).map(v=>String(parseInt(v,10))));
    for (const pair of rows.spikes.split(',')) {
      if (!cores.delete(pair.slice(0,pair.indexOf(':')))) return false;
    }
  }
  if (typeof allies==='string' && typeof opponents==='string') {
    const champions=(v:string)=>v.slice(v.indexOf(':')+1).split(',').map(id=>parseInt(id,10));
    const own=new Set(champions(allies));
    if (champions(opponents).some(id=>own.has(id))) return false;
  }
  return true;
}

// Reject contradictory trends at the IPC boundary. Only Go chooses the
// observation interval and determines whether evidence is sufficient.
export function validMovement(code:unknown,a:number,b:number) {
  if (a===b) return code==='flat';
  if (!a) return code===(b>0?'ahead':'behind');
  if (!b) return code===(a<0?'caughtUp':'caught');
  if (a<0 && b>0) return code==='overtook';
  if (a>0 && b<0) return code==='overtaken';
  if (b>0) return code===(b>a?'leadGrew':'leadShrank');
  return code===(b<a?'deficitGrew':'closing');
}

function validGapRow(row:string|undefined,duration:number) {
  if (!row?.startsWith('gap:')) return true;
  const match=/^gap:([A-Za-z]+):(-?\d{1,7}):(-?\d{1,7})$/.exec(row);
  return duration>=intervalSeconds && !!match && validMovement(match[1],Number(match[2]),Number(match[3]));
}

function validSituation(row:string|undefined,duration:number,end:number) {
  if (row===undefined) return true;
  if (duration<intervalSeconds || typeof row!=='string') return false;
  // Direction-only assessments have incomplete inputs and no overall trend.
  if (row==='ahead' || row==='behind') return true;
  return /^(strongLead|lead|even|deficit|strongDeficit)(:(improving|flat|worsening))?$/.test(row)
    && (!row.includes(':') || end-duration>=intervalSeconds);
}

function validSpan(start:unknown, end:unknown, limit:number, allowed:boolean) {
  if (start===undefined && end===undefined) return true;
  return allowed && typeof start==='number' && typeof end==='number' &&
    Number.isSafeInteger(start) && Number.isSafeInteger(end) && start>=0 && start<end && end<=limit;
}

function hasVerifiedCore(row:unknown) {
  return typeof row==='string' && row.startsWith('push:') && row.slice(5).split(',').some(t=>!t.endsWith('e'));
}

export function validImpact(value:unknown) {
  return typeof value==='string' && /^(0|[1-9]\d{0,3}),(0|[1-9]\d{0,3})$/.test(value)
    && value.split(',')[0]!==value.split(',')[1];
}

function backedAlternative(p:QuickPacket, held=false) {
  if (!p.rows.alt) return p.altBasis===undefined;
  if (p.altBasis==='completeNow') return (held || !!p.rows.gold) && p.end-p.start>=intervalSeconds;
  if (p.altBasis==='coreSpike') return hasVerifiedCore(p.rows.opponents) && p.end-p.start>=intervalSeconds;
  return p.altBasis===undefined && (typeof p.rows.feedback==='string' && /^repeat:[1-9]\d{0,3}$/.test(p.rows.feedback)
    || (p.rows.feedback==='deaths' && hasVerifiedCore(p.rows.opponents)));
}

export function validQuick(input:unknown): input is QuickPacket {
  if (!input || typeof input !== 'object') return false;
  const p = input as QuickPacket;
  if (![p.generation,p.liveSeq,p.press,p.expires,p.buildUntil,p.start,p.end].every(n=>Number.isSafeInteger(n) && n>=0) ||
      !p.generation || !p.liveSeq || !p.press || p.start>=p.end || !p.rows || typeof p.rows!=='object' || Array.isArray(p.rows)) return false;
  const names=Object.keys(p.rows);
  const hasPush = [p.rows.allies,p.rows.opponents].some(hasVerifiedCore);
  const hasRepeat = typeof p.rows.feedback==='string' && /^repeat:[1-9]\d{0,3}$/.test(p.rows.feedback);
  return names.length>0 && names.every(k=>quickKey(k) && typeof p.rows[k]==='string' && p.rows[k].length<=160)
    && validGapRow(p.rows.kills,p.end-p.start) && validGapRow(p.rows.levels,p.end-p.start)
    && validFocusRows(p.rows,p.start,p.end,true)
    && validSituation(p.rows.situation,p.end-p.start,p.end)
    && validSpan(p.pushStart,p.pushEnd,p.end,hasPush)
    && validSpan(p.exposureStart,p.exposureEnd,p.end,hasRepeat)
    && (p.rows.feedback===undefined || !!p.rows.self)
    && !(p.rows.build && p.rows.reference) && (!p.rows.gold || !!(p.rows.build || p.rows.reference))
    && (p.rows.impact===undefined || (p.end-p.start>=intervalSeconds && validImpact(p.rows.impact)))
    && backedAlternative(p) && (!p.rows.alt || !!(p.rows.build || p.rows.reference))
    && (!(p.rows.build || p.rows.reference) || p.buildUntil>0 && p.buildUntil<=p.expires);
}

// Only one generation of the hidden renderer can authorize a native show.
export class QuickGate {
  private packet?: QuickPacket;
  private liveSeq=0;
  private generation=0;

  // Live events and native presses share the same sidecar. Only compare
  // new presses: the already held historical frame remains trim-only.
  observeLive(seq:unknown,generation:unknown) {
    if(typeof seq!=='number' || !Number.isSafeInteger(seq) || seq<this.liveSeq) return;
    this.liveSeq=seq;
    if(typeof generation==='number' && Number.isSafeInteger(generation) && generation>this.generation) {
      this.generation=generation;
      if(this.packet && this.packet.generation<generation) this.clear();
    }
  }
  private timer?: ReturnType<typeof setTimeout>;
  private token=0;
  private shown=false;

  constructor(private send:(value:{token:number;frame:QuickPacket}|null)=>void,
              private expire:()=>void) {}

  get active() { return !!this.packet; }

  clear() {
    clearTimeout(this.timer);
    this.shown=false;
    if (!this.packet) return;
    this.packet=undefined;
    this.send(null);
  }

  start(p:QuickPacket) {
    if(p.liveSeq<this.liveSeq || p.generation<this.generation) return;
    this.observeLive(p.liveSeq,p.generation);
    this.clear();
    this.packet={...p,rows:{...p.rows}};
    this.refresh();
  }

  trim(press:number, keep:string[], drop:EvidenceTrim={}) {
    const p=this.packet;
    if (!p || p.press!==press) return;
    for (const key of Object.keys(p.rows)) if (!keep.includes(key)) delete p.rows[key];
    if (drop.dropPush) { delete p.pushStart; delete p.pushEnd; }
    if (drop.dropExposure) { delete p.exposureStart; delete p.exposureEnd; }
    this.refresh();
  }

  private refresh() {
    const p=this.packet;
    if (!p) return;
    const now=Date.now();
    clearTimeout(this.timer);
    if (now>=p.buildUntil) {
      delete p.rows.build; delete p.rows.reference;
    }
    if (!p.rows.build && !p.rows.reference) { delete p.rows.gold; delete p.rows.alt; }
    if (!p.rows.opponents) delete p.rows.spikes;
    if (!p.rows.self) delete p.rows.feedback;
    if (!p.rows.feedback) { delete p.exposureStart; delete p.exposureEnd; }
    // A held row may outlive its exact balance. Go rechecks the price
    // interval and trims the alternative when eligibility changes.
    if (!backedAlternative(p,true)) {
      if (p.altBasis) delete p.rows.gold;
      delete p.rows.alt; delete p.altBasis;
    }
    if (![p.rows.allies,p.rows.opponents].some(hasVerifiedCore)) { delete p.pushStart; delete p.pushEnd; }
    if (now>=p.expires || p.expires-now>4000 || !Object.keys(p.rows).length) {
      this.clear();
      this.expire();
      return;
    }
    const due=p.rows.build || p.rows.reference ? p.buildUntil : p.expires;
    this.timer=setTimeout(()=>this.refresh(),due-now);
    this.send({token:++this.token,frame:{...p,rows:{...p.rows}}});
  }

  ready(token:number) {
    if (!this.packet || this.shown || token!==this.token) return false;
    const p=this.packet, now=Date.now();
    if (now>=p.expires || (p.rows.build || p.rows.reference) && now>=p.buildUntil) {
      this.refresh();
      return false;
    }
    this.shown=true;
    return true;
  }
}
