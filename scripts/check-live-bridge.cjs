// Called by TestElectronRankedBridge after the host TypeScript build.
const assert = require('node:assert/strict');
const { readFileSync } = require('node:fs');
const { readEvent } = require('../electron/dist/contracts.js');
const { validQuick } = require('../electron/dist/quickGate.js');

const frames = readFileSync(0, 'utf8').trim().split('\n');
assert.equal(frames.length, 2 * 331);
for (const [index, line] of frames.entries()) {
  const [payload, quick] = JSON.parse(line);
  const { focus, seq, gameTimeSec: second, queueId } = payload;
  const where = 'queue ' + queueId + ' at ' + second + 's';
  assert.equal(queueId, index < 331 ? 420 : 440, where);
  assert.equal(second, 120 + index % 331, where);
  assert.doesNotThrow(() => readEvent({ topic: 'live.snapshot', seq, payload }), where);
  assert.ok(validQuick(quick), where);
  assert.equal(quick.liveSeq, seq, where);
  assert.equal(quick.generation, focus.generation, where);
  assert.equal(quick.expires, focus.expiresAtMs, where);
  for (const key of ['allies', 'opponents', 'feedback', 'impact']) {
    assert.equal(quick.rows[key], focus[key], where + ' ' + key);
  }
  assert.equal(quick.pushStart, focus.push?.start, where);
  assert.equal(quick.pushEnd, focus.push?.end, where);
  const { state, trend } = focus.situation;
  const header = ['conflicting', 'unknown'].includes(state)
    ? undefined : [state, trend].filter(Boolean).join(':');
  assert.equal(quick.rows.situation, header, where);

  // Also enforce non-empty scenarios in case both producers silently drop data.
  if (second === 120) assert.equal(state, 'conflicting', where);
  if (second === 136) {
    assert.equal(focus.feedback, queueId === 440 ? undefined : 'clean', where);
    assert.equal(quick.rows.share !== undefined, queueId === 420, where);
  }
  if (second === 138) assert.equal(focus.feedback, 'clean', where);
  if (second === 250) assert.equal(trend, 'improving', where);
  if (second === 350) assert.equal(trend, 'worsening', where);
  if (second === 299 || second === 300) {
    assert.ok(focus.allies && focus.opponents, where);
    const progress = {start:0,end:240,allies:'103,222'};
    const acceptProgress = value => readEvent({ topic:'live.snapshot', seq,
      payload:{...payload,focus:{...focus,progress:value}} });
    assert.doesNotThrow(() => acceptProgress(progress), where);
    for (const edit of [{allies:'103,103'}, {opponents:'222'}, {end:second}, {start:1}, {name:'extra'}]) {
      assert.throws(() => acceptProgress({...progress,...edit}), where);
    }
    const route = focus.push.routes[0];
    assert.equal(route.structures, second === 299 ? 2 : 1, where);
    assert.equal(route.objectives, second === 299 ? 0 : 1, where);
    assert.equal(route.structures + route.objectives, 2, where);
    assert.equal(route.afterEpic, second === 299 ? 1 : undefined, where);
    for (const invalid of [-1, 0.5, route.structures + 1, '1']) {
      const changed = structuredClone(payload);
      changed.focus.push.routes[0].afterEpic = invalid;
      assert.throws(() => readEvent({ topic: 'live.snapshot', seq, payload: changed }), where);
    }
  }
  if (second === 399 || second === 400) {
    assert.equal(focus.push.routes.length, second === 399 ? 2 : 1, where);
    assert.equal(!!focus.allies, second === 399, where);
    assert.ok(focus.opponents, where);
  }
}
