import test from 'node:test';
import assert from 'node:assert/strict';
import { QuickGate, validQuick } from './quickGate';
import { readEvent } from './contracts';

const packet={generation:1,liveSeq:8,press:1,start:100,end:220,expires:5000,buildUntil:2000,rows:{self:'2 / 1',build:'item',gold:'200'}};

test('one press freezes the whole quote until release, session change or expiry',t=>{
  t.mock.timers.enable({apis:['Date','setTimeout'],now:1000});
  const seen:unknown[]=[];
  let expired=0;
  const gate=new QuickGate(value=>seen.push(value?.frame.rows??null),()=>expired++);
  const rows={...packet.rows,gold:'2100',alt:'choice',opponents:'push:238e',spikes:'238:3031',situation:'lead'};
  gate.start({...packet,rows});
  assert.ok(gate.ready(1));
  gate.observeLive(9,1);
  gate.start({...packet,liveSeq:9,rows:{gold:'2102'}});
  gate.trim(8,[]);
  t.mock.timers.tick(3000);
  assert.deepEqual(seen,[rows]);
  t.mock.timers.tick(1000);
  assert.deepEqual(seen,[rows,null]);
  assert.equal(expired,1);
  gate.start({...packet,press:2,liveSeq:9,expires:7000});
  gate.trim(2,[]);
  assert.equal(gate.active,false);
});

test('transport validates scope and structure, not game rules',()=>{
  const rows={opponents:'push:238e',spikes:'238:3031',feedback:'clean',extra:'new',situation:'next'};
  assert.ok(validQuick({...packet,start:219,rows}));
  assert.ok(!validQuick({...packet,press:0}));
  assert.ok(!validQuick({...packet,rows:null}));
  assert.throws(()=>readEvent({seq:2,topic:'hold.trim',payload:{press:0,keys:[]}}));
  assert.throws(()=>readEvent({seq:2,topic:'hold.trim',payload:{press:1,keys:[1]}}));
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