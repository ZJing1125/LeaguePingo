import { readBootstrap, readEvent } from './contracts';
import test from 'node:test';
import assert from 'node:assert/strict';
import { Sidecar, rpcPath, RpcFailure } from './sidecar';
import { mkdtemp, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { once } from 'node:events';

const fake = `
const http = require('node:http');
const server = http.createServer((req, res) => {
  if (req.headers.authorization !== 'Bearer '+process.env.LP_AUTH_TOKEN) { res.writeHead(401);res.end();return; }
  res.setHeader('Content-Type','application/json');
  if (req.url === '/api/v1/health') res.end(JSON.stringify({protocol:1}));
  else if (req.url === '/api/v1/bootstrap') res.end(JSON.stringify({snapshot:{connected:false}}));
  else if (req.url === '/api/v1/rpc/business/LoadProfile') { res.writeHead(422); res.end(JSON.stringify({code:'RateLimited',retryAt:'2026-12-03T00:00:00Z',message:'private raw detail'})); }
  else if (req.url === '/api/v1/rpc/business/WaitForQueryIdle') { const timer=setTimeout(()=>res.end('{}'),10000);res.on('close',()=>clearTimeout(timer)); }
  else if (req.url === '/api/v1/lifecycle/shutdown') {res.end('{}');server.close(()=>process.exit(0));}
  else res.end(JSON.stringify({path:req.url}));
});
server.listen(0,'127.0.0.1',()=>process.stdout.write(JSON.stringify({type:'ready',port:server.address().port,pid:process.pid,protocol:1})+'\\n'));
process.stdin.resume();process.stdin.on('end',()=>server.close(()=>process.exit(0)));
`;

test('supervisor authenticates, invokes allowed methods and stops the child', async () => {
  const core = new Sidecar();
  try {
    await core.start(process.execPath, ['-e', fake]);
    assert.deepEqual(await core.bootstrap(), { snapshot: { connected: false } });
    assert.deepEqual(await core.call('Snapshot', []), { path: '/api/v1/rpc/business/Snapshot' });
    assert.throws(() => rpcPath('../../lifecycle/shutdown'));
    assert.throws(() => rpcPath('AuthorizeGame'));
    assert.throws(() => rpcPath('FocusGame'));
    assert.throws(() => rpcPath('HostStatus'));
    await Promise.all([core.stop(), core.stop()]);
    await assert.rejects(core.bootstrap());
  } finally { await core.stop(); }
});

test('malformed and mismatched startup messages are rejected', async () => {
  for (const line of [JSON.stringify({type:'ready',port:1,pid:1,protocol:1}), 'invalid', 'x'.repeat(5000)]) {
    const core = new Sidecar();
    await assert.rejects(core.start(process.execPath, ['-e', `process.stdout.write(${JSON.stringify(line+'\n')});process.stdin.resume()`]));
    await core.stop();
  }
});

test('unsupported methods cannot select arbitrary HTTP paths', () => {
  for (const method of ['Run','shutdown','constructor','__proto__','Snapshot?token=x']) {
    assert.throws(() => rpcPath(method));
  }
  assert.equal(rpcPath('ConfigureAutoAccept'),'/api/v1/rpc/settings/ConfigureAutoAccept');
  assert.equal(rpcPath('ExportDiagnostics'),'/api/v1/rpc/diagnostics/ExportDiagnostics');
  assert.equal(rpcPath('ConfigureShortcut'),'/api/v1/rpc/settings/ConfigureShortcut');
});

test('HTTP errors retain code/retry metadata and canceled calls release their transport',async()=>{
  const core=new Sidecar();
  try {
    await core.start(process.execPath,['-e',fake]);
    await assert.rejects(core.call('LoadProfile',['synthetic',1]),error=>error instanceof RpcFailure && error.code==='RateLimited' && error.retryAt==='2026-12-03T00:00:00Z' && !error.message.includes('private'));
    const cancel=new AbortController();
    const request=core.call('WaitForQueryIdle',[],cancel.signal);
    const rejected=assert.rejects(request,error=>error instanceof RpcFailure && error.code==='RequestCanceled');
    cancel.abort();await rejected;
    assert.deepEqual(await core.bootstrap(),{snapshot:{connected:false}});
  } finally {await core.stop();}
});

test('a websocket sequence gap requires resynchronization and never reaches the renderer',async()=>{
  const core=new Sidecar();
  const websocket=`new (require(${JSON.stringify(require.resolve('ws'))}).WebSocketServer)({server}).on('connection',socket=>{socket.send(JSON.stringify({seq:0,topic:'transport.ready',payload:null}));socket.send(JSON.stringify({seq:2,topic:'window.toggle',payload:{}}));});`;
  try {
    await core.start(process.execPath,['-e',fake.replace('server.listen(',websocket+'server.listen(')]);
    const snapshots:string[]=[];core.on('snapshot',event=>snapshots.push(event.topic));
    const disconnected=once(core,'disconnected',{signal:AbortSignal.timeout(3000)});
    core.connect();await disconnected;
    assert.deepEqual(snapshots,['transport.ready']);
  } finally {await core.stop();}
});

test('real Go sidecar handshake, snapshot stream and shutdown', { skip: !process.env.LP_TEST_CORE }, async () => {
  const dir = await mkdtemp(path.join(tmpdir(), 'leaguepingo-electron-'));
  const previous = { APPDATA: process.env.APPDATA, XDG_CONFIG_HOME: process.env.XDG_CONFIG_HOME };
  process.env.APPDATA = dir;
  process.env.XDG_CONFIG_HOME = dir;
  const core = new Sidecar();
  try {
    await core.start(process.env.LP_TEST_CORE!, [], dir);
    const message = once(core, 'snapshot', { signal: AbortSignal.timeout(3000) });
    core.connect();
    const [event] = await message;
    assert.equal(event.topic, 'transport.ready');
    const data = readBootstrap(await core.bootstrap());
    assert.equal(typeof data.snapshot.connected, 'boolean');
    assert.equal(data.live.rulesStatus, 'unverified');
    for (const [topic,payload] of Object.entries({
      'engine.snapshot':data.snapshot, 'live.snapshot':data.live,
      'window.frame':data.host.frame, 'guide.state':data.guides,
    })) assert.equal(readEvent({seq:1,topic,payload}).payload,payload);
    const focus={expiresAtMs:4000,generation:3,start:121,end:241,allies:'push:103sb,222',feedback:'clean'};
    const ranked={...data.live,queueId:420,status:'active',modeKind:'rift',gameTimeSec:241,focus};
    readEvent({seq:2,topic:'live.snapshot',payload:ranked});
    const push={start:120,end:360,continuing:'103'};
    const rotation={...ranked,gameTimeSec:361,focus:{...focus,start:241,end:361,push}};
    readEvent({seq:3,topic:'live.snapshot',payload:rotation});
    for (const range of [{start:14,end:140}, {start:0,end:240},{start:1676,end:1882}]) {
      const end = Math.max(361,range.end+199);
      const live = {...rotation,gameTimeSec:end,focus:{...focus,start:end-120,end,push:{...range,continuing:'103'}}};
      readEvent({seq:4,topic:'live.snapshot',payload:live});
      readBootstrap({...data,live});
    }
    const tower={championId:103,structures:2,objectives:0};
    const mixed={championId:222,structures:1,objectives:1};
    const routed=(routes:unknown[])=>({...data,live:{...rotation,focus:{...rotation.focus,push:{...push,routes}}}});
    readBootstrap(routed([tower,mixed]));
    for(const routes of [[tower],[tower,tower],[tower,{...mixed,championId:333}],
        [tower,{...mixed,structures:0}],[tower,{...mixed,objectives:-1}],[tower,{...mixed,player:'private'}]]){
      assert.throws(()=>readBootstrap(routed(routes)));
    }
    const exposure={expiresAtMs:4000,generation:3,start:121,end:241,role:"adc",activityTrend:"flat",deathTrend:"down",repeatedKiller:22,exposureStart:0,exposureEnd:240};
    readEvent({seq:3,topic:"live.snapshot",payload:{...ranked,focus:exposure}});
    const gap={known:true,comparable:true,start:-1,end:2};
    const evidence={kills:{...gap,movement:'overtook'},levels:gap,resource:"DragonKill",resourceAt:235,
      resourceSide:'allies',spread:{known:true,allies:5,opponents:3}};
    const onlyFacts={expiresAtMs:4000,generation:3,start:121,end:241,evidence};
    readEvent({seq:4,topic:"live.snapshot",payload:{...ranked,focus:onlyFacts}});
    const objective={...onlyFacts,role:'jungle',feedback:'objectiveClean',evidence:{...evidence,resourceSide:'self'}};
    readEvent({seq:5,topic:'live.snapshot',payload:{...ranked,focus:objective}});
    for (const invalid of [
      ...[{...push,continuing:'22'}, {...push,continuing:'103,103'}, {...push,continuing:'PRIVATE'},
        {...push,start:360}, {...push,end:361}, {...push,start:370}, {...push,end:362}, {...push,extra:true}]
        .map(push=>({live:{...rotation,focus:{...rotation.focus,push}}})),
      {live:{...rotation,focus:{...rotation.focus,allies:undefined}}},
      {live:{...rotation,focus:{...rotation.focus,allies:'push:103se'}}},
      {live:{...rotation,focus:{...rotation.focus,allies:'push:103se,222'}}},
      ...[{resourceSide:'unknown'},{structureSide:'opponents'},{spread:{known:true,allies:6,opponents:1}},
        {spread:{known:true,allies:1,opponents:3,player:'PRIVATE'}},{kills:{...gap,movement:'closing'}}]
        .map(change=>({live:{...ranked,focus:{...onlyFacts,evidence:{...evidence,...change}}}})),
      ...[{role:'adc'},{evidence},{feedback:'pushClean'},{feedback:'tempoClean'},{feedback:'assistClean'}]
        .map(change=>({live:{...ranked,focus:{...objective,...change}}})),
      {live:{...ranked,queueId:2400}},
      {live:{...ranked,focus:{...onlyFacts,evidence:{...evidence,resource:"PRIVATE"}}}},
      {live:{...ranked,focus:{...onlyFacts,evidence:{...evidence,resourceAt:242}}}},
      {live:{...ranked,focus:{...onlyFacts,evidence:{...evidence,kills:{...gap,known:false}}}}},
      {live:{...ranked,focus:{...onlyFacts,evidence:{...evidence,player:"PRIVATE"}}}},
      {live:{...ranked,capturedAtMs:1,focus:{...focus,expiresAtMs:4002}}},
      {live:{...ranked,focus:{...focus,expiresAtMs:undefined}}},
      {live:{...ranked,focus:{...exposure,role:"PRIVATE"}}},
      {live:{...ranked,focus:{...exposure,deathTrend:undefined}}},
      {live:{...ranked,focus:{...exposure,exposureStart:1}}},
      {live:{...ranked,focus:{...exposure,exposureEnd:242}}},
      {live:{...ranked,focus:{...exposure,repeatedKiller:"PRIVATE"}}},
      {live:{...ranked,focus:{...focus,generation:0}}},
      {live:{...ranked,focus:{...focus,opponents:'seed4:22'}}},
      {live:{...ranked,focus:{...focus,opponents:'push:103'}}},
      {live:{...ranked,gameTimeSec:242}},
      {live:{...ranked,focus:{...focus,playerName:'unexpected'}}},
      {live:{...ranked,focus:{...focus,opponents:'push:22s'}}},
      {snapshot:{...data.snapshot,connected:'true'}},
      {settings:{...data.settings,overlay:{x:1}}},
      {host:{...data.host,holdVisible:1}},
      {live:{...data.live,timers:[{}]}},
      {guides:{...data.guides,query:null}},
    ]) assert.throws(()=>readBootstrap({...data,...invalid}),/Invalid bootstrap/);
    const closed = once(core, 'closed', { signal: AbortSignal.timeout(3000) });
    await core.stop();
    await closed;
  } finally {
    await core.stop();
    for (const [key,value] of Object.entries(previous)) {
      if (value === undefined) delete process.env[key]; else process.env[key] = value;
    }
    await rm(dir, { recursive: true, force: true });
  }
});

test('unexpected and malformed event payloads are rejected before replay',()=>{
  for (const topic of ['constructor','__proto__','unknown','window.frame','hold.state','engine.snapshot',
    'player.updated','guide.state','automation.accept','automation.postgame','live.snapshot']) {
    assert.throws(()=>readEvent({seq:1,topic,payload:{}}),/Invalid event/);
  }
  assert.throws(()=>readEvent({seq:1,topic:'window.toggle',payload:{extra:1}}));
  assert.throws(()=>readEvent({seq:-1,topic:'window.toggle',payload:{}}));
  assert.throws(()=>readEvent({seq:0,topic:'transport.ready',payload:[]}));
});

test('game client geometry is validated independently of launcher bounds',()=>{
  const payload={connectionId:1,gameId:7,gameRevision:3,gameActive:true,gameAvailable:true,
    supported:true,clientActive:false,client:{x:0,y:0,width:0,height:0},
    access:{self:'standard',game:'standard',client:'unknown',elevationMismatch:false}};
  const event=(gameClient:unknown,gameActive=true)=>readEvent({seq:2,topic:'window.frame',
    payload:{...payload,gameActive,gameClient}});
  const game={x:-1920,y:0,width:1920,height:1080};
  event(game);
  event(payload.client,false);
  assert.throws(()=>event(game,false));
  for (const bad of [null,{...game,x:1.5},{...game,width:0},{...game,height:-1},{...game,y:2**40}])
    assert.throws(()=>event(bad));
});
