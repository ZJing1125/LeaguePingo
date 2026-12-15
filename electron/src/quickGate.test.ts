import test from 'node:test';
import assert from 'node:assert/strict';
import { QuickGate, validQuick } from './quickGate';
import { readEvent } from './contracts';

const packet={press:1,start:100,end:220,expires:5000,buildUntil:2000,rows:{self:'2 / 1',build:'item',gold:'200'}};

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
