export interface QuickPacket {
  press:number; expires:number; buildUntil:number; start:number; end:number;
  rows:Record<string,string>;
}

const keys = new Set(['allies','opponents','feedback','self','share','kills','levels','build','reference','gold']);
export const quickKey = (key:unknown) => typeof key === 'string' && keys.has(key);

export function validFocus(raw:string, allied:boolean) {
  if (!/^(seed[345]|push):[1-9]\d{0,3}s?b?(,[1-9]\d{0,3}s?b?){0,4}$/.test(raw)) return false;
  const [kind,list]=raw.split(':') as [string,string];
  const ids=list.split(',').map(v=>parseInt(v,10));
  if (kind!=='push' && (list.includes('b') || ids.length>=Number(kind.at(-1)))) return false;
  return new Set(ids).size===ids.length && (list.match(/s/g)?.length??0)<=(allied?1:0);
}

export function validQuick(input:unknown): input is QuickPacket {
  if (!input || typeof input !== 'object') return false;
  const p = input as QuickPacket;
  if (![p.press,p.expires,p.buildUntil,p.start,p.end].every(n=>Number.isSafeInteger(n) && n>=0) ||
      !p.press || p.start>=p.end || !p.rows || typeof p.rows!=='object' || Array.isArray(p.rows)) return false;
  const names=Object.keys(p.rows);
  return names.length>0 && names.every(k=>quickKey(k) && typeof p.rows[k]==='string' && p.rows[k].length<=160)
    && (p.rows.allies===undefined || validFocus(p.rows.allies,true))
    && (p.rows.opponents===undefined || validFocus(p.rows.opponents,false))
    && (p.rows.feedback===undefined || !!p.rows.self && ['clean','steady','deaths'].includes(p.rows.feedback))
    && !(p.rows.build && p.rows.reference) && (!p.rows.gold || !!(p.rows.build || p.rows.reference))
    && (!(p.rows.build || p.rows.reference) || p.buildUntil>0 && p.buildUntil<=p.expires);
}

// Only one generation of the hidden renderer can authorize a native show.
export class QuickGate {
  private packet?: QuickPacket;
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
    this.clear();
    this.packet={...p,rows:{...p.rows}};
    this.refresh();
  }

  trim(press:number, keep:string[]) {
    const p=this.packet;
    if (!p || p.press!==press) return;
    for (const key of Object.keys(p.rows)) if (!keep.includes(key)) delete p.rows[key];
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
    if (!p.rows.build && !p.rows.reference) delete p.rows.gold;
    if (!p.rows.self) delete p.rows.feedback;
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
