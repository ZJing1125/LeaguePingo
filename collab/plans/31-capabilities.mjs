// Run from the checkout with Node 24 and the locked frontend dependencies.
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { existsSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { createRequire } from 'node:module';
import { fileURLToPath, pathToFileURL } from 'node:url';

const root = fileURLToPath(new URL('../../', import.meta.url));
const frontend = join(root, 'frontend');
const require = createRequire(join(frontend, 'package.json'));

function capture() {
  const target = join(root, 'internal/livegame/analysis31_test.go');
  assert(!existsSync(target));
  const dir = mkdtempSync(join(tmpdir(), 'audit31-'));
  try {
    const overlay = join(dir, 'overlay.json');
    const source = fileURLToPath(new URL('_replay/capabilities_test.go', import.meta.url));
    writeFileSync(overlay, JSON.stringify({Replace: {[target]: source}}));
    const log = execFileSync('go', ['test', '-overlay=' + overlay, '-race', '-count=1',
      '-run', '^TestAudit31$', '-v', './internal/livegame'], {cwd: root, encoding: 'utf8'});
    return JSON.parse(log.match(/AUDIT31=(.+)/)[1]);
  } finally {
    rmSync(dir, {recursive: true, force: true});
  }
}

const samples = capture();
for (const key of ['flat', 'partial', 'otherActor', 'otherLane', 'allyGear']) assert.deepEqual(samples[key], samples.rift);
const {createServer} = await import(pathToFileURL(require.resolve('vite')));
const {h, ref, effectScope} = require('vue');
const {renderToString} = require('vue/server-renderer');
const vite = await createServer({root: frontend, mode: 'electron', logLevel: 'error',
  server: {middlewareMode: true, hmr: false, watch: null}, optimizeDeps: {noDiscovery: true}});
try {
  const {readEvent} = await vite.ssrLoadModule('/@fs/' + join(root, 'electron/src/contracts.ts'));
  const {default: Bar} = await vite.ssrLoadModule('/src/components/LiveGameBar.vue');
  const {useLiveGame} = await vite.ssrLoadModule('/src/composables/useLiveGame.ts');
  const {hostSleeping} = await vite.ssrLoadModule('/src/hostActivity.ts');
  for (const [key, payload] of Object.entries(samples)) {
    // Only the host transport and wall-clock arrival time are substituted.
    const {payload: live} = readEvent({seq: 1, topic: 'live.snapshot',
      payload: {...payload, capturedAtMs: Date.now()}});
    let receive;
    globalThis.window = {leaguepingo: {subscribe(fn) {
      receive = fn;
      return () => { receive = undefined; };
    }}};
    const scope = effectScope();
    const {connectionId, gameId, queueId} = live;
    const session = ref({connectionId, gameId, queueId, connected: true, phase: 'InProgress'});
    const view = scope.run(() => useLiveGame(session));
    let html;
    try {
      const send = data => receive({name: 'leaguepingo:live', data});
      send(live);
      assert.equal(view.value, live);
      html = await renderToString(h(Bar, {live: view.value}));
      hostSleeping.value = true;
      assert.equal(view.value, null);
      hostSleeping.value = false;
      assert.equal(view.value, live);
      send({...live, seq: live.seq + 1, capturedAtMs: Date.now() - 4000});
      send(live);
      assert.equal(view.value, null);
      send({...live, seq: live.seq + 2});
      assert(view.value);
      session.value.gameId++;
      assert.equal(view.value, null);
    } finally {
      scope.stop();
      delete globalThis.window;
    }
    assert.equal(receive, undefined);
    const text = html.replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim();
    console.log(key, text);
    assert.match(text, /00:04/);
    assert.equal(text.includes('持有 125 金'), key !== 'noGold');
    assert.equal(text.includes('合成需'), live.buildAdvice.status === 'ready');
    assert.equal(text.includes('装备版本不匹配'), ['noPatch', 'wrongPatch'].includes(key));
    assert(!html.includes('synthetic') && !html.includes('private'));
    if (key === 'noGold') assert(!/还差|金币足够/.test(text));
    if (key === 'rift') assert(text.includes('还差 ' + (live.buildAdvice.suggestions[0].remainingGold - 125) + ' 金'));
  }
} finally {
  await vite.close();
}
