import test from 'node:test';
import assert from 'node:assert/strict';
import { QuickGate, validQuick } from './quickGate';
import { readEvent } from './contracts';

const packet={generation:1,liveSeq:8,press:1,start:100,end:220,expires:5000,buildUntil:2000,rows:{self:'2 / 1',build:'item',gold:'200'}};

test('build expiry withdraws dependent rows and never backfills',t=>{
  t.mock.timers.enable({apis:['Date','setTimeout'],now:1000});
  const rows:string[][]=[];
  let expired=0;
  const gate=new QuickGate(value=>{if(value)rows.push(Object.keys(value.frame.rows));},()=>expired++);
  gate.start(packet);
  t.mock.timers.tick(1000);
  assert.equal(gate.ready(1),false);
  assert.equal(gate.ready(2),true);
  gate.trim(1,['self','build','gold']);
  assert.deepEqual(rows,[['self','build','gold'],['self'],['self']]);
  gate.trim(1,[]);
  assert.equal(expired,1);
  assert.equal(gate.active,false);
});

test('sidecar quick payloads reject invalid windows, extra row types and malformed withdrawals',()=>{
  assert.ok(validQuick(packet));
  const event={seq:1,topic:'hold.state',payload:{visible:true,available:true,warning:'',connectionId:1,gameId:7,gameRevision:2,quick:packet}};
  assert.ok(readEvent(event));
  for (const change of [{rows:{player:'private'}},{press:0},{end:100},{rows:{gold:'0'}},{buildUntil:5100}]) {
    assert.throws(()=>readEvent({...event,payload:{...event.payload,quick:{...packet,...change}}}));
  }
  assert.ok(readEvent({seq:2,topic:'hold.trim',payload:{press:1,keys:['self']}}));
  assert.throws(()=>readEvent({seq:2,topic:'hold.trim',payload:{press:1,keys:['unknown']}}));
});

test('focus accepts anonymous champion codes only and binds feedback to self',()=>{
  const late={...packet,start:121,end:241};
  const repeated={self:'1 / 2',feedback:'repeat:22'};
  assert.ok(validQuick({...late,rows:repeated}));
  assert.ok(!validQuick({...packet,rows:repeated}));
  assert.ok(!validQuick({...late,rows:{...repeated,feedback:'repeat:PRIVATE'}}));
  assert.ok(validQuick({...late,rows:{self:'2 / 0',feedback:'clean',allies:'push:103sb,99',opponents:'push:22'}}));
  assert.ok(validQuick({...late,rows:{allies:'push:103sb,222e',opponents:'push:22e'}}));
  assert.ok(validQuick({...packet,start:0,end:119,rows:{allies:'seed5:103s,99',opponents:'seed4:22'}}));
  assert.equal(validQuick({...packet,start:0,end:120,rows:{opponents:'seed4:22'}}),false);
  assert.equal(validQuick({...late,rows:{allies:'push:103sb,99',opponents:'seed4:22'}}),false);
  assert.equal(validQuick({...late,rows:{allies:'push:103sb,99',opponents:'push:103'}}),false);
  assert.equal(validQuick({...late,start:122,rows:{self:'2 / 0',feedback:'clean'}}),false);
  assert.equal(validQuick({...packet,start:0,end:119,rows:{opponents:'push:22'}}),false);
  assert.ok(validQuick({...packet,start:120,end:240,rows:{opponents:'push:22'}}));
  for (const rows of [{allies:'seed3:1,2,3'},{allies:'push:1,1b'},{opponents:'push:12s'},{allies:'seed4:22b'},{allies:'seed4:22e'},{allies:'push:103sbe'},{feedback:'clean'},{allies:'push:private'}]) {
    assert.equal(validQuick({...late,rows}),false);
  }
});

test('new items stay attached to verified enemy cores without a build recommendation',t=>{
  t.mock.timers.enable({apis:['Date','setTimeout'],now:1000});
  const rows={self:'1 / 0',opponents:'push:238b,22,1e',spikes:'238:3031,22:3036'};
  assert.ok(validQuick({...packet,rows}));
  for (const spikes of ['1:3031','99:3031','238:3031,238:3036','238:0']) {
    assert.ok(!validQuick({...packet,rows:{...rows,spikes}}));
  }
  const seen:string[][]=[];
  const gate=new QuickGate(value=>{if(value)seen.push(Object.keys(value.frame.rows));},()=>{});
  gate.start({...packet,rows});
  gate.trim(1,['self','spikes']);
  assert.deepEqual(seen.at(-1),['self']);
});

test('a full focus snapshot can be trimmed without breaking the bridge',()=>{
  const trim=(keys:string[])=>readEvent({seq:2,topic:'hold.trim',payload:{press:1,keys}});
  const keys=['self','share','allies','opponents','feedback','levels','kills','build','gold'];
  assert.ok(trim(keys));
  assert.ok(trim(keys.slice(0,8)));
  assert.throws(()=>trim(['self','self']));
  assert.throws(()=>trim(['build','reference']));
});

test('only coherent ranked comparisons can cross the hold bridge',()=>{
  const rows={levels:'gap:closing:-5:-2',kills:'gap:overtaken:1:-2'};
  assert.ok(validQuick({...packet,rows}));
  assert.equal(validQuick({...packet,start:101,rows}),false);
  for(const kills of ['gap:closing:1:-2','gap:overtook:0:3','gap:flat:1:2','gap:PRIVATE:2:3','gap:flat:1:1:1']){
    assert.equal(validQuick({...packet,rows:{...rows,kills}}),false);
  }
});

test('role observations require a complete consistent personal row',()=>{
  for (const feedback of ['objectiveClean','pushClean','assistClean','tempoClean','surviveClean']) {
    const f={...packet,start:120,end:240};
    assert.ok(validQuick({...f,rows:{self:'2 / 0',feedback}}));
    assert.ok(!validQuick({...f,rows:{self:'2 / 1',feedback}}));
    assert.ok(!validQuick({...f,rows:{feedback}}));
  }
  assert.ok(!validQuick({...packet,rows:{self:'2 / 0',feedback:'tempoClean'}}));
  assert.ok(!validQuick({...packet,rows:{self:'1 / 0',feedback:'assistClean'}}));
  assert.ok(!validQuick({...packet,rows:{self:'1 / 0',feedback:'surviveClean'}}));
});

test('situational build alternative requires build and repeat threat, and withdraws on trim',t=>{
  t.mock.timers.enable({apis:['Date','setTimeout'],now:1000});
  const late={...packet,start:121,end:241};
  const validRows={self:'1 / 2',feedback:'repeat:238',build:'灭世者的死亡之帽 · 已抵扣 1200 · 合成需 2300',gold:'持有 800 · 还差 1500',alt:'可转 中娅沙漏 · 复用省 1200 · 少差 250'};
  assert.ok(validQuick({...late,rows:validRows}));
  assert.ok(!validQuick({...late,rows:{...validRows,feedback:'clean'}}));
  assert.ok(!validQuick({...late,rows:{self:'1 / 2',feedback:'repeat:238',alt:validRows.alt}}));
  const seen:string[][]=[];
  const gate=new QuickGate(value=>{if(value)seen.push(Object.keys(value.frame.rows));},()=>{});
  gate.start({...late,rows:validRows});
  gate.trim(1,['self','build','gold','alt']); // feedback withdrawn -> dependent alt must also withdraw
  assert.deepEqual(seen.at(-1),['self','build','gold']);

  // R3.03: deaths + live enemy core (non-e) backs alt; unverified expected core (e) or clean does not.
  const coreRows={self:'1 / 2',feedback:'deaths',opponents:'push:238',build:validRows.build,gold:validRows.gold,alt:'防物理·敌核 · 可转 中娅沙漏 · 后期保活延后原装 · 复用省 1200 · 合成少花 250'};
  assert.ok(validQuick({...late,rows:coreRows}));
  assert.ok(!validQuick({...late,rows:{...coreRows,opponents:'push:238e'}}));
  assert.ok(!validQuick({...late,rows:{...coreRows,feedback:'clean'}}));
  gate.start({...late,rows:coreRows});
  gate.trim(1,['self','feedback','build','gold','alt']); // opponents withdrawn -> dependent coreDeaths alt must withdraw
  assert.deepEqual(seen.at(-1),['self','feedback','build','gold']);
});

test('timing and item spike routes retract only when their own evidence changes',t=>{
  t.mock.timers.enable({apis:['Date','setTimeout'],now:1000});
  const seen:string[][]=[];
  const gate=new QuickGate(value=>{if(value)seen.push(Object.keys(value.frame.rows));},()=>{});
  const rows={build:'main',gold:'both quotes',alt:'choice',impact:'103,0'};
  const timing={...packet,altBasis:'completeNow' as const,rows};
  assert.ok(validQuick(timing));
  assert.ok(!validQuick({...timing,rows:{build:'main',alt:'choice'}}));
  assert.ok(!validQuick({...timing,rows:{...rows,impact:'1,1'}}));
  gate.start(timing);
  gate.trim(1,['build','alt']);
  assert.deepEqual(seen.at(-1),['build','alt']);
  gate.trim(1,['build']);
  assert.deepEqual(seen.at(-1),['build']);
  const spike={...packet,altBasis:'coreSpike' as const,rows:{...rows,opponents:'push:238'}};
  assert.ok(validQuick(spike));
  assert.ok(!validQuick({...spike,rows:{...spike.rows,opponents:'push:238e'}}));
  gate.start(spike);
  assert.ok(seen.at(-1)?.includes('alt'));
  gate.trim(1,['build','gold','alt']);
  assert.deepEqual(seen.at(-1),['build']);
});

test('independent push and exposure spans require matching rows and withdraw on trim',t=>{
  t.mock.timers.enable({apis:['Date','setTimeout'],now:1000});
  const base={...packet,start:1320,end:1440,pushStart:1200,pushEnd:1440,exposureStart:1200,exposureEnd:1440,rows:{self:'3 / 2',feedback:'repeat:238',allies:'push:103sb,51b'}};
  assert.ok(validQuick(base));
  assert.equal(validQuick({...base,pushStart:1440,pushEnd:1440}),false);
  assert.equal(validQuick({...base,pushEnd:1441}),false);
  assert.ok(validQuick({...base,pushStart:14,pushEnd:140}));
  assert.equal(validQuick({...base,rows:{...base.rows,allies:'push:103se'}}),false);
  assert.ok(validQuick({...base,rows:{...base.rows,allies:'push:103se',opponents:'push:22'}}));
  assert.equal(validQuick({...base,rows:{self:'3 / 2',feedback:'repeat:238'}}),false); // pushStart without push row
  assert.equal(validQuick({...base,exposureStart:1200,exposureEnd:undefined}),false);
  let last:any=null;
  const gate=new QuickGate(value=>{last=value;},()=>{});
  gate.start(base);
  assert.equal(last.frame.pushStart,1200);
  assert.equal(last.frame.exposureStart,1200);
  gate.trim(1,['self']); // feedback and allies withdrawn -> both spans must clear
  assert.equal(last.frame.pushStart,undefined);
  assert.equal(last.frame.exposureStart,undefined);
});

test('late native packets cannot replace a newer live version or refill an existing press',t=>{
  t.mock.timers.enable({apis:['Date','setTimeout'],now:1000});
  const gate=new QuickGate(()=>{},()=>{});
  for(const bad of [{generation:0},{liveSeq:0},{generation:1.5},{liveSeq:undefined}]) {
    assert.equal(validQuick({...packet,...bad}),false);
  }
  gate.observeLive(9,1);
  gate.start(packet);
  assert.equal(gate.active,false);
  gate.start({...packet,liveSeq:9});
  gate.observeLive(10,1);
  assert.equal(gate.active,true);
  gate.observeLive(11,2);
  assert.equal(gate.active,false);
  gate.start({...packet,liveSeq:11});
  assert.equal(gate.active,false);
});

test('native smoke presses satisfy the current hold contract after live updates',()=>{
  const {quickPackets}=require('../scripts/quick-smoke.cjs');
  const packets=quickPackets();
  assert.equal(packets.length,4);
  for(const packet of packets){
    const quick={...packet,expires:Date.now()+3900};
    const payload={connectionId:777,gameId:99,gameRevision:222,visible:true,available:true,warning:'',quick};
    readEvent({seq:packet.press,topic:'hold.state',payload});
    if(packet.press>2) assert.ok(packet.liveSeq>=900002);
  }
});

test('held situation needs a full observation and only comparable windows carry a trend',()=>{
  const valid=(situation:string,end=240,duration=120)=>validQuick({...packet,start:end-duration,end,rows:{situation}});
  assert.ok(valid('strongLead:worsening'));
  assert.ok(valid('even:improving'));
  assert.ok(valid('behind',120));
  assert.equal(valid('deficit',120,119),false);
  assert.equal(valid('ahead:flat'),false);
  assert.equal(valid('lead:flat',239),false);
  for (const value of ['unknown','private','lead:unknown','lead:flat:flat','']) assert.equal(valid(value),false);
});

test('full withdrawal lists remain valid and metadata can retract while rows survive',t=>{
  t.mock.timers.enable({apis:['Date','setTimeout'],now:1000});
  const keys=['situation','self','share','allies','opponents','feedback','levels','kills','build','gold','alt'];
  const trim={seq:9,topic:'hold.trim',payload:{press:1,keys,dropPush:true,dropExposure:true}};
  assert.ok(readEvent(trim));
  assert.throws(()=>readEvent({...trim,payload:{...trim.payload,dropPush:'yes'}}));
  const rows={self:'3 / 1',feedback:'repeat:22',allies:'push:103sb',situation:'lead:worsening'};
  let last:any;
  const gate=new QuickGate(v=>{last=v?.frame},()=>{});
  gate.start({...packet,start:300,end:420,rows,pushStart:10,pushEnd:299,exposureStart:120,exposureEnd:360});
  gate.trim(1,['self','allies','feedback'],trim.payload);
  gate.trim(1,keys);
  assert.equal(last.pushStart,undefined);
  assert.equal(last.pushEnd,undefined);
  assert.equal(last.exposureStart,undefined);
  assert.equal(last.exposureEnd,undefined);
  assert.deepEqual(last.rows,{self:'3 / 1',allies:'push:103sb',feedback:'repeat:22'});
  gate.clear();
});
