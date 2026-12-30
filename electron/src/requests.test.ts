import test from 'node:test';
import assert from 'node:assert/strict';
import { Requests, allowedHUDCall } from './requests';
import { RpcFailure } from './sidecar';

test('cancellation belongs to its window and suppresses late success', async () => {
  const requests = new Requests();
  let finish!: (value: unknown) => void;
  let signal!: AbortSignal;
  const result = requests.run(1,'same',value => {signal=value;return new Promise(resolve=>{finish=resolve;});});
  requests.cancel(2,'same');assert.equal(signal.aborted,false);
  requests.cancel(1,'same');assert.equal(signal.aborted,true);
  finish('late');assert.deepEqual(await result,{ok:false,error:{code:'RequestCanceled'}});
});

test('request limits, owner teardown and structured failures', async () => {
  const requests = new Requests();
  const waiting: Promise<unknown>[]=[];
  for (let i=0;i<32;i++) waiting.push(requests.run(1,String(i),signal=>new Promise((_,reject)=>signal.addEventListener('abort',()=>reject(new Error('private'))))));
  assert.deepEqual(await requests.run(1,'overflow',async()=>true),{ok:false,error:{code:'ServiceBusy'}});
  assert.deepEqual(await requests.run(1,'bad/id',async()=>true),{ok:false,error:{code:'InvalidResponse'}});
  assert.deepEqual(await requests.run(1,'0',async()=>true),{ok:false,error:{code:'ServiceBusy'}});
  requests.close(1);
  for (const value of await Promise.all(waiting)) assert.equal((value as any).error.code,'RequestCanceled');
  assert.deepEqual(await requests.run(1,'again',async()=>42),{ok:true,value:42});
  const failure=await requests.run(1,'error',async()=>{throw new RpcFailure('RateLimited','2026-12-03T00:00:00Z');});
  assert.deepEqual(failure,{ok:false,error:{code:'RateLimited',retryAt:'2026-12-03T00:00:00Z'}});
  const privateFailure=await requests.run(1,'error',async()=>{throw new Error('private backend detail');});
  assert.equal(JSON.stringify(privateFailure).includes('private'),false);
  assert.equal(privateFailure.error?.code,'Unexpected');
});

test('HUD can read and cancel but cannot configure, export or invoke unknown methods', () => {
  for (const method of ['Snapshot','AuxiliaryReady','SkipAutoAccept','CancelPostGame','MuteAnalysisBrief']) {
    assert.equal(allowedHUDCall(method,[]),true);
    assert.equal(allowedHUDCall(method,[true]),false);
  }
  for (const method of ['ConfigureAutoAccept','ExportDiagnostics','Info','InstallUpdate','constructor']) {
    assert.equal(allowedHUDCall(method,[]),false);
  }
  assert.ok(allowedHUDCall('ApplyGuideRunes',[99,[8229,8226,8210,8237,8444,8451,5008,5008,5001]]));
  assert.ok(!allowedHUDCall('ApplyGuideRunes',[99,[8229]]));
  assert.ok(allowedHUDCall('SelectGuide',['mid',0,false]));
  assert.ok(allowedHUDCall('AcknowledgeResponse',[1,0.5]));
  assert.ok(!allowedHUDCall('SetOverlayPinned',['false']));
  assert.ok(!allowedHUDCall('SetScoutQueue',[NaN]));
});
