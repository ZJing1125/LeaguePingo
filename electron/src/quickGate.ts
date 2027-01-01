export interface QuickPacket {
  generation:number; liveSeq:number; press:number; expires:number; buildUntil:number; start:number; end:number;
  pushStart?:number; pushEnd?:number; exposureStart?:number; exposureEnd?:number;
  buildItemId?:number; altItemId?:number; buildGap?:number; altGap?:number;
  altReason?:string; altSaving?:number; resource?:string; resourceSeconds?:number;
  phase?:'early'|'mid'|'late';
  rows:Record<string,string>;
  altBasis?:'coreSpike'|'completeNow';
}

export function validQuick(input:unknown): input is QuickPacket {
  if (!input || typeof input!=='object') return false;
  const p=input as QuickPacket;
  return [p.generation,p.liveSeq,p.press,p.expires].every(n=>Number.isSafeInteger(n) && n>0)
    && [p.start,p.end].every(n=>Number.isSafeInteger(n) && n>=0)
    && !!p.rows && typeof p.rows==='object' && !Array.isArray(p.rows)
    && Object.values(p.rows).some(v=>typeof v==='string');
}

// Only one generation of the hidden renderer can authorize a native show.
export class QuickGate {
  private packet?: QuickPacket;
  private liveSeq=0;
  private generation=0;

  // Live events and native presses share the same sidecar. Only compare
  // new presses. Subsequent live samples never replace the held frame.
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
    if (p.liveSeq<this.liveSeq || p.generation<this.generation ||
        this.packet && this.packet.generation===p.generation && this.packet.press>=p.press) return;
    this.observeLive(p.liveSeq,p.generation);
    this.clear();
    const remaining=p.expires-Date.now();
    if (remaining<=0) return;
    const rows=Object.fromEntries(Object.entries(p.rows).filter(([,value])=>typeof value==='string'));
    this.packet={...p,rows};
    this.timer=setTimeout(()=>this.dismiss(),remaining);
    this.send({token:++this.token,frame:this.packet});
  }

  private dismiss() {
    this.clear();
    this.expire();
  }

  // Go now revokes the entire press. Accept explicit older host trims too.
  trim(press:number, keep:string[]) {
    const p=this.packet;
    if (!p || p.press!==press) return;
    if (!keep.length) return this.dismiss();
    const rows=Object.fromEntries(Object.entries(p.rows).filter(([key])=>keep.includes(key)));
    if (!Object.keys(rows).length) return this.dismiss();
    this.packet={...p,rows};
    this.send({token:++this.token,frame:this.packet});
  }

  ready(token:number) {
    if (!this.packet || this.shown || token!==this.token) return false;
    if (Date.now()>=this.packet.expires) {
      this.dismiss();
      return false;
    }
    this.shown=true;
    return true;
  }
}
