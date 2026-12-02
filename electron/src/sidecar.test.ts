import test from 'node:test';
import assert from 'node:assert/strict';
import { Sidecar, rpcPath } from './sidecar';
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
  for (const method of ['Run','shutdown','constructor','__proto__','Snapshot?token=x','ConfigureShortcut']) {
    assert.throws(() => rpcPath(method));
  }
  assert.equal(rpcPath('ConfigureAutoAccept'),'/api/v1/rpc/settings/ConfigureAutoAccept');
  assert.equal(rpcPath('ExportDiagnostics'),'/api/v1/rpc/diagnostics/ExportDiagnostics');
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
    const data = await core.bootstrap() as { snapshot: { connected: boolean }, live: { rulesStatus: string } };
    assert.equal(typeof data.snapshot.connected, 'boolean');
    assert.equal(data.live.rulesStatus, 'unverified');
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
